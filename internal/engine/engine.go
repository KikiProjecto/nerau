// Package engine implements Module 1's trigger, Module 2's parallel
// four-pillar analysis, and Module 3's confidence scoring.
package engine

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"nerau/internal/ai"
	"nerau/internal/config"
	"nerau/internal/model"
	"nerau/internal/source"
)

// Score weights from nerau.md Module 3. They sum to 100.
const (
	ScoreKOLs     = 30
	ScoreVolume   = 20
	ScoreBubbles  = 30
	ScoreVirality = 20
)

type hotState interface {
	RecordBuy(context.Context, model.BuyEvent) (bool, error)
	KOLCount(context.Context, string, time.Duration, time.Time) (int64, error)
	CacheSignal(context.Context, model.Signal) error
}

// Engine turns a stream of KOL buy events into scored trade signals.
type Engine struct {
	cfg      *config.Config
	state    hotState
	market   source.MarketSource
	security source.SecuritySource
	bubble   source.BubbleSource
	virality source.ViralitySource
	advisor  ai.Advisor

	// inflight debounces concurrent analyses of the same token.
	// ponytail: in-process only; move to a Redis SETNX lock if nerau ever runs
	// more than one analysis instance.
	mu       sync.Mutex
	inflight map[string]time.Time
}

// New wires the engine to its data sources.
func New(cfg *config.Config, state hotState, m source.MarketSource, s source.SecuritySource, b source.BubbleSource, v source.ViralitySource, advisors ...ai.Advisor) *Engine {
	var advisor ai.Advisor
	if len(advisors) > 0 {
		advisor = advisors[0]
	}
	return &Engine{
		cfg:      cfg,
		state:    state,
		market:   m,
		security: s,
		bubble:   b,
		virality: v,
		advisor:  advisor,
		inflight: make(map[string]time.Time),
	}
}

