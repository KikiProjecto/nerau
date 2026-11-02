// Package exec implements Module 4: raw transaction submission through a
// private order flow (Jito bundles on Solana, Flashbots on EVM) instead of a
// public DEX router.
package exec

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"time"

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
	TokenRaw uint64 // base units credited (buy) or debited (sell)
	Decimals uint8
	SOLDelta int64 // fee payer lamport change, signed
	Slot     uint64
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
// verifier makes live execution fail after landing instead of reporting an
// unverified fill.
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
	res := &model.TradeResult{
		Chain:       req.Chain,
		Token:       req.Token,
		Side:        req.Side,
		AmountSOL:   req.AmountSOL,
		AmountToken: req.AmountToken,
		PriceUSD:    req.PriceUSD,
		TipSOL:      req.TipSOL,
		Simulated:   j.cfg.Trade.DryRun,
		At:          time.Now().UTC(),
	}
	if res.AmountToken <= 0 && res.PriceUSD > 0 {
		res.AmountToken = res.AmountSOL / res.PriceUSD
	}
	if res.PriceUSD <= 0 && res.AmountToken > 0 {
		res.PriceUSD = res.AmountSOL / res.AmountToken
	}
	if j.cfg.Trade.DryRun {
		res.Signature = "dryrun-" + req.Token
		slog.Info("dry-run execution", "side", req.Side, "token", req.Token, "amount_sol", req.AmountSOL)
		return res, nil
	}

	built, err := build(ctx, req)
	if err != nil {
		return nil, err
	}
	bundleID, err := j.sendBundle(ctx, built.Base64)
	if err != nil {
		return nil, err
	}
	status, err := j.awaitBundle(ctx, bundleID)
	if err != nil {
		return nil, err
	}
	res.BundleID = bundleID
	res.Signature = status.Signature
	if j.verifier == nil {
		return nil, fmt.Errorf("transaction %s landed but no fill verifier is configured; not reporting an unverified fill", status.Signature)
	}
	fill, err := j.verifier.VerifyFill(ctx, status.Signature, req.Token, req.Side)
	if err != nil {
		return nil, fmt.Errorf("verify fill %s: %w", status.Signature, err)
	}
	switch req.Side {
	case model.SideBuy:
		if fill.TokenRaw < built.MinOutRaw {
			return nil, fmt.Errorf("fill %s underfilled: received %d raw token units, quote minimum %d", status.Signature, fill.TokenRaw, built.MinOutRaw)
		}
		res.AmountToken = uiAmount(fill.TokenRaw, fill.Decimals)
		if fill.SOLDelta < 0 {
			res.AmountSOL = uiAmount(uint64(-fill.SOLDelta), 9)
		}
	case model.SideSell:
		if fill.TokenRaw < built.InRaw {
			return nil, fmt.Errorf("fill %s sold %d raw token units, order was for %d", status.Signature, fill.TokenRaw, built.InRaw)
		}
		res.AmountToken = uiAmount(built.InRaw, fill.Decimals)
		// Proceeds come from the chain, never from the quote: a sell that nets
		// no SOL must not book the estimate as realised.
		res.AmountSOL = 0
		if fill.SOLDelta > 0 {
			res.AmountSOL = uiAmount(uint64(fill.SOLDelta), 9)
		}
	}
	if res.AmountToken > 0 {
		res.PriceUSD = res.AmountSOL / res.AmountToken
	}
	res.Verified = true
	return res, nil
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
	v := body.Result.Value[0]
	if failure := bundleFailure(v.Err); failure != "" {
		return bundleStatus{}, fmt.Errorf("bundle %s landed with error: %s", bundleID, failure)
	}
	out := bundleStatus{ConfirmationStatus: v.ConfirmationStatus}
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
		"params":  []any{[]string{base64Tx}},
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
	return body.Result, nil
}

// MockExecutor records intents without touching the network. It is the
// default while TRADE_ENABLED is false.
type MockExecutor struct{}

// Buy implements the pipeline's executor contract.
func (MockExecutor) Buy(_ context.Context, req model.TradeRequest) (*model.TradeResult, error) {
	return mockResult(req), nil
}

// Sell implements the pipeline's executor contract.
func (MockExecutor) Sell(_ context.Context, req model.TradeRequest) (*model.TradeResult, error) {
	return mockResult(req), nil
}

func mockResult(req model.TradeRequest) *model.TradeResult {
	res := &model.TradeResult{
		Chain: req.Chain, Token: req.Token, Side: req.Side,
		Signature: "mock-" + req.Token, AmountSOL: req.AmountSOL,
		AmountToken: req.AmountToken, PriceUSD: req.PriceUSD,
		TipSOL: req.TipSOL, Simulated: true, At: time.Now().UTC(),
	}
	if res.AmountToken <= 0 && res.PriceUSD > 0 {
		res.AmountToken = res.AmountSOL / res.PriceUSD
	}
	return res
}
