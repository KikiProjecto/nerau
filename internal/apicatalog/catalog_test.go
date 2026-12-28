package apicatalog

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

const (
	testMint        = "So11111111111111111111111111111111111111112"
	fixtureClientID = "00000000-0000-4000-8000-000000000001"
	fixtureChainID  = "fixture-chain" // Synthetic; not a claim about DEXTools' real identifier.
)

func TestCatalogOrderAndExplicitAccessBoundary(t *testing.T) {
	got := Catalog()
	want := []string{"birdeye", "dexscreener", "rugcheck", "bubblemaps", "gmgn", "dextools", "nansen", "dune", "solana-rpc"}
	if len(got) != len(want) {
		t.Fatalf("provider count=%d", len(got))
	}
	for i := range want {
		if got[i].ID != want[i] || got[i].Reference == "" || got[i].Access == "" {
			t.Fatalf("provider[%d]=%+v", i, got[i])
		}
	}
	if !strings.Contains(got[0].Access, "API key") || !strings.Contains(got[3].Access, "X-ApiKey") || !strings.Contains(got[4].Access, "API key") {
		t.Fatal("credential and paid boundaries are not documented")
	}
}

func TestBuildRequestsAreInertAndUseDocumentedContracts(t *testing.T) {
	now := time.Unix(1_798_416_000, 0).UTC()
	cases := []struct {
		provider string
		queryID  string
		clientID string
		chainID  string
		method   string
		contains string
	}{
		{"birdeye", "", "", "", "GET", "address=" + testMint},
		{"dexscreener", "", "", "", "GET", "/tokens/v1/solana/" + testMint},
		{"rugcheck", "", "", "", "GET", "/v1/tokens/" + testMint + "/report"},
		{"bubblemaps", "", "", "", "GET", "/v0/tokens/map/solana/" + testMint},
		{"gmgn", "", fixtureClientID, "", "GET", "client_id=" + fixtureClientID},
		{"dextools", "", "", fixtureChainID, "GET", "/v3/tokens/" + fixtureChainID + "/" + testMint},
		{"nansen", "", "", "", "POST", "/api/v1/token-screener"},
		{"dune", "42", "", "", "GET", "/api/v1/query/42/results"},
		{"solana-rpc", "", "", "", "POST", "<configured SOLANA_RPC_URL>"},
	}
	for _, tc := range cases {
		t.Run(tc.provider, func(t *testing.T) {
			req, err := BuildRequest(tc.provider, testMint, tc.queryID, tc.clientID, tc.chainID, now)
			if err != nil {
				t.Fatal(err)
			}
			if req.NetworkUsed || req.Method != tc.method || !strings.Contains(req.URL, tc.contains) {
				t.Fatalf("unexpected request: %+v", req)
			}
			serialized, err := json.Marshal(req)
			if err != nil || strings.Contains(string(serialized), "Bearer ") {
				t.Fatal("request JSON must be inert and secret-free")
			}
		})
	}
	gmgn, err := BuildRequest("gmgn", testMint, "", fixtureClientID, "", now)
	if err != nil || !strings.Contains(gmgn.URL, "timestamp=1798416000") || gmgn.Headers["X-APIKEY"] != "<set GMGN_API_KEY>" {
		t.Fatalf("GMGN request=%+v err=%v", gmgn, err)
	}
	birdeye, _ := BuildRequest("birdeye", testMint, "", "", "", now)
	if birdeye.Headers["x-chain"] != "solana" || birdeye.Headers["X-API-KEY"] != "<set BIRDEYE_API_KEY>" {
		t.Fatalf("Birdeye request=%+v", birdeye)
	}
	for _, chainID := range []string{"", "../fixture-chain", "fixture?chain", strings.Repeat("a", 65)} {
		if _, err := BuildRequest("dextools", testMint, "", "", chainID, now); err == nil {
			t.Fatalf("invalid DEXTools chain id %q accepted", chainID)
		}
	}
}

func TestBuildRequestRequiresExplicitInputs(t *testing.T) {
	for _, tc := range []struct {
		provider string
		queryID  string
		clientID string
	}{
		{"birdeye", "", ""},
		{"gmgn", "", ""},
		{"dune", "0", ""},
		{"dune", "not-a-number", ""},
		{"unknown", "", ""},
	} {
		if _, err := BuildRequest(tc.provider, "", tc.queryID, tc.clientID, "", time.Time{}); err == nil {
			t.Fatalf("request accepted missing/invalid input: %+v", tc)
		}
	}
}

