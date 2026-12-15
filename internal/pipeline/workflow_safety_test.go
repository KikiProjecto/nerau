package pipeline

import (
	"context"
	"errors"
	"math"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nerau/internal/config"
	"nerau/internal/exec"
	"nerau/internal/model"
	"nerau/internal/source"
	"nerau/internal/store"
)

func TestSimulatedPipelinesNeverUsePersistentTradingLedger(t *testing.T) {
	pg := &store.Postgres{}
	for _, trade := range []config.Trade{{}, {Enabled: true, DryRun: true}} {
		p := New(&config.Config{Trade: trade}, source.Set{}, nil, nil, pg, exec.MockExecutor{}, nil, nil)
		if _, ok := p.positions.(*memPositions); !ok || p.ledger != nil || p.liveExecution || p.pg != pg {
			t.Fatal("simulation shares persistent positions/trades or lost settings access")
		}
	}
	p := New(&config.Config{Trade: config.Trade{Enabled: true}}, source.Set{}, nil, nil, pg, nil, nil, nil)
	if p.positions != pg || p.ledger != pg || !p.liveExecution {
		t.Fatal("live ledger wiring changed")
	}
}

func TestSimulatedPortfolioUsesOperatorLedgerAndCopiesBasis(t *testing.T) {
	ctx := t.Context()
	p, _, _ := buyAccountingPipeline(true)
	p.pg = &store.Postgres{} // Simulation must never ask this store for history.
	now := time.Now().UTC()
	for _, chatID := range []int64{7, 8} {
		pos := pricedPosition(now)
		pos.ChatID, pos.Chain, pos.Token, pos.CostSOL, pos.Quantity = chatID, model.ChainSolana, "closed", 0.1, 15
		if ok, err := p.positions.OpenPosition(ctx, pos); !ok || err != nil {
			t.Fatal("failed to open close fixture")
		}
		open, _ := p.positions.Positions(ctx, chatID)
		if err := p.positions.ClosePosition(ctx, open[0].ID, -0.05, now); err != nil {
			t.Fatal(err)
		}
		pos.Token = "open"
		if ok, err := p.positions.OpenPosition(ctx, pos); !ok || err != nil {
			t.Fatal("failed to open remaining fixture")
		}
	}
	view, err := p.SimulatedPortfolio(ctx, 7)
	if err != nil || view == nil || len(view.Open) != 1 || view.Open[0].Token != "open" || view.Open[0].ChatID != 7 || view.Closed != 1 || view.RealizedPnLSOL != -0.05 || view.ReconciliationRequired {
		t.Fatalf("incorrect process snapshot: %+v err=%v", view, err)
	}
	view.Open[0].EntryUSDQuote.USDPerSOL = 1
	view.Open[0].Quantity = 0
	p.unresolved.Store("held", true)
	view, err = p.SimulatedPortfolio(ctx, 7)
	if err != nil || len(view.Open) != 1 || view.Open[0].Quantity != 15 || !view.Open[0].PriceBasisKnown() || !view.ReconciliationRequired {
		t.Fatal("snapshot aliased ledger state or missed reconciliation")
	}
	if pnl, err := p.positions.RealizedPnL(ctx, 7, now); err != nil || pnl != -0.05 {
		t.Fatal("daily loss calculation included another chat")
	}
	if view, err := p.SimulatedPortfolio(ctx, 8); err == nil || view != nil {
		t.Fatal("non-operator snapshot allowed")
	}
}

func TestSimulatedPortfolioRefusesUnavailableEvidence(t *testing.T) {
	for _, phase := range []string{"canceled", "missing ledger", "malformed position", "invalid pnl"} {
		t.Run(phase, func(t *testing.T) {
			p, _, _ := buyAccountingPipeline(true)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			switch phase {
			case "canceled":
				cancel()
			case "missing ledger":
				p.positions = nil
			case "malformed position":
				p.positions.OpenPosition(ctx, model.Position{ChatID: 7, Token: "bad", Quantity: math.NaN()})
			case "invalid pnl":
				p.positions.(*memPositions).closed = []closedPosition{{chatID: 7, at: time.Now(), pnl: math.Inf(-1)}}
			}
			if view, err := p.SimulatedPortfolio(ctx, 7); err == nil || view != nil {
				t.Fatal("failed snapshot could fall back to persistent trade history")
			}
		})
	}
}

