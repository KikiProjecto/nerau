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

func (s *admissionSettings) LookupSettings(ctx context.Context, chatID int64) (model.Settings, error) {
	return s.Settings(ctx, chatID)
}

type operatorSettingsProbe struct {
	value   model.Settings
	err     error
	lookups int
	cancel  context.CancelFunc
}

func (*operatorSettingsProbe) Settings(context.Context, int64) (model.Settings, error) {
	panic("operator display must not initialize missing settings")
}

func (s *operatorSettingsProbe) LookupSettings(_ context.Context, chatID int64) (model.Settings, error) {
	if chatID != 7 {
		panic("unexpected operator lookup")
	}
	s.lookups++
	if s.cancel != nil {
		s.cancel()
	}
	return s.value, s.err
}

func TestOperatorSettingsReadOnlyAndRecovery(t *testing.T) {
	p, ex, notes := buyAccountingPipeline(true)
	ctx := t.Context()
	p.cfg.Limits.MinScore, p.cfg.Limits.MinKOLs, p.cfg.Limits.MaxTokenAgeMin = 92, 5, 13
	p.cfg.Postgres.Enabled = true
	if view, err := p.OperatorSettings(ctx, 7); err == nil || view != (model.OperatorSettings{}) {
		t.Fatalf("absent configured store exposed defaults: %+v", view)
	}
	if s := p.settings(ctx); s.EngineRunning || s.ChatID != 7 {
		t.Fatal("missing configured store enabled buying or lost monitor identity")
	}
	p.executeBuy(ctx, buyAccountingSignal("no-settings-adapter"))
	if len(ex.buys) != 0 || p.approved.Load() != 0 {
		t.Fatal("missing configured store admitted a buy")
	}
	row := model.Settings{ChatID: 7, AutoBuyAmount: 0.01234, SlippagePct: 1.75, JitoTipSOL: 0, UpdatedAt: time.Unix(12, 0)}
	probe := &operatorSettingsProbe{value: row, err: errors.New("synthetic partial read")}
	p.settingsStore = probe
	p.buyAccountingFailed.Store(true)
	if view, err := p.OperatorSettings(ctx, 7); err != model.ErrUnavailable || view != (model.OperatorSettings{}) {
		t.Fatalf("partial read leaked state: %+v, %v", view, err)
	}
	probe.err = nil
	want := row
	want.MinScore, want.MinKOLs, want.MaxTokenAgeMin = 92, 5, 13
	view, err := p.OperatorSettings(ctx, 7)
	if err != nil || !view.FromStore || view.Effective != want || probe.value != row || sameAdmissionSettings(row, view.Effective) {
		t.Fatalf("incorrect effective pause, thresholds or row identity: %+v, %v", view, err)
	}
	probe.value.EngineRunning = true
	probe.value.MinScore, probe.value.MinKOLs, probe.value.MaxTokenAgeMin = 93, 4, 19
	view, err = p.OperatorSettings(ctx, 7)
	if err != nil || !view.FromStore || view.Effective != probe.value || probe.lookups != 3 || !p.ProcessStats().AccountingHold {
		t.Fatalf("new settings were stale or cleared hold: %+v, %v", view, err)
	}
	if len(ex.buys)+len(ex.sells)+len(notes.notes) != 0 {
		t.Fatal("display attempted execution or notification")
	}
}

