package pipeline

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"nerau/internal/exec"
	"nerau/internal/model"
	"nerau/internal/source"
)

// The second mint cannot observe a mark until the first is inside the
// dependency under test. Keep that dependency occupied even during shutdown.
type monitorProbe struct {
	stage                                   string
	entered, canceled, release              chan struct{}
	slowReads, fastReads, quotes, fastExits atomic.Int32
	exitOnRead                              int32
}

func (m *monitorProbe) stall(ctx context.Context) {
	close(m.entered)
	<-ctx.Done()
	close(m.canceled)
	<-m.release
}

func (m *monitorProbe) Metrics(ctx context.Context, token string, chain model.Chain) (*model.MarketMetrics, error) {
	price := 0.5
	if token == "slow" {
		if m.slowReads.Add(1) == 1 && m.stage == "market" {
			m.stall(ctx)
		}
	} else {
		select {
		case <-m.entered:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		if m.fastReads.Add(1) < m.exitOnRead {
			price = 1
		}
	}
	now := time.Now().UTC()
	return &model.MarketMetrics{Token: token, Chain: chain, PriceUSD: price, ObservedAt: now,
		CreatedAt: now.Add(-time.Minute), LiquidityUSD: 50_000, Volume5mUSD: 100_000}, ctx.Err()
}

func (m *monitorProbe) Check(ctx context.Context, token string, chain model.Chain) (*model.SecurityReport, error) {
	if token == "slow" && m.stage == "security" {
		m.stall(ctx)
	}
	return (&offlineScenario{}).Check(ctx, token, chain)
}

func (m *monitorProbe) SOLUSD(ctx context.Context) (*model.NativePrice, error) {
	if m.quotes.Add(1) == 1 && m.stage == "conversion" {
		m.stall(ctx)
	}
	return (source.MockNativePrice{}).SOLUSD(ctx)
}

func (m *monitorProbe) Notify(ctx context.Context, n model.Notification) error {
	if n.Kind == "exit" && n.Trade != nil && n.Trade.Simulated && n.Text == "stop loss" {
		if n.Trade.Token == "slow" && m.stage == "notification" {
			m.stall(ctx)
		}
		if n.Trade.Token == "fast" {
			m.fastExits.Add(1)
		}
	}
	return ctx.Err()
}

func TestExitSlowDependencyDoesNotStarveOtherPosition(t *testing.T) {
	for _, stage := range []string{"market", "security", "conversion", "notification"} {
		t.Run(stage, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) { checkIndependentExit(t, stage, 1) })
		})
	}
}

func TestPausedBuysKeepOtherExitsProgressing(t *testing.T) {
	// The other mint becomes unsafe on a later tick while the first read is
	// still blocked. A per-tick join would leave this stop loss unobserved.
	synctest.Test(t, func(t *testing.T) { checkIndependentExit(t, "market", 2) })
}

func TestNotificationDeadlineLeavesRiskContextActive(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := t.Context()
		p, _, _ := buyAccountingPipeline(true)
		p.cfg.APIs.Timeout = 2 * time.Second
		start := time.Now()
		p.notifier = buyAccountingNotifierFunc(func(delivery context.Context, _ model.Notification) error {
			if deadline, ok := delivery.Deadline(); !ok || !deadline.Equal(start.Add(p.cfg.APIs.Timeout)) {
				t.Fatal("notification has no bounded delivery deadline")
			}
			<-delivery.Done()
			return delivery.Err()
		})
		p.notify(ctx, model.Notification{Kind: "error"})
		if ctx.Err() != nil || time.Since(start) != p.cfg.APIs.Timeout {
			t.Fatal("notification timeout leaked into the risk monitor")
		}
	})
}

