package source

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"nerau/internal/config"
	"nerau/internal/model"
)

// APIClient is one shared HTTP client for every provider, so connection
// reuse and the timeout budget are controlled in a single place.
type APIClient struct {
	HTTP *http.Client
}

// NewAPIClient builds the shared client used by the live providers.
func NewAPIClient(timeout time.Duration) *APIClient {
	return &APIClient{HTTP: &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			MaxIdleConns:        128,
			MaxIdleConnsPerHost: 32,
			IdleConnTimeout:     90 * time.Second,
			ForceAttemptHTTP2:   true,
		},
	}}
}

// getJSON performs a GET and decodes the body into out.
func (c *APIClient) getJSON(ctx context.Context, rawURL string, headers map[string]string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		if v != "" {
			req.Header.Set(k, v)
		}
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode/100 != 2 {
		return fmt.Errorf("GET %s: HTTP %d", redact(rawURL), res.StatusCode)
	}
	return decodeJSONBody(res.Body, out)
}

// postJSON sends a bounded JSON request and decodes a bounded JSON response.
// Transport errors intentionally omit their underlying text because it may
// contain credentials embedded in a provider URL.
func (c *APIClient) postJSON(ctx context.Context, rawURL string, headers map[string]string, body, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("encode JSON request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, rawURL, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create POST request: invalid URL")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		if v != "" {
			req.Header.Set(k, v)
		}
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("POST request failed")
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode/100 != 2 {
		return fmt.Errorf("POST request: HTTP %d", res.StatusCode)
	}
	return decodeJSONBody(res.Body, out)
}

func decodeJSONBody(body io.Reader, out any) error {
	const maxResponseBytes = 1 << 20
	data, err := io.ReadAll(io.LimitReader(body, maxResponseBytes+1))
	if err != nil {
		return fmt.Errorf("read JSON response: %w", err)
	}
	if len(data) > maxResponseBytes {
		return fmt.Errorf("JSON response exceeds %d bytes", maxResponseBytes)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(out); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return fmt.Errorf("response contains trailing JSON")
		}
		return fmt.Errorf("response contains trailing data")
	}
	return nil
}

// redact strips query strings so keys never reach the logs.
func redact(rawURL string) string {
	if u, err := url.Parse(rawURL); err == nil {
		return u.Scheme + "://" + u.Host + u.Path
	}
	return rawURL
}

// ---------------------------------------------------------------------------
// Pillar 1 — market metrics.
//
// NOTE: field mappings below follow the providers' documented shapes but have
// not been exercised against a live key in this build. Confirm each field
// against current provider docs before running with USE_MOCK_SOURCES=false.
// ---------------------------------------------------------------------------

// HTTPMarket reads price, liquidity and volume from Birdeye, falling back to
// DexScreener (keyless) when no Birdeye key is configured.
type HTTPMarket struct {
	api *APIClient
	cfg *config.Config
}

// Metrics implements MarketSource.
func (h *HTTPMarket) Metrics(ctx context.Context, token string, chain model.Chain) (*model.MarketMetrics, error) {
	if h.cfg.APIs.BirdeyeKey != "" {
		if m, err := h.birdeye(ctx, token, chain); err == nil {
			return m, nil
		}
	}
	return h.dexScreener(ctx, token, chain)
}

func (h *HTTPMarket) birdeye(ctx context.Context, token string, chain model.Chain) (*model.MarketMetrics, error) {
	endpoint := "https://public-api.birdeye.so/defi/token_overview?address=" + url.QueryEscape(token)
	var body struct {
		Data struct {
			CreationTime int64   `json:"creationTime"`
			Liquidity    float64 `json:"liquidity"`
			Volume5m     float64 `json:"v5mUSD"`
			Volume5mPrev float64 `json:"v5mUSDPrev"`
			Price        float64 `json:"price"`
		} `json:"data"`
	}
	headers := map[string]string{
		"X-API-KEY": h.cfg.APIs.BirdeyeKey,
		"x-chain":   string(chain),
	}
	if err := h.api.getJSON(ctx, endpoint, headers, &body); err != nil {
		return nil, fmt.Errorf("birdeye: %w", err)
	}
	if body.Data.CreationTime == 0 && body.Data.Liquidity == 0 {
		return nil, fmt.Errorf("birdeye: unexpected response shape for %s", token)
	}
	return &model.MarketMetrics{
		Token:         token,
		Chain:         chain,
		CreatedAt:     time.Unix(body.Data.CreationTime, 0).UTC(),
		LiquidityUSD:  body.Data.Liquidity,
		Volume5mUSD:   body.Data.Volume5m,
		PrevVolumeUSD: body.Data.Volume5mPrev,
		PriceUSD:      body.Data.Price,
	}, nil
}

