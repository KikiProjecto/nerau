// Package apicatalog contains inert request templates and saved-response
// contract checks. It never makes provider requests or loads credentials.
package apicatalog

import (
	"bytes"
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

// Catalog is in the order requested by the user, followed by additional
// documented providers and the existing public Solana RPC surface.
func Catalog() []Provider {
	return []Provider{
		{ID: "birdeye", Access: "Free plan requires an API key and has request/credit limits.", RuntimeUse: "Optional only; not in the keyless default.", IdentityPolicy: "Response echoes data.address.", Reference: "https://data.birdeye.so/docs/data-api/stats/get-defi-token-overview"},
		{ID: "dexscreener", Access: "Documented keyless public endpoint; rate-limited.", RuntimeUse: "Existing keyless market source.", IdentityPolicy: "Require exact Solana chain and base-token mint.", Reference: "https://docs.dexscreener.com/api/reference"},
		{ID: "rugcheck", Access: "Public report endpoint; omit paid refresh.", RuntimeUse: "Existing public security evidence; unknown fields stay unknown.", IdentityPolicy: "Report schema does not establish requested-mint identity.", Reference: "https://api.rugcheck.xyz/swagger/doc.json"},
		{ID: "bubblemaps", Access: "Requires X-ApiKey and credits; x402 is paid.", RuntimeUse: "Not enabled in the default source set.", IdentityPolicy: "Map response has no requested-mint echo; shape-only.", Reference: "https://docs.bubblemaps.io/data/api/tokens/map"},
		{ID: "gmgn", Access: "Requires an API key, including read-only requests.", RuntimeUse: "Optional read-only only; never on trading path.", IdentityPolicy: "Require exact data.address.", Reference: "https://docs.gmgn.ai/index/gmgn-agent-api"},
		{ID: "dextools", Access: "API key required; free-plan credits and rate limits apply.", RuntimeUse: "Not enabled in the keyless default.", IdentityPolicy: "The v3 response check reports an exact address match but cannot verify chain identity.", Reference: "https://api.dextools.io/v3/docs"},
		{ID: "nansen", Access: "Free plan requires a key and has finite credits; x402 is paid.", RuntimeUse: "Optional read-only screener; not in the keyless default.", IdentityPolicy: "Require exact solana/token_address row.", Reference: "https://docs.nansen.ai/api/token-god-mode/token-screener"},
		{ID: "dune", Access: "Requires API key; result retrieval is scoped and may consume credits.", RuntimeUse: "Optional analytics; does not execute SQL.", IdentityPolicy: "Require requested query_id and completed result envelope.", Reference: "https://dune.com/docs/api-reference/executions/endpoint/get-query-result"},
		{ID: "solana-rpc", Access: "Public mainnet endpoint is best-effort and may be rate-limited; configure an endpoint.", RuntimeUse: "Existing RPC evidence source.", IdentityPolicy: "getAccountInfo response does not echo queried pubkey; shape-only.", Reference: "https://solana.com/docs/rpc/http/getaccountinfo"},
	}
}

// BuildRequest returns an inert, printable request description. It never
// creates an HTTP client, resolves a credential, or sends the request.
func BuildRequest(provider, mint, queryID, clientID, chainID string, now time.Time) (Request, error) {
	id := strings.ToLower(provider)
	switch id {
	case "birdeye", "dexscreener", "rugcheck", "bubblemaps", "gmgn", "dextools", "solana-rpc":
		if !validMint(mint) {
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
	case "bubblemaps":
		return Request{Provider: "bubblemaps", Method: "GET", URL: "https://api.bubblemaps.io/v0/tokens/map/solana/" + url.PathEscape(mint), Headers: map[string]string{"X-ApiKey": "<set BUBBLEMAPS_API_KEY>"}, NetworkUsed: false}, nil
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
		return Request{Provider: "dextools", Method: "GET", URL: "https://public-api.dextools.io/v3/tokens/" + url.PathEscape(chainID) + "/" + url.PathEscape(mint), Headers: map[string]string{"X-API-Key": "<set DEXTOOLS_API_KEY>"}, NetworkUsed: false}, nil
	case "nansen":
		body, err := json.Marshal(struct {
			Chains     []string `json:"chains"`
			Timeframe  string   `json:"timeframe"`
			Pagination struct {
				Page    int `json:"page"`
				PerPage int `json:"per_page"`
			} `json:"pagination"`
		}{Chains: []string{"solana"}, Timeframe: "24h", Pagination: struct {
			Page    int `json:"page"`
			PerPage int `json:"per_page"`
		}{Page: 1, PerPage: 5}})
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
		}{JSONRPC: "2.0", ID: 1, Method: "getAccountInfo", Params: []any{mint, map[string]string{"encoding": "jsonParsed", "commitment": "confirmed"}}})
		if err != nil {
			return Request{}, errors.New("could not encode Solana RPC request")
		}
		return Request{Provider: "solana-rpc", Method: "POST", URL: "<configured SOLANA_RPC_URL>", Headers: map[string]string{"Content-Type": "application/json"}, Body: body, NetworkUsed: false}, nil
	default:
		return Request{}, errors.New("unknown provider; see apis list")
	}
}

