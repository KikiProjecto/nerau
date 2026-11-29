package source

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"nerau/internal/config"
	"nerau/internal/model"
)

func TestMarketContextKeepsIdentityUnitsAndCachedTimestamp(t *testing.T) {
	now := time.Now().UTC()
	pair := marketPair(now)
	pair["baseToken"] = map[string]any{"address": testMint, "name": "Token\nname", "symbol": "T\u202eKN"}
	pair["marketCap"], pair["fdv"] = 1200000, 9000000
	pair["txns"] = map[string]any{"m5": map[string]int{"buys": 20, "sells": 8}}
	pair["priceChange"] = map[string]float64{"m5": -12.5}
	older := marketPair(now)
	older["pairAddress"], older["pairCreatedAt"] = "older-pool", now.Add(-72*time.Hour).UnixMilli()
	older["liquidity"] = map[string]any{"usd": 1}
	wrong := marketPair(now)
	wrong["baseToken"] = map[string]any{"address": "wrong-mint", "symbol": "FAKE"}
	wrong["liquidity"] = map[string]any{"usd": 999999999}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { json.NewEncoder(w).Encode([]any{wrong, older, pair}) }))
	defer srv.Close()
	m := &HTTPMarket{api: NewAPIClient(time.Second), cfg: &config.Config{APIs: config.APIs{DexScreener: srv.URL}}, now: func() time.Time { return now }}
	first, err := m.Metrics(context.Background(), testMint, model.ChainSolana)
	if err != nil {
		t.Fatal(err)
	}
	if first.Name != "Tokenname" || first.Symbol != "TKN" || len(first.MetadataWarnings) != 1 || first.PairAddress != "pool-1" || first.Source != "dexscreener" || first.LiquidityScope != "selected_pool" {
		t.Fatalf("identity/provenance lost: %+v", first)
	}
	if first.MarketCapUSD == nil || *first.MarketCapUSD != 1200000 || first.FDVUSD == nil || *first.FDVUSD != 9000000 || first.Buys5m == nil || *first.Buys5m != 20 || first.Sells5m == nil || *first.Sells5m != 8 || first.PriceChange5mPct == nil || *first.PriceChange5mPct != -12.5 {
		t.Fatalf("units or optional values changed: %+v", first)
	}
	if !first.CreatedAt.Equal(now.Add(-72*time.Hour).Truncate(time.Millisecond)) || !first.PairCreatedAt.Equal(now.Add(-time.Hour).Truncate(time.Millisecond)) {
		t.Fatal("new selected pool hid an older observed pool")
	}
	observed := first.ObservedAt
	*first.MarketCapUSD, *first.FDVUSD, *first.Buys5m = 1, 2, 3
	first.MetadataWarnings[0] = "mutated"
	now = now.Add(time.Second)
	second, err := m.Metrics(context.Background(), testMint, model.ChainSolana)
	if err != nil || *second.MarketCapUSD != 1200000 || *second.FDVUSD != 9000000 || *second.Buys5m != 20 || !second.ObservedAt.Equal(observed) || second.MetadataWarnings[0] == "mutated" {
		t.Fatalf("cache mutated or observation restamped: %+v %v", second, err)
	}
}

func TestAbsentAndInvalidOptionalMarketValuesStayUnknown(t *testing.T) {
	for _, caps := range []map[string]any{{}, {"marketCap": nil, "fdv": 4000000}, {"marketCap": 0, "fdv": -1}} {
		pair := marketPair(time.Now().UTC())
		for k, v := range caps {
			pair[k] = v
		}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { json.NewEncoder(w).Encode([]any{pair}) }))
		m := &HTTPMarket{api: NewAPIClient(time.Second), cfg: &config.Config{APIs: config.APIs{DexScreener: srv.URL}}}
		got, err := m.Metrics(context.Background(), testMint, model.ChainSolana)
		srv.Close()
		if err != nil {
			t.Fatal(err)
		}
		if got.MarketCapUSD != nil || got.Buys5m != nil || got.Sells5m != nil || got.PriceChange5mPct != nil {
			t.Fatalf("missing field fabricated: %+v", got)
		}
		if v, ok := caps["fdv"].(int); ok && v > 0 && (got.FDVUSD == nil || *got.FDVUSD != float64(v)) {
			t.Fatal("known FDV lost")
		}
	}
}
