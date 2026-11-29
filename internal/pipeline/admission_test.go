package pipeline

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nerau/internal/config"
	"nerau/internal/model"
)

func TestBuyFinalAdmissionRejectsCanceledOrExpiredEvidence(t *testing.T) {
	for _, kind := range []string{"canceled", "old analysis", "old market", "future decision", "unapproved"} {
		t.Run(kind, func(t *testing.T) {
			p, ex, _ := buyAccountingPipeline(true)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			sig := buyAccountingSignal("mint-admission")
			switch kind {
			case "canceled":
				cancel()
			case "old analysis":
				sig.DetectedAt = time.Now().Add(-2 * config.NativePriceMaxAge)
			case "old market":
				sig.Market.ObservedAt = time.Now().Add(-2 * config.NativePriceMaxAge)
			case "future decision":
				sig.DecidedAt = time.Now().Add(time.Minute)
			case "unapproved":
				sig.Approved = false
			}
			p.executeBuy(ctx, sig)
			if len(ex.buys) != 0 || p.approved.Load() != 0 || p.traded.Load() != 0 {
				t.Fatalf("inadmissible signal reached executor: buys=%d approved=%d trades=%d", len(ex.buys), p.approved.Load(), p.traded.Load())
			}
			open, err := p.positions.Positions(context.Background(), 7)
			if err != nil || len(open) != 0 {
				t.Fatalf("inadmissible signal mutated positions: %+v %v", open, err)
			}
		})
	}
}

type admissionSettings struct {
	mu    sync.Mutex
	value model.Settings
	err   error
}

func (s *admissionSettings) Settings(context.Context, int64) (model.Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.value, s.err
}

type admissionNativePrice struct {
	read func() (*model.NativePrice, error)
}

func (s admissionNativePrice) SOLUSD(context.Context) (*model.NativePrice, error) { return s.read() }

func TestQueuedBuyUsesCurrentSettingsAndEvidence(t *testing.T) {
	for _, kind := range []string{"pause", "unreadable", "score", "confluence", "age", "canceled", "expired", "new bounds"} {
		t.Run(kind, func(t *testing.T) {
			p, ex, _ := buyAccountingPipeline(true)
			initial := p.settings(context.Background())
			reader := &admissionSettings{value: initial}
			p.settingsStore = reader
			sig := buyAccountingSignal("mint-queued")
			sig.Score = 90
			sig.Market.CreatedAt = time.Now().Add(-2 * time.Minute)
			var clock atomic.Int64
			clock.Store(time.Now().UnixNano())
			p.now = func() time.Time { return time.Unix(0, clock.Load()) }
			quoteAt := p.currentTime()
			p.sources.NativePrice = admissionNativePrice{read: func() (*model.NativePrice, error) {
				return &model.NativePrice{USDPerSOL: 150, ObservedAt: quoteAt}, nil
			}}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			p.tradeMu.Lock()
			var unlocked sync.Once
			t.Cleanup(func() { unlocked.Do(p.tradeMu.Unlock) })
			started, done := make(chan struct{}), make(chan struct{})
			go func() { close(started); p.executeBuy(ctx, sig); close(done) }()
			lifecycleWait(t, started)
			reader.mu.Lock()
			switch kind {
			case "pause":
				reader.value.EngineRunning = false
			case "unreadable":
				reader.err = errors.New("synthetic settings unavailable")
			case "score":
				reader.value.MinScore = 95
			case "confluence":
				reader.value.MinKOLs = 4
			case "age":
				reader.value.MaxTokenAgeMin = 1
			case "canceled":
				cancel()
			case "expired":
				clock.Add(int64(2 * config.NativePriceMaxAge))
			case "new bounds":
				reader.value.AutoBuyAmount, reader.value.SlippagePct, reader.value.JitoTipSOL = 0.03, 2, 0.001
			}
			reader.mu.Unlock()
			unlocked.Do(p.tradeMu.Unlock)
			lifecycleWait(t, done)
			if kind != "new bounds" {
				if len(ex.buys) != 0 || p.approved.Load() != 0 || p.traded.Load() != 0 {
					t.Fatalf("queued buy bypassed %s: %+v", kind, ex.buys)
				}
			} else if len(ex.buys) != 1 || ex.buys[0].AmountSOL != 0.03 || ex.buys[0].SlippagePct != 2 || ex.buys[0].TipSOL != 0.001 || p.approved.Load() != 1 || p.traded.Load() != 1 {
				t.Fatalf("latest bounds not used: %+v", ex.buys)
			}
		})
	}
}

