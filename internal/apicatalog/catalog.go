// Package apicatalog contains inert request templates and saved-response
// contract checks. It never makes provider requests or loads credentials.
package apicatalog

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gagliardetto/solana-go"
)

const MaxResponseBytes = 1 << 20
const accountInfoID = 1

var (
	clientIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	chainIDPattern  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)
)

type Provider struct {
	ID             string `json:"id"`
	Access         string `json:"access"`
	RuntimeUse     string `json:"runtime_use"`
	IdentityPolicy string `json:"identity_policy"`
	Reference      string `json:"reference"`
}

type Request struct {
	Provider    string            `json:"provider"`
	Method      string            `json:"method"`
	URL         string            `json:"url"`
	Headers     map[string]string `json:"headers,omitempty"`
	Body        json.RawMessage   `json:"body,omitempty"`
	NetworkUsed bool              `json:"network_used"`
}

type Check struct {
	Provider    string `json:"provider"`
	Accepted    bool   `json:"accepted"`
	Identity    string `json:"identity"`
	Reason      string `json:"reason"`
	NetworkUsed bool   `json:"network_used"`
}

type bubblemapsMetrics struct {
	SupplyStats struct {
		CEXs          *float64 `json:"cexs"`
		DEXs          *float64 `json:"dexs"`
		Contracts     *float64 `json:"contracts"`
		FreshWallets  *float64 `json:"fresh_wallets"`
		Top10Adjusted *float64 `json:"top_10_adjusted"`
		Bundles       *float64 `json:"bundles"`
	} `json:"supply_stats"`
	Scores struct {
		Gini     *float64        `json:"gini_index"`
		HHI      *float64        `json:"herfindahl_hirschman_index"`
		Nakamoto *uint64         `json:"nakamoto_coefficient"`
		Score    json.RawMessage `json:"bubblemaps_score"`
	} `json:"scores"`
}

// Catalog is in the order requested by the user, followed by additional
// documented providers and the existing public Solana RPC surface.
func Catalog() []Provider {
	return []Provider{
		{ID: "birdeye", Access: "Free plan requires an API key and has request/credit limits.", RuntimeUse: "Optional only; not in the keyless default.", IdentityPolicy: "Response echoes data.address.", Reference: "https://data.birdeye.so/docs/data-api/stats/get-defi-token-overview"},
		{ID: "dexscreener", Access: "Documented keyless public endpoint; rate-limited.", RuntimeUse: "Existing keyless market source.", IdentityPolicy: "The local check requires exact Solana chain/base-token mint and a canonical pair address.", Reference: "https://docs.dexscreener.com/api/reference"},
		{ID: "rugcheck", Access: "Public report endpoint; omit paid refresh.", RuntimeUse: "Existing public security evidence; unknown fields stay unknown.", IdentityPolicy: "A top-level mint must match if present; report identity remains unproven.", Reference: "https://api.rugcheck.xyz/swagger/doc.json"},
		{ID: "bubblemaps", Access: "Requires X-ApiKey and credits; x402 is paid.", RuntimeUse: "Not enabled in the default source set.", IdentityPolicy: "Map response has no requested-mint echo; shape-only.", Reference: "https://docs.bubblemaps.io/data/api/tokens/map"},
		{ID: "bubblemaps-metrics", Access: "Requires X-ApiKey and credits; x402 is paid.", RuntimeUse: "Not enabled in the default source set.", IdentityPolicy: "Metrics response has no requested-mint echo; shape-only.", Reference: "https://docs.bubblemaps.io/data/api/tokens/metrics"},
		{ID: "gmgn", Access: "Requires an API key, including read-only requests.", RuntimeUse: "Optional read-only only; never on trading path.", IdentityPolicy: "Require exact data.address.", Reference: "https://docs.gmgn.ai/index/gmgn-agent-api"},
		{ID: "dextools", Access: "API key required; free-plan credits and rate limits apply.", RuntimeUse: "Not enabled in the keyless default.", IdentityPolicy: "The v3 response check reports an exact address match but cannot verify chain identity.", Reference: "https://api.dextools.io/v3/docs"},
		{ID: "nansen", Access: "Free plan requires a key and has finite credits; x402 is paid.", RuntimeUse: "Optional read-only screener; not in the keyless default.", IdentityPolicy: "Request sets filters.token_address to the Solana mint; check independently requires an exact matching row with a positive price.", Reference: "https://docs.nansen.ai/api/token-god-mode/token-screener"},
		{ID: "dune", Access: "Requires API key; result retrieval is scoped and may consume credits.", RuntimeUse: "Optional analytics; does not execute SQL.", IdentityPolicy: "Require requested query_id and completed result envelope.", Reference: "https://dune.com/docs/api-reference/executions/endpoint/get-query-result"},
		{ID: "solana-rpc", Access: "Public mainnet endpoint is best-effort and may be rate-limited; configure an endpoint.", RuntimeUse: "Existing RPC evidence source.", IdentityPolicy: "getAccountInfo response does not echo queried pubkey; shape-only.", Reference: "https://solana.com/docs/rpc/http/getaccountinfo"},
	}
}

