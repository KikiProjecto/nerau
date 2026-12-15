package source

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"nerau/internal/model"
)

// The last byte of this synthetic 64-byte signature is 1.
var logTestSignature = strings.Repeat("1", 63) + "2"

func logFrame(id uint64) string {
	return fmt.Sprintf(`{"jsonrpc":"2.0","method":"logsNotification","params":{"subscription":%d,"result":{"context":{"slot":321},"value":{"signature":%q,"err":null,"logs":[]}}}}`, id, logTestSignature)
}

// Only KOL has a positive delta and paid a quote. OTHER is also tracked. A
// frame for OTHER must never emit the KOL event from the same RPC fixture.
func subscriptionPeer(t *testing.T, script func(*websocket.Conn, []uint64)) (*SolanaListener, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rpc" {
			calls.Add(1)
			_, _ = w.Write([]byte(strings.ReplaceAll(listenerResolveFixture(`1`), "requested-signature", logTestSignature)))
			return
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		_ = conn.SetReadDeadline(time.Now().Add(4 * time.Second))
		var ids []uint64
		for _, name := range []string{"KOL", "OTHER"} {
			var req struct {
				ID     uint64
				Method string
				Params []struct{ Mentions []string }
			}
			if err := conn.ReadJSON(&req); err != nil || req.Method != "logsSubscribe" || len(req.Params) != 2 || len(req.Params[0].Mentions) != 1 || req.Params[0].Mentions[0] != name {
				t.Errorf("bad subscription for %s, err=%v", name, err)
				return
			}
			ids = append(ids, req.ID)
		}
		script(conn, ids)
	}))
	t.Cleanup(srv.Close)
	l := lifecycleListener(srv.URL, 20, 200)
	l.cfg.Solana.RPCURL = srv.URL + "/rpc"
	l.cfg.APIs.Timeout = 2 * time.Second
	l.rpc.Timeout = l.cfg.APIs.Timeout
	return l, &calls
}

func subscriptionSession(t *testing.T, l *SolanaListener) ([]model.BuyEvent, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out := make(chan model.BuyEvent, 4)
	err := l.session(ctx, []string{"KOL", "OTHER"}, out)
	if err == nil || ctx.Err() != nil || strings.Contains(err.Error(), "opaque-test-marker") {
		t.Fatalf("unexpected session termination: %v", err)
	}
	close(out)
	var events []model.BuyEvent
	for event := range out {
		events = append(events, event)
	}
	return events, err
}

func TestListenerRequiresCurrentWalletSubscription(t *testing.T) {
	const first = `{"jsonrpc":"2.0","id":1,"result":81}`
	const second = `{"jsonrpc":"2.0","id":2,"result":82}`
	for _, tc := range []struct {
		name   string
		frames []string
		calls  int32
	}{
		{"before_ack", []string{logFrame(81)}, 0},
		{"partial_set", []string{first, logFrame(81)}, 0},
		{"unknown", []string{second, first, logFrame(83)}, 0},
		{"other_wallet", []string{second, first, logFrame(82)}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l, calls := subscriptionPeer(t, func(conn *websocket.Conn, ids []uint64) {
				for _, frame := range tc.frames {
					if err := conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
						t.Error(err)
						return
					}
				}
			})
			l.backoff = 160 * time.Millisecond
			events, _ := subscriptionSession(t, l)
			t.Logf("resolutions=%d events=%d retry=%s", calls.Load(), len(events), l.backoff)
			if calls.Load() != tc.calls || len(events) != 0 {
				t.Error("unattributed notification crossed its boundary")
			}
			if len(tc.frames) < 3 && l.backoff != 160*time.Millisecond {
				t.Error("incomplete handshake reset retry delay")
			}
		})
	}
}

