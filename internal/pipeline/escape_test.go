package pipeline

import (
	"context"
	"errors"
	"math"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"nerau/internal/config"
	"nerau/internal/exec"
	"nerau/internal/model"
	"nerau/internal/source"
)

func TestEscapeSeverityScoresPostEntryChanges(t *testing.T) {
	pos := model.Position{EntrySecurityKnown: true, EntryMintRevoked: true, EntryTop10Pct: 10}
	cases := []struct {
		name string
		sec  *model.SecurityReport
		bub  *model.BubbleReport
		want int
	}{
		{"honeypot enabled", &model.SecurityReport{Honeypot: model.Ptr(true), MintRevoked: model.Ptr(true)}, nil, 70},
		{"mint authority back", &model.SecurityReport{MintRevoked: model.Ptr(false)}, nil, 55},
		{"honeypot and mint", &model.SecurityReport{Honeypot: model.Ptr(true), MintRevoked: model.Ptr(false)}, nil, 125},
		{"top10 rose 20pp", nil, &model.BubbleReport{Top10Pct: model.Ptr(float64(30))}, 22},
		{"top10 rose 10pp", nil, &model.BubbleReport{Top10Pct: model.Ptr(float64(20))}, 0},
		{"no change", &model.SecurityReport{MintRevoked: model.Ptr(true)}, &model.BubbleReport{Top10Pct: model.Ptr(float64(10))}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			severity, detail := escapeSeverity(pos, tc.sec, tc.bub)
			if severity != tc.want {
				t.Fatalf("severity = %d (%s), want %d", severity, detail, tc.want)
			}
			if severity > 0 && detail == "" {
				t.Fatal("positive severity without a reason")
			}
		})
	}
}

func TestHoneypotAloneCrossesEscapeThreshold(t *testing.T) {
	pos := model.Position{EntrySecurityKnown: true, EntryMintRevoked: true}
	severity, _ := escapeSeverity(pos, &model.SecurityReport{Honeypot: model.Ptr(true), MintRevoked: model.Ptr(true)}, nil)
	if severity < escapeSeverityThreshold {
		t.Fatalf("severity = %d, want at least %d for a new honeypot", severity, escapeSeverityThreshold)
	}
}

func TestEscapeSeveritySkipsPositionsWithoutSnapshot(t *testing.T) {
	pos := model.Position{EntryMintRevoked: true}
	if severity, _ := escapeSeverity(pos, &model.SecurityReport{Honeypot: model.Ptr(true)}, nil); severity != 0 {
		t.Fatalf("legacy position scored %d, want 0", severity)
	}
}

type failingMarket struct{ err error }

func (f failingMarket) Metrics(context.Context, string, model.Chain) (*model.MarketMetrics, error) {
	return nil, f.err
}

type fixedPositionMarket struct {
	metrics *model.MarketMetrics
	err     error
}

func (f fixedPositionMarket) Metrics(context.Context, string, model.Chain) (*model.MarketMetrics, error) {
	return f.metrics, f.err
}

type staticSecurity struct{ report *model.SecurityReport }

func (s staticSecurity) Check(context.Context, string, model.Chain) (*model.SecurityReport, error) {
	return s.report, nil
}

type staticBubble struct{ report *model.BubbleReport }

func (s staticBubble) Analyze(context.Context, string, model.Chain) (*model.BubbleReport, error) {
	return s.report, nil
}

type recordingExecutor struct {
	sells []model.TradeRequest
	fill  *model.TradeResult
}

func (r *recordingExecutor) Buy(context.Context, model.TradeRequest) (*model.TradeResult, error) {
	return nil, errors.New("unexpected buy")
}

func (r *recordingExecutor) Sell(_ context.Context, req model.TradeRequest) (*model.TradeResult, error) {
	r.sells = append(r.sells, req)
	if r.fill != nil {
		copy := *r.fill
		return &copy, nil
	}
	if req.USDQuote != nil && req.PriceUSD > 0 {
		return (exec.MockExecutor{}).Sell(context.Background(), req)
	}
	return &model.TradeResult{
		Chain: req.Chain, Token: req.Token, Side: req.Side,
		Signature: "local-confirmed-sell", Verified: true,
		// A deterministic verified dust fill, independent of the request's
		// estimate. This exercises exits with no market/conversion available.
		AmountSOL: -0.000005, AmountToken: req.AmountToken,
		PriceSOL: -0.000005 / req.AmountToken, At: time.Now().UTC(),
	}, nil
}

type recordingNotifier struct{ notes []model.Notification }

