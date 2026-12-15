package source

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gorilla/websocket"
)

// Keep only small, validated notices while the remaining wallets subscribe.
// Overflow invalidates this handshake. There is no durable catch-up here.
const maxEarlyLogNotices = 256

type logNotice struct {
	wallet, signature string
	slot              uint64
}

// One socket owns both ID spaces. Neither map survives reconnection.
type logSubscriptions struct {
	wallets map[string]struct{}
	pending map[uint64]string // client request ID -> wallet
	active  map[uint64]string // server subscription ID -> wallet
}

func (l *SolanaListener) subscribe(ctx context.Context, conn *websocket.Conn, wallets []string) (*logSubscriptions, []logNotice, error) {
	s := &logSubscriptions{
		wallets: make(map[string]struct{}, len(wallets)),
		pending: make(map[uint64]string, len(wallets)),
		active:  make(map[uint64]string, len(wallets)),
	}
	for _, wallet := range wallets {
		_, duplicate := s.wallets[wallet]
		if wallet == "" || strings.TrimSpace(wallet) != wallet || duplicate {
			return nil, nil, fmt.Errorf("invalid or duplicate subscription wallet")
		}
		s.wallets[wallet] = struct{}{}
	}
	if len(wallets) == 0 || l.cfg.APIs.Timeout <= 0 {
		return nil, nil, fmt.Errorf("missing wallets or subscription timeout")
	}
	deadline := time.Now().Add(l.cfg.APIs.Timeout)
	if err := conn.SetWriteDeadline(deadline); err != nil {
		return nil, nil, err
	}
	if err := conn.SetReadDeadline(deadline); err != nil {
		return nil, nil, err
	}
	for _, wallet := range wallets {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		id := l.nextID.Add(1)
		req := map[string]any{
			"jsonrpc": "2.0", "id": id, "method": "logsSubscribe",
			"params": []any{
				map[string]any{"mentions": []string{wallet}},
				map[string]any{"commitment": "processed"},
			},
		}
		if err := conn.WriteJSON(req); err != nil {
			return nil, nil, fmt.Errorf("subscribe %s: %w", wallet, err)
		}
		s.pending[id] = wallet
	}
	var early []logNotice
	for len(s.pending) != 0 {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		notice, err := s.read(conn)
		if err != nil {
			slog.Warn("solana subscription incomplete", "acknowledged", len(s.active), "pending", len(s.pending))
			return nil, nil, err
		}
		// A busy socket can have buffered frames even after the deadline.
		if !time.Now().Before(deadline) {
			return nil, nil, context.DeadlineExceeded
		}
		if notice.signature != "" {
			if len(early) >= maxEarlyLogNotices {
				return nil, nil, fmt.Errorf("subscription notification buffer full")
			}
			early = append(early, notice)
		}
	}
	if err := conn.SetReadDeadline(time.Time{}); err != nil {
		return nil, nil, err
	}
	if err := conn.SetWriteDeadline(time.Time{}); err != nil {
		return nil, nil, err
	}
	return s, early, nil
}

func (s *logSubscriptions) read(conn *websocket.Conn) (logNotice, error) {
	kind, raw, err := conn.ReadMessage()
	if err != nil {
		return logNotice{}, err
	}
	if kind != websocket.TextMessage {
		return logNotice{}, fmt.Errorf("unexpected subscription message type")
	}
	return s.accept(raw)
}

// Decode with the bounded, case-sensitive JSON reader shared with observation
// fixtures. Never round IDs through float64 or accept an absent err as null.
func (s *logSubscriptions) accept(raw []byte) (logNotice, error) {
	decoded, err := obsStrictJSON(raw)
	msg, _ := obsMap(decoded)
	if err != nil || len(msg) != 3 || msg["jsonrpc"] != "2.0" {
		return logNotice{}, fmt.Errorf("invalid subscription envelope")
	}
	if _, response := msg["id"]; response {
		id, idOK := obsUint(msg["id"], false)
		sub, subOK := obsUint(msg["result"], false)
		wallet, pending := s.pending[id]
		_, reused := s.active[sub]
		if !idOK || !subOK || !pending || reused {
			return logNotice{}, fmt.Errorf("refused or unmatched subscription response")
		}
		delete(s.pending, id)
		s.active[sub] = wallet
		return logNotice{}, nil
	}
	params, _ := obsMap(msg["params"])
	sub, subOK := obsUint(params["subscription"], false)
	wallet, active := s.active[sub]
	if msg["method"] != "logsNotification" || len(params) != 2 || !subOK || !active {
		return logNotice{}, fmt.Errorf("unknown log subscription")
	}
	result, _ := obsMap(params["result"])
	ctx, _ := obsMap(result["context"])
	slot, slotOK := obsUint(ctx["slot"], false)
	for field := range ctx {
		if field != "slot" && field != "apiVersion" {
			return logNotice{}, fmt.Errorf("unexpected log context field")
		}
	}
	value, _ := obsMap(result["value"])
	failure, hasErr := value["err"]
	if len(result) != 2 || !slotOK || !hasErr || len(value) != 3 {
		return logNotice{}, fmt.Errorf("incomplete log notification")
	}
	if failure != nil {
		return logNotice{}, nil
	}
	sig, _ := value["signature"].(string)
	parsed, err := solana.SignatureFromBase58(sig)
	if err != nil || parsed == (solana.Signature{}) || parsed.String() != sig {
		return logNotice{}, fmt.Errorf("invalid log signature")
	}
	logs, ok := value["logs"].([]any)
	if !ok {
		return logNotice{}, fmt.Errorf("missing transaction logs")
	}
	for _, line := range logs {
		if _, ok := line.(string); !ok {
			return logNotice{}, fmt.Errorf("invalid transaction log")
		}
	}
	return logNotice{wallet, sig, slot}, nil
}
