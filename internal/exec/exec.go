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
	"net/http"
	"time"

	"nerau/internal/config"
	"nerau/internal/model"
)

// TxBuilder turns a trade intent into a signed, base64-encoded transaction.
// Building a Solana transaction requires assembling the pump.fun/AMM swap
// instruction, the Jito tip transfer, the slippage guard and the signature —
// that is the one piece a live deployment must supply.
type TxBuilder interface {
	BuildBuy(ctx context.Context, req model.TradeRequest) (base64Tx string, err error)
	BuildSell(ctx context.Context, req model.TradeRequest) (base64Tx string, err error)
}

// UnimplementedBuilder refuses to build transactions. It exists so the
// executor cannot silently pretend to trade: arming live trading without a
// real builder fails at startup, not at the moment a signal fires.
type UnimplementedBuilder struct{}

// BuildBuy implements TxBuilder.
func (UnimplementedBuilder) BuildBuy(context.Context, model.TradeRequest) (string, error) {
	return "", fmt.Errorf("no transaction builder configured: wire a solana-go builder before setting TRADE_DRY_RUN=false")
}

// BuildSell implements TxBuilder.
func (UnimplementedBuilder) BuildSell(context.Context, model.TradeRequest) (string, error) {
	return "", fmt.Errorf("no transaction builder configured: wire a solana-go builder before setting TRADE_DRY_RUN=false")
}

// JitoExecutor submits transactions as Jito bundles so they reach the
// validator directly, skipping the public mempool and sandwich bots.
type JitoExecutor struct {
	cfg     *config.Config
	builder TxBuilder
	http    *http.Client
}

// NewJitoExecutor builds the executor. A nil builder falls back to
// UnimplementedBuilder, which keeps dry-run safe and live trading loud.
func NewJitoExecutor(cfg *config.Config, builder TxBuilder) *JitoExecutor {
	if builder == nil {
		builder = UnimplementedBuilder{}
	}
	return &JitoExecutor{
		cfg:     cfg,
		builder: builder,
		http:    &http.Client{Timeout: 5 * time.Second},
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

func (j *JitoExecutor) execute(ctx context.Context, req model.TradeRequest, build func(context.Context, model.TradeRequest) (string, error)) (*model.TradeResult, error) {
	res := &model.TradeResult{
		Chain:     req.Chain,
		Token:     req.Token,
		Side:      req.Side,
		AmountSOL: req.AmountSOL,
		TipSOL:    req.TipSOL,
		Simulated: j.cfg.Trade.DryRun,
		At:        time.Now().UTC(),
	}
	if j.cfg.Trade.DryRun {
		res.Signature = "dryrun-" + req.Token
		slog.Info("dry-run execution", "side", req.Side, "token", req.Token, "amount_sol", req.AmountSOL)
		return res, nil
	}

	tx, err := build(ctx, req)
	if err != nil {
		return nil, err
	}
	bundleID, err := j.sendBundle(ctx, tx)
	if err != nil {
		return nil, err
	}
	res.BundleID = bundleID
	res.Signature = bundleID
	return res, nil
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
	return &model.TradeResult{
		Chain: req.Chain, Token: req.Token, Side: req.Side,
		Signature: "mock-" + req.Token, AmountSOL: req.AmountSOL,
		TipSOL: req.TipSOL, Simulated: true, At: time.Now().UTC(),
	}, nil
}

// Sell implements the pipeline's executor contract.
func (MockExecutor) Sell(_ context.Context, req model.TradeRequest) (*model.TradeResult, error) {
	return &model.TradeResult{
		Chain: req.Chain, Token: req.Token, Side: req.Side,
		Signature: "mock-" + req.Token, AmountSOL: req.AmountSOL,
		TipSOL: req.TipSOL, Simulated: true, At: time.Now().UTC(),
	}, nil
}