func liveStartupConfig() *config.Config {
	return &config.Config{
		Trade:    config.Trade{Enabled: true, DryRun: false},
		Postgres: config.Postgres{Enabled: true, DSN: "postgres://test.invalid/nerau"},
		Limits:   config.Limits{Workers: 1},
	}
}

func TestLivePipelineRunRejectsMissingDurablePrerequisites(t *testing.T) {
	pg := &store.Postgres{}
	for _, tc := range []struct {
		name     string
		cfg      *config.Config
		pg       *store.Postgres
		balances TokenBalanceReader
	}{
		{name: "postgres disabled", cfg: func() *config.Config { c := liveStartupConfig(); c.Postgres.Enabled = false; return c }(), pg: pg, balances: fakeBalances{}},
		{name: "postgres DSN missing", cfg: func() *config.Config { c := liveStartupConfig(); c.Postgres.DSN = ""; return c }(), pg: pg, balances: fakeBalances{}},
		{name: "postgres instance missing", cfg: liveStartupConfig(), balances: fakeBalances{}},
		{name: "balance reader missing", cfg: liveStartupConfig(), pg: pg},
		{name: "memory positions", cfg: liveStartupConfig(), balances: fakeBalances{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := New(tc.cfg, source.Set{}, nil, nil, tc.pg, nil, nil, tc.balances)
			err := p.Run(context.Background())
			if err == nil {
				t.Fatal("Run() accepted live mode without durable prerequisites")
			}
			if strings.Contains(err.Error(), tc.cfg.Postgres.DSN) && tc.cfg.Postgres.DSN != "" {
				t.Fatalf("startup error exposed the configured DSN: %v", err)
			}
		})
	}
}

type partialReconcileTestStore struct {
	*memPositions
	positions []model.Position
}

func (s partialReconcileTestStore) Positions(context.Context, int64) ([]model.Position, error) {
	return s.positions, nil
}

type countingListener struct{ calls atomic.Int32 }

func (l *countingListener) Run(context.Context, []string, chan<- model.BuyEvent) error {
	l.calls.Add(1)
	return nil
}

func TestLivePipelineRunStopsBeforeListenerOnPartialReconcileFailure(t *testing.T) {
	positions := []model.Position{
		{ID: 1, ChatID: 7, Chain: model.ChainSolana, Token: "mint-ok", Quantity: 100},
		{ID: 2, ChatID: 7, Chain: model.ChainSolana, Token: "mint-rpc-error", Quantity: 50},
	}
	listener := &countingListener{}
	reconcileErr := errors.New("rpc unavailable")
	p := New(liveStartupConfig(), source.Set{Listener: listener}, nil, nil, &store.Postgres{}, nil, nil, fakeBalances{
		balances: map[string]exec.TokenBalance{"mint-ok": {Raw: 100, UIAmount: 100}},
		errs:     map[string]error{"mint-rpc-error": reconcileErr},
	})
	// A non-memory test store stands in for the configured durable store while
	// injecting a partial reconciliation failure without a database service.
	p.positions = partialReconcileTestStore{memPositions: newMemPositions(), positions: positions}

	err := p.Run(context.Background())
	if !errors.Is(err, reconcileErr) || !strings.Contains(err.Error(), "startup reconciliation") {
		t.Fatalf("Run() error = %v, want startup reconciliation failure", err)
	}
	if calls := listener.calls.Load(); calls != 0 {
		t.Fatalf("listener started %d times after failed reconciliation", calls)
	}
}

