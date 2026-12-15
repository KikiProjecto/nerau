package pipeline

import (
	"context"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"nerau/internal/model"
)

type peakWriteProbe struct {
	positionStore
	writes []float64
	fail   bool
}

func (s *peakWriteProbe) UpdatePositionPeak(ctx context.Context, id int64, peak float64) error {
	s.writes = append(s.writes, peak)
	if s.fail {
		return errors.New("synthetic write detail")
	}
	return s.positionStore.UpdatePositionPeak(ctx, id, peak)
}

func TestTrailingStopRetainsPeakAfterWriteFailure(t *testing.T) {
	ctx := t.Context()
	p, ex, notes := buyAccountingPipeline(true)
	store := &peakWriteProbe{positionStore: p.positions, fail: true}
	p.positions = store
	pos := pricedPosition(time.Now().UTC().Add(-time.Minute))
	pos.Token, pos.Chain, pos.ChatID, pos.Quantity, pos.CostSOL = "held", model.ChainSolana, 7, 15, 0.1
	if ok, err := store.OpenPosition(ctx, pos); err != nil || !ok {
		t.Fatalf("open position: %v", err)
	}
	settings := p.settings(ctx)
	settings.EngineRunning = false
	watch := &positionWatch{}
	check := func(price float64) {
		t.Helper()
		open, err := store.Positions(ctx, 7)
		if err != nil || len(open) != 1 {
			t.Fatalf("expected the original open lot: %v, err=%v", open, err)
		}
		now := time.Now().UTC()
		p.sources.Market = fixedPositionMarket{metrics: &model.MarketMetrics{
			Token: pos.Token, Chain: pos.Chain, PriceUSD: price, ObservedAt: now,
			CreatedAt: now.Add(-time.Minute), LiquidityUSD: 50_000, Volume5mUSD: 100_000,
		}}
		p.managePosition(ctx, settings, open[0], now, watch)
	}
	check(1.4)
	check(1.3)
	if !p.ProcessStats().AccountingHold || len(notes.notes) != 1 || !notes.notes[0].ReconciliationRequired ||
		notes.notes[0].Trade != nil || !strings.Contains(notes.notes[0].Text, "peak") || strings.Contains(notes.notes[0].Text, "synthetic write detail") {
		t.Errorf("expected one peak reconciliation alert and a buy hold, got hold=%v alerts=%d", p.ProcessStats().AccountingHold, len(notes.notes))
	}
	if len(ex.sells) != 0 || p.hasUnresolved() {
		t.Fatal("a failed peak write is not a sale or an unknown dispatch")
	}
	// The last persisted peak is 1. A 25% drawdown from 1.4 triggers at 1.05.
	// Losing that high, or replacing it with 1.3, misses this exit.
	check(1.04)
	open, _ := store.Positions(ctx, 7)
	if len(open) != 0 || len(ex.sells) != 1 || ex.sells[0].Reason != "trailing stop" || p.ProcessStats().RecordedExits != 1 {
		t.Errorf("retracement missed: open=%d sells=%d recorded=%d", len(open), len(ex.sells), p.ProcessStats().RecordedExits)
	}
	if len(store.writes) == 0 || store.writes[0] != 1.4 {
		t.Fatal("peak fault was not reached")
	}
	for _, peak := range store.writes {
		if peak != 1.4 {
			t.Errorf("attempted lower peak %g", peak)
		}
	}
	p.executeBuy(ctx, buyAccountingSignal("other"))
	if len(ex.buys) != 0 || !p.ProcessStats().AccountingHold {
		t.Error("sale or resume cleared an accounting incident")
	}
}

func TestPeakRepairNeverLowersHighOrClearsHold(t *testing.T) {
	ctx := t.Context()
	p, _, _ := buyAccountingPipeline(true)
	s := &peakWriteProbe{positionStore: p.positions, fail: true}
	p.positions = s
	pos := openTestPosition(t, s, "peak-repair", 100)
	watch := &positionWatch{}
	if warning := p.observePeak(ctx, &pos, 1.4, watch); warning == "" {
		t.Fatal("missing initial warning")
	}
	s.fail = false
	open, _ := s.Positions(ctx, 7)
	if warning := p.observePeak(ctx, &open[0], 1.2, watch); warning != "" || !p.ProcessStats().AccountingHold {
		t.Fatal("repair repeated alert or cleared hold")
	}
	if len(s.writes) != 2 || s.writes[1] != 1.4 {
		t.Fatalf("wrong repair price: %v", s.writes)
	}
	if err := s.UpdatePositionPeak(ctx, pos.ID, 1.1); err != nil {
		t.Fatal(err)
	}
	open, _ = s.Positions(ctx, 7)
	if open[0].PeakPriceUSD != 1.4 {
		t.Fatal("stale update lowered the stored peak")
	}
	if err := s.UpdatePositionPeak(ctx, pos.ID, 1.45); err != nil {
		t.Fatal(err)
	}
	open, _ = s.Positions(ctx, 7)
	p.observePeak(ctx, &open[0], 1.2, watch)
	if watch.observedPeak != 1.45 || len(s.writes) != 4 {
		t.Fatal("newer stored high was lost or rewritten")
	}
}

func TestMissingPeakRowHoldsOnlyAffectedSale(t *testing.T) {
	ctx := t.Context()
	p, ex, notes := buyAccountingPipeline(true)
	pos := pricedPosition(time.Now().UTC().Add(-time.Minute))
	pos.ID, pos.ChatID, pos.Token, pos.Chain, pos.Quantity, pos.CostSOL = 91, 7, "missing", model.ChainSolana, 15, 0.1
	settings := p.settings(ctx)
	now := time.Now().UTC()
	p.sources.Market = fixedPositionMarket{metrics: &model.MarketMetrics{
		Token: pos.Token, Chain: pos.Chain, PriceUSD: 2, ObservedAt: now,
		CreatedAt: now.Add(-time.Minute), LiquidityUSD: 50_000, Volume5mUSD: 100_000,
	}}
	watch := &positionWatch{}
	for range 2 {
		p.managePosition(ctx, settings, pos, now, watch)
	}
	if len(ex.sells) != 0 || p.ProcessStats().UnresolvedTokens != 1 || !p.ProcessStats().AccountingHold ||
		len(notes.notes) != 1 || !notes.notes[0].ReconciliationRequired {
		t.Fatalf("stale lot authorized or conflict missed: sells=%d alerts=%d", len(ex.sells), len(notes.notes))
	}
	other := openTestPosition(t, p.positions, "unrelated", 15)
	p.exitPosition(ctx, settings, other, now, 1, "max hold time")
	if len(ex.sells) != 1 || ex.sells[0].Token != other.Token || p.ProcessStats().RecordedExits != 1 {
		t.Fatal("conflict blocked a separate holding")
	}
}

func TestPeakInvalidStoredValuePreservesRisk(t *testing.T) {
	for _, invalid := range []float64{math.NaN(), math.Inf(1), -1} {
		p, _, _ := buyAccountingPipeline(true)
		pos := pricedPosition(time.Now().UTC())
		pos.PeakPriceUSD = invalid
		watch := &positionWatch{observedPeak: 1.4}
		if warning := p.observePeak(t.Context(), &pos, 1.04, watch); warning == "" || !p.ProcessStats().AccountingHold || p.hasUnresolved() {
			t.Fatal("malformed peak was silently replaced or inferred a missing row")
		}
		if reason, ok := exitDecision(pos, 1.04, time.Now().UTC(), p.cfg.Risk); !ok || reason != "trailing stop" {
			t.Fatal("earlier verified high lost after malformed read")
		}
	}
}