func TestExitQuoteGuardsAdmissionAndSamePosition(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := t.Context()
		p, ex, notes := buyAccountingPipeline(true)
		settings := p.settings(ctx)
		pos := pricedPosition(time.Now().UTC().Add(-time.Minute))
		pos.Token, pos.Chain, pos.ChatID, pos.CostSOL, pos.Quantity = "held", model.ChainSolana, 7, 0.1, 15
		if ok, err := p.positions.OpenPosition(ctx, pos); !ok || err != nil {
			t.Fatalf("fixture open: %v", err)
		}
		open, _ := p.positions.Positions(ctx, 7)
		entered, release := make(chan struct{}), make(chan struct{})
		var quotes atomic.Int32
		p.sources.NativePrice = admissionNativePrice{read: func() (*model.NativePrice, error) {
			if quotes.Add(1) == 1 {
				close(entered)
				<-release
			}
			return (source.MockNativePrice{}).SOLUSD(ctx)
		}}
		go p.exitPosition(ctx, settings, open[0], time.Now().UTC(), 0.5, "stop loss")
		<-entered
		go p.exitPosition(ctx, settings, open[0], time.Now().UTC(), 2, "take profit")
		go p.executeBuy(ctx, buyAccountingSignal("other"))
		synctest.Wait()
		if quotes.Load() != 2 || p.approved.Load() != 0 || len(ex.buys) != 0 || len(ex.sells) != 0 {
			t.Error("overlapping exit or buy reached execution during conversion")
		}
		close(release)
		synctest.Wait()
		if quotes.Load() != 2 || len(ex.sells) != 1 || ex.sells[0].Reason != "stop loss" || len(ex.buys) != 0 || len(notes.notes) != 1 || notes.notes[0].Kind != "exit" || p.exitRevision.Load() != 1 {
			t.Errorf("exit ownership or release failed: quotes=%d buys=%d sells=%+v notes=%+v", quotes.Load(), len(ex.buys), ex.sells, notes.notes)
		}
	})
}

func checkIndependentExit(t *testing.T, stage string, exitOnRead int32) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	p, _, _ := buyAccountingPipeline(true)
	p.cfg.Limits.Workers = 1
	p.cfg.Risk.MonitorSeconds = 1
	p.cfg.APIs.Timeout = 4 * time.Second
	settings := model.DefaultSettings(7)
	settings.EngineRunning = false
	p.settingsStore = &admissionSettings{value: settings}
	probe := &monitorProbe{stage: stage, exitOnRead: exitOnRead, entered: make(chan struct{}), canceled: make(chan struct{}), release: make(chan struct{})}
	p.sources = source.Set{Market: probe, Security: probe, Bubble: &offlineScenario{}, NativePrice: probe}
	p.executor, p.notifier = exec.MockExecutor{}, probe
	for _, token := range []string{"slow", "fast"} {
		pos := pricedPosition(time.Now().UTC().Add(-time.Minute))
		pos.Token, pos.Chain, pos.ChatID, pos.CostSOL, pos.Quantity = token, model.ChainSolana, 7, 0.1, 15
		pos.EntrySecurityKnown, pos.EntryTop10Pct = true, 10
		if ok, err := p.positions.OpenPosition(ctx, pos); !ok || err != nil {
			t.Fatalf("fixture open: %v", err)
		}
	}
	joined := make(chan struct{})
	go func() { defer close(joined); p.managePositions(ctx) }()
	synctest.Wait()
	for tick := int32(1); tick <= exitOnRead; tick++ {
		time.Sleep(time.Second)
		synctest.Wait()
	}
	open, err := p.positions.Positions(ctx, 7)
	wantOpen := 1
	if stage == "notification" {
		wantOpen = 0 // Accounting for the first mint preceded its notification.
	}
	if err != nil || len(open) != wantOpen || len(open) == 1 && open[0].Token != "slow" || probe.fastExits.Load() != 1 || probe.slowReads.Load() != 1 || probe.fastReads.Load() != exitOnRead {
		t.Errorf("paused monitor stalled or repeated a position: open=%d slow=%d fast=%d exits=%d err=%v", len(open), probe.slowReads.Load(), probe.fastReads.Load(), probe.fastExits.Load(), err)
	}
	cancel()
	synctest.Wait()
	select {
	case <-probe.canceled:
	default:
		t.Error("monitor failed to cancel its active dependency")
	}
	select {
	case <-joined:
		t.Error("monitor returned before the stalled worker was released")
	default:
	}
	close(probe.release)
	<-joined
	if p.exitRevision.Load() != uint64(2-wantOpen) || p.approved.Load() != 0 || p.hasUnresolved() {
		t.Error("unexpected execution or hold after shutdown")
	}
}