// BuildRequest returns an inert, printable request description. It never
// creates an HTTP client, resolves a credential, or sends the request.
func BuildRequest(provider, mint, queryID, clientID, chainID string, now time.Time) (Request, error) {
	id := strings.ToLower(provider)
	switch id {
	case "birdeye", "dexscreener", "rugcheck", "bubblemaps", "bubblemaps-metrics", "gmgn", "dextools", "nansen", "solana-rpc":
		if !validSolanaAddress(mint) {
			return Request{}, errors.New("request requires an exact Solana mint address")
		}
	}
	if id == "dextools" && !chainIDPattern.MatchString(chainID) {
		return Request{}, errors.New("dextools requires a caller-supplied chain id containing only letters, digits, hyphens, or underscores")
	}
	switch id {
	case "birdeye":
		u, _ := url.Parse("https://public-api.birdeye.so/defi/token_overview")
		q := u.Query()
		q.Set("address", mint)
		u.RawQuery = q.Encode()
		return Request{Provider: "birdeye", Method: "GET", URL: u.String(), Headers: map[string]string{"x-chain": "solana", "X-API-KEY": "<set BIRDEYE_API_KEY>"}, NetworkUsed: false}, nil
	case "dexscreener":
		return Request{Provider: "dexscreener", Method: "GET", URL: "https://api.dexscreener.com/tokens/v1/solana/" + url.PathEscape(mint), NetworkUsed: false}, nil
	case "rugcheck":
		return Request{Provider: "rugcheck", Method: "GET", URL: "https://api.rugcheck.xyz/v1/tokens/" + url.PathEscape(mint) + "/report", NetworkUsed: false}, nil
	case "bubblemaps", "bubblemaps-metrics":
		endpoint := "map"
		if id == "bubblemaps-metrics" {
			endpoint = "metrics"
		}
		return Request{Provider: id, Method: "GET", URL: "https://api.bubblemaps.io/v0/tokens/" + endpoint + "/solana/" + url.PathEscape(mint), Headers: map[string]string{"X-ApiKey": "<set BUBBLEMAPS_API_KEY>"}, NetworkUsed: false}, nil
	case "gmgn":
		if !clientIDPattern.MatchString(clientID) || now.IsZero() {
			return Request{}, errors.New("gmgn template requires a UUID client id and timestamp")
		}
		u, _ := url.Parse("https://openapi.gmgn.ai/v1/token/info")
		q := u.Query()
		q.Set("chain", "sol")
		q.Set("address", mint)
		q.Set("timestamp", strconv.FormatInt(now.Unix(), 10))
		q.Set("client_id", clientID)
		u.RawQuery = q.Encode()
		return Request{Provider: "gmgn", Method: "GET", URL: u.String(), Headers: map[string]string{"X-APIKEY": "<set GMGN_API_KEY>"}, NetworkUsed: false}, nil
	case "dextools":
		return Request{Provider: "dextools", Method: "GET", URL: "https://api.dextools.io/v3/tokens/" + url.PathEscape(chainID) + "/" + url.PathEscape(mint), Headers: map[string]string{"X-API-Key": "<set DEXTOOLS_API_KEY>"}, NetworkUsed: false}, nil
	case "nansen":
		var screener struct {
			Chains    []string `json:"chains"`
			Timeframe string   `json:"timeframe"`
			Filters   struct {
				TokenAddress        string `json:"token_address"`
				IncludeNativeTokens bool   `json:"include_native_tokens"`
			} `json:"filters"`
			Pagination struct {
				Page    int `json:"page"`
				PerPage int `json:"per_page"`
			} `json:"pagination"`
		}
		screener.Chains = []string{"solana"}
		screener.Timeframe = "24h"
		screener.Filters.TokenAddress = mint
		screener.Filters.IncludeNativeTokens = true // Otherwise wrapped SOL is excluded by default.
		screener.Pagination.Page = 1
		screener.Pagination.PerPage = 5
		body, err := json.Marshal(screener)
		if err != nil {
			return Request{}, errors.New("could not encode nansen request")
		}
		return Request{Provider: "nansen", Method: "POST", URL: "https://api.nansen.ai/api/v1/token-screener", Headers: map[string]string{"apikey": "<set NANSEN_API_KEY>", "Content-Type": "application/json"}, Body: body, NetworkUsed: false}, nil
	case "dune":
		id, err := strconv.ParseInt(queryID, 10, 64)
		if err != nil || id < 1 {
			return Request{}, errors.New("dune requires a positive numeric query id")
		}
		return Request{Provider: "dune", Method: "GET", URL: "https://api.dune.com/api/v1/query/" + strconv.FormatInt(id, 10) + "/results", Headers: map[string]string{"X-Dune-Api-Key": "<set DUNE_API_KEY>"}, NetworkUsed: false}, nil
	case "solana-rpc":
		body, err := json.Marshal(struct {
			JSONRPC string `json:"jsonrpc"`
			ID      int    `json:"id"`
			Method  string `json:"method"`
			Params  []any  `json:"params"`
		}{JSONRPC: "2.0", ID: accountInfoID, Method: "getAccountInfo", Params: []any{mint, map[string]string{"encoding": "jsonParsed", "commitment": "confirmed"}}})
		if err != nil {
			return Request{}, errors.New("could not encode Solana RPC request")
		}
		return Request{Provider: "solana-rpc", Method: "POST", URL: "<configured SOLANA_RPC_URL>", Headers: map[string]string{"Content-Type": "application/json"}, Body: body, NetworkUsed: false}, nil
	default:
		return Request{}, errors.New("unknown provider; see apis list")
	}
}

