package pipeline

import (
	"context"
	"errors"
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
	p := &Pipeline{executor: e, notifier: &recordingNotifier{}}
	sig := &model.Signal{Token: "mint-a", Chain: model.ChainSolana}
	fill := &model.TradeResult{AmountToken: 100, AmountSOL: 0.1}
	p.flattenUnrecorded(context.Background(), model.Settings{}, sig, fill)
	if !p.hasUnresolved() || e.attempts != 1 {
		t.Fatal("confirmed unrecorded holding was left outside buy guard")
	}
	p.flattenUnrecorded(context.Background(), model.Settings{}, sig, fill)
	if e.attempts != 1 || !p.hasUnresolved() {
		t.Fatal("unreconciled holding caused duplicate sell")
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
		Trade:  config.Trade{Enabled: true, DryRun: simulated, AmountSOL: 0.1, SlippagePct: 5, TipSOL: 0.005},
		Limits: config.Limits{MinKOLs: 1, MinScore: 85, MaxTokenAgeMin: 1440},
	}
	ex, notes := &buyAccountingExecutor{simulated: simulated}, &recordingNotifier{}
	p := New(cfg, source.Set{
		NativePrice: source.MockNativePrice{},
		Market:      failingMarket{err: errors.New("offline price unavailable")},
	}, nil, nil, nil, ex, notes, nil)
	return p, ex, notes
}

func buyAccountingSignal(token string) *model.Signal {
	now := time.Now().UTC()
	return &model.Signal{Token: token, Chain: model.ChainSolana, Approved: true, Score: 100, KOLCount: 3,
		DetectedAt: now, DecidedAt: now,
		Market: &model.MarketMetrics{Token: token, Chain: model.ChainSolana, PriceUSD: 0.01, ObservedAt: now, CreatedAt: now.Add(-time.Minute)}}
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
	stale, alerted := map[int64]*stalePosition{}, map[int64]bool{}
	p.managePosition(ctx, settings, pos, pos.OpenedAt.Add(time.Hour), stale, alerted)
	p.managePosition(ctx, settings, pos, pos.OpenedAt.Add(time.Hour), stale, alerted)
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
