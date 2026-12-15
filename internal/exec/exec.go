// Package exec implements Module 4: Solana transaction submission through
// Jito bundles, with fill accounting verified from chain balance deltas.
package exec

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/gagliardetto/solana-go"

	"nerau/internal/config"
	"nerau/internal/model"
)

// BuiltTransaction is a signed swap together with the bounds its quote
// guarantees, so the fill can be checked against the order that was sent.
type BuiltTransaction struct {
	Base64    string
	InRaw     uint64 // buy: lamports spent; sell: token base units sold
	MinOutRaw uint64 // buy: minimum token base units the quote guarantees
}

// TxBuilder turns a trade intent into a signed, base64-encoded transaction.
type TxBuilder interface {
	BuildBuy(ctx context.Context, req model.TradeRequest) (BuiltTransaction, error)
	BuildSell(ctx context.Context, req model.TradeRequest) (BuiltTransaction, error)
}

// Fill is the on-chain result of a landed transaction.
type Fill struct {
	TokenRaw      uint64 // base units credited (buy) or debited (sell)
	Decimals      uint8
	SOLDelta      int64 // fee payer lamport change, signed
	Slot          uint64
	MessageDigest string
}

// FillVerifier reads the landed transaction and reports the wallet's balance
// deltas. A confirmed status alone is not a fill.
type FillVerifier interface {
	VerifyFill(ctx context.Context, signature, mint string, side model.Side) (Fill, error)
}

// UnimplementedBuilder refuses to build transactions. It exists so the
// executor cannot silently pretend to trade: arming live trading without a
// real builder fails at startup, not at the moment a signal fires.
type UnimplementedBuilder struct{}

// BuildBuy implements TxBuilder.
func (UnimplementedBuilder) BuildBuy(context.Context, model.TradeRequest) (BuiltTransaction, error) {
	return BuiltTransaction{}, fmt.Errorf("no transaction builder configured: wire a solana-go builder before setting TRADE_DRY_RUN=false")
}

// BuildSell implements TxBuilder.
func (UnimplementedBuilder) BuildSell(context.Context, model.TradeRequest) (BuiltTransaction, error) {
	return BuiltTransaction{}, fmt.Errorf("no transaction builder configured: wire a solana-go builder before setting TRADE_DRY_RUN=false")
}

// JitoExecutor submits transactions as Jito bundles so they reach the
// validator directly, skipping the public mempool and sandwich bots.
type JitoExecutor struct {
	cfg      *config.Config
	builder  TxBuilder
	verifier FillVerifier
	http     *http.Client
}

// NewJitoExecutor builds the executor. A nil builder falls back to
// UnimplementedBuilder, which keeps dry-run safe and live trading loud. A nil
// verifier refuses live execution before submission.
func NewJitoExecutor(cfg *config.Config, builder TxBuilder, verifier FillVerifier) *JitoExecutor {
	if builder == nil {
		builder = UnimplementedBuilder{}
	}
	return &JitoExecutor{
		cfg:      cfg,
		builder:  builder,
		verifier: verifier,
		http:     &http.Client{Timeout: 5 * time.Second},
	}
}

// Buy executes a buy order.
func (j *JitoExecutor) Buy(ctx context.Context, req model.TradeRequest) (*model.TradeResult, error) {
	return j.execute(ctx, req, j.builder.BuildBuy)
}

// Sell executes a sell order.
func (j *JitoExecutor) Sell(ctx context.Context, req model.TradeRequest) (*model.TradeResult, error) {
	return j.execute(ctx, req, j.builder.BuildSell)
}