// CheckResponse checks only saved response bytes and never contacts a service.
// "accepted" means the documented shape and any echoed identity matched; it
// does not mean that the data proves a token is safe or sellable.
func CheckResponse(provider, mint, queryID, chainID string, body []byte) (Check, error) {
	id := strings.ToLower(provider)
	result := Check{Provider: id, Identity: "not_proven", NetworkUsed: false}
	switch id {
	case "birdeye", "dexscreener", "rugcheck", "bubblemaps", "gmgn", "dextools", "nansen", "solana-rpc":
		if !validMint(mint) {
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
		for _, p := range pairs {
			if p.Chain != "solana" || p.Base.Address != mint {
				continue
			}
			result.Identity = "verified"
			if p.Address != "" && positiveDecimal(p.Price) && p.Created != nil && *p.Created > 0 && p.Liquidity != nil && p.Liquidity.USD != nil && *p.Liquidity.USD >= 0 && p.Volume["m5"] != nil && *p.Volume["m5"] >= 0 {
				return accept("verified", "Solana base mint and required pair fields matched")
			}
		}
		if result.Identity == "verified" {
			return reject("matching Solana base mint lacks required pair fields")
		}
		if len(pairs) > 0 {
			result.Identity = "mismatch"
		}
		return reject("no Solana base-token pair matched the requested mint")
	case "rugcheck":
		var v struct {
			Token   json.RawMessage `json:"token"`
			Risks   json.RawMessage `json:"risks"`
			Markets json.RawMessage `json:"markets"`
		}
		if err := json.Unmarshal(body, &v); err != nil || !jsonObject(v.Token) || len(v.Risks) > 0 && !jsonArray(v.Risks) || len(v.Markets) > 0 && !jsonArray(v.Markets) {
			return reject("report shape is incomplete or malformed")
		}
		return accept("not_proven", "report shape only; it does not echo the requested mint or prove sellability")
	case "bubblemaps":
		var v struct {
			Metadata *struct {
				Date string `json:"dt_update"`
				Time int64  `json:"ts_update"`
			} `json:"metadata"`
			Metrics *struct {
				SupplyStats json.RawMessage `json:"supply_stats"`
				Scores      json.RawMessage `json:"scores"`
			} `json:"metrics"`
		}
		if err := json.Unmarshal(body, &v); err != nil || v.Metadata == nil || v.Metadata.Date == "" || v.Metadata.Time <= 0 || v.Metrics == nil || !jsonObject(v.Metrics.SupplyStats) || !jsonObject(v.Metrics.Scores) {
			return reject("map metadata and metrics.supply_stats/metrics.scores objects are required")
		}
		return accept("not_proven", "map shape only; the response does not echo the requested mint")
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
			Data []struct {
				Chain   string   `json:"chain"`
				Address string   `json:"token_address"`
				Price   *float64 `json:"price_usd"`
			} `json:"data"`
			Pagination json.RawMessage `json:"pagination"`
		}
		if err := json.Unmarshal(body, &v); err != nil || v.Data == nil || !jsonObject(v.Pagination) {
			return reject("data array and pagination object are required")
		}
		for _, row := range v.Data {
			if row.Chain != "solana" || row.Address != mint {
				continue
			}
			result.Identity = "verified"
			if row.Price != nil && *row.Price > 0 {
				return accept("verified", "exact Solana token_address row matched")
			}
		}
		if result.Identity == "verified" {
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
			QueryID           json.RawMessage `json:"query_id"`
			State             string          `json:"state"`
			ExecutionFinished *bool           `json:"is_execution_finished"`
			Result            *struct {
				Rows json.RawMessage `json:"rows"`
			} `json:"result"`
		}
		if err := json.Unmarshal(body, &v); err != nil || v.QueryID == nil || v.ExecutionFinished == nil || !*v.ExecutionFinished || v.State != "QUERY_STATE_COMPLETED" || v.Result == nil || !jsonArray(v.Result.Rows) {
			return reject("completed query envelope and result.rows array are required")
		}
		var got int64
		if err := json.Unmarshal(v.QueryID, &got); err != nil || got != expected {
			result.Identity = "mismatch"
			return reject("response query_id does not match requested query")
		}
		return accept("verified", "completed query result and exact query_id matched; query rows are not token identity evidence")
	case "solana-rpc":
		var v struct {
			JSONRPC string          `json:"jsonrpc"`
			Error   json.RawMessage `json:"error"`
			Result  *struct {
				Context *struct {
					Slot *uint64 `json:"slot"`
				} `json:"context"`
				Value json.RawMessage `json:"value"`
			} `json:"result"`
		}
		if err := json.Unmarshal(body, &v); err != nil || v.JSONRPC != "2.0" || hasRPCError(v.Error) || v.Result == nil || v.Result.Context == nil || v.Result.Context.Slot == nil || *v.Result.Context.Slot == 0 || !jsonObject(v.Result.Value) {
			return reject("getAccountInfo result, context.slot, and account object are required")
		}
		return accept("not_proven", "account-info shape only; the response does not echo the queried pubkey")
	default:
		return result, errors.New("unknown provider; see apis list")
	}
}

func hasRPCError(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null"))
}

func validMint(mint string) bool {
	if len(mint) < 32 || len(mint) > 44 {
		return false
	}
	key, err := solana.PublicKeyFromBase58(mint)
	return err == nil && key.String() == mint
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
			folded := foldJSONName(name)
			if _, exists := seen[folded]; exists {
				return errors.New("duplicate object key")
			}
			seen[folded] = struct{}{}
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