// CheckResponse checks only saved response bytes and never contacts a service.
// A verified identity requires an accepted response. The converse isn't true:
// a shape-only response cannot prove identity, safety or sellability.
func CheckResponse(provider, mint, queryID, chainID string, body []byte) (Check, error) {
	id := strings.ToLower(provider)
	result := Check{Provider: id, Identity: "not_proven", NetworkUsed: false}
	switch id {
	case "birdeye", "dexscreener", "rugcheck", "bubblemaps", "bubblemaps-metrics", "gmgn", "dextools", "nansen", "solana-rpc":
		if !validSolanaAddress(mint) {
			return result, errors.New("check requires an exact expected Solana mint address")
		}
	}
	if id == "dextools" && !chainIDPattern.MatchString(chainID) {
		return result, errors.New("dextools check requires a caller-supplied chain id containing only letters, digits, hyphens, or underscores")
	}
	if len(body) == 0 || len(body) > MaxResponseBytes {
		return result, errors.New("saved response is empty or exceeds 1 MiB")
	}
	if err := validateJSON(body); err != nil {
		return result, errors.New("saved response is malformed, too deeply nested, or has duplicate object keys")
	}
	if err := validateResponseFieldCasing(id, body); err != nil {
		result.Reason = "recognized response fields must use their documented casing"
		return result, nil
	}
	reject := func(reason string) (Check, error) {
		result.Accepted = false
		result.Reason = reason
		return result, nil
	}
	accept := func(identity, reason string) (Check, error) {
		result.Accepted = true
		result.Identity = identity
		result.Reason = reason
		return result, nil
	}

	switch id {
	case "birdeye":
		var v struct {
			Success *bool `json:"success"`
			Data    *struct {
				Address string   `json:"address"`
				Price   *float64 `json:"price"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &v); err != nil || v.Success == nil || !*v.Success || v.Data == nil || v.Data.Address == "" || v.Data.Price == nil || *v.Data.Price <= 0 {
			return reject("success, data.address, and positive data.price are required")
		}
		if v.Data.Address != mint {
			result.Identity = "mismatch"
			return reject("response address does not match requested mint")
		}
		return accept("verified", "documented overview shape and exact mint matched")
	case "dexscreener":
		var pairs []struct {
			Chain   string `json:"chainId"`
			Address string `json:"pairAddress"`
			Base    struct {
				Address string `json:"address"`
			} `json:"baseToken"`
			Price     string `json:"priceUsd"`
			Created   *int64 `json:"pairCreatedAt"`
			Liquidity *struct {
				USD *float64 `json:"usd"`
			} `json:"liquidity"`
			Volume map[string]*float64 `json:"volume"`
		}
		if err := json.Unmarshal(body, &pairs); err != nil || pairs == nil {
			return reject("response must be a pair array")
		}
		matchedBaseMint, matchedPairAddress := false, false
		for _, p := range pairs {
			if p.Chain != "solana" || p.Base.Address != mint {
				continue
			}
			matchedBaseMint = true
			if !validSolanaAddress(p.Address) {
				continue
			}
			matchedPairAddress = true
			if positiveDecimal(p.Price) && p.Created != nil && *p.Created > 0 && p.Liquidity != nil && p.Liquidity.USD != nil && *p.Liquidity.USD >= 0 && p.Volume["m5"] != nil && *p.Volume["m5"] >= 0 {
				return accept("verified", "Solana base mint and required pair fields matched")
			}
		}
		if matchedPairAddress {
			return reject("matching Solana base mint lacks required pair fields")
		}
		if matchedBaseMint {
			return reject("matching Solana base mint lacks a canonical pair address")
		}
		if len(pairs) > 0 {
			result.Identity = "mismatch"
		}
		return reject("no Solana base-token pair matched the requested mint")
	case "rugcheck":
		var v struct {
			Mint  json.RawMessage `json:"mint"`
			Token *struct {
				MintAuthority   json.RawMessage `json:"mintAuthority"`
				FreezeAuthority json.RawMessage `json:"freezeAuthority"`
				Supply          *float64        `json:"supply"`
			} `json:"token"`
			Risks   json.RawMessage `json:"risks"`
			Markets json.RawMessage `json:"markets"`
		}
		if err := json.Unmarshal(body, &v); err != nil || v.Token == nil || len(v.Risks) > 0 && !jsonArray(v.Risks) || len(v.Markets) > 0 && !jsonArray(v.Markets) {
			return reject("report shape is incomplete or malformed")
		}
		if v.Mint != nil {
			var echo string
			if err := json.Unmarshal(v.Mint, &echo); err != nil || echo == "" {
				return reject("report mint must be a nonempty string when present")
			}
			if echo != mint {
				result.Identity = "mismatch"
				return reject("report mint does not match requested mint")
			}
		}
		if v.Token.Supply == nil && v.Token.MintAuthority == nil && v.Token.FreezeAuthority == nil {
			return reject("report token requires supply or an authority field")
		}
		if v.Token.Supply != nil && (math.IsNaN(*v.Token.Supply) || math.IsInf(*v.Token.Supply, 0) || *v.Token.Supply < 0) {
			return reject("report token supply must be finite and nonnegative")
		}
		for _, raw := range []json.RawMessage{v.Token.MintAuthority, v.Token.FreezeAuthority} {
			if raw == nil || bytes.Equal(raw, []byte("null")) {
				continue
			}
			var authority string
			if err := json.Unmarshal(raw, &authority); err != nil || !validSolanaAddress(authority) {
				return reject("token authority must be null or a Solana address")
			}
		}
		return accept("not_proven", "report shape only; an optional mint echo does not establish identity or sellability")
	case "bubblemaps", "bubblemaps-metrics":
		var metrics bubblemapsMetrics
		responseName := "metrics"
		isMap := id == "bubblemaps"
		if isMap {
			responseName = "map"
			var v struct {
				Metadata *struct {
					Date string `json:"dt_update"`
					Time int64  `json:"ts_update"`
				} `json:"metadata"`
				Metrics bubblemapsMetrics `json:"metrics"`
			}
			if err := json.Unmarshal(body, &v); err != nil || v.Metadata == nil {
				return reject("map metadata and numeric metrics are required")
			}
			updated, err := time.Parse(time.RFC3339, v.Metadata.Date)
			if err != nil || v.Metadata.Time <= 0 || updated.Unix() != v.Metadata.Time {
				return reject("map dt_update and ts_update must identify the same positive Unix second")
			}
			metrics = v.Metrics
		} else if err := json.Unmarshal(body, &metrics); err != nil {
			return reject("metrics requires numeric supply_stats and scores")
		}
		stats := metrics.SupplyStats
		for _, share := range []*float64{stats.CEXs, stats.DEXs, stats.Contracts, stats.FreshWallets, stats.Top10Adjusted, stats.Bundles} {
			if share == nil || *share < 0 || *share > 1 {
				return reject(responseName + " supply_stats requires six fractions from 0 to 1")
			}
		}
		scores := metrics.Scores
		if scores.Gini == nil || *scores.Gini < 0 || *scores.Gini > 1 || scores.HHI == nil || *scores.HHI < 0 || *scores.HHI > 1 || scores.Nakamoto == nil {
			return reject(responseName + " requires a Gini index and HHI from 0 to 1 plus a Nakamoto coefficient")
		}
		if isMap && len(scores.Score) == 0 {
			return reject("map requires the bubblemaps_score field, which may be null")
		}
		if len(scores.Score) != 0 && !bytes.Equal(bytes.TrimSpace(scores.Score), []byte("null")) {
			var score float64
			if err := json.Unmarshal(scores.Score, &score); err != nil || math.IsNaN(score) || math.IsInf(score, 0) || score < 0 || score > 100 {
				return reject(responseName + " bubblemaps_score must be null or a finite number from 0 to 100")
			}
		}
		return accept("not_proven", responseName+" shape only; the response does not echo the requested mint")
	case "gmgn":
		var v struct {
			Code *int `json:"code"`
			Data *struct {
				Address string `json:"address"`
				Price   *struct {
					Price string `json:"price"`
				} `json:"price"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &v); err != nil || v.Code == nil || *v.Code != 0 || v.Data == nil || v.Data.Address == "" || v.Data.Price == nil {
			return reject("code 0, data.address, and data.price.price are required")
		}
		if !positiveDecimal(v.Data.Price.Price) {
			return reject("data.price.price must be a finite positive decimal string")
		}
		if v.Data.Address != mint {
			result.Identity = "mismatch"
			return reject("response address does not match requested mint")
		}
		return accept("verified", "read-only token response and exact mint matched")
	case "dextools":
		var v struct {
			Address string `json:"address"`
		}
		if err := json.Unmarshal(body, &v); err != nil || v.Address == "" {
			return reject("the documented v3 TokenDescription.address is required at the top level")
		}
		if v.Address != mint {
			result.Identity = "mismatch"
			return reject("response address does not match requested mint")
		}
		return accept("address_match", "v3 TokenDescription address matched; response does not echo or verify the requested chain")
	case "nansen":
		var v struct {
			Error json.RawMessage `json:"error"`
			Data  []struct {
				Chain   string   `json:"chain"`
				Address string   `json:"token_address"`
				Symbol  string   `json:"token_symbol"`
				Price   *float64 `json:"price_usd"`
			} `json:"data"`
			Pagination struct {
				Page    int `json:"page"`
				PerPage int `json:"per_page"`
			} `json:"pagination"`
		}
		if err := json.Unmarshal(body, &v); err != nil || hasResponseError(v.Error) || v.Data == nil {
			return reject("expected a successful screener response with a data array")
		}
		page := v.Pagination
		if page.Page < 1 || page.PerPage < 1 || page.PerPage > 1000 || len(v.Data) > page.PerPage {
			return reject("expected a positive page and per_page of 1 to 1000 covering the returned rows")
		}
		matched, priced := false, false
		for _, row := range v.Data {
			if row.Chain != "solana" || !validSolanaAddress(row.Address) || strings.TrimSpace(row.Symbol) == "" {
				return reject("each screener row requires chain solana, a valid token_address and a non-empty token_symbol")
			}
			if row.Address != mint {
				continue
			}
			matched = true
			priced = priced || row.Price != nil && *row.Price > 0
		}
		if priced {
			return accept("verified", "exact Solana token_address row matched")
		}
		if matched {
			return reject("matching Solana row lacks a positive price")
		}
		if len(v.Data) > 0 {
			result.Identity = "mismatch"
		}
		return reject("no Solana row matched the requested mint")
	case "dune":
		expected, err := strconv.ParseInt(queryID, 10, 64)
		if err != nil || expected < 1 {
			return result, errors.New("dune check requires a positive numeric query id")
		}
		var v struct {
			QueryID           *int64          `json:"query_id"`
			Error             json.RawMessage `json:"error"`
			State             string          `json:"state"`
			ExecutionFinished *bool           `json:"is_execution_finished"`
			Result            *struct {
				Rows     []json.RawMessage `json:"rows"`
				Metadata json.RawMessage   `json:"metadata"`
			} `json:"result"`
		}
		if err := json.Unmarshal(body, &v); err != nil || v.QueryID == nil || hasResponseError(v.Error) || v.ExecutionFinished == nil || !*v.ExecutionFinished || v.State != "QUERY_STATE_COMPLETED" || v.Result == nil || v.Result.Rows == nil {
			return reject("completed query envelope and result.rows array are required")
		}
		if *v.QueryID != expected {
			result.Identity = "mismatch"
			return reject("response query_id does not match requested query")
		}
		for _, row := range v.Result.Rows {
			if !jsonObject(row) {
				return reject("query rows must be objects")
			}
		}
		if v.Result.Metadata != nil {
			var metadata *struct {
				RowCount      json.RawMessage `json:"row_count"`
				TotalRowCount json.RawMessage `json:"total_row_count"`
			}
			if err := json.Unmarshal(v.Result.Metadata, &metadata); err != nil || metadata == nil {
				return reject("query metadata must be an object when present")
			}
			count := uint64(len(v.Result.Rows))
			if metadata.RowCount != nil {
				rows, err := strconv.ParseUint(string(metadata.RowCount), 10, 64)
				if err != nil || rows != count {
					return reject("query metadata row_count must be an unsigned integer equal to the saved page length")
				}
			}
			if metadata.TotalRowCount != nil {
				total, err := strconv.ParseUint(string(metadata.TotalRowCount), 10, 64)
				if err != nil || total < count {
					return reject("query metadata total_row_count must be an unsigned integer at least the saved page length")
				}
			}
		}
		return accept("verified", "completed query result and exact query_id matched; query rows are not token identity evidence")
	case "solana-rpc":
		var v struct {
			JSONRPC string          `json:"jsonrpc"`
			ID      int             `json:"id"`
			Error   json.RawMessage `json:"error"`
			Result  *struct {
				Context *struct {
					Slot *uint64 `json:"slot"`
				} `json:"context"`
				Value *struct {
					Owner      string          `json:"owner"`
					Lamports   *uint64         `json:"lamports"`
					Executable *bool           `json:"executable"`
					RentEpoch  *uint64         `json:"rentEpoch"`
					Space      *uint64         `json:"space"`
					Data       json.RawMessage `json:"data"`
				} `json:"value"`
			} `json:"result"`
		}
		if err := json.Unmarshal(body, &v); err != nil || v.JSONRPC != "2.0" || v.ID != accountInfoID || hasResponseError(v.Error) {
			return reject("expected a successful JSON-RPC response with the template request ID")
		}
		if v.Result == nil || v.Result.Context == nil || v.Result.Context.Slot == nil || *v.Result.Context.Slot == 0 {
			return reject("getAccountInfo requires a positive context.slot")
		}
		account := v.Result.Value
		if account == nil || !validSolanaAddress(account.Owner) || account.Lamports == nil || account.Executable == nil || account.RentEpoch == nil || !accountDataShape(account.Data, account.Space) {
			return reject("getAccountInfo requires a complete account wrapper")
		}
		return accept("not_proven", "account-info shape only; the response does not echo the queried pubkey")
	default:
		return result, errors.New("unknown provider; see apis list")
	}
}

func hasResponseError(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null"))
}

// https://solana.com/docs/rpc/http/getaccountinfo — jsonParsed can fall back
// to a base64 tuple. Neither representation echoes the requested pubkey.
func accountDataShape(raw json.RawMessage, space *uint64) bool {
	if jsonArray(raw) {
		var tuple []*string
		if json.Unmarshal(raw, &tuple) != nil || len(tuple) != 2 || tuple[0] == nil || tuple[1] == nil || *tuple[1] != "base64" {
			return false
		}
		decoded, err := base64.StdEncoding.DecodeString(*tuple[0])
		return err == nil && (space == nil || uint64(len(decoded)) == *space)
	}
	var envelope struct {
		Program string          `json:"program"`
		Parsed  json.RawMessage `json:"parsed"`
		Space   *uint64         `json:"space"`
	}
	if json.Unmarshal(raw, &envelope) != nil || strings.TrimSpace(envelope.Program) == "" || !jsonObject(envelope.Parsed) || envelope.Space == nil {
		return false
	}
	return space == nil || *envelope.Space == *space
}

func validSolanaAddress(address string) bool {
	if len(address) < 32 || len(address) > 44 {
		return false
	}
	key, err := solana.PublicKeyFromBase58(address)
	return err == nil && key.String() == address
}

func positiveDecimal(s string) bool {
	// This must be a JSON decimal literal, not a Go float literal (which also
	// permits non-finite values, hex floats, and numeric separators).
	if len(s) == 0 || s[0] < '0' || s[0] > '9' || !json.Valid([]byte(s)) {
		return false
	}
	n, err := strconv.ParseFloat(s, 64)
	return err == nil && n > 0 && !math.IsInf(n, 0)
}

func jsonObject(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) >= 2 && trimmed[0] == '{' && trimmed[len(trimmed)-1] == '}'
}

