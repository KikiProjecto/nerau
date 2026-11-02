package source

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"

	"nerau/internal/config"
	"nerau/internal/model"
)

// SolanaListener tracks KOL wallets over the JSON-RPC WebSocket endpoint.
//
// It subscribes with logsSubscribe filtered by `mentions: [wallet]`, which
// pushes one notification per matching transaction, then resolves the
// transaction via getTransaction to see whether the wallet's token balance
// for a mint increased (a buy).
//
// ponytail: every wallet is subscribed on a single socket. Solana caps
// subscriptions per connection, so past a few hundred KOLs shard the wallet
// list across connections or move to the Yellowstone gRPC stream
// (accountSubscribe on the wallet's ATA) — same Listener interface either way.
type SolanaListener struct {
	cfg     *config.Config
	rpc     *http.Client
	nextID  atomic.Uint64
	backoff time.Duration
}

// NewSolanaListener builds the WebSocket listener.
func NewSolanaListener(cfg *config.Config) *SolanaListener {
	return &SolanaListener{
		cfg:     cfg,
		rpc:     &http.Client{Timeout: cfg.APIs.Timeout},
		backoff: time.Duration(cfg.Solana.ReconnectMinMs) * time.Millisecond,
	}
}

// Run implements Listener. It reconnects with exponential backoff and
// re-subscribes every wallet after each reconnect.
func (l *SolanaListener) Run(ctx context.Context, wallets []string, out chan<- model.BuyEvent) error {
	if len(wallets) == 0 {
		return fmt.Errorf("solana listener: no KOL wallets configured")
	}
	maxBackoff := time.Duration(l.cfg.Solana.ReconnectMaxMs) * time.Millisecond

	for {
		if err := l.session(ctx, wallets, out); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			slog.Warn("solana listener disconnected", "err", err, "retry_in", l.backoff)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(l.backoff):
		}
		l.backoff = min(l.backoff*2, maxBackoff)
	}
}

func (l *SolanaListener) session(ctx context.Context, wallets []string, out chan<- model.BuyEvent) error {
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, l.cfg.Solana.WSURL, nil)
	if err != nil {
		return fmt.Errorf("ws dial: %w", err)
	}
	defer func() { _ = conn.Close() }()

	if err := l.subscribe(ctx, conn, wallets); err != nil {
		return err
	}
	l.backoff = time.Duration(l.cfg.Solana.ReconnectMinMs) * time.Millisecond
	slog.Info("solana listener subscribed", "wallets", len(wallets))

	// Close the socket when the context is cancelled so the read loop unblocks.
	go func() {
		<-ctx.Done()
		_ = conn.Close()
	}()

	tracked := make(map[string]struct{}, len(wallets))
	for _, w := range wallets {
		tracked[w] = struct{}{}
	}

	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			return err
		}
		sig, slot, ok := parseNotification(raw)
		if !ok {
			continue
		}
		mint, owner, delta, err := l.resolve(ctx, sig, tracked)
		if err != nil {
			slog.Debug("skip signature", "sig", sig, "err", err)
			continue
		}
		ev := model.BuyEvent{
			Wallet:    owner,
			Token:     mint,
			Chain:     model.ChainSolana,
			Signature: sig,
			Slot:      slot,
			At:        time.Now().UTC(),
		}
		// Raw base units are exact; USD value is left to the market pillar.
		_ = delta
		select {
		case out <- ev:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (l *SolanaListener) subscribe(_ context.Context, conn *websocket.Conn, wallets []string) error {
	for _, w := range wallets {
		req := map[string]any{
			"jsonrpc": "2.0",
			"id":      l.nextID.Add(1),
			"method":  "logsSubscribe",
			"params": []any{
				map[string]any{"mentions": []string{w}},
				map[string]any{"commitment": "processed"},
			},
		}
		if err := conn.WriteJSON(req); err != nil {
			return fmt.Errorf("subscribe %s: %w", w, err)
		}
	}
	return nil
}

type logsNotification struct {
	Method string `json:"method"`
	Params struct {
		Result struct {
			Context struct {
				Slot uint64 `json:"slot"`
			} `json:"context"`
			Value struct {
				Signature string   `json:"signature"`
				Err       any      `json:"err"`
				Logs      []string `json:"logs"`
			} `json:"value"`
		} `json:"result"`
	} `json:"params"`
}

// parseNotification extracts the signature from a logsNotification frame.
// It only proves a tracked wallet touched the transaction; direction and mint
// are resolved by getTransaction.
func parseNotification(raw []byte) (sig string, slot uint64, ok bool) {
	var n logsNotification
	if err := json.Unmarshal(raw, &n); err != nil {
		return "", 0, false
	}
	v := n.Params.Result.Value
	if n.Method != "logsNotification" || v.Signature == "" || v.Err != nil {
		return "", 0, false
	}
	return v.Signature, n.Params.Result.Context.Slot, true
}

type tokenBalance struct {
	Owner string `json:"owner"`
	Mint  string `json:"mint"`
	UI    struct {
		Amount   string   `json:"amount"`
		Decimals int      `json:"decimals"`
		UIAmount *float64 `json:"uiAmount"`
	} `json:"uiTokenAmount"`
}

// Quote mints are what a tracked wallet pays with. A token delta alone is not
// a buy: transfers and airdrops also increase a balance.
const (
	solMint  = "So11111111111111111111111111111111111111112"
	usdcMint = "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v"
	usdtMint = "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB"
)

func isQuoteMint(mint string) bool {
	return mint == solMint || mint == usdcMint || mint == usdtMint
}

type accountKey struct {
	PubKey string `json:"pubkey"`
}

type txMeta struct {
	Err               any            `json:"err"`
	Fee               uint64         `json:"fee"`
	PreBalances       []uint64       `json:"preBalances"`
	PostBalances      []uint64       `json:"postBalances"`
	PreTokenBalances  []tokenBalance `json:"preTokenBalances"`
	PostTokenBalances []tokenBalance `json:"postTokenBalances"`
}

type parsedTx struct {
	Transaction struct {
		Message struct {
			AccountKeys []accountKey `json:"accountKeys"`
		} `json:"message"`
	} `json:"transaction"`
	Meta *txMeta `json:"meta"`
}

// resolve fetches the transaction and returns the (mint, raw delta) for the
// first tracked wallet whose token balance grew. Raw integer amounts are
// compared rather than floats, so no precision is lost.
func (l *SolanaListener) resolve(ctx context.Context, sig string, wallets map[string]struct{}) (mint, wallet string, delta uint64, err error) {
	payload, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "getTransaction",
		"params": []any{sig, map[string]any{
			"encoding":                       "jsonParsed",
			"commitment":                     "confirmed",
			"maxSupportedTransactionVersion": 0,
		}},
	})
	if err != nil {
		return "", "", 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, l.cfg.Solana.RPCURL, bytes.NewReader(payload))
	if err != nil {
		return "", "", 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := l.rpc.Do(req)
	if err != nil {
		return "", "", 0, err
	}
	defer func() { _ = res.Body.Close() }()

	var envelope struct {
		Result *parsedTx `json:"result"`
	}
	if err := json.NewDecoder(res.Body).Decode(&envelope); err != nil {
		return "", "", 0, err
	}
	if envelope.Result == nil || envelope.Result.Meta == nil || envelope.Result.Meta.Err != nil {
		return "", "", 0, fmt.Errorf("transaction %s not found or failed", sig)
	}
	mint, wallet, delta, err = diffBalances(envelope.Result.Meta.PreTokenBalances, envelope.Result.Meta.PostTokenBalances, wallets)
	if err != nil {
		return "", "", 0, err
	}
	if !spentQuote(envelope.Result.Meta, envelope.Result.Transaction.Message.AccountKeys, wallet) {
		return "", "", 0, fmt.Errorf("tracked wallet %s received %s without spending a quote asset", wallet, mint)
	}
	return mint, wallet, delta, nil
}