func TestListenerSubscriptionReconnectAndEarlyDelivery(t *testing.T) {
	// Reverse the two acknowledgments. A notification from the acknowledged
	// wallet may precede the other acknowledgment, but cannot be resolved yet.
	l, calls := subscriptionPeer(t, func(conn *websocket.Conn, ids []uint64) {
		var frames []string
		switch ids[0] {
		case 1:
			frames = []string{
				`{"jsonrpc":"2.0","id":2,"result":82}`,
				`{"jsonrpc":"2.0","id":1,"result":81}`,
				strings.Replace(logFrame(81), `"err":null`, `"err":{"InstructionError":[0,1]}`, 1),
				logFrame(81),
			}
		case 3:
			frames = []string{
				`{"jsonrpc":"2.0","id":3,"result":91}`,
				logFrame(91),
				`{"jsonrpc":"2.0","id":4,"result":92}`,
				strings.Replace(logFrame(91), `"slot":321`, `"slot":322`, 1),
				logFrame(81), // Previous socket's ID must be rejected.
			}
		default:
			t.Errorf("unexpected request IDs %v", ids)
		}
		for _, frame := range frames {
			if err := conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
				t.Error(err)
				return
			}
		}
	})
	l.backoff = 160 * time.Millisecond
	first, _ := subscriptionSession(t, l)
	if len(first) != 1 || calls.Load() != 1 || l.backoff != 20*time.Millisecond {
		t.Fatalf("first handshake: events=%d calls=%d backoff=%s", len(first), calls.Load(), l.backoff)
	}
	second, err := subscriptionSession(t, l)
	if len(second) != 2 || calls.Load() != 3 || !strings.Contains(err.Error(), "unknown log subscription") {
		t.Fatalf("reconnect: events=%d calls=%d err=%v", len(second), calls.Load(), err)
	}
	for i, got := range append(first, second...) {
		if got.Wallet != "KOL" || got.Token != "MINT" || got.Chain != model.ChainSolana || got.Signature != logTestSignature || got.Slot != []uint64{321, 321, 322}[i] {
			t.Fatalf("event %d has incorrect binding: %+v", i, got)
		}
	}
}

func TestListenerSubscriptionRejectsAmbiguousFrames(t *testing.T) {
	good := logFrame(81)
	for name, raw := range map[string]string{
		"replayed":        `{"jsonrpc":"2.0","id":1,"result":91}`,
		"collision":       `{"jsonrpc":"2.0","id":2,"result":81}`,
		"unknown_request": `{"jsonrpc":"2.0","id":3,"result":82}`,
		"failed":          `{"jsonrpc":"2.0","id":2,"error":{"message":"opaque-test-marker"}}`,
		"mixed":           `{"jsonrpc":"2.0","id":2,"result":82,"error":null}`,
		"null_id":         `{"jsonrpc":"2.0","id":null,"result":82}`,
		"no_result":       `{"jsonrpc":"2.0","id":2}`,
		"null_result":     `{"jsonrpc":"2.0","id":2,"result":null}`,
		"string":          `{"jsonrpc":"2.0","id":2,"result":"82"}`,
		"fraction":        `{"jsonrpc":"2.0","id":2,"result":82.0}`,
		"overflow":        `{"jsonrpc":"2.0","id":2,"result":18446744073709551616}`,
		"duplicate":       `{"jsonrpc":"2.0","id":2,"i\u0064":2,"result":82}`,
		"version":         strings.Replace(good, "2.0", "1.0", 1),
		"wrong_method":    strings.Replace(good, "logsNotification", "slotNotification", 1),
		"mixed_notice":    strings.Replace(good, `"method":`, `"id":2,"method":`, 1),
		"case_alias":      strings.Replace(good, `"subscription":`, `"Subscription":`, 1),
		"missing_sub":     strings.Replace(good, `"subscription":81,`, "", 1),
		"null_sub":        strings.Replace(good, `"subscription":81`, `"subscription":null`, 1),
		"missing_slot":    strings.Replace(good, `"slot":321`, "", 1),
		"aliased_slot":    strings.Replace(good, `"slot":321`, `"Slot":42,"slot":321`, 1),
		"null_slot":       strings.Replace(good, `"slot":321`, `"slot":null`, 1),
		"missing_error":   strings.Replace(good, `"err":null,`, "", 1),
		"duplicate_error": strings.Replace(good, `"err":null`, `"err":false,"err":null`, 1),
		"bad_signature":   strings.Replace(good, logTestSignature, "invalid", 1),
		"zero_signature":  strings.Replace(good, logTestSignature, strings.Repeat("1", 64), 1),
		"bad_log":         strings.Replace(good, `"logs":[]`, `"logs":[false]`, 1),
		"trailing":        good + `{}`,
	} {
		t.Run(name, func(t *testing.T) {
			s := logSubscriptions{pending: map[uint64]string{2: "OTHER"}, active: map[uint64]string{81: "KOL"}}
			n, err := s.accept([]byte(raw))
			if err == nil || strings.Contains(err.Error(), "opaque-test-marker") || n != (logNotice{}) || len(s.pending) != 1 || s.pending[2] != "OTHER" || len(s.active) != 1 || s.active[81] != "KOL" {
				t.Fatalf("malformed message accepted, echoed or changed state: %v", err)
			}
		})
	}
}

