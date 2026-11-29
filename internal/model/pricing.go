package model

import (
	"fmt"
	"math"
	"time"
)

// NativePrice is an observed USD-per-SOL conversion. ObservedAt records local
// acquisition time, not a guarantee about the provider's underlying update.
// Adapters truncate it to PostgreSQL's microsecond precision so JSONB quotes
// cannot appear newer than a fill timestamp after a database round trip.
type NativePrice struct {
	USDPerSOL  float64   `json:"usd_per_sol"`
	ObservedAt time.Time `json:"observed_at"`
}

func (q *NativePrice) Validate(now time.Time, maxAge time.Duration) error {
	if q == nil || !Finite(q.USDPerSOL) || q.USDPerSOL <= 0 || q.ObservedAt.IsZero() || q.ObservedAt.After(now) || maxAge <= 0 || now.Sub(q.ObservedAt) > maxAge {
		return fmt.Errorf("%w: SOL/USD quote missing, invalid or stale", ErrUnavailable)
	}
	return nil
}

// ValidateNative checks wallet-net accounting independently of USD availability.
// A sell may net zero or negative SOL after fees; that is a loss, not an
// unavailable receipt. Buy cost and token quantity must be strictly positive.
func (r *TradeResult) ValidateNative() error {
	if r == nil || r.Chain != ChainSolana || r.At.IsZero() || !Finite(r.AmountSOL) || !Finite(r.AmountToken) || r.AmountToken <= 0 || !Finite(r.PriceSOL) {
		return fmt.Errorf("%w: invalid native fill accounting", ErrUnavailable)
	}
	if (r.Side != SideBuy && r.Side != SideSell) || (r.Side == SideBuy && r.AmountSOL <= 0) || (r.AmountSOL != 0 && r.PriceSOL == 0) || !sameValue(r.PriceSOL, r.AmountSOL/r.AmountToken) {
		return fmt.Errorf("%w: inconsistent native fill accounting", ErrUnavailable)
	}
	return nil
}

// ValueUSD marks a verified native result using an explicit observed rate.
// It does not fabricate a conversion from the requested token market price.
// Freshness is enforced before the order; the observation timestamp travels
// with the receipt, including when confirmation took longer than that window.
func (r *TradeResult) ValueUSD(q *NativePrice) error {
	if r == nil {
		return fmt.Errorf("%w: fill unavailable", ErrUnavailable)
	}
	r.PriceUSD, r.AmountUSD, r.USDQuote = 0, 0, nil
	if err := r.ValidateNative(); err != nil {
		return err
	}
	if q == nil || !Finite(q.USDPerSOL) || q.USDPerSOL <= 0 || q.ObservedAt.IsZero() || q.ObservedAt.After(r.At) {
		return fmt.Errorf("%w: USD conversion unavailable", ErrUnavailable)
	}
	price, amount := r.PriceSOL*q.USDPerSOL, r.AmountSOL*q.USDPerSOL
	if !Finite(price) || !Finite(amount) || (r.AmountSOL != 0 && (price == 0 || amount == 0)) {
		return fmt.Errorf("%w: USD conversion out of range", ErrUnavailable)
	}
	quote := *q
	r.USDQuote, r.PriceUSD, r.AmountUSD = &quote, price, amount
	return nil
}

// USDValuationKnown rejects legacy or inconsistent marks, even if their USD
// fields happen to be nonzero. An old receipt retains its original quote age.
func (r *TradeResult) USDValuationKnown() bool {
	if r.ValidateNative() != nil || r.USDQuote == nil {
		return false
	}
	q := r.USDQuote
	if r.AmountSOL != 0 && (r.PriceUSD == 0 || r.AmountUSD == 0) {
		return false
	}
	return Finite(q.USDPerSOL) && q.USDPerSOL > 0 && !q.ObservedAt.IsZero() && !q.ObservedAt.After(r.At) &&
		sameValue(r.PriceUSD, r.PriceSOL*q.USDPerSOL) && sameValue(r.AmountUSD, r.AmountSOL*q.USDPerSOL)
}

// PriceBasisKnown requires explicit units and a conversion snapshot. A legacy
// field that happens to contain a positive number is insufficient evidence.
func (p Position) PriceBasisKnown() bool {
	q := p.EntryUSDQuote
	if q == nil || !Finite(q.USDPerSOL) || q.USDPerSOL <= 0 || q.ObservedAt.IsZero() || p.OpenedAt.IsZero() || q.ObservedAt.After(p.OpenedAt) || !Finite(p.EntryPriceSOL) || p.EntryPriceSOL <= 0 || !Finite(p.EntryPriceUSD) || p.EntryPriceUSD <= 0 {
		return false
	}
	return sameValue(p.EntryPriceUSD, p.EntryPriceSOL*q.USDPerSOL)
}

func sameValue(actual, expected float64) bool {
	return Finite(actual) && Finite(expected) && math.Abs(actual-expected) <= math.Abs(expected)*1e-9
}