func (h *HTTPMarket) dexScreener(ctx context.Context, token string, chain model.Chain) (*model.MarketMetrics, error) {
	endpoint := strings.TrimRight(h.cfg.APIs.DexScreener, "/") + "/latest/dex/tokens/" + url.PathEscape(token)
	var body struct {
		Pairs []struct {
			ChainID     string `json:"chainId"`
			PairCreated int64  `json:"pairCreatedAt"`
			PriceUSD    string `json:"priceUsd"`
			Liquidity   struct {
				USD float64 `json:"usd"`
			} `json:"liquidity"`
			Volume struct {
				M5 float64 `json:"m5"`
				H1 float64 `json:"h1"`
			} `json:"volume"`
		} `json:"pairs"`
	}
	if err := h.api.getJSON(ctx, endpoint, nil, &body); err != nil {
		return nil, fmt.Errorf("dexscreener: %w", err)
	}
	if len(body.Pairs) == 0 {
		return nil, fmt.Errorf("dexscreener: no pairs for %s", token)
	}
	best := body.Pairs[0]
	for _, p := range body.Pairs[1:] {
		if p.Liquidity.USD > best.Liquidity.USD {
			best = p
		}
	}
	price, _ := strconv.ParseFloat(best.PriceUSD, 64)
	// DexScreener exposes 5m volume but no previous 5m window, so the surge
	// is measured against the 1h average per 5m slot.
	prev := best.Volume.H1 / 12
	return &model.MarketMetrics{
		Token:         token,
		Chain:         chain,
		CreatedAt:     time.UnixMilli(best.PairCreated).UTC(),
		LiquidityUSD:  best.Liquidity.USD,
		Volume5mUSD:   best.Volume.M5,
		PrevVolumeUSD: prev,
		PriceUSD:      price,
	}, nil
}

// ---------------------------------------------------------------------------
// Pillar 2 — contract security.
// ---------------------------------------------------------------------------

// HTTPSecurity queries RugCheck for authority, tax and LP state.
type HTTPSecurity struct {
	api *APIClient
	cfg *config.Config
}

// Check implements SecuritySource.
func (h *HTTPSecurity) Check(ctx context.Context, token string, _ model.Chain) (*model.SecurityReport, error) {
	endpoint := strings.TrimRight(h.cfg.APIs.RugCheck, "/") + "/v1/tokens/" + url.PathEscape(token) + "/report"
	var body struct {
		Token struct {
			MintAuthority   json.RawMessage `json:"mintAuthority"`
			FreezeAuthority json.RawMessage `json:"freezeAuthority"`
			Supply          float64         `json:"supply"`
		} `json:"token"`
		Creator        string  `json:"creator"`
		CreatorBalance float64 `json:"creatorBalance"`
		Risks          []struct {
			Name        string `json:"name"`
			Level       string `json:"level"`
			Description string `json:"description"`
		} `json:"risks"`
		Markets []struct {
			LP struct {
				LPLockedPct float64 `json:"lpLockedPct"`
			} `json:"lp"`
		} `json:"markets"`
	}
	if err := h.api.getJSON(ctx, endpoint, nil, &body); err != nil {
		return nil, fmt.Errorf("rugcheck: %w", err)
	}

	r := &model.SecurityReport{
		MintRevoked:   authorityRevoked(body.Token.MintAuthority),
		FreezeRevoked: authorityRevoked(body.Token.FreezeAuthority),
	}
	// RugCheck reports both values as raw base units, so their ratio is the
	// creator's share. Leave it nil when either side is missing.
	if body.Creator != "" && body.Token.Supply > 0 && body.CreatorBalance >= 0 {
		share := body.CreatorBalance / body.Token.Supply * 100
		r.DevHoldPct = &share
	}
	if len(body.Markets) > 0 {
		best := body.Markets[0].LP.LPLockedPct
		for _, m := range body.Markets[1:] {
			if m.LP.LPLockedPct > best {
				best = m.LP.LPLockedPct
			}
		}
		r.LPLockedPct = best
	}
	for _, risk := range body.Risks {
		lower := strings.ToLower(risk.Name + " " + risk.Description)
		switch {
		case strings.Contains(lower, "honeypot"):
			r.Honeypot = true
		case strings.Contains(lower, "freeze authority"):
			r.FreezeRevoked = false
		case strings.Contains(lower, "mint authority"):
			r.MintRevoked = false
		}
		if pct, ok := percentInText(risk.Description); ok {
			if strings.Contains(lower, "sell") {
				r.SellTaxPct = pct
			} else if strings.Contains(lower, "buy") {
				r.BuyTaxPct = pct
			}
		}
	}
	return r, nil
}

// authorityRevoked accepts only an explicit null or empty authority. A missing
// field means the provider did not answer; that must fail the gate closed
// instead of reading as a revoked authority.
func authorityRevoked(raw json.RawMessage) bool {
	if len(raw) == 0 {
		return false
	}
	var authority *string
	if err := json.Unmarshal(raw, &authority); err != nil {
		return false
	}
	return authority == nil || *authority == ""
}

