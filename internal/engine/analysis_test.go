package engine

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"nerau/internal/ai"
	"nerau/internal/config"
	"nerau/internal/model"
	"nerau/internal/source"
)

type marketFixture struct{ report *model.MarketMetrics }

func (f marketFixture) Metrics(context.Context, string, model.Chain) (*model.MarketMetrics, error) {
	return f.report, nil
}

type securityFixture struct{ report *model.SecurityReport }

func (f securityFixture) Check(context.Context, string, model.Chain) (*model.SecurityReport, error) {
	return f.report, nil
}

type holderFixture struct{ report *model.BubbleReport }

func (f holderFixture) Analyze(context.Context, string, model.Chain) (*model.BubbleReport, error) {
	return f.report, nil
}

type viralityFixture struct{ report *model.ViralityReport }

func (f viralityFixture) Signal(context.Context, string, model.Chain) (*model.ViralityReport, error) {
	return f.report, nil
}

type testAdvisor struct {
	calls int
	fail  bool
}

func (a *testAdvisor) Explain(_ context.Context, c ai.Candidate) (*model.Advice, error) {
	a.calls++
	c.Metrics["lp_locked_pct"] = 0 // Must not alias the signal's evidence.
	c.Flags["mint_revoked"] = false
	if a.fail {
		return nil, errors.New("provider unavailable")
	}
	return &model.Advice{Summary: "Evidence passed deterministic checks.", RiskNotes: []string{}}, nil
}

func completeEngine(t *testing.T, a *testAdvisor) *Engine {
	t.Helper()
	ctx := context.Background()
	mint := "So11111111111111111111111111111111111111112"
	m, _ := (source.MockMarket{}).Metrics(ctx, mint, model.ChainSolana)
	m.Volume5mUSD = 300000
	m.PrevVolumeUSD = model.Ptr(100000.0)
	s, _ := (source.MockSecurity{}).Check(ctx, mint, model.ChainSolana)
	b, _ := (source.MockBubble{}).Analyze(ctx, mint, model.ChainSolana)
	v, _ := (source.MockVirality{}).Signal(ctx, mint, model.ChainSolana)
	return New(&config.Config{Limits: testLimits()}, nil, marketFixture{m}, securityFixture{s}, holderFixture{b}, viralityFixture{v}, a)
}

func TestAIOnlyRunsAfterApprovalAndCannotMutateEvidence(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "successful explanation", true: "advisor unavailable"}[fail], func(t *testing.T) {
			a := &testAdvisor{fail: fail}
			e := completeEngine(t, a)
			sig, err := e.Analyze(context.Background(), "So11111111111111111111111111111111111111112", model.ChainSolana, 3, model.Settings{})
			if err != nil || !sig.Approved || sig.Score != 100 || a.calls != 1 || *sig.Security.LPLockedPct != 95 || !*sig.Security.MintRevoked {
				t.Fatalf("verdict/evidence changed: %+v error=%v calls=%d", sig, err, a.calls)
			}
			if (sig.Advice != nil) == fail {
				t.Fatal("unexpected explanation state")
			}
		})
	}
}

func TestFailedGatesRetainEvidenceAndNeverCallAI(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Engine)
	}{
		{"missing honeypot", func(e *Engine) { e.security.(securityFixture).report.Honeypot = nil }},
		{"missing tax", func(e *Engine) { e.security.(securityFixture).report.BuyTaxPct = nil }},
		{"invalid tax", func(e *Engine) { e.security.(securityFixture).report.SellTaxPct = model.Ptr(math.NaN()) }},
		{"missing cluster", func(e *Engine) { e.bubble.(holderFixture).report.MaxClusterPct = nil }},
		{"missing mentions with boost", func(e *Engine) {
			v := e.virality.(viralityFixture).report
			v.Mentions15m = nil
			v.DexPaid = model.Ptr(true)
		}},
		{"nil market", func(e *Engine) { e.market = marketFixture{} }},
		{"nil security", func(e *Engine) { e.security = securityFixture{} }},
		{"nil holder", func(e *Engine) { e.bubble = holderFixture{} }},
		{"nil virality", func(e *Engine) { e.virality = viralityFixture{} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := &testAdvisor{}
			e := completeEngine(t, a)
			e.cfg.Limits.MinScore = 0
			tc.mutate(e)
			sig, err := e.Analyze(context.Background(), "mint", model.ChainSolana, 3, model.Settings{})
			if err != nil || sig.Approved || sig.Score != 0 || a.calls != 0 || len(sig.Reasons) == 0 {
				t.Fatalf("unsafe approval: %+v error=%v calls=%d", sig, err, a.calls)
			}
			if tc.name != "nil market" && sig.Market == nil {
				t.Fatal("partial diagnostics lost")
			}
		})
	}
}

func TestNoKOLConfluenceNeverApprovesEvenWithZeroScoreThreshold(t *testing.T) {
	a := &testAdvisor{}
	e := completeEngine(t, a)
	e.cfg.Limits.MinScore = 0
	sig, err := e.Analyze(context.Background(), "mint", model.ChainSolana, 0, model.Settings{})
	if err != nil || sig.Approved || a.calls != 0 {
		t.Fatalf("missing KOLs approved: %+v error=%v", sig, err)
	}
}

func TestMissingOptionalEvidenceNeverEarnsPoints(t *testing.T) {
	l := testLimits()
	l.VolumeSurgePct = 0
	if got := Score(3, model.MarketMetrics{}, model.BubbleReport{}, model.ViralityReport{}, l); got != 30 {
		t.Fatalf("missing evidence earned points: %d", got)
	}
	for _, baseline := range []*float64{nil, model.Ptr(0.0), model.Ptr(math.NaN()), model.Ptr(math.Inf(1)), model.Ptr(-1.0)} {
		if got := Score(3, model.MarketMetrics{Volume5mUSD: 1e6, PrevVolumeUSD: baseline}, model.BubbleReport{}, model.ViralityReport{}, l); got != 30 {
			t.Fatalf("invalid baseline earned points: %d", got)
		}
	}
}

func TestMarketGateRejectsNonfiniteAndFutureValues(t *testing.T) {
	e := &Engine{cfg: &config.Config{Limits: testLimits()}}
	now := time.Now()
	good := model.MarketMetrics{CreatedAt: now.Add(-time.Hour), ObservedAt: now, PriceUSD: 1, LiquidityUSD: 1e5, Volume5mUSD: 1e5}
	for _, change := range []func(*model.MarketMetrics){func(m *model.MarketMetrics) { m.PriceUSD = math.NaN() }, func(m *model.MarketMetrics) { m.Volume5mUSD = math.Inf(1) }, func(m *model.MarketMetrics) { m.LiquidityUSD = -1 }, func(m *model.MarketMetrics) { m.CreatedAt = now.Add(time.Minute) }, func(m *model.MarketMetrics) { m.CreatedAt = time.Time{} }} {
		m := good
		change(&m)
		if err := e.gateMarket(&m, now, 24*time.Hour); err == nil {
			t.Fatal("invalid market passed")
		}
	}
}