func (j *JitoExecutor) execute(ctx context.Context, req model.TradeRequest, build func(context.Context, model.TradeRequest) (BuiltTransaction, error)) (*model.TradeResult, error) {
	if req.Chain != model.ChainSolana || (req.Side != model.SideBuy && req.Side != model.SideSell) {
		return nil, fmt.Errorf("invalid Solana trade intent")
	}
	// Freeze the observation before building. A slow confirmation must not
	// silently change the rate or its timestamp on the resulting receipt.
	var quote *model.NativePrice
	if err := req.USDQuote.Validate(time.Now().UTC(), config.NativePriceMaxAge); err != nil {
		if req.Side == model.SideBuy {
			return nil, fmt.Errorf("buy accounting: %w", err)
		}
	} else {
		copy := *req.USDQuote
		quote = &copy
	}
	req.USDQuote = quote
	if j.cfg.Trade.DryRun {
		res, err := simulatedResult(req, "dryrun-")
		if err != nil {
			return nil, err
		}
		slog.Info("dry-run execution", "side", req.Side, "token", req.Token, "amount_sol", req.AmountSOL)
		return res, nil
	}
	if j.verifier == nil {
		return nil, fmt.Errorf("no fill verifier configured; refusing to submit")
	}

	built, err := build(ctx, req)
	if err != nil {
		return nil, err
	}
	if built.InRaw == 0 || (req.Side == model.SideBuy && built.MinOutRaw == 0) {
		return nil, fmt.Errorf("transaction builder returned missing fill bounds")
	}
	binding, err := bindSignedTransaction(built.Base64)
	if err != nil || binding.payer.String() != j.cfg.Trade.SubWallet {
		return nil, fmt.Errorf("transaction builder returned an invalid signed transaction identity")
	}
	if req.Side == model.SideBuy {
		if err := quote.Validate(time.Now().UTC(), config.NativePriceMaxAge); err != nil {
			return nil, fmt.Errorf("buy accounting before submission: %w", err)
		}
	}
	bundleID, err := j.sendBundle(ctx, built.Base64)
	if err != nil {
		return nil, &UncertainOutcome{Signature: binding.signature, Cause: err}
	}
	status, err := j.awaitBundle(ctx, bundleID)
	if err != nil {
		return nil, &UncertainOutcome{BundleID: bundleID, Signature: binding.signature, Cause: err}
	}
	unverified := func(cause error) (*model.TradeResult, error) {
		return nil, &UncertainOutcome{BundleID: bundleID, Signature: binding.signature, Cause: cause}
	}
	if status.Signature != binding.signature {
		return unverified(fmt.Errorf("bundle status does not match the submitted transaction signature"))
	}
	fill, err := j.verifier.VerifyFill(ctx, binding.signature, req.Token, req.Side)
	if err != nil {
		return unverified(fmt.Errorf("verify fill: %w", err))
	}
	if fill.MessageDigest != binding.messageDigest {
		return unverified(fmt.Errorf("fill does not match the submitted transaction message"))
	}
	res := &model.TradeResult{
		Chain: req.Chain, Token: req.Token, Side: req.Side,
		BundleID: bundleID, Signature: status.Signature, TipSOL: req.TipSOL,
		At: time.Now().UTC(),
	}
	if fill.TokenRaw == 0 {
		return unverified(fmt.Errorf("fill moved no tokens"))
	}
	switch req.Side {
	case model.SideBuy:
		if fill.TokenRaw < built.MinOutRaw {
			return unverified(fmt.Errorf("underfilled: received %d raw token units, quote minimum %d", fill.TokenRaw, built.MinOutRaw))
		}
		res.AmountToken = uiAmount(fill.TokenRaw, fill.Decimals)
		if fill.SOLDelta >= 0 {
			return unverified(fmt.Errorf("no verified SOL debit for buy"))
		}
		res.AmountSOL = -float64(fill.SOLDelta) / 1e9
	case model.SideSell:
		if fill.TokenRaw != built.InRaw {
			return unverified(fmt.Errorf("sold %d raw token units, order was for %d", fill.TokenRaw, built.InRaw))
		}
		res.AmountToken = uiAmount(fill.TokenRaw, fill.Decimals)
		// Preserve negative net proceeds too: fees can exceed a dust sale.
		res.AmountSOL = float64(fill.SOLDelta) / 1e9
	}
	res.PriceSOL = res.AmountSOL / res.AmountToken
	if err := res.ValidateNative(); err != nil {
		return unverified(err)
	}
	if err := res.ValueUSD(quote); err != nil {
		// The fill already happened. Keep its verified native accounting even
		// if a USD mark cannot be represented; never substitute a request price.
		slog.Warn("fill USD valuation unavailable", "token", req.Token)
	}
	res.Verified = true
	return res, nil
}

type transactionBinding struct {
	signature     string
	messageDigest string
	payer         solana.PublicKey
}

