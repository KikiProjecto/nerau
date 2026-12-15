package pipeline

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"nerau/internal/config"
	"nerau/internal/model"
)

func unpricedBuy(token string) *model.TradeResult {
	return &model.TradeResult{Chain: model.ChainSolana, Token: token, Side: model.SideBuy,
		Signature: "synthetic-buy-" + token, Verified: true, At: time.Now().UTC(),
		AmountSOL: 0.1, AmountToken: 100, PriceSOL: 0.001}
}

func TestFlattenUnrecordedSellsTheFill(t *testing.T) {
	exec := &recordingExecutor{}
	notes := &recordingNotifier{}
	p := &Pipeline{
		cfg:           &config.Config{TelegramChatID: 7},
		executor:      exec,
		notifier:      notes,
		liveExecution: true, // This fixture intentionally returns a synthetic Verified receipt.
	}
	sig := &model.Signal{Chain: model.ChainSolana, Token: "mint-a"}
	fill := unpricedBuy(sig.Token)

	p.flattenUnrecorded(context.Background(), model.Settings{ChatID: 7, SlippagePct: 5, JitoTipSOL: 0.001}, sig, fill)

	if len(exec.sells) != 1 {
		t.Fatalf("sells = %d, want one flatten", len(exec.sells))
	}
	sell := exec.sells[0]
	if sell.Side != model.SideSell || sell.AmountToken != fill.AmountToken {
		t.Fatalf("sell = %+v, want the full bought quantity", sell)
	}
	if sell.Reason != "unrecorded position" {
		t.Fatalf("reason = %q, want unrecorded position", sell.Reason)
	}
	if len(notes.notes) != 1 || notes.notes[0].Kind != "trade" {
		t.Fatalf("notifications = %+v, want one trade", notes.notes)
	}
}

func TestFlattenCancellationKeepsUnrecordedHoldingBlocked(t *testing.T) {
	for _, phase := range []string{"before quote", "during quote"} {
		t.Run(phase, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			p, orders, notes := buyAccountingPipeline(false)
			sig := buyAccountingSignal("held")
			reads := 0
			p.sources.NativePrice = admissionNativePrice{read: func() (*model.NativePrice, error) {
				reads++
				if !p.hasUnresolved() || !p.exitMu.TryLock() {
					t.Fatal("quote must see the hold and leave other exits free")
				}
				p.exitMu.Unlock()
				cancel()
				return &model.NativePrice{USDPerSOL: 150, ObservedAt: time.Now().UTC()}, nil
			}}
			if phase == "before quote" {
				cancel()
			}
			p.flattenUnrecorded(ctx, model.DefaultSettings(7), sig, unpricedBuy(sig.Token))
			if (phase == "before quote" && reads != 0) || (phase == "during quote" && reads != 1) || len(orders.sells) != 0 || !p.hasUnresolved() || p.exitRevision.Load() != 0 {
				t.Fatalf("cancellation lost the hold or allowed work: quotes=%d sells=%d held=%v", reads, len(orders.sells), p.hasUnresolved())
			}
			if len(notes.notes) != 1 || !notes.notes[0].ReconciliationRequired {
				t.Fatal("canceled cleanup did not request reconciliation")
			}
		})
	}
}

func TestFlattenRefusesUnverifiedOrSimulatedPurchase(t *testing.T) {
	for _, phase := range []string{"missing", "mismatched", "unverified", "simulated", "malformed"} {
		t.Run(phase, func(t *testing.T) {
			p, orders, notes := buyAccountingPipeline(phase == "simulated")
			sig := buyAccountingSignal("held")
			fill := unpricedBuy(sig.Token)
			switch phase {
			case "missing":
				fill = nil
			case "mismatched":
				fill.Token = "other"
			case "unverified":
				fill.Verified = false
			case "simulated":
				fill.Verified, fill.Simulated = false, true
				fill.PriceUSD = 5 // A stray USD field cannot supply a market observation.
			case "malformed":
				fill.AmountToken = math.NaN()
			}
			p.sources.NativePrice = admissionNativePrice{read: func() (*model.NativePrice, error) {
				t.Fatal("refused cleanup fetched a quote")
				return nil, model.ErrUnavailable
			}}
			p.flattenUnrecorded(t.Context(), model.DefaultSettings(7), sig, fill)
			if len(orders.sells) != 0 || !p.hasUnresolved() || len(notes.notes) != 1 || !notes.notes[0].ReconciliationRequired {
				t.Fatal("unsafe purchase authorized cleanup or lost its hold")
			}
		})
	}
}