func (r *recordingNotifier) Notify(_ context.Context, n model.Notification) error {
	r.notes = append(r.notes, n)
	return nil
}

type countingMockExecutor struct{ sells []model.TradeRequest }

func (e *countingMockExecutor) Buy(ctx context.Context, req model.TradeRequest) (*model.TradeResult, error) {
	return (exec.MockExecutor{}).Buy(ctx, req)
}

func (e *countingMockExecutor) Sell(ctx context.Context, req model.TradeRequest) (*model.TradeResult, error) {
	e.sells = append(e.sells, req)
	return (exec.MockExecutor{}).Sell(ctx, req)
}

func TestExpiredExitMarkWaitsForFreshEvidence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := t.Context()
		p, _, notes := buyAccountingPipeline(true)
		store := p.positions.(*memPositions)
		start := time.Now().UTC()
		pos := model.Position{ChatID: 7, Token: "mint-slow", Chain: model.ChainSolana, Quantity: 15, CostSOL: 0.1,
			EntryPriceUSD: 1, EntryPriceSOL: 1.0 / 150, PeakPriceUSD: 1, OpenedAt: start.Add(-time.Minute),
			EntryUSDQuote: &model.NativePrice{USDPerSOL: 150, ObservedAt: start.Add(-time.Minute)}}
		if ok, err := store.OpenPosition(ctx, pos); !ok || err != nil {
			t.Fatalf("fixture open: %v", err)
		}
		open, _ := store.Positions(ctx, 7)
		pos = open[0]
		orders := &countingMockExecutor{}
		p.executor = orders
		m := &model.MarketMetrics{Chain: pos.Chain, Token: pos.Token, PriceUSD: 0.5, CreatedAt: pos.OpenedAt,
			ObservedAt: start.Add(-config.NativePriceMaxAge + time.Second), LiquidityUSD: 50_000, Volume5mUSD: 100_000}
		p.sources.Market = fixedPositionMarket{metrics: m}
		p.sources.NativePrice = admissionNativePrice{read: func() (*model.NativePrice, error) {
			// The mark is already 29s old when received. The new conversion
			// is fresh, but a two-second wait takes the mark beyond its limit.
			time.Sleep(2 * time.Second)
			return &model.NativePrice{USDPerSOL: 150, ObservedAt: time.Now().UTC()}, nil
		}}
		settings := model.DefaultSettings(7)
		settings.EngineRunning = false
		watch := &positionWatch{}
		p.managePosition(ctx, settings, pos, start, watch)
		reason, pending := p.pendingExitReason(pos.ID)
		if !pending || reason != "stop loss" || len(orders.sells) != 0 || len(store.open) != 1 || len(store.closed) != 0 || p.hasUnresolved() {
			t.Fatalf("expired mark produced a sale or lost its trigger: reason=%q pending=%t sells=%d", reason, pending, len(orders.sells))
		}
		if len(notes.notes) != 1 || notes.notes[0].Kind != "error" || notes.notes[0].Trade != nil {
			t.Fatalf("expected one unfilled exit alert: %+v", notes.notes)
		}
		m.ObservedAt, m.PriceUSD = time.Now().UTC(), 1.1
		p.managePosition(ctx, settings, pos, time.Now().UTC(), watch)
		if _, pending := p.pendingExitReason(pos.ID); pending || len(orders.sells) != 1 || orders.sells[0].Reason != reason || len(store.open) != 0 || len(store.closed) != 1 || math.Abs(store.closed[0].pnl-0.01) > 1e-12 {
			t.Fatalf("fresh mark failed to close the pending exit once: sells=%+v closed=%+v", orders.sells, store.closed)
		}
	})
}

func TestPendingExitEscalatesReconciliationOnce(t *testing.T) {
	for _, kind := range []string{"invalid receipt", "unknown outcome", "missing cost"} {
		t.Run(kind, func(t *testing.T) {
			ctx := t.Context()
			p, _, notes := buyAccountingPipeline(false)
			pos := model.Position{ID: 1, ChatID: 7, Chain: model.ChainSolana, Token: "mint-hold", CostSOL: 0.1, Quantity: 15}
			if kind == "missing cost" {
				pos.CostSOL = 0
			}
			p.executor = &failedFlattenExecutor{}
			attempt := func() { p.exitPosition(ctx, model.DefaultSettings(7), pos, time.Now().UTC(), 0, "max hold time") }
			attempt()
			attempt()
			if len(notes.notes) != 1 || notes.notes[0].ReconciliationRequired || p.hasUnresolved() {
				t.Fatal("ordinary refusals must warn once and remain retryable")
			}
			switch kind {
			case "invalid receipt":
				p.executor = &recordingExecutor{fill: &model.TradeResult{}}
			case "unknown outcome":
				p.executor = &uncertainSellExecutor{}
			case "missing cost":
				p.executor = &recordingExecutor{}
			}
			attempt()
			attempt()
			if !p.hasUnresolved() || len(notes.notes) != 2 || notes.notes[1].Kind != "error" || !notes.notes[1].ReconciliationRequired || !strings.Contains(notes.notes[1].Text, "reconcile") {
				t.Fatalf("reconciliation alert lost or repeated: %+v", notes.notes)
			}
		})
	}
}