func bindSignedTransaction(encoded string) (transactionBinding, error) {
	if len(encoded) > base64.StdEncoding.EncodedLen(stageWireLimit) {
		return transactionBinding{}, fmt.Errorf("signed transaction exceeds the local decode limit")
	}
	raw, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || len(raw) == 0 || base64.StdEncoding.EncodeToString(raw) != encoded {
		return transactionBinding{}, fmt.Errorf("signed transaction encoding is not canonical")
	}
	tx, err := solana.TransactionFromBase64(encoded)
	if err != nil {
		return transactionBinding{}, fmt.Errorf("signed transaction cannot be decoded")
	}
	canonical, err := tx.MarshalBinary()
	if err != nil || !bytes.Equal(raw, canonical) {
		return transactionBinding{}, fmt.Errorf("signed transaction bytes are not canonical")
	}
	return bindTransaction(tx)
}

func bindTransaction(tx *solana.Transaction) (transactionBinding, error) {
	if tx == nil || len(tx.Message.AccountKeys) == 0 || tx.Message.Header.NumRequiredSignatures != 1 || len(tx.Signatures) != 1 {
		return transactionBinding{}, fmt.Errorf("transaction signature count is invalid")
	}
	message, err := tx.Message.MarshalBinary()
	if err != nil || !ed25519.Verify(ed25519.PublicKey(tx.Message.AccountKeys[0][:]), message, tx.Signatures[0][:]) {
		return transactionBinding{}, fmt.Errorf("transaction signature does not authenticate its message")
	}
	return transactionBinding{signature: tx.Signatures[0].String(), messageDigest: stageMessageDigest(string(message)), payer: tx.Message.AccountKeys[0]}, nil
}

// uiAmount converts base units to whole units.
func uiAmount(raw uint64, decimals uint8) float64 {
	return float64(raw) / math.Pow10(int(decimals))
}

type bundleStatus struct {
	Signature          string
	ConfirmationStatus string
}