func TestSimulationStartupRefusesToHidePersistentHoldings(t *testing.T) {
	ctx := context.Background()
	ledger := newMemPositions()
	if err := ensureSimulationLedgerEmpty(ctx, ledger, 7); err != nil {
		t.Fatal(err)
	}
	ledger.OpenPosition(ctx, model.Position{ChatID: 7, Chain: model.ChainSolana, Token: "held-mint"})
	if err := ensureSimulationLedgerEmpty(ctx, ledger, 7); err == nil {
		t.Fatal("simulation hid an existing persistent holding")
	}
	if err := ensureSimulationLedgerEmpty(ctx, ledger, 8); err != nil {
		t.Fatal("another chat's position affected the operator")
	}
}

type unreadablePositionStore struct {
	*memPositions
	err error
}

func (s unreadablePositionStore) Positions(context.Context, int64) ([]model.Position, error) {
	return nil, s.err
}

func TestSimulationStartupRejectsUnreadablePersistentLedger(t *testing.T) {
	readErr := errors.New("ledger unavailable")
	ledger := unreadablePositionStore{memPositions: newMemPositions(), err: readErr}
	if err := ensureSimulationLedgerEmpty(context.Background(), ledger, 7); !errors.Is(err, readErr) {
		t.Fatalf("simulation must preserve the ledger-read failure, got %v", err)
	}
}

type failedFlattenExecutor struct{ attempts int }

func (*failedFlattenExecutor) Buy(context.Context, model.TradeRequest) (*model.TradeResult, error) {
	return nil, errors.New("unexpected buy")
}

func (e *failedFlattenExecutor) Sell(context.Context, model.TradeRequest) (*model.TradeResult, error) {
	e.attempts++
	return nil, errors.New("failed before submission")
}

func TestOrdinaryEmergencySellFailureKeepsHoldingBlocked(t *testing.T) {
	e := &failedFlattenExecutor{}
	// A synthetic verified buy is the prerequisite for the emergency path.
	p := &Pipeline{executor: e, notifier: &recordingNotifier{}, liveExecution: true}
	sig := &model.Signal{Token: "mint-a", Chain: model.ChainSolana}
	fill := unpricedBuy(sig.Token)
	p.flattenUnrecorded(context.Background(), model.Settings{}, sig, fill)
	if !p.hasUnresolved() || e.attempts != 1 {
		t.Fatal("confirmed unrecorded holding was left outside buy guard")
	}
	p.flattenUnrecorded(context.Background(), model.Settings{}, sig, fill)
	if e.attempts != 1 || !p.hasUnresolved() {
		t.Fatal("unreconciled holding caused duplicate sell")
	}
}

func TestUncertainFlattenRequiresReviewBeforeAnyRetry(t *testing.T) {
	ex, notes := &uncertainSellExecutor{}, &recordingNotifier{}
	p := &Pipeline{executor: ex, notifier: notes, liveExecution: true}
	sig := &model.Signal{Token: "mint-held", Chain: model.ChainSolana}
	fill := unpricedBuy(sig.Token)
	for range 2 {
		p.flattenUnrecorded(t.Context(), model.Settings{}, sig, fill)
	}
	if ex.calls != 1 || !p.hasUnresolved() || len(notes.notes) != 2 {
		t.Fatalf("uncertain sell must remain blocked: calls=%d notes=%+v", ex.calls, notes.notes)
	}
	for _, n := range notes.notes {
		if n.Kind != "error" || !n.ReconciliationRequired || strings.Contains(n.Text, "sell it manually") || strings.Contains(n.Text, "local-unverified-signature") {
			t.Fatalf("unsafe sell instruction or raw submission detail: %+v", n)
		}
	}
}