func TestBuyRechecksAfterBlockingDependencies(t *testing.T) {
	for _, kind := range []string{"pause", "size", "score", "unreadable", "canceled", "expired", "metadata only", "unchanged"} {
		t.Run(kind, func(t *testing.T) {
			p, ex, _ := buyAccountingPipeline(true)
			reader := &admissionSettings{value: p.settings(context.Background())}
			p.settingsStore = reader
			sig := buyAccountingSignal("mint-slow-quote")
			var clock atomic.Int64
			clock.Store(time.Now().UnixNano())
			p.now = func() time.Time { return time.Unix(0, clock.Load()) }
			quoteAt := p.currentTime()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			p.sources.NativePrice = admissionNativePrice{read: func() (*model.NativePrice, error) {
				reader.mu.Lock()
				defer reader.mu.Unlock()
				switch kind {
				case "pause":
					reader.value.EngineRunning = false
				case "size":
					reader.value.AutoBuyAmount = 0.2
				case "score":
					reader.value.MinScore = 95
				case "unreadable":
					reader.err = errors.New("synthetic readback failure")
				case "canceled":
					cancel()
				case "expired":
					clock.Add(int64(2 * config.NativePriceMaxAge))
				case "metadata only":
					reader.value.UpdatedAt = reader.value.UpdatedAt.Add(time.Second)
				}
				return &model.NativePrice{USDPerSOL: 100, ObservedAt: quoteAt}, nil
			}}
			p.executeBuy(ctx, sig)
			want := 0
			if kind == "unchanged" || kind == "metadata only" {
				want = 1
			}
			if len(ex.buys) != want || p.approved.Load() != uint64(want) || p.traded.Load() != uint64(want) {
				t.Fatalf("final boundary %s: buys=%d approved=%d trades=%d", kind, len(ex.buys), p.approved.Load(), p.traded.Load())
			}
		})
	}
}

func TestAdmissionRejectsMalformedAndStaleSignals(t *testing.T) {
	p, _, _ := buyAccountingPipeline(true)
	now := time.Now().UTC()
	settings := p.settings(context.Background())
	for _, kind := range []string{"nil", "missing start", "missing decision", "out of order", "missing retrieval", "future retrieval", "wrong identity", "wrong chain", "missing market", "bad price", "too old token", "bad slippage", "bad size", "wrong operator", "score over range", "negative confluence", "negative age", "age overflow"} {
		t.Run(kind, func(t *testing.T) {
			sig, s := buyAccountingSignal("mint-malformed"), settings
			sig.DetectedAt, sig.DecidedAt, sig.Market.ObservedAt = now, now, now
			switch kind {
			case "nil":
				sig = nil
			case "missing start":
				sig.DetectedAt = time.Time{}
			case "missing decision":
				sig.DecidedAt = time.Time{}
			case "out of order":
				sig.DecidedAt = now.Add(-time.Second)
			case "missing retrieval":
				sig.Market.ObservedAt = time.Time{}
			case "future retrieval":
				sig.Market.ObservedAt = now.Add(time.Second)
			case "wrong identity":
				sig.Market.Token = "other"
			case "wrong chain":
				sig.Chain = "unsupported"
			case "missing market":
				sig.Market = nil
			case "bad price":
				sig.Market.PriceUSD = math.NaN()
			case "too old token":
				s.MaxTokenAgeMin = 1
				sig.Market.CreatedAt = now.Add(-time.Minute - time.Nanosecond)
			case "bad slippage":
				s.SlippagePct = 51
			case "bad size":
				s.AutoBuyAmount = math.Inf(1)
			case "wrong operator":
				s.ChatID++
			case "score over range":
				sig.Score = 101
			case "negative confluence":
				s.MinKOLs = -1
			case "negative age":
				s.MaxTokenAgeMin = -1
			case "age overflow":
				s.MaxTokenAgeMin = int((1<<63-1)/int64(time.Minute) + 1)
			}
			if err := p.validateBuyAdmission(s, sig, now); err == nil {
				t.Fatalf("%s accepted", kind)
			}
		})
	}
	sig := buyAccountingSignal("mint-boundary")
	sig.DetectedAt, sig.DecidedAt, sig.Market.ObservedAt = now.Add(-config.NativePriceMaxAge), now, now.Add(-config.NativePriceMaxAge)
	if err := p.validateBuyAdmission(settings, sig, now); err != nil {
		t.Fatalf("freshness boundary rejected: %v", err)
	}
}

type admissionFailedExecutor struct {
	Executor
	err error
}

func (e admissionFailedExecutor) Buy(ctx context.Context, req model.TradeRequest) (*model.TradeResult, error) {
	if e.err != nil {
		return nil, e.err
	}
	// A nil receipt without an execution error is still not a verified trade.
	return nil, nil
}

func TestBuyCountersRequireAdmissionAndValidReceipt(t *testing.T) {
	for _, failed := range []bool{false, true} {
		t.Run(fmt.Sprint(failed), func(t *testing.T) {
			p, _, _ := buyAccountingPipeline(true)
			ex := admissionFailedExecutor{}
			if failed {
				ex.err = errors.New("synthetic execution failure")
			}
			p.executor = ex
			p.executeBuy(context.Background(), buyAccountingSignal("mint-counter"))
			if p.approved.Load() != 1 || p.traded.Load() != 0 {
				t.Fatalf("failed execution counters: approved=%d trades=%d", p.approved.Load(), p.traded.Load())
			}
			open, err := p.positions.Positions(context.Background(), 7)
			if err != nil || len(open) != 0 {
				t.Fatalf("failed execution created position: %+v %v", open, err)
			}
		})
	}
}
