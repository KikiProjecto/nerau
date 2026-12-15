package pipeline

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"nerau/internal/config"
	"nerau/internal/exec"
	"nerau/internal/model"
	"nerau/internal/source"
)

type staticNativePrice struct {
	quote *model.NativePrice
	err   error
}

func (s staticNativePrice) SOLUSD(context.Context) (*model.NativePrice, error) {
	return s.quote, s.err
}

func TestNativeQuoteRequiresFreshCompleteEvidence(t *testing.T) {
	now := time.Now().UTC()
	for _, tc := range []struct {
		name string
		src  source.NativePriceSource
	}{
		{"no source", nil},
		{"no observation", staticNativePrice{}},
		{"provider error with partial value", staticNativePrice{&model.NativePrice{USDPerSOL: 150, ObservedAt: now}, errors.New("unavailable")}},
		{"stale", staticNativePrice{quote: &model.NativePrice{USDPerSOL: 150, ObservedAt: now.Add(-time.Minute)}}},
		{"future", staticNativePrice{quote: &model.NativePrice{USDPerSOL: 150, ObservedAt: now.Add(time.Hour)}}},
		{"non-finite", staticNativePrice{quote: &model.NativePrice{USDPerSOL: math.NaN(), ObservedAt: now}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := &Pipeline{sources: source.Set{NativePrice: tc.src}}
			if quote, err := p.nativeQuote(context.Background()); err == nil || quote != nil {
				t.Fatalf("unusable conversion accepted: %+v err=%v", quote, err)
			}
		})
	}
}