func TestExitWarningDoesNotInheritAnotherTokensHold(t *testing.T) {
	p, _, notes := buyAccountingPipeline(false)
	p.unresolved.Store(tradeKey(model.ChainSolana, "other-mint"), true)
	executor := &failedFlattenExecutor{}
	p.executor = executor
	pos := model.Position{ID: 1, ChatID: 7, Chain: model.ChainSolana, Token: "mint-retry", CostSOL: 0.1, Quantity: 15}
	for range 2 {
		p.exitPosition(t.Context(), model.DefaultSettings(7), pos, time.Time{}, 0, "max hold time")
	}
	if executor.attempts != 2 || len(notes.notes) != 1 || strings.Contains(notes.notes[0].Text, "reconcile") {
		t.Fatalf("ordinary exit refusal misclassified: attempts=%d alerts=%+v", executor.attempts, notes.notes)
	}
}

func TestPriceOutageKeepsSecurityExitPendingUntilMeasuredRecovery(t *testing.T) {
	ctx := context.Background()
	openedAt := time.Now().UTC().Add(-time.Minute)
	position := model.Position{
		ChatID: 7, Chain: model.ChainSolana, Token: "mint-pending", Quantity: 100, CostSOL: 0.1,
		EntryPriceUSD: 1, EntryPriceSOL: 1.0 / 150,
		EntryUSDQuote: &model.NativePrice{USDPerSOL: 150, ObservedAt: openedAt.Add(-time.Second)},
		PeakPriceUSD:  1, OpenedAt: openedAt, EntrySecurityKnown: true,
		EntryMintRevoked: true, EntryFreezeRevoked: true, EntryTop10Pct: 10,
	}
	positions := newMemPositions()
	if ok, err := positions.OpenPosition(ctx, position); err != nil || !ok {
		t.Fatalf("open position: ok=%v err=%v", ok, err)
	}
	open, _ := positions.Positions(ctx, 7)
	position = open[0]
	security := &staticSecurity{report: &model.SecurityReport{
		MintRevoked: model.Ptr(true), FreezeRevoked: model.Ptr(true), Honeypot: model.Ptr(true),
		BuyTaxPct: model.Ptr(0.0), SellTaxPct: model.Ptr(0.0), LPLockedPct: model.Ptr(95.0), DevHoldPct: model.Ptr(2.0),
	}}
	bubble := staticBubble{report: &model.BubbleReport{
		Top10Pct: model.Ptr(10.0), InsiderPct: model.Ptr(2.0), MaxClusterPct: model.Ptr(5.0), HolderCount: model.Ptr(100),
	}}
	executor, notes := &countingMockExecutor{}, &recordingNotifier{}
	pipe := &Pipeline{
		cfg: &config.Config{TelegramChatID: 7, Risk: testRisk()}, positions: positions, executor: executor, notifier: notes,
		sources: source.Set{Market: failingMarket{err: errors.New("offline price")}, NativePrice: staticNativePrice{err: model.ErrUnavailable}, Security: security, Bubble: bubble},
	}
	settings := model.DefaultSettings(7)
	settings.EngineRunning = false
	watch := &positionWatch{}
	pipe.cfg.Risk.StaleDataMinutes = 1
	start := time.Now().UTC()
	pipe.managePosition(ctx, settings, position, start, watch)

	remaining, _ := positions.Positions(ctx, 7)
	if len(executor.sells) != 0 || len(remaining) != 1 || len(positions.closed) != 0 {
		t.Fatalf("missing mark fabricated a simulated disposition: sells=%d open=%d closed=%+v", len(executor.sells), len(remaining), positions.closed)
	}
	if reason, pending := pipe.pendingExitReason(position.ID); !pending || reason != "security escape: honeypot enabled" {
		t.Fatalf("risk trigger not retained: reason=%q pending=%v", reason, pending)
	}
	if len(notes.notes) != 1 || notes.notes[0].Kind != "error" || !strings.Contains(notes.notes[0].Text, "no fill, proceeds, or PnL") {
		t.Fatalf("missing honest pending-exit alert: %+v", notes.notes)
	}
	if pnl, _ := positions.RealizedPnL(ctx, 7, time.Time{}); pnl != 0 {
		t.Fatalf("outage created realized PnL %v", pnl)
	}
	for _, elapsed := range []time.Duration{time.Minute, 2 * time.Minute} {
		pipe.managePosition(ctx, settings, position, start.Add(elapsed), watch)
		if len(notes.notes) != 2 || !strings.Contains(notes.notes[1].Text, "no price for open position") || notes.notes[1].Trade != nil {
			t.Fatalf("pending exit lost or repeated the stale-price alert at %s: %+v", elapsed, notes.notes)
		}
	}

	// The original security change has cleared, but the already-triggered exit
	// remains pending. Only a fresh matching mark and SOL/USD quote permit a
	// simulated sale.
	security.report.Honeypot = model.Ptr(false)
	now := time.Now().UTC()
	pipe.sources.Market = fixedPositionMarket{metrics: &model.MarketMetrics{
		Token: position.Token, Chain: position.Chain, ObservedAt: now, CreatedAt: now.Add(-time.Minute),
		PriceUSD: 1, LiquidityUSD: 50_000, Volume5mUSD: 100_000,
	}}
	pipe.managePosition(ctx, settings, position, now, watch)
	if len(executor.sells) != 0 || len(positions.open) != 1 || len(positions.closed) != 0 || len(notes.notes) != 2 || !watch.staleSince.IsZero() || watch.staleAlerted {
		t.Fatal("restoring the token mark alone must clear the stale-price timer and leave the exit unfilled")
	}
	pipe.sources.NativePrice = source.MockNativePrice{}
	pipe.managePosition(ctx, settings, position, now, watch)
	remaining, _ = positions.Positions(ctx, 7)
	if len(executor.sells) != 1 || len(remaining) != 0 || len(positions.closed) != 1 || math.Abs(positions.closed[0].pnl-0.5666666666666667) > 1e-9 {
		t.Fatalf("recovery did not complete one measured exit: sells=%d open=%+v closed=%+v", len(executor.sells), remaining, positions.closed)
	}
	if executor.sells[0].Reason != "security escape: honeypot enabled" || len(notes.notes) != 3 || notes.notes[2].Kind != "exit" || notes.notes[2].Trade == nil || !notes.notes[2].Trade.Simulated {
		t.Fatalf("recovery lost the pending reason or simulated accounting: sells=%+v notifications=%+v", executor.sells, notes.notes)
	}
}

