// Package engine implements Module 1's trigger, Module 2's parallel
// four-pillar analysis, and Module 3's confidence scoring.
package engine

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"nerau/internal/config"
	"nerau/internal/model"
	"nerau/internal/source"
	"nerau/internal/store"
)

// Score weights from nerau.md Module 3. They sum to 100.
const (
	ScoreKOLs     = 30
	ScoreVolume   = 20
	ScoreBubbles  = 30
	ScoreVirality = 20
)

// Engine turns a stream of KOL buy events into scored trade signals.
type Engine struct {
	cfg      *config.Config
	state    *store.Redis
	market   source.MarketSource
	security source.SecuritySource
	bubble   source.BubbleSource
	virality source.ViralitySource

	// inflight debounces concurrent analyses of the same token.
	// ponytail: in-process only; move to a Redis SETNX lock if nerau ever runs
	// more than one analysis instance.
	mu       sync.Mutex
	inflight map[string]time.Time
}

// New wires the engine to its data sources.
func New(cfg *config.Config, state *store.Redis, m source.MarketSource, s source.SecuritySource, b source.BubbleSource, v source.ViralitySource) *Engine {
	return &Engine{
		cfg:      cfg,
		state:    state,
		market:   m,
		security: s,
		bubble:   b,
		virality: v,
		inflight: make(map[string]time.Time),
	}
}

// HandleBuy records a detection and, when the KOL trigger fires, runs the
// full analysis. It returns a non-nil signal only when a token is scored.
func (e *Engine) HandleBuy(ctx context.Context, ev model.BuyEvent, settings model.Settings) (*model.Signal, error) {
	fresh, err := e.state.RecordBuy(ctx, ev)
	if err != nil {
		return nil, err
	}
	if !fresh {
		return nil, nil // duplicate signature, already counted
	}

	minKOLs := e.cfg.Limits.MinKOLs
	if settings.MinKOLs > 0 {
		minKOLs = settings.MinKOLs
	}
	window := time.Duration(e.cfg.Limits.WindowSeconds) * time.Second
	count, err := e.state.KOLCount(ctx, ev.Token, window, ev.At)
	if err != nil {
		return nil, err
	}
	if count < int64(minKOLs) {
		return nil, nil
	}
	if !e.claim(ev.Token, ev.At) {
		return nil, nil // analysed within the cooldown window
	}

	sig, err := e.Analyze(ctx, ev.Token, ev.Chain, int(count), settings)
	if err != nil {
		return nil, err
	}
	if err := e.state.CacheSignal(ctx, *sig); err != nil {
		return nil, err
	}
	return sig, nil
}

// claim returns false while the token is inside its cooldown, so a steady
// stream of KOL buys does not re-analyse (and re-buy) the same token on every
// event. The timestamp is kept, not deleted, so the cooldown outlives the
// analysis goroutine.
func (e *Engine) claim(token string, now time.Time) bool {
	const cooldown = 30 * time.Second
	e.mu.Lock()
	defer e.mu.Unlock()
	if last, ok := e.inflight[token]; ok {
		if now.Sub(last) < cooldown {
			return false
		}
	} else if len(e.inflight) > 4096 { // prune so the map cannot grow forever
		for t, at := range e.inflight {
			if now.Sub(at) > time.Hour {
				delete(e.inflight, t)
			}
		}
	}
	e.inflight[token] = now
	return true
}

// Analyze runs all four pillars concurrently. The first failing pillar
// cancels the rest so the engine stops spending time and bandwidth.
func (e *Engine) Analyze(ctx context.Context, token string, chain model.Chain, kolCount int, settings model.Settings) (*model.Signal, error) {
	started := time.Now()
	limits := e.cfg.Limits
	if settings.MinKOLs > 0 {
		limits.MinKOLs = settings.MinKOLs
	}
	maxAge := time.Duration(limits.MaxTokenAgeMin) * time.Minute
	if settings.MaxTokenAgeMin > 0 {
		maxAge = time.Duration(settings.MaxTokenAgeMin) * time.Minute
	}
	g, gctx := errgroup.WithContext(ctx)

	var (
		mu      sync.Mutex
		reasons []string
		market  model.MarketMetrics
		sec     model.SecurityReport
		bub     model.BubbleReport
		vir     model.ViralityReport
	)

	addReason := func(format string, args ...any) {
		mu.Lock()
		reasons = append(reasons, fmt.Sprintf(format, args...))
		mu.Unlock()
	}

	g.Go(func() error {
		m, err := e.market.Metrics(gctx, token, chain)
		if err != nil {
			return fmt.Errorf("market: %w", err)
		}
		if err := e.gateMarket(m, time.Now(), maxAge); err != nil {
			return err
		}
		mu.Lock()
		market = *m
		mu.Unlock()
		addReason("liq $%.0f, vol5m $%.0f (+%.0f%%), age %s",
			m.LiquidityUSD, m.Volume5mUSD, m.VolumeSurgePct(), m.Age(time.Now()).Round(time.Minute))
		return nil
	})

	g.Go(func() error {
		s, err := e.security.Check(gctx, token, chain)
		if err != nil {
			return fmt.Errorf("security: %w", err)
		}
		if err := e.gateSecurity(s); err != nil {
			return err
		}
		mu.Lock()
		sec = *s
		mu.Unlock()
		addReason("mint/freeze revoked, no honeypot, tax %.1f%%/%.1f%%", s.BuyTaxPct, s.SellTaxPct)
		return nil
	})

	g.Go(func() error {
		b, err := e.bubble.Analyze(gctx, token, chain)
		if err != nil {
			return fmt.Errorf("bubble: %w", err)
		}
		if err := e.gateBubble(b); err != nil {
			return err
		}
		mu.Lock()
		bub = *b
		mu.Unlock()
		addReason("top10 %.1f%%, insiders %.1f%%, biggest cluster %.1f%%", b.Top10Pct, b.InsiderPct, b.MaxClusterPct)
		return nil
	})

	g.Go(func() error {
		v, err := e.virality.Signal(gctx, token, chain)
		if err != nil {
			return fmt.Errorf("virality: %w", err)
		}
		if err := e.gateVirality(v); err != nil {
			return err
		}
		mu.Lock()
		vir = *v
		mu.Unlock()
		addReason("%d CA mentions/15m, dexscreener paid=%t", v.Mentions15m, v.DexPaid)
		return nil
	})

	if err := g.Wait(); err != nil {
		return &model.Signal{
			Token:      token,
			Chain:      chain,
			Score:      0,
			Approved:   false,
			Reasons:    append([]string{err.Error()}, reasons...),
			KOLCount:   kolCount,
			DetectedAt: started,
			DecidedAt:  time.Now(),
		}, nil
	}

	score := Score(kolCount, market, bub, vir, limits)
	reasons = append(reasons, fmt.Sprintf("%d KOL wallets in %ds", kolCount, e.cfg.Limits.WindowSeconds))

	return &model.Signal{
		Token:      token,
		Chain:      chain,
		Score:      score,
		Approved:   score >= e.cfg.Limits.MinScore,
		Reasons:    reasons,
		KOLCount:   kolCount,
		Market:     &market,
		Security:   &sec,
		Bubble:     &bub,
		Virality:   &vir,
		DetectedAt: started,
		DecidedAt:  time.Now(),
	}, nil
}

