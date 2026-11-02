package exec

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"

	"nerau/internal/config"
	"nerau/internal/model"
)

const jupiterTimeout = 15 * time.Second

// SolanaBuilder quotes swaps on Jupiter for the configured wallet, has Jupiter
// add the Jito tip to the transaction, and signs it with TRADE_PRIVATE_KEY.
// Nothing here broadcasts; the executor submits the result as a bundle.
type SolanaBuilder struct {
	cfg    *config.Config
	http   *http.Client
	rpc    *rpc.Client
	wallet solana.PublicKey
	key    solana.PrivateKey
}

// NewSolanaBuilder verifies that TRADE_WALLET is the public key of
// TRADE_PRIVATE_KEY before any transaction can be signed.
func NewSolanaBuilder(cfg *config.Config) (*SolanaBuilder, error) {
	wallet, err := solana.PublicKeyFromBase58(cfg.Trade.SubWallet)
	if err != nil {
		return nil, fmt.Errorf("TRADE_WALLET is not a Solana address: %w", err)
	}
	key, err := solana.PrivateKeyFromBase58(cfg.Trade.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("TRADE_PRIVATE_KEY is not a base58 ed25519 key: %w", err)
	}
	if !key.PublicKey().Equals(wallet) {
		return nil, fmt.Errorf("TRADE_WALLET does not match the public key of TRADE_PRIVATE_KEY")
	}
	return newSolanaBuilder(cfg, wallet, key, rpc.New(cfg.Solana.RPCURL)), nil
}

func newSolanaBuilder(cfg *config.Config, wallet solana.PublicKey, key solana.PrivateKey, client *rpc.Client) *SolanaBuilder {
	return &SolanaBuilder{
		cfg:    cfg,
		http:   &http.Client{Timeout: jupiterTimeout},
		rpc:    client,
		wallet: wallet,
		key:    key,
	}
}

// BuildBuy swaps SOL for req.Token.
func (b *SolanaBuilder) BuildBuy(ctx context.Context, req model.TradeRequest) (BuiltTransaction, error) {
	lamports, err := toRaw(req.AmountSOL, 9, "TRADE_AMOUNT_SOL")
	if err != nil {
		return BuiltTransaction{}, err
	}
	mint, err := solana.PublicKeyFromBase58(req.Token)
	if err != nil {
		return BuiltTransaction{}, fmt.Errorf("token %q is not a Solana mint: %w", req.Token, err)
	}
	quote, raw, err := b.quote(ctx, solana.SolMint.String(), mint.String(), lamports, req.SlippagePct)
	if err != nil {
		return BuiltTransaction{}, err
	}
	minOut, err := strconv.ParseUint(quote.OtherAmountThreshold, 10, 64)
	if err != nil {
		return BuiltTransaction{}, fmt.Errorf("jupiter minimum out %q: %w", quote.OtherAmountThreshold, err)
	}
	built, err := b.swap(ctx, raw, req.TipSOL)
	if err != nil {
		return BuiltTransaction{}, err
	}
	built.InRaw = lamports
	built.MinOutRaw = minOut
	return built, nil
}

// BuildSell sells the wallet's actual on-chain balance of req.Token. The
// requested size is ignored so a stale ledger quantity cannot ask the chain for
// tokens that are not there.
func (b *SolanaBuilder) BuildSell(ctx context.Context, req model.TradeRequest) (BuiltTransaction, error) {
	mint, err := solana.PublicKeyFromBase58(req.Token)
	if err != nil {
		return BuiltTransaction{}, fmt.Errorf("token %q is not a Solana mint: %w", req.Token, err)
	}
	raw, err := b.tokenBalanceRaw(ctx, mint)
	if err != nil {
		return BuiltTransaction{}, err
	}
	if raw == 0 {
		return BuiltTransaction{}, fmt.Errorf("wallet holds no %s to sell", req.Token)
	}
	_, rawQuote, err := b.quote(ctx, mint.String(), solana.SolMint.String(), raw, req.SlippagePct)
	if err != nil {
		return BuiltTransaction{}, err
	}
	built, err := b.swap(ctx, rawQuote, req.TipSOL)
	if err != nil {
		return BuiltTransaction{}, err
	}
	built.InRaw = raw
	return built, nil
}

