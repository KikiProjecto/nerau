package source

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"nerau/internal/apicatalog"
	"nerau/internal/config"
	"nerau/internal/model"
)

// Catalog checks are saved-response shape/identity checks, not production
// admission. These paired fixtures make the intentional differences explicit.
func TestCatalogRuntimeRugCheckMintParity(t *testing.T) {
	const otherMint = "11111111111111111111111111111112"
	for _, tc := range []struct {
		name, body string
		accepted   bool
		identity   string
		runtimeOK  bool
	}{
		{"matching mint is still shape only", `{"mint":"` + testMint + `","token":{"mintAuthority":null,"freezeAuthority":null,"supply":100},"creator":"dev","creatorBalance":5,"risks":[],"markets":[{"lp":{"lpLockedPct":80}}]}`, true, "not_proven", true},
		{"absent mint is still shape only", `{"token":{"mintAuthority":null,"freezeAuthority":null,"supply":100},"creator":"dev","creatorBalance":5,"risks":[],"markets":[{"lp":{"lpLockedPct":80}}]}`, true, "not_proven", true},
		{"conflicting mint", `{"mint":"` + otherMint + `","token":{"mintAuthority":null,"freezeAuthority":null,"supply":100},"creator":"dev","creatorBalance":5,"risks":[{"name":"honeypot"}],"markets":[{"lp":{"lpLockedPct":80}}]}`, false, "mismatch", false},
		{"null mint", `{"mint":null,"token":{"supply":100}}`, false, "not_proven", false},
		{"empty mint", `{"mint":"","token":{"supply":100}}`, false, "not_proven", false},
		{"non-string mint", `{"mint":12,"token":{"supply":100}}`, false, "not_proven", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check, err := apicatalog.CheckResponse("rugcheck", testMint, "", "", []byte(tc.body))
			if err != nil || check.Accepted != tc.accepted || check.Identity != tc.identity || check.NetworkUsed {
				t.Fatalf("catalog check=%+v err=%v", check, err)
			}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/tokens/"+testMint+"/report" || r.URL.RawQuery != "" {
					t.Error("unexpected RugCheck request")
				}
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			s := &HTTPSecurity{api: NewAPIClient(time.Second), cfg: &config.Config{APIs: config.APIs{RugCheck: srv.URL}}}
			report, err := s.Check(context.Background(), testMint, model.ChainSolana)
			if tc.runtimeOK {
				if err != nil || report == nil || report.MintRevoked == nil || !*report.MintRevoked || report.FreezeRevoked == nil || !*report.FreezeRevoked || report.DevHoldPct == nil || *report.DevHoldPct != 5 || report.LPLockedPct == nil || *report.LPLockedPct != 80 || report.Honeypot != nil || report.BuyTaxPct != nil || report.SellTaxPct != nil {
					t.Fatalf("runtime report=%+v err=%v", report, err)
				}
			} else if report != nil || !errors.Is(err, model.ErrUnavailable) {
				t.Fatalf("rejected identity projected observations: report=%+v err=%v", report, err)
			}
		})
	}
}

