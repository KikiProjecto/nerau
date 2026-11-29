package model

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
)

func TestFalseAndZeroStayDistinctFromUnknown(t *testing.T) {
	var missing SecurityReport
	if err := json.Unmarshal([]byte(`{}`), &missing); err != nil {
		t.Fatal(err)
	}
	if missing.Honeypot != nil || missing.BuyTaxPct != nil || !errors.Is(missing.Validate(), ErrUnavailable) {
		t.Fatal("absent fields became clean values")
	}
	var explicit SecurityReport
	if err := json.Unmarshal([]byte(`{"honeypot":false,"buy_tax_pct":0}`), &explicit); err != nil {
		t.Fatal(err)
	}
	if explicit.Honeypot == nil || *explicit.Honeypot || explicit.BuyTaxPct == nil || *explicit.BuyTaxPct != 0 {
		t.Fatal("explicit false/zero lost")
	}
}

func TestPercentRejectsUnknownOutOfRangeAndNonfinite(t *testing.T) {
	for _, value := range []*float64{nil, Ptr(-1.0), Ptr(100.1), Ptr(math.NaN()), Ptr(math.Inf(1)), Ptr(math.Inf(-1))} {
		if !errors.Is(Percent("test", value), ErrUnavailable) {
			t.Fatalf("invalid percentage accepted: %v", value)
		}
	}
	for _, value := range []float64{0, 1, 100} {
		if err := Percent("test", Ptr(value)); err != nil {
			t.Fatal(err)
		}
	}
}