// jupiterQuote is the subset of the quote response the builder enforces.
type jupiterQuote struct {
	PriceImpactPct       string `json:"priceImpactPct"`
	OtherAmountThreshold string `json:"otherAmountThreshold"`
}

// quote fetches a quote and rejects it when the route price impact exceeds the
// configured limit. Jupiter reports priceImpactPct as a fraction, so it is
// multiplied by 100 to compare with the percent limit. The raw body is
// returned because Jupiter needs fields the builder does not model.
func (b *SolanaBuilder) quote(ctx context.Context, inputMint, outputMint string, amount uint64, slippagePct float64) (jupiterQuote, json.RawMessage, error) {
	params := url.Values{}
	params.Set("inputMint", inputMint)
	params.Set("outputMint", outputMint)
	params.Set("amount", strconv.FormatUint(amount, 10))
	params.Set("slippageBps", strconv.Itoa(int(math.Round(slippagePct*100))))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.cfg.Trade.JupiterBaseURL+"/swap/v1/quote?"+params.Encode(), nil)
	if err != nil {
		return jupiterQuote{}, nil, err
	}
	body, err := b.do(req)
	if err != nil {
		return jupiterQuote{}, nil, fmt.Errorf("jupiter quote: %w", err)
	}
	var quote jupiterQuote
	if err := json.Unmarshal(body, &quote); err != nil {
		return jupiterQuote{}, nil, fmt.Errorf("jupiter quote decode: %w", err)
	}
	impact, err := strconv.ParseFloat(quote.PriceImpactPct, 64)
	if err != nil {
		return jupiterQuote{}, nil, fmt.Errorf("jupiter quote price impact %q: %w", quote.PriceImpactPct, err)
	}
	if impactPct := impact * 100; impactPct > b.cfg.Trade.MaxPriceImpactPct {
		return jupiterQuote{}, nil, fmt.Errorf("quote price impact %.2f%% exceeds limit %.2f%%", impactPct, b.cfg.Trade.MaxPriceImpactPct)
	}
	return quote, body, nil
}