func TestPositionMarkRequiresFreshMatchingIdentity(t *testing.T) {
	now := time.Now().UTC()
	for _, kind := range []string{"wrong mint", "wrong chain", "missing time", "stale", "future"} {
		t.Run(kind, func(t *testing.T) {
			store := newMemPositions()
			openedAt := now.Add(-time.Minute)
			pos := model.Position{ChatID: 7, Chain: model.ChainSolana, Token: "mint-mark", Quantity: 100, CostSOL: 0.1,
				EntryPriceUSD: 1, EntryPriceSOL: 1.0 / 150, EntryUSDQuote: &model.NativePrice{USDPerSOL: 150, ObservedAt: openedAt.Add(-time.Second)},
				PeakPriceUSD: 1, OpenedAt: openedAt}
			if ok, err := store.OpenPosition(context.Background(), pos); err != nil || !ok {
				t.Fatalf("open position: ok=%v err=%v", ok, err)
			}
			open, _ := store.Positions(context.Background(), 7)
			metric := &model.MarketMetrics{Token: pos.Token, Chain: pos.Chain, ObservedAt: now, CreatedAt: now.Add(-time.Minute),
				PriceUSD: 2, LiquidityUSD: 50_000, Volume5mUSD: 100_000}
			switch kind {
			case "wrong mint":
				metric.Token = "other-mint"
			case "wrong chain":
				metric.Chain = "other-chain"
			case "missing time":
				metric.ObservedAt = time.Time{}
			case "stale":
				metric.ObservedAt = now.Add(-config.NativePriceMaxAge - time.Second)
			case "future":
				metric.ObservedAt = now.Add(time.Second)
			}
			executor, notes := &countingMockExecutor{}, &recordingNotifier{}
			p := &Pipeline{cfg: &config.Config{Risk: testRisk()}, positions: store, executor: executor, notifier: notes,
				sources: source.Set{Market: fixedPositionMarket{metrics: metric}}}
			p.managePosition(context.Background(), model.DefaultSettings(7), open[0], now, &positionWatch{})
			remaining, _ := store.Positions(context.Background(), 7)
			if len(executor.sells) != 0 || len(remaining) != 1 || remaining[0].PeakPriceUSD != 1 {
				t.Fatalf("untrusted mark triggered or updated the position: sells=%d remaining=%+v", len(executor.sells), remaining)
			}
		})
	}
}

