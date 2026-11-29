package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"nerau/internal/model"
)

func TestMockInspectNeedsNoRedisWalletOrAI(t *testing.T) {
	t.Setenv("REDIS_ADDR", "unreachable.invalid:6379")
	t.Setenv("TRADE_ENABLED", "true")
	t.Setenv("TRADE_DRY_RUN", "false")
	t.Setenv("TRADE_PRIVATE_KEY", "")
	t.Setenv("TRADE_WALLET", "")
	t.Setenv("XINGCHI_AI_ENABLED", "true")
	t.Setenv("XINGCHI_API_KEY", "")
	var out bytes.Buffer
	if err := inspect([]string{"--mock", "So11111111111111111111111111111111111111112"}, &out); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Mode      string        `json:"mode"`
		Simulated bool          `json:"simulated"`
		Signal    *model.Signal `json:"signal"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Mode != "read_only_inspection" || !result.Simulated || result.Signal == nil || result.Signal.Approved || result.Signal.KOLCount != 0 || result.Signal.Advice != nil {
		t.Fatalf("unsafe inspection=%s", out.String())
	}
	if result.Signal.Market == nil || result.Signal.Security == nil || result.Signal.Bubble == nil {
		t.Fatal("diagnostic evidence lost")
	}
}

func TestRealAdapterInspectionRetainsUnknownEvidenceAndRejects(t *testing.T) {
	const mint = "So11111111111111111111111111111111111111112"
	// The actual SPL program is deliberately fixed, rather than supplied by
	// metadata or a model. Fixture requests exercise the production adapters.
	const tokenProgram = "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" || r.Header.Get("X-API-KEY") != "" {
			t.Error("data request used credentials")
		}
		var body any
		if r.Method == "POST" {
			var req struct {
				Method string `json:"method"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Error(err)
			}
			switch req.Method {
			case "getAccountInfo":
				body = map[string]any{"jsonrpc": "2.0", "id": 1, "result": map[string]any{"context": map[string]any{"slot": 100}, "value": map[string]any{"owner": tokenProgram, "data": map[string]any{"parsed": map[string]any{"type": "mint", "info": map[string]any{"mintAuthority": nil, "freezeAuthority": nil, "isInitialized": true, "supply": "100", "decimals": 6}}}}}}
			case "getProgramAccounts":
				body = map[string]any{"jsonrpc": "2.0", "id": 1, "result": map[string]any{"context": map[string]any{"slot": 101}, "value": []any{map[string]any{"pubkey": "11111111111111111111111111111111", "account": map[string]any{"owner": tokenProgram, "data": map[string]any{"parsed": map[string]any{"type": "account", "info": map[string]any{"mint": mint, "owner": mint, "tokenAmount": map[string]any{"amount": "100", "decimals": 6}}}}}}}}}
			default:
				t.Errorf("unexpected method %s", req.Method)
			}
		} else if strings.HasPrefix(r.URL.Path, "/tokens/v1/solana/") {
			body = []any{map[string]any{"chainId": "solana", "pairAddress": "fixture-pool", "baseToken": map[string]any{"address": mint}, "pairCreatedAt": time.Now().Add(-time.Hour).UnixMilli(), "priceUsd": "1", "liquidity": map[string]any{"usd": 100000}, "volume": map[string]any{"m5": 100000}}}
		} else {
			body = map[string]any{"creator": "creator", "creatorBalance": 1, "token": map[string]any{"mintAuthority": nil, "freezeAuthority": nil, "supply": 100}, "markets": []any{map[string]any{"lp": map[string]any{"lpLockedPct": 100}}}, "risks": []any{}}
		}
		json.NewEncoder(w).Encode(body)
	}))
	defer srv.Close()
	t.Setenv("SOLANA_RPC_URL", srv.URL)
	t.Setenv("DEXSCREENER_BASE_URL", srv.URL)
	t.Setenv("RUGCHECK_BASE_URL", srv.URL)
	t.Setenv("HTTP_TIMEOUT", "2s")
	t.Setenv("X_BEARER_TOKEN", "ignored-test-marker")
	t.Setenv("BUBBLEMAPS_API_KEY", "ignored-test-marker")
	var out bytes.Buffer
	if err := inspect([]string{mint}, &out); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Simulated bool          `json:"simulated"`
		Signal    *model.Signal `json:"signal"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	s := result.Signal
	if result.Simulated || s == nil || s.Approved || s.Score != 0 || len(s.Reasons) < 4 {
		t.Fatalf("unsafe result: %s", out.String())
	}
	if s.Security == nil || s.Security.MintRevoked == nil || !*s.Security.MintRevoked || s.Security.Honeypot != nil || s.Security.BuyTaxPct != nil || s.Security.SellTaxPct != nil {
		t.Fatal("security evidence was invented or lost")
	}
	if s.Bubble == nil || s.Bubble.Top10Pct == nil || *s.Bubble.Top10Pct != 100 || s.Bubble.InsiderPct != nil || s.Bubble.MaxClusterPct != nil || s.Bubble.HolderCount == nil || *s.Bubble.HolderCount != 1 {
		t.Fatal("holder evidence was invented or lost")
	}
	if s.Virality == nil || s.Virality.Mentions15m != nil || strings.Contains(out.String(), "ignored-test-marker") {
		t.Fatal("credential/mention isolation failed")
	}
}