func TestOperatorSettingsRefusesMalformedOrCanceledRead(t *testing.T) {
	p, _, _ := buyAccountingPipeline(true)
	probe := &operatorSettingsProbe{value: model.DefaultSettings(7)}
	p.settingsStore = probe
	refuse := func(ctx context.Context, id int64) {
		t.Helper()
		if view, err := p.OperatorSettings(ctx, id); err != model.ErrUnavailable || view != (model.OperatorSettings{}) {
			t.Fatalf("invalid read returned %+v, %v", view, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	refuse(ctx, 7)
	refuse(nil, 7)
	refuse(t.Context(), 0)
	refuse(t.Context(), 8)
	if probe.lookups != 0 {
		t.Fatal("canceled or unauthorized call reached settings")
	}
	for _, change := range []func(*model.Settings){
		func(s *model.Settings) { s.ChatID++ },
		func(s *model.Settings) { s.SlippagePct = 0 },
		func(s *model.Settings) { s.AutoBuyAmount = math.NaN() },
		func(s *model.Settings) { s.JitoTipSOL = math.Inf(1) },
		func(s *model.Settings) { s.MinScore = 101 },
		func(s *model.Settings) { s.MinKOLs = -1 },
		func(s *model.Settings) { s.MaxTokenAgeMin = -1 },
		func(s *model.Settings) { s.MaxTokenAgeMin = int(math.MaxInt64/int64(time.Minute) + 1) },
	} {
		probe.value = model.DefaultSettings(7)
		change(&probe.value)
		refuse(t.Context(), 7)
	}
	probe.value = model.DefaultSettings(7)
	probe.value.MinKOLs, p.cfg.Limits.MinKOLs = 0, 0
	refuse(t.Context(), 7)
	probe.value.MinKOLs = 3
	ctx, cancel = context.WithCancel(t.Context())
	defer cancel()
	probe.cancel = cancel
	refuse(ctx, 7)
	if ctx.Err() == nil {
		t.Fatal("cancellation did not occur during lookup")
	}
}

type operatorPingProbe struct {
	lifecycleWallets
	calls int
	err   error
}

func (w *operatorPingProbe) Ping(context.Context) (time.Duration, error) {
	w.calls++
	return time.Second, w.err
}

func TestOperatorStatsDiscardsFailedPingDuration(t *testing.T) {
	p, _, _ := buyAccountingPipeline(true)
	probe := &operatorPingProbe{err: model.ErrUnavailable}
	p.state = probe
	if p.ProcessStats().RedisPing != 0 || probe.calls != 0 {
		t.Fatal("local hold snapshot probed Redis")
	}
	if p.Stats(t.Context()).RedisPing != 0 || probe.calls != 1 {
		t.Fatal("failed ping reported as successful")
	}
	probe.err = nil
	if p.Stats(t.Context()).RedisPing != time.Second || probe.calls != 2 {
		t.Fatal("successful ping missing after recovery")
	}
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

func TestBuyRechecksRiskAfterQuote(t *testing.T) {
	for _, change := range []string{"accounting hold", "unknown outcome", "duplicate", "exposure", "realized loss", "unreadable positions", "unreadable pnl"} {
		t.Run(change, func(t *testing.T) {
			p, ex, _ := buyAccountingPipeline(true)
			ctx := t.Context()
			sig := buyAccountingSignal("mint-new")
			positions := p.positions.(*memPositions)
			seen := false
			p.sources.NativePrice = admissionNativePrice{read: func() (*model.NativePrice, error) {
				seen = true
				switch change {
				case "accounting hold":
					p.buyAccountingFailed.Store(true)
				case "unknown outcome":
					p.unresolved.Store(tradeKey(sig.Chain, "other"), true)
				case "duplicate", "exposure":
					pos := model.Position{ChatID: 7, Chain: sig.Chain, Token: sig.Token, CostSOL: 0.1}
					if change == "exposure" {
						pos.Token, pos.CostSOL = "other", p.cfg.Risk.MaxExposureSOL
					}
					if ok, err := positions.OpenPosition(ctx, pos); !ok || err != nil {
						t.Fatalf("fixture open: %v", err)
					}
				case "realized loss":
					positions.closed = append(positions.closed, closedPosition{chatID: p.cfg.TelegramChatID, at: time.Now(), pnl: -p.cfg.Risk.MaxDailyLossSOL})
				case "unreadable positions", "unreadable pnl":
					p.positions = failedRiskRead{memPositions: positions, failPnL: change == "unreadable pnl"}
				}
				return &model.NativePrice{USDPerSOL: 150, ObservedAt: time.Now().UTC()}, nil
			}}
			p.executeBuy(ctx, sig)
			if !seen || len(ex.buys) != 0 || p.approved.Load() != 0 || p.traded.Load() != 0 {
				t.Fatalf("quote=%v buys=%d approved=%d trades=%d", seen, len(ex.buys), p.approved.Load(), p.traded.Load())
			}
		})
	}
}

type failedRiskRead struct {
	*memPositions
	failPnL bool
}

func (s failedRiskRead) Positions(ctx context.Context, chatID int64) ([]model.Position, error) {
	if !s.failPnL {
		return nil, model.ErrUnavailable
	}
	return s.memPositions.Positions(ctx, chatID)
}

func (s failedRiskRead) RealizedPnL(context.Context, int64, time.Time) (float64, error) {
	return 0, model.ErrUnavailable
}

func TestExitCanFinishDuringBuyQuoteAndInvalidatesAdmission(t *testing.T) {
	p, ex, _ := buyAccountingPipeline(true)
	ctx := t.Context()
	pos := model.Position{ChatID: 7, Chain: model.ChainSolana, Token: "mint-old", Quantity: 100, CostSOL: 0.31}
	if ok, err := p.positions.OpenPosition(ctx, pos); !ok || err != nil {
		t.Fatalf("fixture open: %v", err)
	}
	open, _ := p.positions.Positions(ctx, 7)
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	p.sources.NativePrice = admissionNativePrice{read: func() (*model.NativePrice, error) {
		if calls.Add(1) == 1 {
			close(entered)
			<-release
		}
		return &model.NativePrice{USDPerSOL: 150, ObservedAt: time.Now().UTC()}, nil
	}}
	go func() {
		defer close(done)
		p.executeBuy(ctx, buyAccountingSignal("mint-new"))
	}()
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(release) }); lifecycleWait(t, done) })
	lifecycleWait(t, entered)
	exited := make(chan struct{})
	go func() {
		defer close(exited)
		p.exitPosition(ctx, model.DefaultSettings(7), open[0], time.Now().UTC(), 1, "stop loss")
	}()
	lifecycleWait(t, exited)
	once.Do(func() { close(release) })
	lifecycleWait(t, done)
	remaining, err := p.positions.Positions(ctx, 7)
	if err != nil || len(remaining) != 0 || len(ex.sells) != 1 || len(ex.buys) != 0 || p.approved.Load() != 0 {
		t.Fatalf("exit must finish independently and invalidate the old admission: open=%d sells=%d buys=%d err=%v", len(remaining), len(ex.sells), len(ex.buys), err)
	}
	realized, err := p.positions.RealizedPnL(ctx, 7, time.Time{})
	if err != nil || realized > -p.cfg.Risk.MaxDailyLossSOL || p.unsavedPnL() != 0 || p.hasUnresolved() {
		t.Fatalf("exit did not account for loss: realized=%v err=%v", realized, err)
	}
}