func TestManagePositionEscapesWhenPriceFeedIsDown(t *testing.T) {
	ctx := context.Background()
	store := newMemPositions()
	opened := model.Position{
		ChatID: 7, Chain: model.ChainSolana, Token: "mint-a",
		EntryPriceUSD: 0.001, Quantity: 100, CostSOL: 0.1, PeakPriceUSD: 0.001,
		OpenedAt: time.Now().UTC(), EntrySecurityKnown: true,
		EntryMintRevoked: true, EntryTop10Pct: 10,
	}
	opened.EntryPriceSOL = opened.EntryPriceUSD / 150
	opened.EntryUSDQuote = &model.NativePrice{USDPerSOL: 150, ObservedAt: opened.OpenedAt}
	if ok, err := store.OpenPosition(ctx, opened); err != nil || !ok {
		t.Fatalf("open position: ok=%v err=%v", ok, err)
	}
	positions, _ := store.Positions(ctx, 7)
	pos := positions[0]

	exec := &recordingExecutor{}
	notes := &recordingNotifier{}
	pipe := &Pipeline{
		cfg: &config.Config{TelegramChatID: 7, Risk: testRisk()},
		sources: source.Set{
			Market:   failingMarket{err: errors.New("rpc down")},
			Security: staticSecurity{report: &model.SecurityReport{Honeypot: model.Ptr(true), MintRevoked: model.Ptr(false)}},
			Bubble:   staticBubble{report: &model.BubbleReport{Top10Pct: model.Ptr(float64(10))}},
		},
		executor:      exec,
		notifier:      notes,
		positions:     store,
		liveExecution: true, // The fixture returns a synthetic Verified receipt, not a mock-mode receipt.
	}
	settings := model.Settings{ChatID: 7, SlippagePct: 5, JitoTipSOL: 0.001}
	pipe.managePosition(ctx, settings, pos, time.Now().UTC(), &positionWatch{})

	if len(exec.sells) != 1 {
		t.Fatalf("sells = %d, want one emergency sell", len(exec.sells))
	}
	if !strings.HasPrefix(exec.sells[0].Reason, "security escape:") {
		t.Fatalf("reason = %q, want security escape", exec.sells[0].Reason)
	}
	if exec.sells[0].AmountToken != pos.Quantity {
		t.Fatalf("sell quantity = %v, want %v", exec.sells[0].AmountToken, pos.Quantity)
	}
	remaining, _ := store.Positions(ctx, 7)
	if len(remaining) != 0 {
		t.Fatalf("positions = %+v, want ledger closed", remaining)
	}
	if len(notes.notes) != 2 || notes.notes[0].Kind != "error" || notes.notes[1].Kind != "exit" {
		t.Fatalf("notifications = %+v, want an unavailable-data alert and an exit from known unsafe evidence", notes.notes)
	}
}

type closeFailureStore struct{ positionStore }

func (s closeFailureStore) ClosePosition(context.Context, int64, float64, time.Time) error {
	return errors.New("ledger offline")
}

func TestFilledSellIsNotRepeatedAfterLedgerFailure(t *testing.T) {
	ctx := context.Background()
	store := newMemPositions()
	store.OpenPosition(ctx, model.Position{ChatID: 7, Token: "mint-a", Chain: model.ChainSolana, Quantity: 100, CostSOL: 0.1, EntryPriceUSD: 1})
	positions, _ := store.Positions(ctx, 7)
	ex := &recordingExecutor{}
	p := &Pipeline{positions: closeFailureStore{store}, executor: ex, notifier: &recordingNotifier{}, liveExecution: true}
	for range 2 {
		p.exitPosition(ctx, model.Settings{ChatID: 7}, positions[0], time.Now(), 1, "test exit")
	}
	if len(ex.sells) != 1 || !p.buyAccountingFailed.Load() {
		t.Fatalf("sold %d times or failed to latch accounting after ledger failure", len(ex.sells))
	}
}

func TestUnknownAuthorityDoesNotInventSecurityChange(t *testing.T) {
	p := model.Position{EntrySecurityKnown: true, EntryMintRevoked: true}
	if severity, _ := escapeSeverity(p, &model.SecurityReport{}, &model.BubbleReport{}); severity != 0 {
		t.Fatalf("unknown fields invented severity=%d", severity)
	}
}