func jsonArray(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) >= 2 && trimmed[0] == '[' && trimmed[len(trimmed)-1] == ']'
}

type jsonFieldSchema struct {
	fields  map[string]jsonFieldSchema
	element *jsonFieldSchema
}

func jsonObjectFields(fields map[string]jsonFieldSchema) jsonFieldSchema {
	return jsonFieldSchema{fields: fields}
}

func jsonArrayElements(element jsonFieldSchema) jsonFieldSchema {
	return jsonFieldSchema{element: &element}
}

func validateResponseFieldCasing(provider string, raw []byte) error {
	schema, ok := responseFieldSchema(provider)
	if !ok {
		return nil
	}
	return validateJSONFieldCasing(raw, schema)
}

func responseFieldSchema(provider string) (jsonFieldSchema, bool) {
	leaf := jsonFieldSchema{}
	switch provider {
	case "birdeye":
		return jsonObjectFields(map[string]jsonFieldSchema{
			"success": leaf,
			"data": jsonObjectFields(map[string]jsonFieldSchema{
				"address": leaf,
				"price":   leaf,
			}),
		}), true
	case "dexscreener":
		return jsonArrayElements(jsonObjectFields(map[string]jsonFieldSchema{
			"chainId":     leaf,
			"pairAddress": leaf,
			"baseToken": jsonObjectFields(map[string]jsonFieldSchema{
				"address": leaf,
			}),
			"priceUsd":      leaf,
			"pairCreatedAt": leaf,
			"liquidity": jsonObjectFields(map[string]jsonFieldSchema{
				"usd": leaf,
			}),
			"volume": jsonObjectFields(map[string]jsonFieldSchema{
				"m5": leaf,
			}),
		})), true
	case "rugcheck":
		return jsonObjectFields(map[string]jsonFieldSchema{
			"mint": leaf,
			"token": jsonObjectFields(map[string]jsonFieldSchema{
				"mintAuthority":   leaf,
				"freezeAuthority": leaf,
				"supply":          leaf,
			}),
			"risks":   leaf,
			"markets": leaf,
		}), true
	case "bubblemaps", "bubblemaps-metrics":
		metrics := jsonObjectFields(map[string]jsonFieldSchema{
			"supply_stats": jsonObjectFields(map[string]jsonFieldSchema{
				"cexs":            leaf,
				"dexs":            leaf,
				"contracts":       leaf,
				"fresh_wallets":   leaf,
				"top_10_adjusted": leaf,
				"bundles":         leaf,
			}),
			"scores": jsonObjectFields(map[string]jsonFieldSchema{
				"gini_index":                 leaf,
				"herfindahl_hirschman_index": leaf,
				"nakamoto_coefficient":       leaf,
				"bubblemaps_score":           leaf,
			}),
		})
		if provider == "bubblemaps-metrics" {
			return metrics, true
		}
		return jsonObjectFields(map[string]jsonFieldSchema{
			"metadata": jsonObjectFields(map[string]jsonFieldSchema{
				"dt_update": leaf,
				"ts_update": leaf,
			}),
			"metrics": metrics,
		}), true
	case "gmgn":
		return jsonObjectFields(map[string]jsonFieldSchema{
			"code": leaf,
			"data": jsonObjectFields(map[string]jsonFieldSchema{
				"address": leaf,
				"price": jsonObjectFields(map[string]jsonFieldSchema{
					"price": leaf,
				}),
			}),
		}), true
	case "dextools":
		return jsonObjectFields(map[string]jsonFieldSchema{
			"address": leaf,
		}), true
	case "nansen":
		return jsonObjectFields(map[string]jsonFieldSchema{
			"error": jsonFieldSchema{},
			"data": jsonArrayElements(jsonObjectFields(map[string]jsonFieldSchema{
				"chain":         leaf,
				"token_address": leaf,
				"token_symbol":  leaf,
				"price_usd":     leaf,
			})),
			"pagination": jsonObjectFields(map[string]jsonFieldSchema{
				"page":     leaf,
				"per_page": leaf,
			}),
		}), true
	case "dune":
		return jsonObjectFields(map[string]jsonFieldSchema{
			"query_id":              leaf,
			"error":                 leaf,
			"state":                 leaf,
			"is_execution_finished": leaf,
			"result": jsonObjectFields(map[string]jsonFieldSchema{
				"rows": leaf,
				"metadata": jsonObjectFields(map[string]jsonFieldSchema{
					"row_count":       leaf,
					"total_row_count": leaf,
				}),
			}),
		}), true
	case "solana-rpc":
		return jsonObjectFields(map[string]jsonFieldSchema{
			"jsonrpc": leaf,
			"id":      leaf,
			"error":   leaf,
			"result": jsonObjectFields(map[string]jsonFieldSchema{
				"context": jsonObjectFields(map[string]jsonFieldSchema{
					"slot": leaf,
				}),
				"value": jsonObjectFields(map[string]jsonFieldSchema{
					"owner":      leaf,
					"lamports":   leaf,
					"executable": leaf,
					"rentEpoch":  leaf,
					"space":      leaf,
					"data": jsonFieldSchema{
						fields: map[string]jsonFieldSchema{
							"program": leaf,
							"parsed":  leaf,
							"space":   leaf,
						},
					},
				}),
			}),
		}), true
	default:
		return jsonFieldSchema{}, false
	}
}