// Score applies the Module 3 weights: KOLs +30, volume surge +20,
// clean distribution +30, virality +20.
func Score(kolCount int, m model.MarketMetrics, b model.BubbleReport, v model.ViralityReport, l config.Limits) int {
	total := 0
	if kolCount >= l.MinKOLs {
		total += ScoreKOLs
	}
	if m.VolumeSurgePct() >= l.VolumeSurgePct {
		total += ScoreVolume
	}
	if b.MaxClusterPct <= l.MaxClusterPct && b.Top10Pct <= l.MaxTop10Pct && b.InsiderPct <= l.MaxInsiderPct {
		total += ScoreBubbles
	}
	if v.DexPaid || v.Mentions15m >= l.MinMentions15m {
		total += ScoreVirality
	}
	return total
}

func (e *Engine) gateMarket(m *model.MarketMetrics, now time.Time, maxAge time.Duration) error {
	l := e.cfg.Limits
	if m.PriceUSD <= 0 {
		return fmt.Errorf("market: no price available")
	}
	if age := m.Age(now); age > maxAge {
		return fmt.Errorf("market: token too old (%s > %s)", age.Round(time.Minute), maxAge)
	}
	if m.LiquidityUSD < l.MinLiquidityUSD {
		return fmt.Errorf("market: liquidity $%.0f below $%.0f", m.LiquidityUSD, l.MinLiquidityUSD)
	}
	if m.Volume5mUSD < l.MinVolume5mUSD {
		return fmt.Errorf("market: 5m volume $%.0f below $%.0f", m.Volume5mUSD, l.MinVolume5mUSD)
	}
	return nil
}

func (e *Engine) gateSecurity(s *model.SecurityReport) error {
	l := e.cfg.Limits
	switch {
	case !s.MintRevoked:
		return fmt.Errorf("security: mint authority still live")
	case !s.FreezeRevoked:
		return fmt.Errorf("security: freeze authority still live")
	case s.Honeypot:
		return fmt.Errorf("security: honeypot detected")
	case s.BuyTaxPct > l.MaxTaxPct || s.SellTaxPct > l.MaxTaxPct:
		return fmt.Errorf("security: tax %.1f%%/%.1f%% above %.1f%%", s.BuyTaxPct, s.SellTaxPct, l.MaxTaxPct)
	case s.LPLockedPct < l.MinLPLockedPct:
		return fmt.Errorf("security: LP only %.1f%% locked (need %.1f%%)", s.LPLockedPct, l.MinLPLockedPct)
	case s.DevHoldPct == nil:
		return fmt.Errorf("security: dev holding unavailable")
	case *s.DevHoldPct > l.MaxDevHoldPct:
		return fmt.Errorf("security: dev holds %.1f%% (max %.1f%%)", *s.DevHoldPct, l.MaxDevHoldPct)
	}
	return nil
}

func (e *Engine) gateBubble(b *model.BubbleReport) error {
	l := e.cfg.Limits
	switch {
	case b.MaxClusterPct > l.MaxClusterPct:
		return fmt.Errorf("bubble: linked cluster holds %.1f%% (max %.1f%%)", b.MaxClusterPct, l.MaxClusterPct)
	case b.Top10Pct > l.MaxTop10Pct:
		return fmt.Errorf("bubble: top10 holds %.1f%% (max %.1f%%)", b.Top10Pct, l.MaxTop10Pct)
	case b.InsiderPct > l.MaxInsiderPct:
		return fmt.Errorf("bubble: insiders hold %.1f%% (max %.1f%%)", b.InsiderPct, l.MaxInsiderPct)
	}
	return nil
}

func (e *Engine) gateVirality(v *model.ViralityReport) error {
	if v.Mentions15m < e.cfg.Limits.MinMentions15m {
		return fmt.Errorf("virality: %d mentions/15m below %d", v.Mentions15m, e.cfg.Limits.MinMentions15m)
	}
	return nil
}
