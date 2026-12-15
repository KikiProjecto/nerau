package source

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/gagliardetto/solana-go"

	"nerau/internal/config"
	"nerau/internal/model"
)

// HTTPMarket is keyless. A rolling hourly average is never represented as
// the previous five-minute window. Baselines come from our own observations.
type HTTPMarket struct {
	api     *APIClient
	cfg     *config.Config
	mu      sync.Mutex
	history map[string][]volumeSample
	cache   map[string]marketSnapshot
	flights map[string]*marketFlight
	now     func() time.Time
}

// Analysis, promotion and position checks can share a fetch. Each owns its
// wait independently. The last departing waiter cancels and joins the fetch.
type marketFlight struct {
	waiters int
	cancel  context.CancelFunc
	done    chan struct{}
	result  marketSnapshot
	err     error
}

type volumeSample struct {
	at     time.Time
	volume float64
}
type marketSnapshot struct {
	at      time.Time
	metrics model.MarketMetrics
	paid    *bool
}

// SOLUSD reads the exact wrapped-SOL base mint through the same keyless market
// client and cache. A different base or a quote-side SOL match is insufficient.
func (h *HTTPMarket) SOLUSD(ctx context.Context) (*model.NativePrice, error) {
	snapshot, err := h.snapshot(ctx, solana.SolMint.String(), model.ChainSolana)
	if err != nil {
		return nil, err
	}
	quote := &model.NativePrice{USDPerSOL: snapshot.metrics.PriceUSD, ObservedAt: snapshot.at.Truncate(time.Microsecond)}
	if err := quote.Validate(h.clock(), config.NativePriceMaxAge); err != nil {
		return nil, err
	}
	return quote, nil
}

func (h *HTTPMarket) Metrics(ctx context.Context, token string, chain model.Chain) (*model.MarketMetrics, error) {
	snapshot, err := h.snapshot(ctx, token, chain)
	if err != nil {
		return nil, err
	}
	m := snapshot.metrics
	m.MarketCapUSD = copyNumber(m.MarketCapUSD)
	m.FDVUSD = copyNumber(m.FDVUSD)
	m.PrevVolumeUSD = copyNumber(m.PrevVolumeUSD)
	m.PriceChange5mPct = copyNumber(m.PriceChange5mPct)
	if m.Buys5m != nil {
		m.Buys5m = model.Ptr(*m.Buys5m)
	}
	if m.Sells5m != nil {
		m.Sells5m = model.Ptr(*m.Sells5m)
	}
	m.MetadataWarnings = append([]string(nil), m.MetadataWarnings...)
	return &m, nil
}

func copyNumber(value *float64) *float64 {
	if value == nil {
		return nil
	}
	return model.Ptr(*value)
}

func marketText(value string, limit int) (string, bool) {
	out := make([]rune, 0, min(len(value), limit))
	changed := false
	for _, r := range value {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || len(out) >= limit {
			changed = true
			continue
		}
		out = append(out, r)
	}
	return strings.TrimSpace(string(out)), changed
}

func (h *HTTPMarket) clock() time.Time {
	if h.now != nil {
		return h.now().UTC()
	}
	return time.Now().UTC()
}

func (h *HTTPMarket) snapshot(ctx context.Context, token string, chain model.Chain) (marketSnapshot, error) {
	if chain != model.ChainSolana {
		return marketSnapshot{}, fmt.Errorf("Solana is the only supported chain")
	}
	if h.api == nil || h.api.HTTP == nil || h.api.HTTP.Timeout <= 0 {
		return marketSnapshot{}, fmt.Errorf("%w: bounded market client required", model.ErrUnavailable)
	}
	key := string(chain) + ":" + token
	h.mu.Lock()
	if err := ctx.Err(); err != nil {
		h.mu.Unlock()
		return marketSnapshot{}, err
	}
	if cached, ok := h.cache[key]; ok {
		if age := h.clock().Sub(cached.at); age >= 0 && age < 5*time.Second {
			h.mu.Unlock()
			return cached, nil
		}
	}
	f := h.flights[key]
	if f == nil {
		if h.flights == nil {
			h.flights = make(map[string]*marketFlight)
		}
		// The provider budget starts once, including time in the pacing queue.
		request, cancel := context.WithTimeout(context.Background(), h.api.HTTP.Timeout)
		f = &marketFlight{cancel: cancel, done: make(chan struct{})}
		h.flights[key] = f
		go func() {
			f.result, f.err = h.fetch(request, token, chain)
			cancel()
			h.mu.Lock()
			if h.flights[key] == f {
				delete(h.flights, key)
			}
			close(f.done)
			h.mu.Unlock()
		}()
	}
	f.waiters++
	h.mu.Unlock()

	select {
	case <-f.done:
		if err := ctx.Err(); err != nil {
			return marketSnapshot{}, err
		}
		return f.result, f.err
	case <-ctx.Done():
		h.mu.Lock()
		f.waiters--
		last := f.waiters == 0
		if last && h.flights[key] == f {
			delete(h.flights, key)
			f.cancel()
		}
		h.mu.Unlock()
		if last {
			<-f.done
		}
		return marketSnapshot{}, ctx.Err()
	}
}