func TestCheckResponseIdentityShapeAndUnknownBoundaries(t *testing.T) {
	cases := []struct {
		name     string
		provider string
		queryID  string
		body     string
		accepted bool
		identity string
	}{
		{"Birdeye exact mint", "birdeye", "", `{"success":true,"data":{"address":"` + testMint + `","price":1.25}}`, true, "verified"},
		{"Birdeye wrong mint", "birdeye", "", `{"success":true,"data":{"address":"other","price":1.25}}`, false, "mismatch"},
		{"Birdeye missing price", "birdeye", "", `{"success":true,"data":{"address":"` + testMint + `"}}`, false, "not_proven"},
		{"DexScreener exact base", "dexscreener", "", `[{"chainId":"solana","pairAddress":"pool","baseToken":{"address":"` + testMint + `"},"priceUsd":"1.25","pairCreatedAt":1798400000000,"liquidity":{"usd":25},"volume":{"m5":0}}]`, true, "verified"},
		{"DexScreener quote-only", "dexscreener", "", `[{"chainId":"solana","pairAddress":"pool","baseToken":{"address":"other"},"quoteToken":{"address":"` + testMint + `"},"priceUsd":"1.25","pairCreatedAt":1798400000000,"liquidity":{"usd":25},"volume":{"m5":0}}]`, false, "mismatch"},
		{"RugCheck shape only", "rugcheck", "", `{"token":{"mintAuthority":null},"risks":[]}`, true, "not_proven"},
		{"RugCheck missing token", "rugcheck", "", `{"risks":[]}`, false, "not_proven"},
		{"BubbleMaps shape only", "bubblemaps", "", `{"metadata":{"dt_update":"2026-12-28T00:00:00Z","ts_update":1798416000},"metrics":{"supply_stats":{"top_10_adjusted":0.2},"scores":{"score":80}}}`, true, "not_proven"},
		{"BubbleMaps missing metrics", "bubblemaps", "", `{"metadata":{"dt_update":"2026-12-28T00:00:00Z","ts_update":1798416000}}`, false, "not_proven"},
		{"GMGN exact mint", "gmgn", "", `{"code":0,"data":{"address":"` + testMint + `","price":{"price":"1.25"}}}`, true, "verified"},
		{"GMGN wrong mint", "gmgn", "", `{"code":0,"data":{"address":"other","price":{"price":"1.25"}}}`, false, "mismatch"},
		{"GMGN provider error", "gmgn", "", `{"code":1,"data":{"address":"` + testMint + `","price":{"price":"1.25"}}}`, false, "not_proven"},
		{"DEXTools v3 address match only", "dextools", "", `{"address":"` + testMint + `"}`, true, "address_match"},
		{"DEXTools v3 wrong address", "dextools", "", `{"address":"other"}`, false, "mismatch"},
		{"DEXTools v3 wrong envelope", "dextools", "", `{"data":{"address":"` + testMint + `"}}`, false, "not_proven"},
		{"Nansen exact row", "nansen", "", `{"data":[{"chain":"solana","token_address":"` + testMint + `","price_usd":1.25}],"pagination":{"page":1}}`, true, "verified"},
		{"Nansen wrong row", "nansen", "", `{"data":[{"chain":"ethereum","token_address":"` + testMint + `","price_usd":1.25}],"pagination":{"page":1}}`, false, "mismatch"},
		{"Dune completed exact query", "dune", "42", `{"query_id":42,"state":"QUERY_STATE_COMPLETED","is_execution_finished":true,"result":{"rows":[]}}`, true, "verified"},
		{"Dune wrong query", "dune", "42", `{"query_id":43,"state":"QUERY_STATE_COMPLETED","is_execution_finished":true,"result":{"rows":[]}}`, false, "mismatch"},
		{"Solana account shape only", "solana-rpc", "", `{"jsonrpc":"2.0","result":{"context":{"slot":42},"value":{"owner":"token-program"}}}`, true, "not_proven"},
		{"Solana account explicit null error", "solana-rpc", "", `{"jsonrpc":"2.0","error":null,"result":{"context":{"slot":42},"value":{"owner":"token-program"}}}`, true, "not_proven"},
		{"Solana missing account", "solana-rpc", "", `{"jsonrpc":"2.0","result":{"context":{"slot":42},"value":null}}`, false, "not_proven"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CheckResponse(tc.provider, testMint, tc.queryID, fixtureChainID, []byte(tc.body))
			if err != nil || got.Accepted != tc.accepted || got.Identity != tc.identity || got.NetworkUsed {
				t.Fatalf("check=%+v err=%v", got, err)
			}
		})
	}
}

func TestCheckResponseTokenProvidersRequireExpectedMint(t *testing.T) {
	for _, provider := range []string{"rugcheck", "bubblemaps", "solana-rpc"} {
		if got, err := CheckResponse(provider, "", "", "", []byte(`{}`)); err == nil || got.Accepted {
			t.Fatalf("%s accepted a missing expected mint: %+v err=%v", provider, got, err)
		}
	}
}

func TestCheckDEXToolsRequiresCallerSuppliedChainID(t *testing.T) {
	body := []byte(`{"address":"` + testMint + `"}`)
	for _, chainID := range []string{"", "../fixture-chain"} {
		if got, err := CheckResponse("dextools", testMint, "", chainID, body); err == nil || got.Accepted {
			t.Fatalf("accepted invalid chain ID %q: %+v err=%v", chainID, got, err)
		}
	}
	got, err := CheckResponse("dextools", testMint, "", fixtureChainID, body)
	if err != nil || !got.Accepted || got.Identity != "address_match" {
		t.Fatalf("exact address with caller-supplied chain id: check=%+v err=%v", got, err)
	}
}

func TestCheckResponseRejectsMalformedDuplicateOversizedAndUnknown(t *testing.T) {
	for _, body := range []string{
		``,
		`not json`,
		`{"success":true,"success":false,"data":{"address":"` + testMint + `","price":1}}`,
		`{"success":true,"Success":false,"data":{"address":"` + testMint + `","price":1}}`,
		`{"success":true,"data":{"address":"` + testMint + `","\u0061ddress":"other","price":1}}`,
		strings.Repeat("[", 130) + "0" + strings.Repeat("]", 130),
	} {
		if _, err := CheckResponse("birdeye", testMint, "", "", []byte(body)); err == nil {
			t.Fatalf("invalid saved body accepted: %q", body)
		}
	}
	if _, err := CheckResponse("birdeye", testMint, "", "", []byte(strings.Repeat(" ", MaxResponseBytes+1))); err == nil {
		t.Fatal("oversized saved response accepted")
	}
	if _, err := CheckResponse("not-a-provider", testMint, "", "", []byte(`{}`)); err == nil {
		t.Fatal("unknown provider accepted")
	}
}
