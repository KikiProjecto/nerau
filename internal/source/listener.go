package source

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode"

	"github.com/gorilla/websocket"

	"nerau/internal/config"
	"nerau/internal/model"
)

// Bound each whole subscription message, including continuation frames, just
// as the independently fetched transaction response is bounded to 1 MiB.
const maxSolanaWSMessageBytes = 1 << 20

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
		cfg: cfg,
		rpc: &http.Client{
			Timeout:       cfg.APIs.Timeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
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
			// Dial errors and WebSocket close reasons can contain private URLs or peer text.
			slog.Warn("solana listener disconnected", "retry_in", l.backoff)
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
	conn.SetReadLimit(maxSolanaWSMessageBytes)
	closed := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		defer close(closed)
		_ = conn.Close()
	})
	defer func() {
		if !stop() {
			<-closed
		}
		_ = conn.Close()
	}()

	subs, early, err := l.subscribe(ctx, conn, wallets)
	if err != nil {
		return err
	}
	l.backoff = time.Duration(l.cfg.Solana.ReconnectMinMs) * time.Millisecond
	slog.Info("solana listener subscribed", "wallets", len(subs.active))

	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		var notice logNotice
		if len(early) != 0 {
			notice, early = early[0], early[1:]
		} else {
			notice, err = subs.read(conn)
			if err != nil {
				return err
			}
			if notice.signature == "" { // Failed transaction.
				continue
			}
		}
		// Preserve the existing whole-transaction heuristic. A different
		// tracked wallet's delta cannot qualify this subscription.
		mint, owner, _, err := l.resolve(ctx, notice.signature, subs.wallets)
		if err != nil || owner != notice.wallet {
			slog.Debug("unresolved or mismatched wallet notification", "sig", notice.signature)
			continue
		}
		ev := model.BuyEvent{
			Wallet:    owner,
			Token:     mint,
			Chain:     model.ChainSolana,
			Signature: notice.signature,
			Slot:      notice.slot,
			At:        time.Now().UTC(),
		}
		select {
		case out <- ev:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

type tokenBalance struct {
	Owner string `json:"owner"`
	Mint  string `json:"mint"`
	UI    struct {
		Amount   string   `json:"amount"`
		Decimals *int     `json:"decimals"`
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
	Err               json.RawMessage `json:"err"`
	Fee               *uint64         `json:"fee"`
	PreBalances       []*uint64       `json:"preBalances"`
	PostBalances      []*uint64       `json:"postBalances"`
	PreTokenBalances  []tokenBalance  `json:"preTokenBalances"`
	PostTokenBalances []tokenBalance  `json:"postTokenBalances"`
}

type parsedTx struct {
	Version     json.RawMessage `json:"version"`
	Transaction struct {
		Signatures []string `json:"signatures"`
		Message    struct {
			AccountKeys []accountKey `json:"accountKeys"`
		} `json:"message"`
	} `json:"transaction"`
	Meta *txMeta `json:"meta"`
}

// resolve reads parsed balances and keys for a heuristic buy candidate;
// version compatibility and matching signature do not authenticate RPC data
// or validate instruction semantics. Raw integer deltas remain exact.
func (l *SolanaListener) resolve(ctx context.Context, sig string, wallets map[string]struct{}) (mint, wallet string, delta uint64, err error) {
	payload, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "getTransaction",
		"params": []any{sig, map[string]any{
			"encoding":                       "jsonParsed",
			"commitment":                     "confirmed",
			"maxSupportedTransactionVersion": 1,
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
		if ctx.Err() != nil {
			return "", "", 0, ctx.Err()
		}
		return "", "", 0, fmt.Errorf("solana RPC getTransaction transport failed")
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode/100 != 2 {
		return "", "", 0, fmt.Errorf("solana RPC getTransaction HTTP %d", res.StatusCode)
	}

	var raw json.RawMessage
	if err := decodeJSONBody(res.Body, &raw); err != nil {
		return "", "", 0, err
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	tokens := 0
	var scan func(int) bool
	scan = func(depth int) bool {
		tokens++
		if depth > 64 || tokens > 100000 {
			return false
		}
		token, err := decoder.Token()
		if err != nil {
			return false
		}
		delim, ok := token.(json.Delim)
		if !ok {
			return true
		}
		if delim != '{' && delim != '[' {
			return false
		}
		seen := make(map[string]struct{})
		for decoder.More() {
			if delim == '{' {
				tokens++
				keyToken, err := decoder.Token()
				key, ok := keyToken.(string)
				if err != nil || !ok || tokens > 100000 {
					return false
				}
				key = strings.Map(func(r rune) rune {
					for {
						next := unicode.SimpleFold(r)
						if next <= r {
							return next
						}
						r = next
					}
				}, key)
				if _, duplicate := seen[key]; duplicate {
					return false
				}
				seen[key] = struct{}{}
			}
			if !scan(depth + 1) {
				return false
			}
		}
		tokens++
		_, err = decoder.Token()
		return err == nil && tokens <= 100000
	}
	if !scan(0) {
		return "", "", 0, fmt.Errorf("ambiguous or excessive solana RPC getTransaction JSON")
	}
	var envelope struct {
		JSONRPC string `json:"jsonrpc"`
		ID      *int   `json:"id"`
		Error   *struct {
			Code int `json:"code"`
		} `json:"error"`
		Result *parsedTx `json:"result"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return "", "", 0, fmt.Errorf("malformed solana RPC getTransaction JSON")
	}
	if envelope.JSONRPC != "2.0" || envelope.ID == nil || *envelope.ID != 1 {
		return "", "", 0, fmt.Errorf("malformed solana RPC getTransaction envelope")
	}
	if envelope.Error != nil {
		return "", "", 0, fmt.Errorf("solana RPC getTransaction failed (code %d)", envelope.Error.Code)
	}
	if envelope.Result == nil || envelope.Result.Meta == nil || !bytes.Equal(bytes.TrimSpace(envelope.Result.Meta.Err), []byte("null")) {
		return "", "", 0, fmt.Errorf("transaction not found or failed")
	}
	version := bytes.TrimSpace(envelope.Result.Version)
	if !bytes.Equal(version, []byte("0")) && !bytes.Equal(version, []byte("1")) {
		var legacy string
		if json.Unmarshal(version, &legacy) != nil || legacy != "legacy" {
			return "", "", 0, fmt.Errorf("unsupported or missing transaction version")
		}
	}
	if sig == "" || len(envelope.Result.Transaction.Signatures) == 0 || envelope.Result.Transaction.Signatures[0] != sig {
		return "", "", 0, fmt.Errorf("transaction signature does not match request")
	}
	meta, keys := envelope.Result.Meta, envelope.Result.Transaction.Message.AccountKeys
	if !meta.completeBalances(keys) {
		return "", "", 0, fmt.Errorf("incomplete transaction balance evidence")
	}
	mint, wallet, delta, err = diffBalances(meta.PreTokenBalances, meta.PostTokenBalances, wallets)
	if err != nil {
		return "", "", 0, err
	}
	if !spentQuote(meta, keys, wallet) {
		return "", "", 0, fmt.Errorf("tracked wallet %s received %s without spending a quote asset", wallet, mint)
	}
	return mint, wallet, delta, nil
}

// An empty token list is a measurement. An omitted list or an unattributable
// row could hide a prior holding or falsely imply a payment.
func (meta *txMeta) completeBalances(keys []accountKey) bool {
	if meta.Fee == nil || len(keys) == 0 || len(keys) != len(meta.PreBalances) || len(keys) != len(meta.PostBalances) {
		return false
	}
	present := func(id string) bool { return id != "" && strings.IndexFunc(id, unicode.IsSpace) < 0 }
	seen := make(map[string]struct{}, len(keys))
	for i, key := range keys {
		_, duplicate := seen[key.PubKey]
		if duplicate || !present(key.PubKey) || meta.PreBalances[i] == nil || meta.PostBalances[i] == nil {
			return false
		}
		seen[key.PubKey] = struct{}{}
	}
	for _, side := range [][]tokenBalance{meta.PreTokenBalances, meta.PostTokenBalances} {
		if side == nil {
			return false
		}
		for _, b := range side {
			if !present(b.Owner) || !present(b.Mint) || b.UI.Decimals == nil || b.UI.Amount == "" {
				return false
			}
		}
	}
	return true
}

// spentQuote reports whether the wallet paid SOL or a stablecoin in the same
// transaction. A wallet that only received tokens was transferred to, not buying.
func spentQuote(meta *txMeta, keys []accountKey, wallet string) bool {
	if meta == nil {
		return false
	}
	wallets := map[string]struct{}{wallet: {}}
	decimals := make(map[string]int)
	before, err := tokenBalanceTotals(meta.PreTokenBalances, wallets, true, decimals)
	if err != nil {
		return false
	}
	after, err := tokenBalanceTotals(meta.PostTokenBalances, wallets, true, decimals)
	if err != nil {
		return false
	}
	for key, had := range before {
		if had > after[key] {
			return true
		}
	}
	for i, key := range keys {
		if key.PubKey != wallet || i >= len(meta.PreBalances) || i >= len(meta.PostBalances) {
			continue
		}
		pre, post := meta.PreBalances[i], meta.PostBalances[i]
		if meta.Fee != nil && pre != nil && post != nil && *pre > *post && *pre-*post > *meta.Fee {
			return true
		}
	}
	return false
}

// diffBalances reports the largest positive non-quote token delta among
// tracked wallets.
func diffBalances(pre, post []tokenBalance, wallets map[string]struct{}) (mint, wallet string, delta uint64, err error) {
	decimals := make(map[string]int)
	before, err := tokenBalanceTotals(pre, wallets, false, decimals)
	if err != nil {
		return "", "", 0, err
	}
	after, err := tokenBalanceTotals(post, wallets, false, decimals)
	if err != nil {
		return "", "", 0, err
	}
	for key, now := range after {
		had := before[key]
		if now > had && (now-had > delta || (now-had == delta && (key[0] < wallet || (key[0] == wallet && key[1] < mint)))) {
			delta, mint, wallet = now-had, key[1], key[0]
		}
	}
	if delta == 0 {
		return "", "", 0, fmt.Errorf("no positive token delta for tracked wallets")
	}
	return mint, wallet, delta, nil
}

func tokenBalanceTotals(balances []tokenBalance, wallets map[string]struct{}, quote bool, decimals map[string]int) (map[[2]string]uint64, error) {
	totals := make(map[[2]string]uint64)
	for _, b := range balances {
		if _, tracked := wallets[b.Owner]; !tracked || isQuoteMint(b.Mint) != quote {
			continue
		}
		amount, err := strconv.ParseUint(b.UI.Amount, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("malformed tracked token amount")
		}
		key := [2]string{b.Owner, b.Mint}
		if b.UI.Decimals == nil || *b.UI.Decimals < 0 || *b.UI.Decimals > 255 {
			return nil, fmt.Errorf("invalid tracked token decimals")
		}
		if known, ok := decimals[b.Mint]; ok && known != *b.UI.Decimals {
			return nil, fmt.Errorf("inconsistent tracked token decimals")
		}
		decimals[b.Mint] = *b.UI.Decimals
		if amount > ^uint64(0)-totals[key] {
			return nil, fmt.Errorf("tracked token total overflows uint64")
		}
		totals[key] += amount
	}
	return totals, nil
}