func TestBuyAlertFollowsOutcomeWithoutProviderText(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		hold bool
	}{
		{"refusal", errors.New("provider detail: reconcile"), false},
		{"unknown", &exec.UncertainOutcome{Cause: errors.New("provider detail")}, true},
		{"missing receipt", nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, _, notes := buyAccountingPipeline(true)
			p.executor = admissionFailedExecutor{err: tc.err}
			p.executeBuy(t.Context(), buyAccountingSignal("mint-alert"))
			if len(notes.notes) != 1 || notes.notes[0].Kind != "error" || notes.notes[0].ReconciliationRequired != tc.hold || p.hasUnresolved() != tc.hold || strings.Contains(notes.notes[0].Text, "provider detail") {
				t.Fatalf("alert differed from the recorded hold: %+v", notes.notes)
			}
		})
	}
}

func TestSimulatedSellCannotCloseLiveLedgerPosition(t *testing.T) {
	ctx := context.Background()
	positions := newMemPositions()
	pos := model.Position{ChatID: 7, Token: "mint-a", Chain: model.ChainSolana, Quantity: 100, CostSOL: 0.1, OpenedAt: time.Now().UTC()}
	positions.OpenPosition(ctx, pos)
	open, _ := positions.Positions(ctx, 7)
	fill := &model.TradeResult{Token: pos.Token, Chain: pos.Chain, Side: model.SideSell, Signature: "simulation", AmountToken: 100, AmountSOL: 0.1, PriceSOL: 0.001, Simulated: true, At: time.Now().UTC()}
	e := &recordingExecutor{fill: fill}
	p := &Pipeline{positions: positions, executor: e, notifier: &recordingNotifier{}, liveExecution: true}
	p.exitPosition(ctx, model.Settings{ChatID: 7}, open[0], time.Now().UTC(), 1, "test")
	remaining, _ := positions.Positions(ctx, 7)
	if len(remaining) != 1 || !p.hasUnresolved() {
		t.Fatal("simulated receipt erased a live position")
	}
}

type buyAccountingLedger struct {
	err      error
	requests []model.TradeRequest
	receipts []model.TradeResult
}

func (l *buyAccountingLedger) SaveTrade(_ context.Context, _ int64, req model.TradeRequest, res model.TradeResult) error {
	l.requests = append(l.requests, req)
	l.receipts = append(l.receipts, res)
	return l.err
}

// These are synthetic verified receipts, not signed or submitted transactions.
type buyAccountingExecutor struct {
	simulated bool
	buys      []model.TradeRequest
	sells     []model.TradeRequest
}

type openPositionResultStore struct {
	*memPositions
	opened bool
	err    error
}

func (s *openPositionResultStore) OpenPosition(_ context.Context, pos model.Position) (bool, error) {
	if s.err != nil {
		return false, s.err
	}
	if !s.opened {
		return false, nil
	}
	return s.memPositions.OpenPosition(context.Background(), pos)
}

func (e *buyAccountingExecutor) receipt(req model.TradeRequest) (*model.TradeResult, error) {
	quantity, amount := 1490.0, 0.100005
	if req.Side == model.SideSell {
		quantity, amount = req.AmountToken, 0.11
	}
	res := &model.TradeResult{
		Chain: req.Chain, Token: req.Token, Side: req.Side,
		Signature: "offline-fixture-" + string(req.Side) + "-" + req.Token,
		AmountSOL: amount, AmountToken: quantity, PriceSOL: amount / quantity,
		Verified: !e.simulated, Simulated: e.simulated, At: time.Now().UTC(),
	}
	if err := res.ValueUSD(req.USDQuote); err != nil {
		return nil, err
	}
	return res, nil
}

func (e *buyAccountingExecutor) Buy(_ context.Context, req model.TradeRequest) (*model.TradeResult, error) {
	e.buys = append(e.buys, req)
	return e.receipt(req)
}

func (e *buyAccountingExecutor) Sell(_ context.Context, req model.TradeRequest) (*model.TradeResult, error) {
	e.sells = append(e.sells, req)
	return e.receipt(req)
}