func validateJSONFieldCasing(raw json.RawMessage, schema jsonFieldSchema) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil
	}
	switch trimmed[0] {
	case '{':
		if len(schema.fields) == 0 {
			return nil
		}
		var object map[string]json.RawMessage
		if err := json.Unmarshal(trimmed, &object); err != nil {
			return nil
		}
		folded := make(map[string]string, len(schema.fields))
		for expected := range schema.fields {
			folded[foldJSONName(expected)] = expected
		}
		for name, value := range object {
			child, exact := schema.fields[name]
			if !exact {
				if expected, ok := folded[foldJSONName(name)]; ok && expected != name {
					return errors.New("recognized response field uses incorrect casing")
				}
				continue
			}
			if err := validateJSONFieldCasing(value, child); err != nil {
				return err
			}
		}
	case '[':
		if schema.element == nil {
			return nil
		}
		var elements []json.RawMessage
		if err := json.Unmarshal(trimmed, &elements); err != nil {
			return nil
		}
		for _, element := range elements {
			if err := validateJSONFieldCasing(element, *schema.element); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateJSON(raw []byte) error {
	if !utf8.Valid(raw) || !json.Valid(raw) {
		return errors.New("invalid JSON")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := scanJSONValue(decoder, 0); err != nil {
		return err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return errors.New("trailing JSON")
	}
	return nil
}

func scanJSONValue(decoder *json.Decoder, depth int) error {
	if depth > 128 {
		return errors.New("JSON nesting exceeds 128")
	}
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		seen := make(map[string]struct{})
		for decoder.More() {
			nameToken, err := decoder.Token()
			if err != nil {
				return err
			}
			name, ok := nameToken.(string)
			if !ok {
				return errors.New("invalid object member")
			}
			// JSON object member names are strings, so keys that differ only
			// by case (for example, Dune row columns "Foo" and "foo") are
			// distinct members. Provider schemas enforce exact casing for
			// recognized fields separately; this scanner only rejects the
			// same decoded member name more than once.
			if _, exists := seen[name]; exists {
				return errors.New("duplicate object key")
			}
			seen[name] = struct{}{}
			if err := scanJSONValue(decoder, depth+1); err != nil {
				return err
			}
		}
		_, err := decoder.Token()
		return err
	case '[':
		for decoder.More() {
			if err := scanJSONValue(decoder, depth+1); err != nil {
				return err
			}
		}
		_, err := decoder.Token()
		return err
	default:
		return errors.New("unexpected delimiter")
	}
}

func foldJSONName(name string) string {
	var folded strings.Builder
	for _, r := range name {
		for {
			next := unicode.SimpleFold(r)
			if next <= r {
				folded.WriteRune(next)
				break
			}
			r = next
		}
	}
	return folded.String()
}