func (h *HTTPMarket) fetch(ctx context.Context, token string, chain model.Chain) (marketSnapshot, error) {
	endpoint := strings.TrimRight(h.cfg.APIs.DexScreener, "/") + "/tokens/v1/solana/" + url.PathEscape(token)
	type pair struct {
		Chain   string `json:"chainId"`
		Address string `json:"pairAddress"`
		Base    struct {
			Address string `json:"address"`
			Name    string `json:"name"`
			Symbol  string `json:"symbol"`
		} `json:"baseToken"`
		MarketCap    *float64 `json:"marketCap"`
		FDV          *float64 `json:"fdv"`
		Transactions map[string]struct {
			Buys  *int `json:"buys"`
			Sells *int `json:"sells"`
		} `json:"txns"`
		PriceChange map[string]*float64 `json:"priceChange"`
		Created     *int64              `json:"pairCreatedAt"`
		Price       *string             `json:"priceUsd"`
		Liquidity   *struct {
			USD *float64 `json:"usd"`
		} `json:"liquidity"`
		Volume map[string]*float64 `json:"volume"`
		Boosts *struct {
			Active *int `json:"active"`
		} `json:"boosts"`
	}
	var pairs []pair
	if err := h.api.getJSON(ctx, endpoint, nil, &pairs); err != nil {
		return marketSnapshot{}, fmt.Errorf("dexscreener: %w", err)
	}
	now := h.clock()
	var best *pair
	var oldest time.Time
	for i := range pairs {
		p := &pairs[i]
		// priceUsd is the base token's price. A quote-token match is insufficient.
		if p.Chain != string(chain) || p.Base.Address != token || p.Address == "" {
			continue
		}
		if p.Created != nil && *p.Created > 0 {
			created := time.UnixMilli(*p.Created).UTC()
			if !created.After(now) && (oldest.IsZero() || created.Before(oldest)) {
				oldest = created
			}
		}
		if p.Created == nil || *p.Created <= 0 || time.UnixMilli(*p.Created).After(now) || p.Price == nil || p.Liquidity == nil || p.Liquidity.USD == nil || p.Volume["m5"] == nil {
			continue
		}
		price, err := strconv.ParseFloat(*p.Price, 64)
		if err != nil || !model.Finite(price) || price <= 0 || !model.Finite(*p.Liquidity.USD) || *p.Liquidity.USD < 0 || !model.Finite(*p.Volume["m5"]) || *p.Volume["m5"] < 0 {
			continue
		}
		if best == nil || *p.Liquidity.USD > *best.Liquidity.USD || (*p.Liquidity.USD == *best.Liquidity.USD && p.Address < best.Address) {
			best = p
		}
	}
	if best == nil {
		return marketSnapshot{}, fmt.Errorf("%w: no complete Solana base-token market", model.ErrUnavailable)
	}
	price, _ := strconv.ParseFloat(*best.Price, 64)
	m := model.MarketMetrics{Token: token, Chain: chain, CreatedAt: oldest, PriceUSD: price, LiquidityUSD: *best.Liquidity.USD, Volume5mUSD: *best.Volume["m5"],
		Source: "dexscreener", SourceURL: "https://dexscreener.com/solana/" + url.PathEscape(best.Address), ObservedAt: now,
		PairAddress: best.Address, PairCreatedAt: time.UnixMilli(*best.Created).UTC(), AgeBasis: "oldest_returned_pool_lower_bound", LiquidityScope: "selected_pool"}
	var changedName, changedSymbol bool
	m.Name, changedName = marketText(best.Base.Name, 120)
	m.Symbol, changedSymbol = marketText(best.Base.Symbol, 32)
	if changedName || changedSymbol {
		m.MetadataWarnings = append(m.MetadataWarnings, "token metadata contained filtered control characters or exceeded display limits")
	}
	for _, field := range []struct {
		name   string
		input  *float64
		output **float64
	}{{"market cap", best.MarketCap, &m.MarketCapUSD}, {"FDV", best.FDV, &m.FDVUSD}} {
		if field.input != nil && model.Finite(*field.input) && *field.input > 0 {
			*field.output = copyNumber(field.input)
		}
	}
	if tx, ok := best.Transactions["m5"]; ok {
		if tx.Buys != nil && *tx.Buys >= 0 {
			m.Buys5m = model.Ptr(*tx.Buys)
		}
		if tx.Sells != nil && *tx.Sells >= 0 {
			m.Sells5m = model.Ptr(*tx.Sells)
		}
	}
	if change := best.PriceChange["m5"]; change != nil && model.Finite(*change) && *change >= -100 {
		m.PriceChange5mPct = copyNumber(change)
	}
	var paid *bool
	if best.Boosts != nil && best.Boosts.Active != nil && *best.Boosts.Active >= 0 {
		paid = model.Ptr(*best.Boosts.Active > 0)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	// A late response from an abandoned fetch must never overwrite its
	// replacement or enter the volume history. Cancellation takes this lock.
	if err := ctx.Err(); err != nil {
		return marketSnapshot{}, err
	}
	if h.history == nil {
		h.history = make(map[string][]volumeSample)
		h.cache = make(map[string]marketSnapshot)
	}
	if len(h.history) >= 4096 {
		h.history = make(map[string][]volumeSample)
		h.cache = make(map[string]marketSnapshot)
	}
	pairKey := token + ":" + best.Address
	previous := h.history[pairKey]
	kept := make([]volumeSample, 0, len(previous)+1)
	var baselineAt time.Time
	for _, sample := range previous {
		age := now.Sub(sample.at)
		if age < 0 || age > 6*time.Minute {
			continue
		}
		if age >= 5*time.Minute && sample.at.After(baselineAt) {
			m.PrevVolumeUSD = model.Ptr(sample.volume)
			baselineAt = sample.at
		}
		kept = append(kept, sample)
	}
	// Sample at most once per 15s, bounding history even under high traffic.
	if len(kept) == 0 || now.Sub(kept[len(kept)-1].at) >= 15*time.Second {
		kept = append(kept, volumeSample{now, m.Volume5mUSD})
	}
	h.history[pairKey] = kept
	snapshot := marketSnapshot{now, m, paid}
	h.cache[string(chain)+":"+token] = snapshot
	return snapshot, nil
}
