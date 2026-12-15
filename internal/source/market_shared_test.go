package source

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"nerau/internal/config"
	"nerau/internal/model"
)

// Use a transport with no sockets but exercise the normal HTTPS pacing path.
func sharedMarket(t *testing.T, wait func(context.Context) error) (*HTTPMarket, *atomic.Int32) {
	t.Helper()
	raw, err := json.Marshal([]any{marketPair(time.Now())})
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	api := NewAPIClient(3 * time.Second)
	api.HTTP.Transport = cooldownRoundTripper(func(r *http.Request) (*http.Response, error) {
		calls.Add(1)
		if err := wait(r.Context()); err != nil {
			return nil, err
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(raw)))}, nil
	})
	cfg := &config.Config{APIs: config.APIs{DexScreener: "https://example.invalid"}}
	return &HTTPMarket{api: api, cfg: cfg}, &calls
}

func TestMarketCancellationIsPerCaller(t *testing.T) {
	for _, name := range []string{"first", "second"} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				release := make(chan struct{})
				market, calls := sharedMarket(t, func(ctx context.Context) error {
					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-release:
						return nil
					}
				})
				candidate, cancel := context.WithCancel(context.Background())
				defer cancel()
				analysis := make(chan error, 1)
				monitor := make(chan error, 1)
				analyze := func() {
					_, err := (&FreeVirality{Market: market}).Signal(candidate, testMint, model.ChainSolana)
					analysis <- err
				}
				checkPosition := func() {
					m, err := market.Metrics(context.Background(), testMint, model.ChainSolana)
					if err == nil && (m == nil || m.PriceUSD != 0.01) {
						err = errors.New("monitor lost its quote")
					}
					monitor <- err
				}
				first, second := analyze, checkPosition
				if name == "second" {
					first, second = second, first
				}
				go first()
				synctest.Wait()
				go second()
				synctest.Wait()
				cancel()
				synctest.Wait()
				analysisReady, monitorReady := len(analysis), len(monitor)
				close(release)
				analysisErr, monitorErr := <-analysis, <-monitor
				t.Logf("before release: analysis=%d monitor=%d; final: analysis=%v monitor=%v requests=%d", analysisReady, monitorReady, analysisErr, monitorErr, calls.Load())
				if analysisReady != 1 || monitorReady != 0 || !errors.Is(analysisErr, context.Canceled) || monitorErr != nil || calls.Load() != 1 {
					t.Fatal("caller cancellation crossed the shared request boundary")
				}
			})
		})
	}
}

func TestMarketCacheHonorsCancellationAndCopy(t *testing.T) {
	for _, name := range []string{"canceled", "copy"} {
		t.Run(name, func(t *testing.T) {
			market, calls := sharedMarket(t, func(context.Context) error { return nil })
			v := &FreeVirality{Market: market}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			first, err := v.Signal(ctx, testMint, model.ChainSolana)
			if err != nil || first.DexPaid == nil || !*first.DexPaid {
				t.Fatalf("fixture failed: %v", err)
			}
			if name == "canceled" {
				cancel()
				if got, err := market.Metrics(ctx, testMint, model.ChainSolana); got != nil || !errors.Is(err, context.Canceled) {
					t.Error("canceled caller received cached metrics")
				}
			} else {
				*first.DexPaid = false
				if got, err := v.Signal(ctx, testMint, model.ChainSolana); err != nil || got.DexPaid == nil || !*got.DexPaid {
					t.Error("a caller mutated cached promotion evidence")
				}
			}
			if calls.Load() != 1 {
				t.Error("unexpected cache miss")
			}
		})
	}
}

func TestMarketLastCallerJoinsAndDiscardsLateResponse(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stopping, release := make(chan struct{}), make(chan struct{})
		var first atomic.Bool
		market, calls := sharedMarket(t, func(ctx context.Context) error {
			if first.CompareAndSwap(false, true) {
				<-ctx.Done()
				close(stopping)
				<-release // Simulate a late successful response during cleanup.
			}
			return nil
		})
		ctx, cancel := context.WithCancel(context.Background())
		finished := make(chan error, 1)
		go func() {
			_, err := market.Metrics(ctx, testMint, model.ChainSolana)
			finished <- err
		}()
		synctest.Wait()
		cancel()
		synctest.Wait()
		select {
		case <-stopping:
		default:
			t.Error("last cancellation did not reach transport")
		}
		if len(finished) != 0 {
			t.Error("last caller left before its transport returned")
		}
		start := time.Now()
		fresh, err := market.Metrics(context.Background(), testMint, model.ChainSolana)
		if err != nil || fresh == nil || calls.Load() != 2 || time.Since(start) != 500*time.Millisecond {
			t.Errorf("replacement did not take its own paced slot: err=%v calls=%d elapsed=%v", err, calls.Load(), time.Since(start))
		}
		time.Sleep(time.Second)
		close(release)
		if err := <-finished; !errors.Is(err, context.Canceled) {
			t.Fatalf("abandoned request returned %v", err)
		}
		cached, err := market.Metrics(context.Background(), testMint, model.ChainSolana)
		if err != nil || cached == nil || fresh == nil || !cached.ObservedAt.Equal(fresh.ObservedAt) || calls.Load() != 2 || len(market.flights) != 0 {
			t.Fatalf("abandoned response changed the replacement: %v", err)
		}
	})
}

func TestMarketProviderDeadlineAndCacheExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var stall atomic.Bool
		market, calls := sharedMarket(t, func(ctx context.Context) error {
			if stall.Load() {
				<-ctx.Done()
				return ctx.Err()
			}
			return nil
		})
		read := func() (*model.MarketMetrics, error) {
			return market.Metrics(context.Background(), testMint, model.ChainSolana)
		}
		first, err := read()
		if err != nil || first == nil {
			t.Fatal("failed to prime the quote")
		}
		stall.Store(true)
		time.Sleep(5*time.Second - time.Nanosecond)
		if cached, err := read(); err != nil || !cached.ObservedAt.Equal(first.ObservedAt) || calls.Load() != 1 {
			t.Fatal("cache did not preserve measurement time")
		}
		time.Sleep(time.Nanosecond)
		start := time.Now()
		if got, err := read(); got != nil || !errors.Is(err, context.DeadlineExceeded) || calls.Load() != 2 || time.Since(start) != 3*time.Second {
			t.Fatalf("expiry reused stale data or exceeded request budget: %v", err)
		}
		stall.Store(false)
		if next, err := read(); err != nil || next == nil || !next.ObservedAt.Equal(time.Now()) || calls.Load() != 3 {
			t.Fatalf("refresh remained stuck: %v", err)
		}
	})
}

func TestMarketRejectsUnboundedOrCanceledFetch(t *testing.T) {
	market, calls := sharedMarket(t, func(context.Context) error { return nil })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got, err := market.Metrics(ctx, testMint, model.ChainSolana); got != nil || !errors.Is(err, context.Canceled) {
		t.Fatal("canceled request accepted")
	}
	market.api.HTTP.Timeout = 0
	if got, err := market.Metrics(context.Background(), testMint, model.ChainSolana); got != nil || !errors.Is(err, model.ErrUnavailable) {
		t.Fatal("unbounded request accepted")
	}
	if calls.Load() != 0 || len(market.flights) != 0 || len(market.api.next) != 0 {
		t.Fatal("rejected caller started work")
	}
}
