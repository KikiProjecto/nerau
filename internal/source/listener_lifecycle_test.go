package source

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"nerau/internal/config"
	"nerau/internal/model"
)

type lifecycleContext struct {
	context.Context
	base       context.Context
	active     atomic.Int64
	registered atomic.Int64
	stopped    chan int64
	finished   chan int64
}

func (c *lifecycleContext) Done() <-chan struct{}       { return c.base.Done() }
func (c *lifecycleContext) Err() error                  { return c.base.Err() }
func (c *lifecycleContext) Deadline() (time.Time, bool) { return c.base.Deadline() }

func (c *lifecycleContext) AfterFunc(f func()) func() bool {
	id := c.registered.Add(1)
	c.active.Add(1)
	stop := context.AfterFunc(c.base, func() {
		defer func() {
			c.active.Add(-1)
			if c.finished != nil {
				c.finished <- id
			}
		}()
		f()
	})
	return func() bool {
		if !stop() {
			return false
		}
		c.active.Add(-1)
		if c.stopped != nil {
			c.stopped <- id
		}
		return true
	}
}

func lifecycleDialer(t *testing.T, wrap func(net.Conn) net.Conn, onDial func()) {
	t.Helper()
	previous := websocket.DefaultDialer
	dialer := *previous
	dialer.NetDialContext = func(_ context.Context, network, address string) (net.Conn, error) {
		if onDial != nil {
			onDial()
		}
		conn, err := (&net.Dialer{Timeout: 2 * time.Second}).DialContext(context.Background(), network, address)
		if err == nil && wrap != nil {
			conn = wrap(conn)
		}
		return conn, err
	}
	websocket.DefaultDialer = &dialer
	t.Cleanup(func() { websocket.DefaultDialer = previous })
}

func lifecycleListener(url string, minMs, maxMs int) *SolanaListener {
	cfg := &config.Config{}
	cfg.APIs.Timeout = 4 * time.Second
	cfg.Solana.WSURL = "ws" + strings.TrimPrefix(url, "http")
	cfg.Solana.ReconnectMinMs, cfg.Solana.ReconnectMaxMs = minMs, maxMs
	return NewSolanaListener(cfg)
}

func lifecycleReceive[T any](t *testing.T, channel <-chan T, label string) T {
	t.Helper()
	select {
	case value := <-channel:
		return value
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for %s", label)
		var zero T
		return zero
	}
}