// awaitBundle polls until the bundle is confirmed on-chain. A bundle ID is not
// a transaction signature, so it is never returned as proof of a fill.
func (j *JitoExecutor) awaitBundle(ctx context.Context, bundleID string) (bundleStatus, error) {
	deadline := time.Now().Add(30 * time.Second)
	for {
		status, err := j.bundleStatus(ctx, bundleID)
		if err != nil {
			return bundleStatus{}, err
		}
		switch status.ConfirmationStatus {
		case "confirmed", "finalized":
			if status.Signature == "" {
				return bundleStatus{}, fmt.Errorf("bundle %s confirmed but Jito returned no transaction signature", bundleID)
			}
			return status, nil
		case "failed", "rejected":
			return bundleStatus{}, fmt.Errorf("bundle %s %s", bundleID, status.ConfirmationStatus)
		}
		if time.Now().After(deadline) {
			return bundleStatus{}, fmt.Errorf("bundle %s not confirmed within 30s; it may still land, verify before retrying", bundleID)
		}
		select {
		case <-ctx.Done():
			return bundleStatus{}, ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}

func (j *JitoExecutor) bundleStatus(ctx context.Context, bundleID string) (bundleStatus, error) {
	payload, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "getBundleStatuses",
		"params":  []any{[]string{bundleID}},
	})
	if err != nil {
		return bundleStatus{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, j.cfg.Trade.JitoURL+"/api/v1/getBundleStatuses", bytes.NewReader(payload))
	if err != nil {
		return bundleStatus{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := j.http.Do(req)
	if err != nil {
		return bundleStatus{}, fmt.Errorf("jito getBundleStatuses: %w", err)
	}
	defer func() { _ = res.Body.Close() }()

	var body struct {
		Result struct {
			Value []struct {
				Transactions       []string        `json:"transactions"`
				ConfirmationStatus string          `json:"confirmation_status"`
				Err                json.RawMessage `json:"err"`
			} `json:"value"`
		} `json:"result"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return bundleStatus{}, fmt.Errorf("jito getBundleStatuses decode: %w", err)
	}
	if body.Error != nil {
		return bundleStatus{}, fmt.Errorf("jito getBundleStatuses: %s", body.Error.Message)
	}
	if len(body.Result.Value) == 0 {
		return bundleStatus{}, nil // still pending
	}
	if len(body.Result.Value) != 1 {
		return bundleStatus{}, fmt.Errorf("bundle status returned multiple bundle results")
	}
	v := body.Result.Value[0]
	if failure := bundleFailure(v.Err); failure != "" {
		return bundleStatus{}, fmt.Errorf("bundle %s landed with error: %s", bundleID, failure)
	}
	out := bundleStatus{ConfirmationStatus: v.ConfirmationStatus}
	if len(v.Transactions) > 1 {
		return bundleStatus{}, fmt.Errorf("bundle status returned multiple transaction signatures")
	}
	if len(v.Transactions) > 0 {
		out.Signature = v.Transactions[0]
	}
	return out, nil
}

// bundleFailure returns the error payload of a bundle status, or "" when the
// transaction succeeded. Jito encodes success as {"Ok": null}.
func bundleFailure(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return string(raw)
	}
	if detail, ok := fields["Err"]; ok && string(detail) != "null" {
		return string(detail)
	}
	return ""
}

// sendBundle posts a single-transaction bundle to the block engine.
func (j *JitoExecutor) sendBundle(ctx context.Context, base64Tx string) (string, error) {
	payload, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "sendBundle",
		"params":  []any{[]string{base64Tx}, map[string]string{"encoding": "base64"}},
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, j.cfg.Trade.JitoURL+"/api/v1/bundles", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := j.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("jito sendBundle: %w", err)
	}
	defer func() { _ = res.Body.Close() }()

	var body struct {
		Result string `json:"result"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return "", fmt.Errorf("jito decode: %w", err)
	}
	if body.Error != nil {
		return "", fmt.Errorf("jito sendBundle: %s", body.Error.Message)
	}
	bundleID := strings.TrimSpace(body.Result)
	if bundleID == "" {
		return "", fmt.Errorf("jito sendBundle: missing bundle ID")
	}
	if bundleID != body.Result {
		return "", fmt.Errorf("jito sendBundle: malformed bundle ID")
	}
	return bundleID, nil
}

// MockExecutor records intents without touching the network. It is the
// default while TRADE_ENABLED is false.
type MockExecutor struct{}

// ErrSimulationMarkUnavailable means a synthetic fill could not be estimated
// from a measured token mark and a valid SOL/USD observation. It is not a fill.
var ErrSimulationMarkUnavailable = errors.New("simulation mark unavailable")

// Buy implements the pipeline's executor contract.
func (MockExecutor) Buy(_ context.Context, req model.TradeRequest) (*model.TradeResult, error) {
	return simulatedResult(req, "mock-")
}

// Sell implements the pipeline's executor contract.
func (MockExecutor) Sell(_ context.Context, req model.TradeRequest) (*model.TradeResult, error) {
	return simulatedResult(req, "mock-")
}

// simulatedResult estimates spot quantities with an explicit conversion. Fees,
// slippage and account rent are not modelled; it can never be a verified fill.
func simulatedResult(req model.TradeRequest, prefix string) (*model.TradeResult, error) {
	if req.Chain != model.ChainSolana {
		return nil, fmt.Errorf("simulation requires Solana")
	}
	if !model.Finite(req.PriceUSD) || req.PriceUSD <= 0 {
		return nil, fmt.Errorf("%w: positive token USD price required", ErrSimulationMarkUnavailable)
	}
	if err := req.USDQuote.Validate(time.Now().UTC(), config.NativePriceMaxAge); err != nil {
		return nil, fmt.Errorf("%w: SOL/USD conversion required", ErrSimulationMarkUnavailable)
	}
	res := &model.TradeResult{
		Chain: req.Chain, Token: req.Token, Side: req.Side,
		Signature: prefix + req.Token,
		TipSOL:    req.TipSOL, Simulated: true, At: time.Now().UTC(),
	}
	switch req.Side {
	case model.SideBuy:
		res.AmountSOL = req.AmountSOL
		res.AmountToken = req.AmountSOL * req.USDQuote.USDPerSOL / req.PriceUSD
	case model.SideSell:
		res.AmountToken = req.AmountToken
		res.AmountSOL = req.AmountToken * req.PriceUSD / req.USDQuote.USDPerSOL
	default:
		return nil, fmt.Errorf("unknown simulated trade side")
	}
	res.PriceSOL = res.AmountSOL / res.AmountToken
	if err := res.ValueUSD(req.USDQuote); err != nil {
		return nil, err
	}
	return res, nil
}