func buyAccountingPipeline(simulated bool) (*Pipeline, *buyAccountingExecutor, *recordingNotifier) {
	cfg := &config.Config{
		TelegramChatID: 7, Risk: testRisk(),
		Trade: config.Trade{Enabled: true, DryRun: simulated, AmountSOL: 0.1, SlippagePct: 5, TipSOL: 0.005},
		Limits: config.Limits{MinKOLs: 3, MinScore: 85, MaxTokenAgeMin: 1440,
			MinLiquidityUSD: 20_000, MinVolume5mUSD: 50_000, VolumeSurgePct: 200,
			MinLPLockedPct: 80, MaxTaxPct: 5, MaxDevHoldPct: 10, MaxTop10Pct: 20,
			MaxClusterPct: 15, MaxInsiderPct: 5, MinMentions15m: 10},
	}
	ex, notes := &buyAccountingExecutor{simulated: simulated}, &recordingNotifier{}
	p := New(cfg, source.Set{
		NativePrice: source.MockNativePrice{},
		Market:      failingMarket{err: errors.New("offline price unavailable")},
		Security:    source.MockSecurity{}, Bubble: source.MockBubble{},
	}, nil, nil, nil, ex, notes, nil)
	return p, ex, notes
}

func buyAccountingSignal(token string) *model.Signal {
	now := time.Now().UTC()
	return &model.Signal{Token: token, Chain: model.ChainSolana, Approved: true, Score: 100, KOLCount: 3,
		DetectedAt: now, DecidedAt: now,
		Market: &model.MarketMetrics{Token: token, Chain: model.ChainSolana, PriceUSD: 0.01, ObservedAt: now, CreatedAt: now.Add(-time.Minute),
			LiquidityUSD: 100_000, Volume5mUSD: 300_000, PrevVolumeUSD: model.Ptr(100_000.0)},
		Security: &model.SecurityReport{MintRevoked: model.Ptr(true), FreezeRevoked: model.Ptr(true), Honeypot: model.Ptr(false),
			BuyTaxPct: model.Ptr(0.0), SellTaxPct: model.Ptr(0.0), LPLockedPct: model.Ptr(95.0), DevHoldPct: model.Ptr(2.0)},
		Bubble:   &model.BubbleReport{Top10Pct: model.Ptr(12.0), InsiderPct: model.Ptr(2.0), MaxClusterPct: model.Ptr(4.0), HolderCount: model.Ptr(1000), ObservedAt: now},
		Virality: &model.ViralityReport{Mentions15m: model.Ptr(10)},
	}
}

