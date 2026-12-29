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
	want := []string{"birdeye", "dexscreener", "rugcheck", "bubblemaps", "bubblemaps-metrics", "gmgn", "dextools", "nansen", "dune", "solana-rpc"}
	if len(got) != len(want) {
		t.Fatalf("provider count=%d", len(got))
	}
	for i := range want {
		if got[i].ID != want[i] || got[i].Reference == "" || got[i].Access == "" {
			t.Fatalf("provider[%d]=%+v", i, got[i])
		}
		switch got[i].ID {
		case "birdeye", "gmgn":
			if !strings.Contains(got[i].Access, "API key") {
				t.Fatalf("missing API key requirement: %+v", got[i])
			}
		case "bubblemaps", "bubblemaps-metrics":
			if !strings.Contains(got[i].Access, "X-ApiKey") || !strings.Contains(got[i].Access, "credits") {
				t.Fatalf("missing key or credit requirement: %+v", got[i])
			}
		}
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
		{"bubblemaps", "", "", "", "GET", "https://api.bubblemaps.io/v0/tokens/map/solana/" + testMint},
		{"bubblemaps-metrics", "", "", "", "GET", "https://api.bubblemaps.io/v0/tokens/metrics/solana/" + testMint},
		{"gmgn", "", fixtureClientID, "", "GET", "client_id=" + fixtureClientID},
		{"dextools", "", "", fixtureChainID, "GET", "https://api.dextools.io/v3/tokens/" + fixtureChainID + "/" + testMint},
		{"nansen", "", "", "", "POST", "https://api.nansen.ai/api/v1/token-screener"},
		{"dune", "42", "", "", "GET", "/api/v1/query/42/results"},
		{"solana-rpc", "", "", "", "POST", "<configured SOLANA_RPC_URL>"},
	}
	for _, tc := range cases {
		t.Run(tc.provider, func(t *testing.T) {
			req, err := BuildRequest(tc.provider, testMint, tc.queryID, tc.clientID, tc.chainID, now)
			if err != nil {
				t.Fatal(err)
			}
			if req.NetworkUsed || req.Provider != tc.provider || req.Method != tc.method || !strings.Contains(req.URL, tc.contains) {
				t.Fatalf("unexpected request: %+v", req)
			}
			switch tc.provider {
			case "bubblemaps", "bubblemaps-metrics":
				if req.Headers["X-ApiKey"] != "<set BUBBLEMAPS_API_KEY>" {
					t.Fatalf("missing Bubblemaps key placeholder: %+v", req)
				}
			case "dextools":
				if req.Headers["X-API-Key"] != "<set DEXTOOLS_API_KEY>" {
					t.Fatalf("missing DEXTools key placeholder: %+v", req)
				}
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

func TestNansenRequestFiltersBySuppliedSolanaMint(t *testing.T) {
	for _, mint := range []string{testMint, "11111111111111111111111111111112"} {
		req, err := BuildRequest("nansen", mint, "", "", "", time.Time{})
		if err != nil || req.Headers["apikey"] != "<set NANSEN_API_KEY>" || req.Headers["Content-Type"] != "application/json" {
			t.Fatalf("Nansen request=%+v err=%v", req, err)
		}
		var body struct {
			Chains     []string       `json:"chains"`
			Timeframe  string         `json:"timeframe"`
			Filters    map[string]any `json:"filters"`
			Pagination map[string]int `json:"pagination"`
		}
		if err := json.Unmarshal(req.Body, &body); err != nil {
			t.Fatal(err)
		}
		if len(body.Chains) != 1 || body.Chains[0] != "solana" || body.Timeframe != "24h" ||
			body.Filters["token_address"] != mint || body.Filters["include_native_tokens"] != true ||
			body.Pagination["page"] != 1 || body.Pagination["per_page"] != 5 {
			t.Fatalf("unexpected Nansen screener body: %s", req.Body)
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
		{"bubblemaps-metrics", "", ""},
		{"nansen", "", ""},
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
	const (
		metrics      = `{"supply_stats":{"cexs":0,"dexs":0.1,"contracts":0,"fresh_wallets":0,"top_10_adjusted":0.2,"bundles":0},"scores":{"gini_index":0.3,"herfindahl_hirschman_index":0.1,"nakamoto_coefficient":3,"bubblemaps_score":80.5}}`
		mapReport    = `{"metadata":{"dt_update":"2026-12-28T00:00:00Z","ts_update":1798416000},"metrics":` + metrics + `}`
		row          = `{"chain":"solana","token_address":"` + testMint + `","token_symbol":"FIXTURE","price_usd":1.25}`
		page         = `{"data":[` + row + `],"pagination":{"page":1,"per_page":5}}`
		query        = `{"query_id":42,"state":"QUERY_STATE_COMPLETED","is_execution_finished":true,"result":{"rows":[{"count":1}],"metadata":{"row_count":1,"total_row_count":3}}}`
		otherAddress = "11111111111111111111111111111112"
		pair         = `{"chainId":"solana","pairAddress":"` + otherAddress + `","baseToken":{"address":"` + testMint + `"},"priceUsd":"1.25","pairCreatedAt":1798400000000,"liquidity":{"usd":25},"volume":{"m5":0}}`
		account      = `{"owner":"` + otherAddress + `","lamports":0,"executable":false,"data":["","base64"],"rentEpoch":0,"space":0}`
		rpc          = `{"jsonrpc":"2.0","id":1,"result":{"context":{"slot":42},"value":` + account + `}}`
	)
	badPair := strings.Replace(pair, otherAddress, "pool", 1)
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
		{"DexScreener exact base", "dexscreener", "", `[` + pair + `]`, true, "verified"},
		{"DexScreener quote-only", "dexscreener", "", `[` + strings.Replace(pair, `"baseToken"`, `"quoteToken"`, 1) + `]`, false, "mismatch"},
		{"DexScreener invalid pair address", "dexscreener", "", `[` + badPair + `]`, false, "not_proven"},
		{"DexScreener valid address missing price", "dexscreener", "", `[` + strings.Replace(pair, `"priceUsd":"1.25"`, `"priceUsd":null`, 1) + `]`, false, "not_proven"},
		{"DexScreener cannot combine rows", "dexscreener", "", `[` + badPair + `,` + strings.Replace(pair, `"m5":0`, `"m5":null`, 1) + `]`, false, "not_proven"},
		{"DexScreener later valid pair", "dexscreener", "", `[` + badPair + `,` + pair + `]`, true, "verified"},
		{"RugCheck shape only", "rugcheck", "", `{"token":{"mintAuthority":null},"risks":[]}`, true, "not_proven"},
		{"RugCheck matching echo", "rugcheck", "", `{"mint":"` + testMint + `","token":{"supply":0}}`, true, "not_proven"},
		{"RugCheck conflicting echo", "rugcheck", "", `{"mint":"` + otherAddress + `","token":{"supply":1}}`, false, "mismatch"},
		{"RugCheck wrong-case conflicting echo", "rugcheck", "", `{"MINT":"` + otherAddress + `","token":{"supply":1}}`, false, "not_proven"},
		{"RugCheck null echo", "rugcheck", "", `{"mint":null,"token":{"supply":1}}`, false, "not_proven"},
		{"RugCheck empty echo", "rugcheck", "", `{"mint":"","token":{"supply":1}}`, false, "not_proven"},
		{"RugCheck invalid supply", "rugcheck", "", `{"token":{"supply":-1,"mintAuthority":null}}`, false, "not_proven"},
		{"RugCheck empty token", "rugcheck", "", `{"token":{}}`, false, "not_proven"},
		{"RugCheck unrelated token data", "rugcheck", "", `{"token":{"name":"fixture"}}`, false, "not_proven"},
		{"RugCheck zero supply", "rugcheck", "", `{"token":{"supply":0}}`, true, "not_proven"},
		{"RugCheck invalid authority", "rugcheck", "", `{"token":{"supply":1,"freezeAuthority":false}}`, false, "not_proven"},
		{"RugCheck valid authority", "rugcheck", "", `{"token":{"freezeAuthority":"` + otherAddress + `"}}`, true, "not_proven"},
		{"RugCheck missing token", "rugcheck", "", `{"risks":[]}`, false, "not_proven"},
		{"BubbleMaps shape only", "bubblemaps", "", mapReport, true, "not_proven"},
		{"BubbleMaps nullable score", "bubblemaps", "", strings.Replace(mapReport, "80.5", "null", 1), true, "not_proven"},
		{"BubbleMaps absent score", "bubblemaps", "", strings.Replace(mapReport, `,"bubblemaps_score":80.5`, "", 1), false, "not_proven"},
		{"BubbleMaps timestamp conflict", "bubblemaps", "", strings.Replace(mapReport, "1798416000", "1798416001", 1), false, "not_proven"},
		{"BubbleMaps malformed date", "bubblemaps", "", strings.Replace(mapReport, "2026-12-28", "invalid", 1), false, "not_proven"},
		{"BubbleMaps missing share", "bubblemaps", "", strings.Replace(mapReport, `"cexs":0,`, "", 1), false, "not_proven"},
		{"BubbleMaps wrong share units", "bubblemaps", "", strings.Replace(mapReport, `"top_10_adjusted":0.2`, `"top_10_adjusted":20`, 1), false, "not_proven"},
		{"BubbleMaps missing index", "bubblemaps", "", strings.Replace(mapReport, `"gini_index":0.3`, `"gini_index":null`, 1), false, "not_proven"},
		{"BubbleMaps HHI above range", "bubblemaps", "", strings.Replace(mapReport, `"herfindahl_hirschman_index":0.1`, `"herfindahl_hirschman_index":1.1`, 1), false, "not_proven"},
		{"BubbleMaps invalid score", "bubblemaps", "", strings.Replace(mapReport, "80.5", "101", 1), false, "not_proven"},
		{"BubbleMaps nonnumeric score", "bubblemaps", "", strings.Replace(mapReport, "80.5", `"80.5"`, 1), false, "not_proven"},
		{"BubbleMaps missing metrics", "bubblemaps", "", `{"metadata":{"dt_update":"2026-12-28T00:00:00Z","ts_update":1798416000}}`, false, "not_proven"},
		{"Map rejects bare metrics", "bubblemaps", "", metrics, false, "not_proven"},
		{"Metrics reject map envelope", "bubblemaps-metrics", "", mapReport, false, "not_proven"},
		{"Metrics shape only", "bubblemaps-metrics", "", metrics, true, "not_proven"},
		{"Metrics score omitted", "bubblemaps-metrics", "", strings.Replace(metrics, `,"bubblemaps_score":80.5`, "", 1), true, "not_proven"},
		{"Metrics null score", "bubblemaps-metrics", "", strings.Replace(metrics, "80.5", "null", 1), true, "not_proven"},
		{"Metrics score out of range", "bubblemaps-metrics", "", strings.Replace(metrics, "80.5", "-1", 1), false, "not_proven"},
		{"Metrics malformed score", "bubblemaps-metrics", "", strings.Replace(metrics, "80.5", `"80.5"`, 1), false, "not_proven"},
		{"Metrics wrong score casing", "bubblemaps-metrics", "", strings.Replace(metrics, "bubblemaps_score", "Bubblemaps_score", 1), false, "not_proven"},
		{"Metrics missing share", "bubblemaps-metrics", "", strings.Replace(metrics, `,"bundles":0`, "", 1), false, "not_proven"},
		{"Metrics invalid share", "bubblemaps-metrics", "", strings.Replace(metrics, `"dexs":0.1`, `"dexs":10`, 1), false, "not_proven"},
		{"Metrics missing index", "bubblemaps-metrics", "", strings.Replace(metrics, `"gini_index":0.3,`, "", 1), false, "not_proven"},
		{"Metrics fractional coefficient", "bubblemaps-metrics", "", strings.Replace(metrics, `"nakamoto_coefficient":3`, `"nakamoto_coefficient":1.5`, 1), false, "not_proven"},
		{"GMGN exact mint", "gmgn", "", `{"code":0,"data":{"address":"` + testMint + `","price":{"price":"1.25"}}}`, true, "verified"},
		{"GMGN wrong mint", "gmgn", "", `{"code":0,"data":{"address":"other","price":{"price":"1.25"}}}`, false, "mismatch"},
		{"GMGN provider error", "gmgn", "", `{"code":1,"data":{"address":"` + testMint + `","price":{"price":"1.25"}}}`, false, "not_proven"},
		{"DEXTools v3 address match only", "dextools", "", `{"address":"` + testMint + `"}`, true, "address_match"},
		{"DEXTools v3 wrong address", "dextools", "", `{"address":"other"}`, false, "mismatch"},
		{"DEXTools v3 wrong envelope", "dextools", "", `{"data":{"address":"` + testMint + `"}}`, false, "not_proven"},
		{"Nansen exact row", "nansen", "", page, true, "verified"},
		{"Nansen wrong chain", "nansen", "", strings.Replace(page, "solana", "ethereum", 1), false, "not_proven"},
		{"Nansen wrong mint", "nansen", "", strings.Replace(page, testMint, otherAddress, 1), false, "mismatch"},
		{"Nansen empty result", "nansen", "", strings.Replace(page, row, "", 1), false, "not_proven"},
		{"Nansen unrelated price cannot qualify mint", "nansen", "", strings.Replace(page, row, strings.Replace(row, testMint, otherAddress, 1)+","+strings.Replace(row, "1.25", "null", 1), 1), false, "not_proven"},
		{"Nansen nested field wrong casing", "nansen", "", strings.Replace(page, `"token_address"`, `"TOKEN_ADDRESS"`, 1), false, "not_proven"},
		{"Nansen null price", "nansen", "", strings.Replace(page, "1.25", "null", 1), false, "not_proven"},
		{"Nansen later valid row", "nansen", "", strings.Replace(page, row, strings.Replace(row, "1.25", "0", 1)+","+row, 1), true, "verified"},
		{"Nansen malformed trailing row", "nansen", "", strings.Replace(page, row, row+",{}", 1), false, "not_proven"},
		{"Nansen trailing non-Solana row", "nansen", "", strings.Replace(page, row, row+","+strings.Replace(row, "solana", "ethereum", 1), 1), false, "not_proven"},
		{"Nansen trailing invalid address", "nansen", "", strings.Replace(page, row, row+","+strings.Replace(row, testMint, "invalid-address", 1), 1), false, "not_proven"},
		{"Nansen trailing empty symbol", "nansen", "", strings.Replace(page, row, row+","+strings.Replace(row, "FIXTURE", "", 1), 1), false, "not_proven"},
		{"Nansen trailing blank symbol", "nansen", "", strings.Replace(page, row, row+","+strings.Replace(row, "FIXTURE", ` \t`, 1), 1), false, "not_proven"},
		{"Nansen missing symbol", "nansen", "", strings.Replace(page, `"token_symbol":"FIXTURE",`, "", 1), false, "not_proven"},
		{"Nansen zero page", "nansen", "", strings.Replace(page, `"page":1`, `"page":0`, 1), false, "not_proven"},
		{"Nansen missing limit", "nansen", "", strings.Replace(page, `,"per_page":5`, "", 1), false, "not_proven"},
		{"Nansen excessive limit", "nansen", "", strings.Replace(page, `"per_page":5`, `"per_page":1001`, 1), false, "not_proven"},
		{"Nansen page overflow", "nansen", "", `{"data":[` + row + `,` + row + `],"pagination":{"page":1,"per_page":1}}`, false, "not_proven"},
		{"Nansen provider error", "nansen", "", strings.Replace(page, `{`, `{"error":"rejected",`, 1), false, "not_proven"},
		{"Nansen wrong-case provider error", "nansen", "", strings.Replace(page, `{`, `{"ERROR":"rejected",`, 1), false, "not_proven"},
		{"Dune partial page", "dune", "42", query, true, "verified"},
		{"Dune metadata without counts", "dune", "42", strings.Replace(query, `"row_count":1,"total_row_count":3`, "", 1), true, "verified"},
		{"Dune null metadata", "dune", "42", strings.Replace(query, `{"row_count":1,"total_row_count":3}`, "null", 1), false, "not_proven"},
		{"Dune array metadata", "dune", "42", strings.Replace(query, `{"row_count":1,"total_row_count":3}`, "[]", 1), false, "not_proven"},
		{"Dune null row count", "dune", "42", strings.Replace(query, `"row_count":1`, `"row_count":null`, 1), false, "not_proven"},
		{"Dune null total count", "dune", "42", strings.Replace(query, `"total_row_count":3`, `"total_row_count":null`, 1), false, "not_proven"},
		{"Dune string row count", "dune", "42", strings.Replace(query, `"row_count":1`, `"row_count":"1"`, 1), false, "not_proven"},
		{"Dune zero counts", "dune", "42", `{"query_id":42,"state":"QUERY_STATE_COMPLETED","is_execution_finished":true,"result":{"rows":[],"metadata":{"row_count":0,"total_row_count":0}}}`, true, "verified"},
		{"Dune row keys remain arbitrary", "dune", "42", strings.Replace(query, `{"count":1}`, `{"STATE":"row value","ERROR":"row value"}`, 1), true, "verified"},
		{"Dune non-object row", "dune", "42", strings.Replace(query, `{"count":1}`, "null", 1), false, "not_proven"},
		{"Dune inconsistent row count", "dune", "42", strings.Replace(query, `"row_count":1`, `"row_count":2`, 1), false, "not_proven"},
		{"Dune impossible total", "dune", "42", strings.Replace(query, `"total_row_count":3`, `"total_row_count":0`, 1), false, "not_proven"},
		{"Dune unfinished", "dune", "42", strings.Replace(query, "true", "false", 1), false, "not_proven"},
		{"Dune conflicting error", "dune", "42", strings.Replace(query, `{`, `{"error":{"message":"fixture"},`, 1), false, "not_proven"},
		{"Dune completed exact query", "dune", "42", `{"query_id":42,"state":"QUERY_STATE_COMPLETED","is_execution_finished":true,"result":{"rows":[]}}`, true, "verified"},
		{"Dune wrong query", "dune", "42", `{"query_id":43,"state":"QUERY_STATE_COMPLETED","is_execution_finished":true,"result":{"rows":[]}}`, false, "mismatch"},
		{"Solana account shape only", "solana-rpc", "", rpc, true, "not_proven"},
		{"Solana account explicit null error", "solana-rpc", "", strings.Replace(rpc, `{`, `{"error":null,`, 1), true, "not_proven"},
		{"Solana RPC error", "solana-rpc", "", strings.Replace(rpc, `{`, `{"error":{"code":-1},`, 1), false, "not_proven"},
		{"Solana missing id", "solana-rpc", "", strings.Replace(rpc, `"id":1,`, ``, 1), false, "not_proven"},
		{"Solana wrong id", "solana-rpc", "", strings.Replace(rpc, `"id":1`, `"id":2`, 1), false, "not_proven"},
		{"Solana string id", "solana-rpc", "", strings.Replace(rpc, `"id":1`, `"id":"1"`, 1), false, "not_proven"},
		{"Solana missing account", "solana-rpc", "", strings.Replace(rpc, account, `null`, 1), false, "not_proven"},
		{"Solana empty account", "solana-rpc", "", strings.Replace(rpc, account, `{}`, 1), false, "not_proven"},
		{"Solana invalid owner", "solana-rpc", "", strings.Replace(rpc, otherAddress, "token-program", 1), false, "not_proven"},
		{"Solana missing lamports", "solana-rpc", "", strings.Replace(rpc, `"lamports":0,`, ``, 1), false, "not_proven"},
		{"Solana missing executable", "solana-rpc", "", strings.Replace(rpc, `"executable":false,`, ``, 1), false, "not_proven"},
		{"Solana null rent epoch", "solana-rpc", "", strings.Replace(rpc, `"rentEpoch":0`, `"rentEpoch":null`, 1), false, "not_proven"},
		{"Solana missing data", "solana-rpc", "", strings.Replace(rpc, `"data":["","base64"],`, ``, 1), false, "not_proven"},
		{"Solana empty parsed data", "solana-rpc", "", strings.Replace(rpc, `["","base64"]`, `{}`, 1), false, "not_proven"},
		{"Solana parsed data", "solana-rpc", "", strings.Replace(rpc, `["","base64"]`, `{"program":"fixture","space":0,"parsed":{"type":"fixture"}}`, 1), true, "not_proven"},
		{"Solana invalid fallback", "solana-rpc", "", strings.Replace(rpc, `["","base64"]`, `[null,"base64"]`, 1), false, "not_proven"},
		{"Solana invalid base64", "solana-rpc", "", strings.Replace(rpc, `["","base64"]`, `["%%%","base64"]`, 1), false, "not_proven"},
		{"Solana null outer space", "solana-rpc", "", strings.Replace(rpc, `"space":0`, `"space":null`, 1), true, "not_proven"},
		{"Solana absent outer space", "solana-rpc", "", strings.Replace(rpc, `,"space":0`, ``, 1), true, "not_proven"},
		{"Solana fallback size mismatch", "solana-rpc", "", strings.Replace(rpc, `"space":0`, `"space":1`, 1), false, "not_proven"},
		{"Solana parsed size mismatch", "solana-rpc", "", strings.Replace(rpc, `["","base64"]`, `{"program":"fixture","space":1,"parsed":{"type":"fixture"}}`, 1), false, "not_proven"},
		{"Solana parsed data missing space", "solana-rpc", "", strings.Replace(rpc, `["","base64"]`, `{"program":"fixture","parsed":{"type":"fixture"}}`, 1), false, "not_proven"},
		{"Solana non-account value", "solana-rpc", "", strings.Replace(rpc, account, `{"program":"fixture"}`, 1), false, "not_proven"},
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
	for _, provider := range []string{"rugcheck", "bubblemaps", "bubblemaps-metrics", "nansen", "solana-rpc"} {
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

func TestCheckResponseRejectsMisCasedRecognizedFieldsWithoutRejectingDistinctDuneColumns(t *testing.T) {
	misCased, err := CheckResponse("birdeye", testMint, "", "", []byte(`{"success":true,"Success":false,"data":{"address":"`+testMint+`","price":1}}`))
	if err != nil || misCased.Accepted || !strings.Contains(misCased.Reason, "documented casing") {
		t.Fatalf("mis-cased recognized field was not rejected cleanly: check=%+v err=%v", misCased, err)
	}

	const dune = `{"query_id":42,"state":"QUERY_STATE_COMPLETED","is_execution_finished":true,"result":{"rows":[{"Foo":1,"foo":2}],"metadata":{"row_count":1,"total_row_count":1}}}`
	distinct, err := CheckResponse("dune", testMint, "42", "", []byte(dune))
	if err != nil || !distinct.Accepted || distinct.Identity != "verified" {
		t.Fatalf("Dune rows with case-distinct provider columns were rejected: check=%+v err=%v", distinct, err)
	}
}