func TestBuyReceiptBecomesPositionWithExplicitUnits(t *testing.T) {
	now := time.Now().UTC()
	req := model.TradeRequest{Chain: model.ChainSolana, Token: "mint-a", Side: model.SideBuy,
		AmountSOL: 0.1, PriceUSD: 0.01, USDQuote: &model.NativePrice{USDPerSOL: 150, ObservedAt: now}}
	res, err := (exec.MockExecutor{}).Buy(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	pos, err := positionFromBuy(7, req, res)
	if err != nil || !pos.PriceBasisKnown() || pos.Quantity != 1500 || pos.CostSOL != 0.1 || math.Abs(pos.EntryPriceUSD-0.01) > 1e-12 {
		t.Fatalf("position=%+v err=%v", pos, err)
	}
	if pos.EntryUSDQuote == res.USDQuote || !pos.EntryUSDQuote.ObservedAt.Equal(now) || pos.EntryPriceSOL != 0.1/1500 {
		t.Fatal("position lost explicit units or copied quote ownership")
	}
	for _, tc := range []struct {
		name   string
		change func(*model.TradeResult)
	}{
		{"missing quantity", func(r *model.TradeResult) { r.AmountToken = 0 }},
		{"missing conversion", func(r *model.TradeResult) { r.USDQuote = nil }},
		{"requested USD fallback", func(r *model.TradeResult) { r.PriceUSD = r.PriceSOL }},
		{"unverified real result", func(r *model.TradeResult) { r.Simulated = false }},
		{"wrong token", func(r *model.TradeResult) { r.Token = "other-mint" }},
		{"wrong side", func(r *model.TradeResult) { r.Side = model.SideSell }},
		{"no signature", func(r *model.TradeResult) { r.Signature = "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := *res
			tc.change(&bad)
			if _, err := positionFromBuy(7, req, &bad); err == nil {
				t.Fatal("invalid fill became an automatic price basis")
			}
		})
	}
	if _, err := positionFromBuy(7, req, nil); err == nil {
		t.Fatal("absent receipt became a position")
	}
}

func TestSellReceiptMustMatchExactExecutionModeAndQuantity(t *testing.T) {
	now := time.Now().UTC()
	req := model.TradeRequest{Chain: model.ChainSolana, Token: "mint-sell", Side: model.SideSell,
		AmountToken: 100, PriceUSD: 1, USDQuote: &model.NativePrice{USDPerSOL: 150, ObservedAt: now}}
	receipt, err := (exec.MockExecutor{}).Sell(context.Background(), req)
	if err != nil || receiptMatches(req, receipt) != nil {
		t.Fatalf("valid simulated sell receipt rejected: receipt=%+v err=%v", receipt, err)
	}
	for _, tc := range []struct {
		name   string
		change func(*model.TradeResult)
	}{
		{"verified and simulated", func(r *model.TradeResult) { r.Verified = true }},
		{"partial quantity", func(r *model.TradeResult) {
			r.AmountToken = 99.999
			r.AmountSOL = r.AmountToken * r.PriceSOL
			r.AmountUSD = r.AmountToken * r.PriceUSD
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := *receipt
			tc.change(&bad)
			if err := bad.ValidateNative(); err != nil || !bad.USDValuationKnown() {
				t.Fatalf("fixture must have internally consistent amounts and prices: %v", err)
			}
			if err := receiptMatches(req, &bad); err == nil {
				t.Fatal("contradictory or mismatched sell receipt accepted")
			}
		})
	}
}

func TestExitValuesSOLUsingCurrentConversion(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	store := newMemPositions()
	pos := model.Position{ChatID: 7, Chain: model.ChainSolana, Token: "mint-a", Quantity: 1500, CostSOL: 0.1,
		EntryPriceUSD: 0.01, EntryPriceSOL: 0.1 / 1500,
		EntryUSDQuote: &model.NativePrice{USDPerSOL: 150, ObservedAt: now}, OpenedAt: now, PeakPriceUSD: 0.01}
	store.OpenPosition(ctx, pos)
	positions, _ := store.Positions(ctx, 7)
	ex := &recordingExecutor{}
	notes := &recordingNotifier{}
	p := &Pipeline{positions: store, executor: ex, notifier: notes,
		sources: source.Set{NativePrice: staticNativePrice{quote: &model.NativePrice{USDPerSOL: 100, ObservedAt: now}}}}
	p.exitPosition(ctx, model.Settings{ChatID: 7}, positions[0], now, 0.01, "test exit")
	if len(ex.sells) != 1 || len(notes.notes) != 1 {
		t.Fatalf("sells=%+v notes=%+v", ex.sells, notes.notes)
	}
	receipt := notes.notes[0].Trade
	if receipt.AmountSOL != 0.15 || math.Abs(receipt.PnLSOL-0.05) > 1e-12 || !receipt.USDValuationKnown() || receipt.USDQuote.USDPerSOL != 100 {
		t.Fatalf("exit reused an entry USD/SOL ratio: %+v", receipt)
	}
	if ex.sells[0].AmountSOL != 0 {
		t.Fatal("sell intent invented proceeds from the entry price")
	}
}

func TestPausedMaxHoldExitWorksWithoutPricesOrKnownLegacyUnits(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	store := newMemPositions()
	store.OpenPosition(ctx, model.Position{ChatID: 7, Chain: model.ChainSolana, Token: "mint-a", Quantity: 1500, CostSOL: 0.1,
		EntryPriceUSD: 0.00001, OpenedAt: now.Add(-time.Hour)})
	positions, _ := store.Positions(ctx, 7)
	notes, ex := &recordingNotifier{}, &recordingExecutor{}
	p := &Pipeline{cfg: &config.Config{Risk: testRisk()}, positions: store, executor: ex, notifier: notes,
		sources: source.Set{Market: failingMarket{err: errors.New("price down")}, NativePrice: staticNativePrice{err: errors.New("conversion down")}}, liveExecution: true}
	p.managePosition(ctx, model.Settings{ChatID: 7, EngineRunning: false}, positions[0], now, &positionWatch{})
	if len(ex.sells) != 1 || ex.sells[0].Reason != "max hold time" {
		t.Fatalf("time exit stopped with buying paused or prices down: %+v", ex.sells)
	}
	remaining, _ := store.Positions(ctx, 7)
	if len(remaining) != 0 {
		t.Fatal("verified emergency sell did not close the ledger")
	}
	last := notes.notes[len(notes.notes)-1]
	if last.Kind != "exit" || last.Trade.PriceUSD != 0 || last.Trade.USDQuote != nil || math.Abs(last.Trade.PnLSOL-(-0.100005)) > 1e-12 {
		t.Fatalf("unknown exit USD fabricated or fee loss hidden: %+v", last)
	}
}

func TestUnknownLegacyBasisAlertsOnceAndKeepsSecurityMonitor(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	store := newMemPositions()
	store.OpenPosition(ctx, model.Position{ChatID: 7, Chain: model.ChainSolana, Token: "mint-a", Quantity: 100, CostSOL: 0.1, OpenedAt: now})
	positions, _ := store.Positions(ctx, 7)
	notes := &recordingNotifier{}
	p := &Pipeline{cfg: &config.Config{Risk: testRisk()}, positions: store, executor: &recordingExecutor{}, notifier: notes,
		sources: source.Set{Market: failingMarket{err: errors.New("down")}}, liveExecution: true}
	watch := &positionWatch{}
	for range 2 {
		p.managePosition(ctx, model.Settings{ChatID: 7}, positions[0], now, watch)
	}
	if len(notes.notes) != 1 {
		t.Fatalf("legacy basis alert count=%d, want one", len(notes.notes))
	}
	pos := positions[0]
	pos.EntrySecurityKnown, pos.EntryMintRevoked = true, true
	p.sources.Security = staticSecurity{report: &model.SecurityReport{Honeypot: model.Ptr(true)}}
	p.sources.Bubble = staticBubble{report: &model.BubbleReport{}}
	p.managePosition(ctx, model.Settings{ChatID: 7}, pos, now, watch)
	remaining, _ := store.Positions(ctx, 7)
	if len(remaining) != 0 {
		t.Fatal("legacy basis prevented a security escape")
	}
}

type uncertainSellExecutor struct{ calls int }

func (*uncertainSellExecutor) Buy(context.Context, model.TradeRequest) (*model.TradeResult, error) {
	return nil, errors.New("unexpected buy")
}

func (e *uncertainSellExecutor) Sell(context.Context, model.TradeRequest) (*model.TradeResult, error) {
	e.calls++
	return nil, &exec.UncertainOutcome{Signature: "local-unverified-signature", Cause: errors.New("fill lookup unavailable")}
}

func TestUnknownSellOutcomeStopsRetriesAndNewBuysButKeepsOtherExits(t *testing.T) {
	ctx := context.Background()
	store := newMemPositions()
	for _, mint := range []string{"mint-a", "mint-b"} {
		store.OpenPosition(ctx, model.Position{ChatID: 7, Chain: model.ChainSolana, Token: mint, Quantity: 100, CostSOL: 0.1})
	}
	positions, _ := store.Positions(ctx, 7)
	unknown := &uncertainSellExecutor{}
	p := &Pipeline{positions: store, executor: unknown, notifier: &recordingNotifier{}, liveExecution: true}
	for range 2 {
		p.exitPosition(ctx, model.Settings{ChatID: 7}, positions[0], time.Now(), 0, "security escape")
	}
	if unknown.calls != 1 || !p.hasUnresolved() {
		t.Fatalf("uncertain sell retried or did not block new buys: calls=%d unresolved=%v", unknown.calls, p.hasUnresolved())
	}
	other := &recordingExecutor{}
	p.executor = other
	p.exitPosition(ctx, model.Settings{ChatID: 7}, positions[1], time.Now(), 0, "max hold time")
	remaining, _ := store.Positions(ctx, 7)
	if len(other.sells) != 1 || len(remaining) != 1 || remaining[0].Token != "mint-a" {
		t.Fatal("uncertain outcome stopped another position's risk exit")
	}
	clean := &Pipeline{}
	clean.noteUncertain(model.TradeRequest{Chain: model.ChainSolana, Token: "mint-c"}, errors.New("preflight rejected before submission"))
	if clean.hasUnresolved() {
		t.Fatal("ordinary pre-submission refusal treated as a landed trade")
	}
}

func TestInvalidSellReceiptCannotBeRepeatedOrCloseLedger(t *testing.T) {
	ctx := context.Background()
	store := newMemPositions()
	store.OpenPosition(ctx, model.Position{ChatID: 7, Chain: model.ChainSolana, Token: "mint-a", Quantity: 100, CostSOL: 0.1})
	positions, _ := store.Positions(ctx, 7)
	ex := &recordingExecutor{fill: &model.TradeResult{Token: "mint-a"}}
	p := &Pipeline{positions: store, executor: ex, notifier: &recordingNotifier{}, liveExecution: true}
	for range 2 {
		p.exitPosition(ctx, model.Settings{ChatID: 7}, positions[0], time.Now(), 0, "security escape")
	}
	remaining, _ := store.Positions(ctx, 7)
	if len(ex.sells) != 1 || len(remaining) != 1 || !p.hasUnresolved() {
		t.Fatal("invalid receipt reported a close or allowed a repeat sell")
	}
}