func TestBuyLedgerFailureBlocksEveryNewBuyAndKeepsMonitoredExit(t *testing.T) {
	ctx := context.Background()
	p, ex, notes := buyAccountingPipeline(false)
	ledger := &buyAccountingLedger{err: errors.New("offline ledger write failed")}
	p.ledger = ledger
	settings := p.settings(ctx)
	p.executeBuy(ctx, buyAccountingSignal("mint-a"))
	if len(ex.buys) != 1 || len(ledger.receipts) != 1 || len(ex.sells) != 0 {
		t.Fatalf("initial fill must be recorded once without flattening: buys=%d writes=%d sells=%d", len(ex.buys), len(ledger.receipts), len(ex.sells))
	}
	open, err := p.positions.Positions(ctx, settings.ChatID)
	if err != nil || len(open) != 1 {
		t.Fatalf("known holding missing from monitor: positions=%+v err=%v", open, err)
	}
	pos, receipt := open[0], ledger.receipts[0]
	if pos.Quantity != receipt.AmountToken || pos.CostSOL != receipt.AmountSOL ||
		pos.EntryPriceSOL != receipt.PriceSOL || pos.EntryPriceUSD != receipt.PriceUSD ||
		pos.EntryUSDQuote == nil || *pos.EntryUSDQuote != *receipt.USDQuote ||
		!pos.OpenedAt.Equal(receipt.At) || !pos.PriceBasisKnown() || !receipt.Verified || receipt.Simulated {
		t.Fatalf("position lost verified fill facts: position=%+v receipt=%+v", pos, receipt)
	}
	if p.hasUnresolved() {
		t.Fatal("known accounted fill was marked uncertain, suppressing its exit")
	}
	var accountingAlert bool
	for _, n := range notes.notes {
		if n.Kind == "trade" {
			t.Error("failed trade persistence emitted an ordinary buy-success notification")
		}
		if n.Kind == "error" && strings.Contains(n.Text, "accounting") && strings.Contains(n.Text, "reconcil") && n.Trade != nil && n.Trade.Signature == receipt.Signature {
			accountingAlert = true
		}
	}
	if !accountingAlert {
		t.Error("missing accounting/reconciliation alert carrying the verified receipt")
	}
	p.executeBuy(ctx, buyAccountingSignal("mint-b"))
	if len(ex.buys) != 1 || len(ledger.receipts) != 1 {
		t.Fatal("failed buy ledger write allowed another token's buy or retried persistence")
	}
	// Recovery of the writer, a successful exit write, and an empty holdings
	// list must never automatically clear the buy latch.
	ledger.err = nil
	settings.EngineRunning = false
	watch := &positionWatch{}
	p.managePosition(ctx, settings, pos, pos.OpenedAt.Add(time.Hour), watch)
	p.managePosition(ctx, settings, pos, pos.OpenedAt.Add(time.Hour), watch)
	remaining, err := p.positions.Positions(ctx, settings.ChatID)
	if err != nil || len(remaining) != 0 || len(ex.sells) != 1 || ex.sells[0].Reason != "max hold time" || ex.sells[0].AmountToken != receipt.AmountToken {
		t.Fatalf("monitor stopped or duplicated the known holding's exit: remaining=%+v sells=%+v err=%v", remaining, ex.sells, err)
	}
	if len(ledger.requests) != 2 || ledger.requests[1].Side != model.SideSell {
		t.Fatalf("successful exit was not independently persisted: %+v", ledger.requests)
	}
	settings.EngineRunning = true
	p.executeBuy(ctx, buyAccountingSignal("mint-c"))
	p.executeBuy(ctx, buyAccountingSignal("mint-a"))
	if len(ex.buys) != 1 || len(ledger.requests) != 2 {
		t.Fatal("successful exit write cleared the accounting latch or repeated a buy")
	}
}

func TestMetricsNeverReportUnaccountedAsFinalized(t *testing.T) {
	ctx := t.Context()
	for _, side := range []model.Side{model.SideBuy, model.SideSell} {
		t.Run(string(side), func(t *testing.T) {
			p, _, _ := buyAccountingPipeline(false)
			ledger := &buyAccountingLedger{}
			p.ledger = ledger
			if side == model.SideBuy {
				ledger.err = model.ErrUnavailable
			}
			p.executeBuy(ctx, buyAccountingSignal("mint-review"))
			open, err := p.positions.Positions(ctx, 7)
			if err != nil || len(open) != 1 {
				t.Fatalf("fixture entry failed: %v", err)
			}
			wantBuys, wantExits := uint64(0), uint64(1)
			if side == model.SideSell {
				wantBuys, wantExits = 1, 0
				ledger.err = model.ErrUnavailable
			} else {
				ledger.err = nil
			}
			p.exitPosition(ctx, p.settings(ctx), open[0], time.Now().UTC(), open[0].EntryPriceUSD, "stop loss")
			s := p.Stats(ctx)
			if s.Simulated || s.Trades != 1 || s.RecordedBuys != wantBuys || s.RecordedExits != wantExits || !s.AccountingHold || s.PendingExits != 0 || s.UnresolvedTokens != 0 {
				t.Fatalf("accounting and receipt milestones disagree: %+v", s)
			}
		})
	}
}