// spentQuote reports whether the wallet paid SOL or a stablecoin in the same
// transaction. A wallet that only received tokens was transferred to, not buying.
func spentQuote(meta *txMeta, keys []accountKey, wallet string) bool {
	before := make(map[string]uint64, len(meta.PreTokenBalances))
	for _, b := range meta.PreTokenBalances {
		if b.Owner == wallet && isQuoteMint(b.Mint) {
			before[b.Mint] = parseAmount(b.UI.Amount)
		}
	}
	for _, b := range meta.PostTokenBalances {
		if b.Owner == wallet && isQuoteMint(b.Mint) && before[b.Mint] > parseAmount(b.UI.Amount) {
			return true
		}
	}
	for i, key := range keys {
		if key.PubKey != wallet || i >= len(meta.PreBalances) || i >= len(meta.PostBalances) {
			continue
		}
		if meta.PreBalances[i] > meta.PostBalances[i] && meta.PreBalances[i]-meta.PostBalances[i] > meta.Fee {
			return true
		}
	}
	return false
}

// diffBalances reports the largest positive non-quote token delta among
// tracked wallets.
func diffBalances(pre, post []tokenBalance, wallets map[string]struct{}) (mint, wallet string, delta uint64, err error) {
	before := make(map[string]uint64, len(pre))
	for _, b := range pre {
		before[b.Owner+":"+b.Mint] = parseAmount(b.UI.Amount)
	}
	for _, p := range post {
		if _, tracked := wallets[p.Owner]; !tracked || isQuoteMint(p.Mint) {
			continue
		}
		now := parseAmount(p.UI.Amount)
		had := before[p.Owner+":"+p.Mint]
		if now > had && now-had > delta {
			delta, mint, wallet = now-had, p.Mint, p.Owner
		}
	}
	if delta == 0 {
		return "", "", 0, fmt.Errorf("no positive token delta for tracked wallets")
	}
	return mint, wallet, delta, nil
}

func parseAmount(s string) uint64 {
	v, _ := strconv.ParseUint(s, 10, 64)
	return v
}