// HandleBuy records a detection and, when the KOL trigger fires, runs the
// full analysis. It returns a non-nil signal only when a token is scored.
func (e *Engine) HandleBuy(ctx context.Context, ev model.BuyEvent, settings model.Settings) (*model.Signal, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if ev.Chain != model.ChainSolana || strings.TrimSpace(ev.Token) == "" || strings.TrimSpace(ev.Wallet) == "" || strings.TrimSpace(ev.Signature) == "" || ev.At.IsZero() {
		return nil, errors.New("incomplete Solana buy event")
	}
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

// Analyze retains partial observations for diagnostics. All hard gates run
// before scoring or AI, and failures produce an explicit rejected signal.
func (e *Engine) Analyze(ctx context.Context, token string, chain model.Chain, kolCount int, settings model.Settings) (*model.Signal, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if chain != model.ChainSolana || strings.TrimSpace(token) == "" {
		return nil, errors.New("Solana token required")
	}
	sig := &model.Signal{Token: token, Chain: chain, KOLCount: kolCount, DetectedAt: time.Now().UTC()}
	limits := e.cfg.Limits
	if settings.MinKOLs > 0 {
		limits.MinKOLs = settings.MinKOLs
	}
	if settings.MinScore > 0 {
		limits.MinScore = settings.MinScore
	}
	if settings.MaxTokenAgeMin > 0 {
		limits.MaxTokenAgeMin = settings.MaxTokenAgeMin
	}
	if settings.MinKOLs < 0 || settings.MinScore < 0 || settings.MaxTokenAgeMin < 0 || limits.MinKOLs < 1 || limits.MinScore < 0 || limits.MinScore > 100 || limits.MaxTokenAgeMin < 1 || int64(limits.MaxTokenAgeMin) > math.MaxInt64/int64(time.Minute) {
		return nil, errors.New("invalid analysis bounds")
	}
	var failures [4]error
	var g errgroup.Group
	g.Go(func() error {
		sig.Market, failures[0] = e.market.Metrics(ctx, token, chain)
		return nil
	})
	g.Go(func() error {
		sig.Security, failures[1] = e.security.Check(ctx, token, chain)
		return nil
	})
	g.Go(func() error {
		sig.Bubble, failures[2] = e.bubble.Analyze(ctx, token, chain)
		return nil
	})
	g.Go(func() error {
		sig.Virality, failures[3] = e.virality.Signal(ctx, token, chain)
		return nil
	})
	_ = g.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Approval uses the market age after the slowest pillar finishes.
	for i, gateErr := range evidenceGates(sig, limits, time.Now()) {
		if failures[i] == nil {
			failures[i] = gateErr
		}
	}
	failed := kolCount < limits.MinKOLs
	if failed {
		sig.Reasons = append(sig.Reasons, fmt.Sprintf("KOL confluence: %d below %d", kolCount, limits.MinKOLs))
	}
	kolStatus := "passed"
	if failed {
		kolStatus = "failed"
	}
	sig.Checks = append(sig.Checks, model.AnalysisCheck{Name: "KOL confluence", Status: kolStatus, Reason: fmt.Sprintf("%d observed; %d required", kolCount, limits.MinKOLs)})
	for i, err := range failures {
		check := model.AnalysisCheck{Name: []string{"market", "security", "holders", "virality"}[i], Status: "passed", Reason: "configured deterministic checks passed"}
		if err != nil {
			failed = true
			check.Status = "failed"
			if errors.Is(err, model.ErrUnavailable) {
				check.Status = "unavailable"
			}
			check.Reason = err.Error()
			sig.Reasons = append(sig.Reasons, fmt.Sprintf("%s: %v", check.Name, err))
		}
		sig.Checks = append(sig.Checks, check)
	}
	selectionDiagnostics(sig)
	if failed {
		sig.DecidedAt = time.Now().UTC()
		return sig, nil
	}
	sig.Score = Score(kolCount, *sig.Market, *sig.Bubble, *sig.Virality, limits)
	sig.Approved = sig.Score >= limits.MinScore
	sig.Reasons = append(sig.Reasons, fmt.Sprintf("all required gates passed; %d KOLs; deterministic score %d", kolCount, sig.Score))
	if sig.Market.PrevVolumeUSD == nil {
		sig.Reasons = append(sig.Reasons, "previous five-minute volume unavailable; no volume points awarded")
	}
	if sig.Approved && e.advisor != nil {
		candidate, err := ai.FromApproved(sig)
		if err == nil {
			sig.Advice, err = e.advisor.Explain(ctx, candidate)
		}
		if err != nil {
			sig.Reasons = append(sig.Reasons, "AI explanation unavailable; deterministic verdict retained")
		}
	}
	// Record completion only once the signal can be consumed. Admission still
	// checks DetectedAt and the original evidence timestamps independently.
	sig.DecidedAt = time.Now().UTC()
	return sig, nil
}

// Score applies the Module 3 weights: KOLs +30, volume surge +20,
// clean distribution +30, virality +20.
func Score(kolCount int, m model.MarketMetrics, b model.BubbleReport, v model.ViralityReport, l config.Limits) int {
	total := 0
	if kolCount >= l.MinKOLs {
		total += ScoreKOLs
	}
	if m.PrevVolumeUSD != nil && model.Finite(*m.PrevVolumeUSD) && *m.PrevVolumeUSD > 0 && model.Finite(m.Volume5mUSD) && m.Volume5mUSD >= 0 && model.Finite(m.VolumeSurgePct()) && m.VolumeSurgePct() >= l.VolumeSurgePct {
		total += ScoreVolume
	}
	if b.Validate() == nil && *b.MaxClusterPct <= l.MaxClusterPct && *b.Top10Pct <= l.MaxTop10Pct && *b.InsiderPct <= l.MaxInsiderPct {
		total += ScoreBubbles
	}
	if v.Validate() == nil && *v.Mentions15m >= l.MinMentions15m {
		total += ScoreVirality
	}
	return total
}

// RecheckEvidence applies the same gates used for analysis to the retained
// observations. It never queries a provider, changes a verdict or calls AI.
func RecheckEvidence(sig *model.Signal, limits config.Limits, now time.Time) error {
	if sig == nil || sig.Chain != model.ChainSolana || strings.TrimSpace(sig.Token) == "" || limits.MinKOLs < 1 || sig.KOLCount < limits.MinKOLs || limits.MaxTokenAgeMin < 1 || int64(limits.MaxTokenAgeMin) > math.MaxInt64/int64(time.Minute) {
		return errors.New("invalid signal or analysis bounds")
	}
	for _, err := range evidenceGates(sig, limits, now) {
		if err != nil {
			return err
		}
	}
	// Reuse can never claim points the current observations do not support.
	if sig.Score > Score(sig.KOLCount, *sig.Market, *sig.Bubble, *sig.Virality, limits) {
		return errors.New("signal score exceeds available evidence")
	}
	return nil
}

func evidenceGates(sig *model.Signal, l config.Limits, now time.Time) [4]error {
	return [4]error{
		gateMarket(sig.Market, sig.Token, sig.Chain, now, l),
		gateSecurity(sig.Security, l),
		gateBubble(sig.Bubble, l),
		gateVirality(sig.Virality, l),
	}
}

func gateMarket(m *model.MarketMetrics, token string, chain model.Chain, now time.Time, l config.Limits) error {
	maxAge := time.Duration(l.MaxTokenAgeMin) * time.Minute
	if err := m.Validate(now); err != nil {
		return err
	}
	if m.ObservedAt.IsZero() || m.ObservedAt.After(now) || now.Sub(m.ObservedAt) > config.NativePriceMaxAge {
		return fmt.Errorf("%w: market retrieval timestamp missing, stale or future-dated", model.ErrUnavailable)
	}
	if m.Token != token || m.Chain != chain {
		return fmt.Errorf("%w: market identity mismatch", model.ErrUnavailable)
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

func gateSecurity(s *model.SecurityReport, l config.Limits) error {
	if err := s.Validate(); err != nil {
		return err
	}
	switch {
	case !*s.MintRevoked:
		return fmt.Errorf("security: mint authority still live")
	case !*s.FreezeRevoked:
		return fmt.Errorf("security: freeze authority still live")
	case *s.Honeypot:
		return fmt.Errorf("security: honeypot detected")
	case *s.BuyTaxPct > l.MaxTaxPct || *s.SellTaxPct > l.MaxTaxPct:
		return fmt.Errorf("security: tax %.1f%%/%.1f%% above %.1f%%", *s.BuyTaxPct, *s.SellTaxPct, l.MaxTaxPct)
	case *s.LPLockedPct < l.MinLPLockedPct:
		return fmt.Errorf("security: LP only %.1f%% locked (need %.1f%%)", *s.LPLockedPct, l.MinLPLockedPct)
	case s.DevHoldPct == nil:
		return fmt.Errorf("security: dev holding unavailable")
	case *s.DevHoldPct > l.MaxDevHoldPct:
		return fmt.Errorf("security: dev holds %.1f%% (max %.1f%%)", *s.DevHoldPct, l.MaxDevHoldPct)
	}
	return nil
}

func gateBubble(b *model.BubbleReport, l config.Limits) error {
	if err := b.Validate(); err != nil {
		return err
	}
	switch {
	case *b.MaxClusterPct > l.MaxClusterPct:
		return fmt.Errorf("bubble: linked cluster holds %.1f%% (max %.1f%%)", *b.MaxClusterPct, l.MaxClusterPct)
	case *b.Top10Pct > l.MaxTop10Pct:
		return fmt.Errorf("bubble: top10 holds %.1f%% (max %.1f%%)", *b.Top10Pct, l.MaxTop10Pct)
	case *b.InsiderPct > l.MaxInsiderPct:
		return fmt.Errorf("bubble: insiders hold %.1f%% (max %.1f%%)", *b.InsiderPct, l.MaxInsiderPct)
	}
	return nil
}

func gateVirality(v *model.ViralityReport, l config.Limits) error {
	if err := v.Validate(); err != nil {
		return err
	}
	if *v.Mentions15m < l.MinMentions15m {
		return fmt.Errorf("virality: %d mentions/15m below %d", *v.Mentions15m, l.MinMentions15m)
	}
	return nil
}