func TestCatalogRuntimeDexScreenerBoundaries(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	const canonicalPair = "11111111111111111111111111111112"
	complete := func(address string, created int64, liquidity float64) map[string]any {
		return map[string]any{"chainId": "solana", "pairAddress": address, "baseToken": map[string]any{"address": testMint}, "priceUsd": "1.25", "pairCreatedAt": created, "liquidity": map[string]any{"usd": liquidity}, "volume": map[string]any{"m5": 0}}
	}
	created := now.Add(-time.Hour).UnixMilli()
	wrong := complete(canonicalPair, created, 200)
	wrong["baseToken"] = map[string]any{"address": canonicalPair}
	wrong["quoteToken"] = map[string]any{"address": testMint}
	for _, tc := range []struct {
		name     string
		pairs    []map[string]any
		accepted bool
		identity string
		selected string
	}{
		{"matching canonical pair", []map[string]any{complete(canonicalPair, created, 25)}, true, "verified", canonicalPair},
		{"quote-only does not match", []map[string]any{wrong}, false, "mismatch", ""},
		{"catalog requires canonical pair while runtime accepts nonempty pair", []map[string]any{complete("pool-1", created, 25)}, false, "not_proven", "pool-1"},
		{"runtime rejects future pair", []map[string]any{complete(canonicalPair, now.Add(time.Hour).UnixMilli(), 25)}, true, "verified", ""},
		{"runtime selects deepest eligible pool", []map[string]any{wrong, complete(canonicalPair, created, 25), complete(splTokenProgramID, created, 100)}, true, "verified", splTokenProgramID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(tc.pairs)
			if err != nil {
				t.Fatal(err)
			}
			check, err := apicatalog.CheckResponse("dexscreener", testMint, "", "", body)
			if err != nil || check.Accepted != tc.accepted || check.Identity != tc.identity || check.NetworkUsed {
				t.Fatalf("catalog check=%+v err=%v", check, err)
			}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/tokens/v1/solana/"+testMint || r.URL.RawQuery != "" {
					t.Error("unexpected DexScreener request")
				}
				_, _ = w.Write(body)
			}))
			defer srv.Close()
			m := &HTTPMarket{api: NewAPIClient(time.Second), cfg: &config.Config{APIs: config.APIs{DexScreener: srv.URL}}, now: func() time.Time { return now }}
			metrics, err := m.Metrics(context.Background(), testMint, model.ChainSolana)
			if tc.selected == "" {
				if metrics != nil || !errors.Is(err, model.ErrUnavailable) {
					t.Fatalf("runtime metrics=%+v err=%v", metrics, err)
				}
			} else if err != nil || metrics == nil || metrics.Token != testMint || metrics.PairAddress != tc.selected {
				t.Fatalf("runtime metrics=%+v err=%v", metrics, err)
			}
		})
	}
}

func TestCatalogRuntimeRPCAccountShapeAndMintOwner(t *testing.T) {
	parsed := func(owner, accountType string, initialized bool) map[string]any {
		return map[string]any{"owner": owner, "lamports": 0, "executable": false, "rentEpoch": 0, "space": 82,
			"data": map[string]any{"program": "spl-token", "space": 82, "parsed": map[string]any{"type": accountType, "info": map[string]any{"isInitialized": initialized, "mintAuthority": nil, "freezeAuthority": nil, "supply": "1200", "decimals": 6}}}}
	}
	for _, tc := range []struct {
		name      string
		account   map[string]any
		catalogOK bool
		runtimeOK bool
	}{
		{"SPL mint", parsed(splTokenProgramID, "mint", true), true, true},
		{"Token-2022 mint", parsed(splToken2022ProgramID, "mint", true), true, true},
		{"canonical non-token owner", parsed("11111111111111111111111111111111", "mint", true), true, false},
		{"non-mint parsed account", parsed(splTokenProgramID, "account", true), true, false},
		{"uninitialized mint", parsed(splTokenProgramID, "mint", false), true, false},
		{"base64 fallback is only account shape", map[string]any{"owner": splTokenProgramID, "lamports": 0, "executable": false, "rentEpoch": 0, "space": 0, "data": []string{"", "base64"}}, true, false},
		{"invalid owner address", parsed("token-program", "mint", true), false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "result": map[string]any{"context": map[string]any{"slot": 42}, "value": tc.account}})
			if err != nil {
				t.Fatal(err)
			}
			check, err := apicatalog.CheckResponse("solana-rpc", testMint, "", "", body)
			if err != nil || check.Accepted != tc.catalogOK || check.Identity != "not_proven" || check.NetworkUsed {
				t.Fatalf("catalog check=%+v err=%v", check, err)
			}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var request accountInfoRequest
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.ID != 1 || request.Method != "getAccountInfo" || len(request.Params) != 2 || request.Params[0] != testMint {
					t.Error("unexpected RPC request")
				}
				_, _ = w.Write(body)
			}))
			defer srv.Close()
			s := &RPCMintSecurity{api: NewAPIClient(time.Second), endpoint: srv.URL}
			mint, freeze, err := s.Authorities(context.Background(), testMint)
			if tc.runtimeOK {
				if err != nil || !mint || !freeze {
					t.Fatalf("runtime mint=%v freeze=%v err=%v", mint, freeze, err)
				}
			} else if !errors.Is(err, model.ErrUnavailable) {
				t.Fatalf("runtime accepted invalid mint: mint=%v freeze=%v err=%v", mint, freeze, err)
			}
		})
	}
}
