package source

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"

	"nerau/internal/config"
	"nerau/internal/model"
)

func marketPair(now time.Time) map[string]any {
	return map[string]any{"chainId": "solana", "pairAddress": "pool-1", "baseToken": map[string]any{"address": testMint}, "pairCreatedAt": now.Add(-time.Hour).UnixMilli(), "priceUsd": "0.01", "liquidity": map[string]any{"usd": 100000}, "volume": map[string]any{"m5": 100000, "h1": 1}, "boosts": map[string]any{"active": 1}}
}

func TestSOLUSDUsesExactWrappedSOLAndPreservesCachedObservationTime(t *testing.T) {
	now := time.Date(2026, 11, 21, 12, 0, 0, 123456789, time.UTC)
	observed := now.Truncate(time.Microsecond)
	pair := marketPair(now)
	pair["baseToken"] = map[string]any{"address": solana.SolMint.String()}
	pair["priceUsd"] = "150"
	wrong := marketPair(now)
	wrong["baseToken"] = map[string]any{"address": "other-mint"}
	wrong["quoteToken"] = map[string]any{"address": solana.SolMint.String()}
	wrong["liquidity"] = map[string]any{"usd": 1000000000}
	var calls atomic.Int32
	var failed atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/tokens/v1/solana/"+solana.SolMint.String() || r.Header.Get("Authorization") != "" {
			t.Error("incorrect or credentialed SOL/USD request")
		}
		if failed.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		json.NewEncoder(w).Encode([]any{wrong, pair})
	}))
	defer srv.Close()
	m := &HTTPMarket{api: NewAPIClient(time.Second), cfg: &config.Config{APIs: config.APIs{DexScreener: srv.URL}}, now: func() time.Time { return now }}
	quote, err := m.SOLUSD(context.Background())
	if err != nil || quote.USDPerSOL != 150 || !quote.ObservedAt.Equal(observed) {
		t.Fatalf("quote=%+v err=%v", quote, err)
	}
	now = now.Add(4 * time.Second)
	cached, err := m.SOLUSD(context.Background())
	if err != nil || calls.Load() != 1 || !cached.ObservedAt.Equal(observed) {
		t.Fatalf("cache restamped an old observation: %+v calls=%d err=%v", cached, calls.Load(), err)
	}
	// Returning a quote must not let its caller mutate the shared cache.
	cached.USDPerSOL = 1
	again, err := m.SOLUSD(context.Background())
	if err != nil || again.USDPerSOL != 150 {
		t.Fatal("consumer changed the cached rate")
	}
	failed.Store(true)
	now = now.Add(time.Minute)
	if quote, err := m.SOLUSD(context.Background()); err == nil || quote != nil {
		t.Fatalf("failed refresh reused a stale rate: %+v err=%v", quote, err)
	}
}

func TestSOLUSDRejectsWrongIdentityAndMalformedPrice(t *testing.T) {
	now := time.Now().UTC()
	for _, change := range []func(map[string]any){
		func(p map[string]any) { p["chainId"] = "ethereum" },
		func(p map[string]any) { p["baseToken"] = map[string]any{"address": "other-mint"} },
		func(p map[string]any) { delete(p, "priceUsd") },
		func(p map[string]any) { p["priceUsd"] = "NaN" },
		func(p map[string]any) { p["priceUsd"] = "0" },
		func(p map[string]any) { p["priceUsd"] = "-150" },
	} {
		pair := marketPair(now)
		pair["baseToken"] = map[string]any{"address": solana.SolMint.String()}
		pair["priceUsd"] = "150"
		change(pair)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { json.NewEncoder(w).Encode([]any{pair}) }))
		m := &HTTPMarket{api: NewAPIClient(time.Second), cfg: &config.Config{APIs: config.APIs{DexScreener: srv.URL}}}
		quote, err := m.SOLUSD(context.Background())
		srv.Close()
		if err == nil || quote != nil {
			t.Fatalf("unusable native quote accepted: %+v err=%v", quote, err)
		}
	}
}

func TestMarketUsesOwnBaselineAndSharesCachedRequest(t *testing.T) {
	now := time.Date(2026, 11, 21, 0, 0, 0, 0, time.UTC)
	var calls atomic.Int32
	pair := marketPair(now)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/tokens/v1/solana/"+testMint || r.Header.Get("Authorization") != "" {
			t.Error("wrong keyless market endpoint")
		}
		json.NewEncoder(w).Encode([]any{pair})
	}))
	defer srv.Close()
	m := &HTTPMarket{api: NewAPIClient(time.Second), cfg: &config.Config{APIs: config.APIs{DexScreener: srv.URL}}, now: func() time.Time { return now }}
	first, err := m.Metrics(context.Background(), testMint, model.ChainSolana)
	if err != nil {
		t.Fatal(err)
	}
	if first.PrevVolumeUSD != nil {
		t.Fatal("hourly volume fabricated a previous-window baseline")
	}
	v, err := (&FreeVirality{Market: m}).Signal(context.Background(), testMint, model.ChainSolana)
	if err != nil || v.Mentions15m != nil || v.DexPaid == nil || !*v.DexPaid || calls.Load() != 1 {
		t.Fatalf("virality=%+v calls=%d error=%v", v, calls.Load(), err)
	}
	now = now.Add(5 * time.Minute)
	pair["volume"].(map[string]any)["m5"] = 300000
	next, err := m.Metrics(context.Background(), testMint, model.ChainSolana)
	if err != nil {
		t.Fatal(err)
	}
	if next.PrevVolumeUSD == nil || *next.PrevVolumeUSD != 100000 || next.VolumeSurgePct() != 200 {
		t.Fatalf("wrong observed baseline: %+v", next)
	}
	now = now.Add(10 * time.Minute)
	late, err := m.Metrics(context.Background(), testMint, model.ChainSolana)
	if err != nil {
		t.Fatal(err)
	}
	if late.PrevVolumeUSD != nil {
		t.Fatal("stale baseline reused")
	}
}

func TestMarketRejectsIncompleteWrongIdentityAndNonfinitePairs(t *testing.T) {
	now := time.Now().UTC()
	cases := []struct {
		name   string
		change func(map[string]any)
	}{
		{"other chain", func(p map[string]any) { p["chainId"] = "ethereum" }},
		{"wrong mint", func(p map[string]any) {
			p["baseToken"] = map[string]any{"address": "other"}
			p["quoteToken"] = map[string]any{"address": testMint}
		}},
		{"missing price", func(p map[string]any) { delete(p, "priceUsd") }},
		{"NaN price", func(p map[string]any) { p["priceUsd"] = "NaN" }},
		{"infinite price", func(p map[string]any) { p["priceUsd"] = "+Inf" }},
		{"null volume", func(p map[string]any) { p["volume"] = nil }},
		{"missing timestamp", func(p map[string]any) { delete(p, "pairCreatedAt") }},
		{"future timestamp", func(p map[string]any) { p["pairCreatedAt"] = now.Add(time.Hour).UnixMilli() }},
		{"negative liquidity", func(p map[string]any) { p["liquidity"] = map[string]any{"usd": -1} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := marketPair(now)
			tc.change(p)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode([]any{p}) }))
			defer srv.Close()
			m := &HTTPMarket{api: NewAPIClient(time.Second), cfg: &config.Config{APIs: config.APIs{DexScreener: srv.URL}}}
			if _, err := m.Metrics(context.Background(), testMint, model.ChainSolana); err == nil {
				t.Fatal("unsafe pair accepted")
			}
		})
	}
}