func TestListenerSubscriptionIntegerIdentity(t *testing.T) {
	s := logSubscriptions{pending: map[uint64]string{1: "KOL", 2: "OTHER"}, active: make(map[uint64]string)}
	for _, raw := range []string{`{"jsonrpc":"2.0","id":2,"result":9007199254740993}`, `{"jsonrpc":"2.0","id":1,"result":0}`} {
		if n, err := s.accept([]byte(raw)); n != (logNotice{}) || err != nil {
			t.Fatalf("valid acknowledgment failed: %v", err)
		}
	}
	if _, err := s.accept([]byte(logFrame(9007199254740992))); err == nil {
		t.Fatal("neighboring subscription ID rounded to a known wallet")
	}
	for id, wallet := range s.active {
		if n, err := s.accept([]byte(logFrame(id))); err != nil || n.wallet != wallet || n.signature != logTestSignature {
			t.Fatalf("id=%d notice=%+v err=%v", id, n, err)
		}
	}
	if len(s.pending) != 0 || len(s.active) != 2 || s.active[0] != "KOL" || s.active[9007199254740993] != "OTHER" {
		t.Fatal("incorrect subscription bindings")
	}
}

func TestListenerSubscriptionTimeoutAndOverflow(t *testing.T) {
	for _, mode := range []string{"silent", "overflow"} {
		t.Run(mode, func(t *testing.T) {
			peerDone := make(chan struct{})
			l, calls := subscriptionPeer(t, func(conn *websocket.Conn, ids []uint64) {
				defer close(peerDone)
				if err := conn.WriteJSON(map[string]any{"jsonrpc": "2.0", "id": ids[0], "result": 81}); err != nil {
					t.Error(err)
					return
				}
				if mode == "overflow" {
					for i := 0; i <= maxEarlyLogNotices; i++ {
						if err := conn.WriteMessage(websocket.TextMessage, []byte(logFrame(81))); err != nil {
							t.Error(err)
							return
						}
					}
				}
				_, _, _ = conn.ReadMessage()
			})
			if mode == "silent" {
				l.cfg.APIs.Timeout = 250 * time.Millisecond
			}
			events, err := subscriptionSession(t, l)
			lifecycleReceive(t, peerDone, "handshake peer shutdown")
			var timeout net.Error
			if mode == "silent" && (!errors.As(err, &timeout) || !timeout.Timeout()) {
				t.Fatalf("missing bounded handshake timeout: %v", err)
			}
			if mode == "overflow" && !strings.Contains(err.Error(), "buffer full") {
				t.Fatalf("missing early-notice bound: %v", err)
			}
			if calls.Load() != 0 || len(events) != 0 {
				t.Fatal("partial handshake allowed transaction resolution")
			}
		})
	}
}
