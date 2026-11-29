package model

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestNativePriceRejectsMissingMalformedAndStale(t *testing.T) {
	now := time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name string
		q    *NativePrice
	}{
		{"absent", nil},
		{"zero rate", &NativePrice{ObservedAt: now}},
		{"negative rate", &NativePrice{USDPerSOL: -150, ObservedAt: now}},
		{"NaN rate", &NativePrice{USDPerSOL: math.NaN(), ObservedAt: now}},
		{"infinite rate", &NativePrice{USDPerSOL: math.Inf(1), ObservedAt: now}},
		{"missing timestamp", &NativePrice{USDPerSOL: 150}},
		{"future", &NativePrice{USDPerSOL: 150, ObservedAt: now.Add(time.Nanosecond)}},
		{"stale", &NativePrice{USDPerSOL: 150, ObservedAt: now.Add(-30*time.Second - time.Nanosecond)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.q.Validate(now, 30*time.Second); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("validation = %v, want unavailable", err)
			}
		})
	}
	q := &NativePrice{USDPerSOL: 150, ObservedAt: now.Add(-30 * time.Second)}
	if err := q.Validate(now, 30*time.Second); err != nil {
		t.Fatalf("freshness boundary: %v", err)
	}
	if err := q.Validate(now, 0); err == nil {
		t.Fatal("invalid freshness policy passed")
	}
}

func TestFillUSDConversionPreservesUnitsAndObservation(t *testing.T) {
	at := time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)
	q := &NativePrice{USDPerSOL: 150, ObservedAt: at.Add(-time.Minute)}
	r := &TradeResult{Chain: ChainSolana, Side: SideBuy, AmountSOL: 0.1, AmountToken: 1500, PriceSOL: 0.1 / 1500, At: at}
	if err := r.ValueUSD(q); err != nil {
		t.Fatal(err)
	}
	if !sameValue(r.PriceUSD, 0.01) || !sameValue(r.AmountUSD, 15) || !r.USDValuationKnown() {
		t.Fatalf("wrong valuation: %+v", r)
	}
	if r.USDQuote == q || !r.USDQuote.ObservedAt.Equal(q.ObservedAt) {
		t.Fatal("conversion provenance was shared or restamped")
	}
	q.USDPerSOL = 1
	if r.USDQuote.USDPerSOL != 150 {
		t.Fatal("receipt conversion changed after the observation was mutated")
	}
	if err := r.ValueUSD(nil); !errors.Is(err, ErrUnavailable) || r.USDQuote != nil || r.PriceUSD != 0 || r.AmountUSD != 0 || r.USDValuationKnown() {
		t.Fatalf("missing conversion retained fabricated USD values: %+v err=%v", r, err)
	}
}

func TestNegativeAndZeroSellProceedsAreKnownLosses(t *testing.T) {
	at := time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)
	for _, amount := range []float64{-0.000005, 0} {
		r := &TradeResult{Chain: ChainSolana, Side: SideSell, AmountSOL: amount, AmountToken: 10, PriceSOL: amount / 10, At: at}
		if err := r.ValueUSD(&NativePrice{USDPerSOL: 150, ObservedAt: at}); err != nil || !r.USDValuationKnown() || r.AmountUSD != amount*150 {
			t.Fatalf("lost signed native proceeds: %+v err=%v", r, err)
		}
	}
}

func TestAccountingRejectsInconsistentOrUnrepresentableValues(t *testing.T) {
	at := time.Now().UTC()
	base := TradeResult{Chain: ChainSolana, Side: SideBuy, AmountSOL: 0.1, AmountToken: 1500, PriceSOL: 0.1 / 1500, At: at}
	q := &NativePrice{USDPerSOL: 150, ObservedAt: at}
	for _, change := range []func(*TradeResult){
		func(r *TradeResult) { r.PriceSOL = 0.01 }, // A USD price in the native field.
		func(r *TradeResult) { r.AmountToken = 0 },
		func(r *TradeResult) { r.AmountToken = math.NaN() },
		func(r *TradeResult) { r.AmountSOL = -0.1 },
		func(r *TradeResult) { r.AmountSOL = math.Inf(1) },
		func(r *TradeResult) { r.At = time.Time{} },
	} {
		r := base
		change(&r)
		if r.ValueUSD(q) == nil || r.USDValuationKnown() {
			t.Fatalf("malformed accounting accepted: %+v", r)
		}
	}
	r := TradeResult{Chain: ChainSolana, Side: SideBuy, AmountSOL: math.MaxFloat64, AmountToken: 1, PriceSOL: math.MaxFloat64, At: at}
	if err := r.ValueUSD(q); err == nil || r.USDQuote != nil {
		t.Fatal("overflowing conversion passed")
	}
}

func TestLegacyPriceBasisIsNotReinterpreted(t *testing.T) {
	at := time.Now().UTC()
	p := Position{EntryPriceUSD: 0.01, EntryPriceSOL: 0.1 / 1500, OpenedAt: at}
	if p.PriceBasisKnown() {
		t.Fatal("legacy numeric price treated as a known USD basis")
	}
	p.EntryUSDQuote = &NativePrice{USDPerSOL: 150, ObservedAt: at}
	if !p.PriceBasisKnown() {
		t.Fatal("consistent explicit units rejected")
	}
	p.EntryPriceUSD = p.EntryPriceSOL
	if p.PriceBasisKnown() {
		t.Fatal("SOL/token accepted as USD/token")
	}
}