func TestListenerRunReconnectsBacksOffAndResubscribes(t *testing.T) {
	upgrader := websocket.Upgrader{}
	var attempts atomic.Int32
	subscribed := make(chan []uint64, 2)
	disconnect := make(chan struct{}, 1)
	peerClosed := make(chan struct{}, 2)
	stopPeers := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempt := attempts.Add(1)
		if attempt <= 4 {
			http.Error(w, "synthetic unavailable", http.StatusServiceUnavailable)
			return
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade: %v", err)
			return
		}
		defer conn.Close()
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		defer func() {
			select {
			case peerClosed <- struct{}{}:
			case <-stopPeers:
			}
		}()
		ids := make([]uint64, 0, 2)
		for _, wallet := range []string{"KOL1", "KOL2"} {
			var request struct {
				ID     uint64            `json:"id"`
				Method string            `json:"method"`
				Params []json.RawMessage `json:"params"`
			}
			if err := conn.ReadJSON(&request); err != nil {
				t.Errorf("subscription: %v", err)
				return
			}
			if request.Method != "logsSubscribe" || len(request.Params) != 2 || string(request.Params[0]) != fmt.Sprintf(`{"mentions":["%s"]}`, wallet) || string(request.Params[1]) != `{"commitment":"processed"}` {
				t.Errorf("unexpected subscription: %+v", request)
				return
			}
			ids = append(ids, request.ID)
		}
		for _, id := range ids {
			if err := conn.WriteJSON(map[string]any{"jsonrpc": "2.0", "id": id, "result": 100 + id}); err != nil {
				t.Errorf("subscription response: %v", err)
				return
			}
		}
		// A pong proves the listener read both acknowledgments before
		// the test disconnects or cancels this session.
		if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(2*time.Second)); err != nil {
			t.Error(err)
			return
		}
		conn.SetPongHandler(func(string) error {
			select {
			case subscribed <- ids:
			case <-stopPeers:
			}
			if attempt == 5 {
				select {
				case <-disconnect:
				case <-stopPeers:
				}
				return errors.New("synthetic disconnect")
			}
			return nil
		})
		_, _, _ = conn.ReadMessage()
	}))
	defer func() {
		close(stopPeers)
		srv.Close()
	}()
	listener := lifecycleListener(srv.URL, 20, 60)
	type dialObservation struct {
		backoff time.Duration
		at      time.Time
	}
	backoffs := make(chan dialObservation, 8)
	base, cancel := context.WithCancel(context.Background())
	defer cancel()
	lifecycleDialer(t, nil, func() {
		select {
		case backoffs <- dialObservation{backoff: listener.backoff, at: time.Now()}:
		case <-base.Done():
		}
	})
	ctx := &lifecycleContext{Context: context.Background(), base: base, stopped: make(chan int64, 16), finished: make(chan int64, 16)}
	result := make(chan error, 1)
	go func() { result <- listener.Run(ctx, []string{"KOL1", "KOL2"}, make(chan model.BuyEvent)) }()
	first := lifecycleReceive(t, subscribed, "first complete subscription")
	firstRegistration := ctx.registered.Load()
	if ctx.active.Load() != 1 || firstRegistration == 0 {
		t.Fatalf("first session registrations: active=%d total=%d", ctx.active.Load(), ctx.registered.Load())
	}
	disconnect <- struct{}{}
	lifecycleReceive(t, peerClosed, "first peer teardown")
	for lifecycleReceive(t, ctx.stopped, "first session cancellation unregister") != firstRegistration {
	}
	second := lifecycleReceive(t, subscribed, "repeated complete subscription")
	if ctx.active.Load() != 1 || ctx.registered.Load() <= firstRegistration || first[0] != 1 || first[1] != 2 || second[0] != 3 || second[1] != 4 {
		t.Fatalf("resubscription identity/ownership: first=%v second=%v active=%d total=%d", first, second, ctx.active.Load(), ctx.registered.Load())
	}
	secondRegistration := ctx.registered.Load()
	cancel()
	if err := lifecycleReceive(t, result, "canceled Run"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Run error = %v", err)
	}
	for lifecycleReceive(t, ctx.finished, "canceled session registration completion") != secondRegistration {
	}
	lifecycleReceive(t, peerClosed, "second peer teardown")
	var previous time.Time
	for index, want := range []time.Duration{20, 40, 60, 60, 60, 40} {
		got := lifecycleReceive(t, backoffs, "dial backoff state")
		if got.backoff != want*time.Millisecond {
			t.Fatalf("dial %d backoff = %s, want %s", index+1, got.backoff, want*time.Millisecond)
		}
		if index > 0 {
			minimum := []time.Duration{20, 40, 60, 60, 20}[index-1] * time.Millisecond
			if elapsed := got.at.Sub(previous); elapsed+2*time.Millisecond < minimum {
				t.Fatalf("dial %d retry wait = %s, want at least %s (2ms tolerance)", index+1, elapsed, minimum)
			}
		}
		previous = got.at
	}
	if ctx.active.Load() != 0 || attempts.Load() != 6 || listener.backoff != 20*time.Millisecond {
		t.Fatalf("Run retained state: active=%d attempts=%d backoff=%s", ctx.active.Load(), attempts.Load(), listener.backoff)
	}
}

func TestListenerRunCancellationInterruptsReconnectBackoff(t *testing.T) {
	upgrader := websocket.Upgrader{}
	var attempts atomic.Int32
	subscribed := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade: %v", err)
			return
		}
		defer conn.Close()
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		_, _, _ = conn.ReadMessage()
		subscribed <- struct{}{}
	}))
	defer srv.Close()
	lifecycleDialer(t, nil, nil)
	base, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx := &lifecycleContext{Context: context.Background(), base: base, stopped: make(chan int64, 2)}
	result := make(chan error, 1)
	go func() {
		result <- lifecycleListener(srv.URL, 30000, 30000).Run(ctx, []string{"KOL"}, make(chan model.BuyEvent))
	}()
	lifecycleReceive(t, subscribed, "subscription before backoff")
	registration := ctx.registered.Load()
	for lifecycleReceive(t, ctx.stopped, "disconnected session unregister") != registration {
	}
	cancel()
	if err := lifecycleReceive(t, result, "backoff cancellation"); !errors.Is(err, context.Canceled) || attempts.Load() != 1 || ctx.active.Load() != 0 {
		t.Fatalf("backoff exit: err=%v attempts=%d active=%d", err, attempts.Load(), ctx.active.Load())
	}
}