// swap builds and signs the transaction.
func (b *SolanaBuilder) swap(ctx context.Context, rawQuote json.RawMessage, tipSOL float64) (BuiltTransaction, error) {
	payload := map[string]any{
		"quoteResponse":             rawQuote,
		"userPublicKey":             b.wallet.String(),
		"wrapAndUnwrapSol":          true,
		"dynamicComputeUnitLimit":   true,
		"prioritizationFeeLamports": nil,
	}
	if tipSOL > 0 {
		tip, err := toRaw(tipSOL, 9, "TRADE_JITO_TIP_SOL")
		if err != nil {
			return BuiltTransaction{}, err
		}
		payload["prioritizationFeeLamports"] = map[string]uint64{"jitoTipLamports": tip}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return BuiltTransaction{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.cfg.Trade.JupiterBaseURL+"/swap/v1/swap", bytes.NewReader(body))
	if err != nil {
		return BuiltTransaction{}, err
	}
	resp, err := b.do(req)
	if err != nil {
		return BuiltTransaction{}, fmt.Errorf("jupiter swap: %w", err)
	}
	var out struct {
		SwapTransaction string          `json:"swapTransaction"`
		SimulationError json.RawMessage `json:"simulationError"`
	}
	if err := json.Unmarshal(resp, &out); err != nil {
		return BuiltTransaction{}, fmt.Errorf("jupiter swap decode: %w", err)
	}
	if simErr := string(out.SimulationError); simErr != "" && simErr != "null" && simErr != "{}" {
		return BuiltTransaction{}, fmt.Errorf("jupiter swap simulation failed: %.500s", simErr)
	}
	if out.SwapTransaction == "" {
		return BuiltTransaction{}, fmt.Errorf("jupiter swap returned no transaction")
	}
	signed, err := b.sign(out.SwapTransaction)
	if err != nil {
		return BuiltTransaction{}, err
	}
	return BuiltTransaction{Base64: signed}, nil
}

// sign refuses a transaction that was not built for this wallet and requires
// exactly one signer, then signs the message with TRADE_PRIVATE_KEY.
func (b *SolanaBuilder) sign(encoded string) (string, error) {
	tx, err := solana.TransactionFromBase64(encoded)
	if err != nil {
		return "", fmt.Errorf("decode jupiter transaction: %w", err)
	}
	if len(tx.Message.AccountKeys) == 0 || !tx.Message.AccountKeys[0].Equals(b.wallet) {
		return "", fmt.Errorf("jupiter transaction fee payer is not TRADE_WALLET")
	}
	if n := tx.Message.Header.NumRequiredSignatures; n != 1 {
		return "", fmt.Errorf("jupiter transaction requires %d signers, want exactly 1", n)
	}
	if _, err := tx.Sign(func(key solana.PublicKey) *solana.PrivateKey {
		if key.Equals(b.wallet) {
			return &b.key
		}
		return nil
	}); err != nil {
		return "", fmt.Errorf("sign jupiter transaction: %w", err)
	}
	return tx.ToBase64()
}

// tokenBalanceRaw reads the wallet's associated token account balance in base
// units. A missing account is a zero balance.
func (b *SolanaBuilder) tokenBalanceRaw(ctx context.Context, mint solana.PublicKey) (uint64, error) {
	info, err := b.rpc.GetAccountInfo(ctx, mint)
	if err != nil {
		return 0, fmt.Errorf("rpc getAccountInfo %s: %w", mint, err)
	}
	if info == nil || info.Value == nil {
		return 0, fmt.Errorf("mint %s not found on chain", mint)
	}
	ata, _, err := solana.FindAssociatedTokenAddressWithProgram(b.wallet, mint, info.Value.Owner)
	if err != nil {
		return 0, fmt.Errorf("derive token account for %s: %w", mint, err)
	}
	bal, err := b.rpc.GetTokenAccountBalance(ctx, ata, rpc.CommitmentConfirmed)
	if err != nil {
		if errors.Is(err, rpc.ErrNotFound) {
			return 0, nil
		}
		return 0, fmt.Errorf("rpc getTokenAccountBalance %s: %w", ata, err)
	}
	if bal == nil || bal.Value == nil {
		return 0, fmt.Errorf("token account %s returned no balance", ata)
	}
	raw, err := strconv.ParseUint(bal.Value.Amount, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("token balance %q: %w", bal.Value.Amount, err)
	}
	return raw, nil
}

func (b *SolanaBuilder) do(req *http.Request) ([]byte, error) {
	req.Header.Set("Content-Type", "application/json")
	if b.cfg.Trade.JupiterAPIKey != "" {
		req.Header.Set("x-api-key", b.cfg.Trade.JupiterAPIKey)
	}
	res, err := b.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d: %.200s", res.StatusCode, body)
	}
	return body, nil
}

// toRaw converts a whole-unit amount to base units, rejecting values that are
// zero, non-positive, or too large to represent.
func toRaw(amount float64, decimals int, name string) (uint64, error) {
	scale := math.Pow10(decimals)
	if !(amount > 0) || amount*scale > float64(math.MaxUint64) {
		return 0, fmt.Errorf("%s must be a positive amount in range, got %v", name, amount)
	}
	raw := uint64(math.Round(amount * scale))
	if raw == 0 {
		return 0, fmt.Errorf("%s rounds to zero base units", name)
	}
	return raw, nil
}
