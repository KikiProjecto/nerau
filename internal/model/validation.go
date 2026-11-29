package model

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// ErrUnavailable covers absent and malformed observations. Callers must never
// convert it to a clean zero or an affirmative safety verdict.
var ErrUnavailable = errors.New("required data unavailable")

func Ptr[T any](value T) *T { return &value }

func Finite(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }

// Percent validates units; it does not infer fractions or repair bad values.
func Percent(name string, value *float64) error {
	if value == nil {
		return fmt.Errorf("%w: %s missing", ErrUnavailable, name)
	}
	if !Finite(*value) || *value < 0 || *value > 100 {
		return fmt.Errorf("%w: %s out of range: %v", ErrUnavailable, name, *value)
	}
	return nil
}

func (m *MarketMetrics) Validate(now time.Time) error {
	if m == nil {
		return fmt.Errorf("%w: market report missing", ErrUnavailable)
	}
	if m.CreatedAt.IsZero() || m.CreatedAt.After(now) {
		return fmt.Errorf("%w: market creation timestamp invalid", ErrUnavailable)
	}
	if !Finite(m.PriceUSD) || m.PriceUSD <= 0 || !Finite(m.LiquidityUSD) || m.LiquidityUSD < 0 || !Finite(m.Volume5mUSD) || m.Volume5mUSD < 0 {
		return fmt.Errorf("%w: market price, liquidity or volume invalid", ErrUnavailable)
	}
	return nil
}

func (s *SecurityReport) Validate() error {
	if s == nil {
		return fmt.Errorf("%w: security report missing", ErrUnavailable)
	}
	if s.MintRevoked == nil || s.FreezeRevoked == nil || s.Honeypot == nil {
		return fmt.Errorf("%w: mint, freeze or honeypot status missing", ErrUnavailable)
	}
	for _, field := range []struct {
		name  string
		value *float64
	}{{"buy tax", s.BuyTaxPct}, {"sell tax", s.SellTaxPct}, {"LP locked", s.LPLockedPct}, {"dev holding", s.DevHoldPct}} {
		if err := Percent(field.name, field.value); err != nil {
			return err
		}
	}
	return nil
}

func (b *BubbleReport) Validate() error {
	if b == nil {
		return fmt.Errorf("%w: holder report missing", ErrUnavailable)
	}
	for _, field := range []struct {
		name  string
		value *float64
	}{{"top10", b.Top10Pct}, {"insiders", b.InsiderPct}, {"largest cluster", b.MaxClusterPct}} {
		if err := Percent(field.name, field.value); err != nil {
			return err
		}
	}
	if *b.Top10Pct == 0 || b.HolderCount == nil || *b.HolderCount < 1 || b.ClusterCount < 0 {
		return fmt.Errorf("%w: holder population invalid", ErrUnavailable)
	}
	return nil
}

func (v *ViralityReport) Validate() error {
	if v == nil || v.Mentions15m == nil || *v.Mentions15m < 0 {
		return fmt.Errorf("%w: recent mention count missing or invalid", ErrUnavailable)
	}
	return nil
}