type subscriptionWriteFailure struct {
	net.Conn
	writes int
	err    error
}

func (c *subscriptionWriteFailure) Write(p []byte) (int, error) {
	c.writes++
	if c.writes > 1 {
		return 0, c.err
	}
	return c.Conn.Write(p)
}

func TestListenerSessionSubscribeFailureReleasesCancellation(t *testing.T) {
	upgrader := websocket.Upgrader{}
	peerClosed := make(chan error, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade: %v", err)
			return
		}
		defer conn.Close()
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		_, _, err = conn.ReadMessage()
		peerClosed <- err
	}))
	defer srv.Close()
	writeErr := errors.New("synthetic subscribe write refusal")
	lifecycleDialer(t, func(conn net.Conn) net.Conn { return &subscriptionWriteFailure{Conn: conn, err: writeErr} }, nil)
	ctx := &lifecycleContext{Context: context.Background(), base: context.Background()}
	base, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx.base = base
	err := lifecycleListener(srv.URL, 20, 60).session(ctx, []string{"KOL"}, make(chan model.BuyEvent))
	if !errors.Is(err, writeErr) || !strings.Contains(err.Error(), "subscribe KOL") || ctx.registered.Load() == 0 || ctx.active.Load() != 0 || ctx.Err() != nil {
		t.Fatalf("subscribe failure: err=%v registered=%d active=%d parent=%v", err, ctx.registered.Load(), ctx.active.Load(), ctx.Err())
	}
	if err := lifecycleReceive(t, peerClosed, "failed subscription peer closure"); err == nil {
		t.Fatal("failed subscription reached peer as usable message")
	}
}

type delayedCloseConn struct {
	net.Conn
	entered    chan struct{}
	release    chan struct{}
	readFailed chan struct{}
	first      sync.Once
	readOnce   sync.Once
	closeCount atomic.Int32
	premature  atomic.Bool
	released   atomic.Bool
}

func (c *delayedCloseConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	if err != nil {
		c.readOnce.Do(func() { close(c.readFailed) })
	}
	return n, err
}

func (c *delayedCloseConn) Close() error {
	count := c.closeCount.Add(1)
	err := c.Conn.Close()
	if count == 1 {
		close(c.entered)
		<-c.release
	} else if !c.released.Load() {
		c.premature.Store(true)
	}
	return err
}

func TestListenerSessionJoinsRunningCancellationBeforeReturning(t *testing.T) {
	upgrader := websocket.Upgrader{}
	subscribed := make(chan struct{})
	peerClosed := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade: %v", err)
			return
		}
		defer conn.Close()
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		if _, _, err := conn.ReadMessage(); err != nil {
			t.Errorf("subscribe: %v", err)
			return
		}
		close(subscribed)
		_, _, _ = conn.ReadMessage()
		close(peerClosed)
	}))
	defer srv.Close()
	wrapped := make(chan *delayedCloseConn, 1)
	lifecycleDialer(t, func(conn net.Conn) net.Conn {
		c := &delayedCloseConn{Conn: conn, entered: make(chan struct{}), release: make(chan struct{}), readFailed: make(chan struct{})}
		wrapped <- c
		return c
	}, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		result <- lifecycleListener(srv.URL, 20, 60).session(ctx, []string{"KOL"}, make(chan model.BuyEvent))
	}()
	c := lifecycleReceive(t, wrapped, "wrapped connection")
	defer c.first.Do(func() { c.released.Store(true); close(c.release) })
	lifecycleReceive(t, subscribed, "quiet subscription")
	cancel()
	lifecycleReceive(t, c.entered, "running cancellation close")
	lifecycleReceive(t, c.readFailed, "unblocked reader")
	select {
	case err := <-result:
		t.Fatalf("session returned before cancellation finished: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	c.first.Do(func() { c.released.Store(true); close(c.release) })
	if err := lifecycleReceive(t, result, "joined cancellation"); err == nil {
		t.Fatal("canceled session succeeded")
	}
	lifecycleReceive(t, peerClosed, "quiet peer teardown")
	if c.premature.Load() || c.closeCount.Load() != 2 {
		t.Fatalf("session cleanup failed to join callback: premature=%v close calls=%d", c.premature.Load(), c.closeCount.Load())
	}
}
