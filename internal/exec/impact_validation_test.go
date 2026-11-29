package exec

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestQuoteRejectsNonfiniteNegativeAndOverflowingImpact(t *testing.T) {
	for _, impact := range []string{"NaN", "-Inf", "+Inf", "-0.01", "1e308", ""} {
		t.Run(impact, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				json.NewEncoder(w).Encode(map[string]string{"priceImpactPct": impact, "otherAmountThreshold": "1"})
			}))
			defer srv.Close()
			wallet, key := newTestWallet(t)
			b := testBuilder(t, srv.URL, wallet, key, "http://unused")
			if _, _, err := b.quote(context.Background(), "in", "out", 1, 5); err == nil {
				t.Fatal("invalid impact bypassed configured cap")
			}
		})
	}
}