func TestPauseResumeDoesNotClearRecoveryHolds(t *testing.T) {
	p, ex, _ := buyAccountingPipeline(true)
	ctx := t.Context()
	settings := &admissionSettings{value: p.settings(ctx)}
	p.settingsStore = settings
	p.executor = &uncertainSellExecutor{}
	pos := model.Position{ID: 1, ChatID: 7, Chain: model.ChainSolana, Token: "held", Quantity: 15, CostSOL: 0.1}
	p.exitPosition(ctx, settings.value, pos, time.Now().UTC(), 1, "stop loss")
	p.executor = ex
	for _, running := range []bool{false, true} {
		settings.value.EngineRunning = running
		p.executeBuy(ctx, buyAccountingSignal("other"))
		p.exitPosition(ctx, settings.value, pos, time.Now().UTC(), 1, "max hold time")
		s := p.Stats(ctx)
		if !s.Simulated || s.AccountingHold || s.UnresolvedTokens != 1 || s.PendingExits != 1 || s.RecordedExits != 0 || len(ex.buys)+len(ex.sells) != 0 {
			t.Fatalf("running=%v: missing hold or repeated order: %+v", running, s)
		}
	}
}

func TestBuyLedgerFailureBlocksQueuedWorkers(t *testing.T) {
	ctx := context.Background()
	p, ex, _ := buyAccountingPipeline(false)
	ledger := &buyAccountingLedger{err: errors.New("offline ledger write failed")}
	p.ledger = ledger
	var wg sync.WaitGroup
	for _, token := range []string{"mint-a", "mint-b", "mint-c", "mint-d"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p.executeBuy(ctx, buyAccountingSignal(token))
		}()
	}
	wg.Wait()
	if len(ex.buys) != 1 || len(ledger.receipts) != 1 {
		t.Fatalf("queued workers passed accounting latch: buys=%d writes=%d", len(ex.buys), len(ledger.receipts))
	}
}

type buyAccountingNotifierFunc func(context.Context, model.Notification) error

func (f buyAccountingNotifierFunc) Notify(ctx context.Context, n model.Notification) error {
	return f(ctx, n)
}

func TestBuyLedgerFailureStoresPositionBeforeAccountingAlert(t *testing.T) {
	ctx := context.Background()
	p, ex, _ := buyAccountingPipeline(false)
	p.ledger = &buyAccountingLedger{err: errors.New("offline ledger write failed")}
	settings := p.settings(ctx)
	alerted := false
	p.notifier = buyAccountingNotifierFunc(func(ctx context.Context, n model.Notification) error {
		if n.Kind == "error" && strings.Contains(n.Text, "accounting") {
			alerted = true
			open, err := p.positions.Positions(ctx, settings.ChatID)
			if err != nil || len(open) != 1 || n.Trade == nil || open[0].Quantity != n.Trade.AmountToken {
				t.Errorf("accounting notifier ran before known holding was monitor-visible: positions=%+v err=%v", open, err)
			}
		}
		return errors.New("offline notification unavailable")
	})
	p.executeBuy(ctx, buyAccountingSignal("mint-a"))
	p.executeBuy(ctx, buyAccountingSignal("mint-b"))
	if !alerted || len(ex.buys) != 1 {
		t.Fatalf("notification failure hid the alert or cleared the buy latch: alerted=%v buys=%d", alerted, len(ex.buys))
	}
}