// percentInText extracts the first "12.5%" style value from a string.
func percentInText(s string) (float64, bool) {
	i := strings.IndexByte(s, '%')
	if i <= 0 {
		return 0, false
	}
	start := i - 1
	for start >= 0 && (s[start] == '.' || (s[start] >= '0' && s[start] <= '9')) {
		start--
	}
	v, err := strconv.ParseFloat(s[start+1:i], 64)
	return v, err == nil
}

// ---------------------------------------------------------------------------
// Pillar 3 — holder distribution.
// ---------------------------------------------------------------------------

// HTTPBubble queries Bubblemaps for holder clusters.
type HTTPBubble struct {
	api *APIClient
	cfg *config.Config
}

// Analyze implements BubbleSource.
func (h *HTTPBubble) Analyze(ctx context.Context, token string, chain model.Chain) (*model.BubbleReport, error) {
	endpoint := "https://api-legacy.bubblemaps.io/map-data?chain=" + url.QueryEscape(string(chain)) + "&token=" + url.QueryEscape(token)
	var body struct {
		Nodes []struct {
			Percentage float64 `json:"percentage"`
			IsContract bool    `json:"is_contract"`
			ClusterID  int     `json:"cluster_id"`
		} `json:"nodes"`
		Clusters []struct {
			ID         int     `json:"id"`
			Percentage float64 `json:"percentage"`
		} `json:"clusters"`
	}
	headers := map[string]string{"X-API-KEY": h.cfg.APIs.BubbleMapsKey}
	if err := h.api.getJSON(ctx, endpoint, headers, &body); err != nil {
		return nil, fmt.Errorf("bubblemaps: %w", err)
	}
	if len(body.Nodes) == 0 {
		return nil, fmt.Errorf("bubblemaps: no holder data")
	}

	r := &model.BubbleReport{ClusterCount: len(body.Clusters)}
	for _, c := range body.Clusters {
		if c.Percentage > r.MaxClusterPct {
			r.MaxClusterPct = c.Percentage
		}
	}
	// Top-10 concentration is the sum of the ten largest non-contract holders.
	largest := make([]float64, 0, len(body.Nodes))
	for _, n := range body.Nodes {
		if n.IsContract {
			continue
		}
		largest = append(largest, n.Percentage)
	}
	sortDesc(largest)
	for i, p := range largest {
		if i == 10 {
			break
		}
		r.Top10Pct += p
	}
	// Insiders are the share of every holder that sits in a linked cluster.
	for _, n := range body.Nodes {
		if n.ClusterID != 0 {
			r.InsiderPct += n.Percentage
		}
	}
	return r, nil
}

func sortDesc(v []float64) {
	for i := 1; i < len(v); i++ {
		for j := i; j > 0 && v[j] > v[j-1]; j-- {
			v[j], v[j-1] = v[j-1], v[j]
		}
	}
}

// ---------------------------------------------------------------------------
// Pillar 4 — virality.
// ---------------------------------------------------------------------------

// HTTPVirality counts recent contract-address mentions on X.
type HTTPVirality struct {
	api *APIClient
	cfg *config.Config
}

// Signal implements ViralitySource.
func (h *HTTPVirality) Signal(ctx context.Context, token string, chain model.Chain) (*model.ViralityReport, error) {
	since := time.Now().Add(-15 * time.Minute).UTC().Format(time.RFC3339)
	endpoint := "https://api.x.com/2/tweets/counts/recent?query=" + url.QueryEscape(token) +
		"&start_time=" + url.QueryEscape(since) + "&granularity=minute"
	var body struct {
		Data []struct {
			TweetCount int `json:"tweet_count"`
		} `json:"data"`
	}
	headers := map[string]string{"Authorization": "Bearer " + h.cfg.APIs.XBearer}
	if err := h.api.getJSON(ctx, endpoint, headers, &body); err != nil {
		return nil, fmt.Errorf("x api: %w", err)
	}
	r := &model.ViralityReport{}
	for _, d := range body.Data {
		r.Mentions15m += d.TweetCount
	}
	r.DexPaid = h.dexBoostPaid(ctx, token, chain)
	return r, nil
}

func (h *HTTPVirality) dexBoostPaid(ctx context.Context, token string, chain model.Chain) bool {
	endpoint := strings.TrimRight(h.cfg.APIs.DexScreener, "/") + "/latest/dex/tokens/" + url.PathEscape(token)
	var body struct {
		Pairs []struct {
			Boosts struct {
				Active int `json:"active"`
			} `json:"boosts"`
		} `json:"pairs"`
	}
	if err := h.api.getJSON(ctx, endpoint, nil, &body); err != nil {
		return false
	}
	for _, p := range body.Pairs {
		if p.Boosts.Active > 0 {
			return true
		}
	}
	return false
}