func TestUnrepresentableSellLossCannotBeRecordedOrRetried(t *testing.T) {
	for _, path := range []string{"monitored", "emergency"} {
		t.Run(path, func(t *testing.T) {
			p, _, notes := buyAccountingPipeline(false)
			ledger := &buyAccountingLedger{}
			sig := buyAccountingSignal("held")
			fill := unpricedBuy(sig.Token)
			fill.AmountToken, fill.AmountSOL, fill.PriceSOL = 1, math.MaxFloat64, math.MaxFloat64
			sale := &recordingExecutor{fill: &model.TradeResult{Token: fill.Token, Chain: fill.Chain, Side: model.SideSell,
				Signature: "synthetic-sale", Verified: true, At: fill.At, AmountToken: 1, AmountSOL: -math.MaxFloat64, PriceSOL: -math.MaxFloat64}}
			p.ledger, p.executor = ledger, sale
			ctx, settings := t.Context(), model.DefaultSettings(7)
			pos := model.Position{ChatID: 7, Chain: fill.Chain, Token: fill.Token, CostSOL: fill.AmountSOL, Quantity: 1, OpenedAt: fill.At}
			if path == "monitored" {
				if ok, err := p.positions.OpenPosition(ctx, pos); !ok || err != nil {
					t.Fatal("failed to open fixture")
				}
				rows, _ := p.positions.Positions(ctx, 7)
				pos = rows[0]
			}
			for range 2 {
				if path == "monitored" {
					p.exitPosition(ctx, settings, pos, fill.At, 0, "max hold time")
				} else {
					p.flattenUnrecorded(ctx, settings, sig, fill)
				}
			}
			rows, _ := p.positions.Positions(ctx, 7)
			if len(sale.sells) != 1 || len(ledger.receipts) != 0 || (path == "monitored" && len(rows) != 1) || !p.buyAccountingFailed.Load() || len(notes.notes) != 1 || !notes.notes[0].ReconciliationRequired {
				t.Fatal("out-of-range loss was repeated, recorded or failed to trigger reconciliation")
			}
		})
	}
}

type flattenProbe struct {
	*buyAccountingExecutor
	p                 *Pipeline
	settling, writing bool
	writeErr          error
}

func (f *flattenProbe) Sell(ctx context.Context, req model.TradeRequest) (*model.TradeResult, error) {
	f.settling = !f.p.exitMu.TryLock()
	if !f.settling {
		f.p.exitMu.Unlock()
	}
	return f.buyAccountingExecutor.Sell(ctx, req)
}

func (f *flattenProbe) SaveTrade(context.Context, int64, model.TradeRequest, model.TradeResult) error {
	if f.p.exitMu.TryLock() {
		f.p.exitMu.Unlock()
	} else {
		f.writing = f.p.hasUnresolved()
	}
	return f.writeErr
}

func TestFlattenSerializesThroughAccountingAndDeduplicatesByFill(t *testing.T) {
	for _, phase := range []string{"recorded", "write failed"} {
		t.Run(phase, func(t *testing.T) {
			p, orders, _ := buyAccountingPipeline(false)
			probe := &flattenProbe{buyAccountingExecutor: orders, p: p}
			if phase == "write failed" {
				probe.writeErr = errors.New("synthetic accounting failure")
			}
			p.executor, p.ledger = probe, probe
			var notes []model.Notification
			p.notifier = buyAccountingNotifierFunc(func(_ context.Context, n model.Notification) error {
				if !p.exitMu.TryLock() {
					t.Fatal("notification held the sell lock")
				}
				p.exitMu.Unlock()
				if p.exitRevision.Load() != uint64(len(orders.sells)) {
					t.Error("completed attempt was not published before notification")
				}
				notes = append(notes, n)
				return nil
			})
			sig := buyAccountingSignal("held")
			fill := unpricedBuy(sig.Token)
			cleanup := func() { p.flattenUnrecorded(t.Context(), model.DefaultSettings(7), sig, fill) }
			cleanup()
			cleanup()
			if !probe.settling || !probe.writing || len(orders.sells) != 1 || p.exitRevision.Load() != 1 {
				t.Fatalf("sell lock=%v accounting lock/hold=%v sells=%d revision=%d", probe.settling, probe.writing, len(orders.sells), p.exitRevision.Load())
			}
			if probe.writeErr != nil {
				if !p.buyAccountingFailed.Load() || !p.hasUnresolved() || len(notes) == 0 || !notes[0].ReconciliationRequired {
					t.Fatal("failed settlement lost its hold or alert")
				}
				return
			}
			if p.hasUnresolved() || len(notes) != 1 || notes[0].Kind != "trade" {
				t.Fatal("recorded cleanup left a hold or repeated its notification")
			}
			fill.Signature = "synthetic-later-buy"
			cleanup()
			if len(orders.sells) != 2 || p.exitRevision.Load() != 2 || p.hasUnresolved() {
				t.Fatal("a distinct purchase of the same token inherited another fill's settlement")
			}
		})
	}
}