type delayedRiskRead struct {
	*memPositions
	afterRead func()
}

func (s delayedRiskRead) RealizedPnL(ctx context.Context, chatID int64, since time.Time) (float64, error) {
	pnl, err := s.memPositions.RealizedPnL(ctx, chatID, since)
	s.afterRead()
	return pnl, err
}

func TestBuyRejectsChangesDuringFinalRiskRead(t *testing.T) {
	for _, change := range []string{"exit after snapshot", "exit in progress", "hold", "unknown outcome", "pause", "expired market"} {
		t.Run(change, func(t *testing.T) {
			p, ex, _ := buyAccountingPipeline(true)
			ctx := t.Context()
			reader := &admissionSettings{value: p.settings(ctx)}
			p.settingsStore = reader
			sig := buyAccountingSignal("mint-new")
			store := p.positions.(*memPositions)
			if ok, err := store.OpenPosition(ctx, model.Position{ChatID: 7, Token: "other", Chain: sig.Chain, CostSOL: 0.31, Quantity: 10}); !ok || err != nil {
				t.Fatalf("fixture open: %v", err)
			}
			open, _ := store.Positions(ctx, 7)
			reads := 0
			p.positions = delayedRiskRead{store, func() {
				reads++
				if reads != 2 {
					return
				}
				switch change {
				case "exit after snapshot":
					p.exitPosition(ctx, reader.value, open[0], time.Now().UTC(), 1, "stop loss")
				case "exit in progress":
					p.exitMu.Lock()
					t.Cleanup(p.exitMu.Unlock)
				case "hold":
					p.buyAccountingFailed.Store(true)
				case "unknown outcome":
					p.unresolved.Store(tradeKey(sig.Chain, "other"), true)
				case "pause":
					reader.value.EngineRunning = false
				case "expired market":
					sig.Market.ObservedAt = time.Now().Add(-2 * config.NativePriceMaxAge)
				}
			}}
			p.executeBuy(ctx, sig)
			if reads != 2 || len(ex.buys) != 0 || p.approved.Load() != 0 || p.traded.Load() != 0 {
				t.Fatalf("risk reads=%d, buys=%d approved=%d trades=%d", reads, len(ex.buys), p.approved.Load(), p.traded.Load())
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

func TestBuyEvidenceRecheckedBeforeAndAfterQuote(t *testing.T) {
	for name, invalidate := range map[string]func(*model.Signal){
		"security unavailable":  func(s *model.Signal) { s.Security = nil },
		"new mint authority":    func(s *model.Signal) { s.Security.MintRevoked = model.Ptr(false) },
		"missing tax":           func(s *model.Signal) { s.Security.SellTaxPct = nil },
		"malformed tax":         func(s *model.Signal) { s.Security.BuyTaxPct = model.Ptr(math.NaN()) },
		"tax over cap":          func(s *model.Signal) { s.Security.SellTaxPct = model.Ptr(5.1) },
		"insider concentration": func(s *model.Signal) { s.Bubble.InsiderPct = model.Ptr(6.0) },
		"missing holder data":   func(s *model.Signal) { s.Bubble = nil },
		"unverified demand":     func(s *model.Signal) { s.Virality = &model.ViralityReport{DexPaid: model.Ptr(true)} },
		"inflated score":        func(s *model.Signal) { s.Market.PrevVolumeUSD = nil },
		"market unavailable":    func(s *model.Signal) { s.Market = nil },
		"market switch":         func(s *model.Signal) { s.Market.Token = "other" },
	} {
		for _, after := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/after-quote=%t", name, after), func(t *testing.T) {
				p, ex, notes := buyAccountingPipeline(true)
				sig := buyAccountingSignal("mint-gates")
				if !after {
					invalidate(sig)
				}
				calls := 0
				p.sources.NativePrice = admissionNativePrice{read: func() (*model.NativePrice, error) {
					calls++
					if after {
						invalidate(sig)
					}
					return &model.NativePrice{USDPerSOL: 150, ObservedAt: time.Now().UTC()}, nil
				}}
				p.executeBuy(t.Context(), sig)
				if (calls == 1) != after || calls > 1 || len(ex.buys) != 0 || len(notes.notes) != 0 || p.approved.Load() != 0 {
					t.Fatalf("refusal effects: quotes=%d buys=%d notifications=%d", calls, len(ex.buys), len(notes.notes))
				}
			})
		}
	}
}