func TestSuccessfulBuyAccountingAndDryRunRemainUnchanged(t *testing.T) {
	for _, simulated := range []bool{false, true} {
		name := "successful ledger"
		if simulated {
			name = "dry run without persistent ledger"
		}
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			p, ex, notes := buyAccountingPipeline(simulated)
			ledger := &buyAccountingLedger{}
			if !simulated {
				p.ledger = ledger
			}
			settings := p.settings(ctx)
			p.executeBuy(ctx, buyAccountingSignal("mint-a"))
			p.executeBuy(ctx, buyAccountingSignal("mint-b"))
			open, err := p.positions.Positions(ctx, settings.ChatID)
			if err != nil || len(open) != 2 || len(ex.buys) != 2 || len(notes.notes) != 2 {
				t.Fatalf("ordinary buys changed: open=%d buys=%d notifications=%+v err=%v", len(open), len(ex.buys), notes.notes, err)
			}
			for _, n := range notes.notes {
				if n.Kind != "trade" || n.Trade == nil || n.Trade.Simulated != simulated {
					t.Fatalf("ordinary receipt/notification changed: %+v", n)
				}
			}
			if (!simulated && len(ledger.receipts) != 2) || (simulated && p.ledger != nil) || len(ex.sells) != 0 {
				t.Fatal("successful persistence, simulation isolation, or sell behavior changed")
			}
		})
	}
}

func TestUncertainPositionWriteNeverBlindlyFlattensOrReportsBuySuccess(t *testing.T) {
	for _, outcome := range []string{"write error", "duplicate conflict"} {
		t.Run(outcome, func(t *testing.T) {
			p, ex, notes := buyAccountingPipeline(true)
			fixture := &openPositionResultStore{memPositions: newMemPositions()}
			if outcome == "write error" {
				fixture.err = errors.New("synthetic ambiguous persistence response")
			}
			p.positions = fixture
			p.executeBuy(context.Background(), buyAccountingSignal("mint-position-write"))
			if len(ex.buys) != 1 || len(ex.sells) != 0 || !p.buyAccountingFailed.Load() {
				t.Fatalf("position write outcome caused a blind sell or missed the global hold: buys=%d sells=%d hold=%v", len(ex.buys), len(ex.sells), p.buyAccountingFailed.Load())
			}
			for _, note := range notes.notes {
				if note.Kind == "trade" {
					t.Fatal("unaccounted buy emitted an ordinary success notification")
				}
			}
			p.executeBuy(context.Background(), buyAccountingSignal("mint-after-write-failure"))
			if len(ex.buys) != 1 {
				t.Fatal("position-write uncertainty failed to block later buys")
			}
		})
	}
}

func TestSellAccountingFailureClosesOnceAlertsAndBlocksNewBuys(t *testing.T) {
	ctx := context.Background()
	p, ex, notes := buyAccountingPipeline(false)
	p.ledger = nil
	p.executeBuy(ctx, buyAccountingSignal("mint-sell-accounting"))
	open, err := p.positions.Positions(ctx, 7)
	if err != nil || len(open) != 1 {
		t.Fatalf("setup position: %+v %v", open, err)
	}
	p.ledger = &buyAccountingLedger{err: errors.New("synthetic sell accounting failure")}
	for range 2 {
		p.exitPosition(ctx, model.Settings{ChatID: 7}, open[0], time.Now().UTC(), open[0].EntryPriceUSD, "test exit")
	}
	remaining, err := p.positions.Positions(ctx, 7)
	if err != nil || len(remaining) != 0 || len(ex.sells) != 1 || !p.buyAccountingFailed.Load() || p.unsavedPnL() != 0 {
		t.Fatalf("sell accounting failure was repeated or failed to latch: remaining=%+v sells=%d hold=%v err=%v", remaining, len(ex.sells), p.buyAccountingFailed.Load(), err)
	}
	for _, n := range notes.notes {
		if n.Kind == "exit" {
			t.Fatal("sell with unpersisted accounting emitted an ordinary exit success")
		}
	}
	var reconciliationAlert bool
	for _, n := range notes.notes {
		if n.Kind == "error" && strings.Contains(n.Text, "trade accounting could not be persisted") && n.Trade != nil {
			reconciliationAlert = true
		}
	}
	if !reconciliationAlert {
		t.Fatalf("missing sell accounting reconciliation alert: %+v", notes.notes)
	}
	p.executeBuy(ctx, buyAccountingSignal("mint-after-sell-accounting"))
	if len(ex.buys) != 1 {
		t.Fatal("sell accounting failure failed to block future buys")
	}
}
