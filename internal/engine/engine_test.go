package engine

import (
	"testing"
	"time"

	"nerau/internal/config"
	"nerau/internal/model"
)

func testLimits() config.Limits {
	return config.Limits{
		MinKOLs:         3,
		MinLiquidityUSD: 20000,
		MinVolume5mUSD:  50000,
		VolumeSurgePct:  200,
		MaxTokenAgeMin:  1440,
		MinLPLockedPct:  80,
		MaxTaxPct:       5,
		MaxDevHoldPct:   10,
		MaxTop10Pct:     20,
		MaxInsiderPct:   5,
		MaxClusterPct:   15,
		MinMentions15m:  10,
		MinScore:        85,
	}
}

func TestScoreMaxes100(t *testing.T) {
	l := testLimits()
	m := model.MarketMetrics{Volume5mUSD: 300_000, PrevVolumeUSD: model.Ptr(float64(100_000))}
	b := model.BubbleReport{HolderCount: model.Ptr(1000), Top10Pct: model.Ptr(float64(12)), InsiderPct: model.Ptr(float64(3)), MaxClusterPct: model.Ptr(float64(8))}
	v := model.ViralityReport{Mentions15m: model.Ptr(40), DexPaid: model.Ptr(true)}

	if got := Score(3, m, b, v, l); got != 100 {
		t.Fatalf("clean token with 3 KOLs scored %d, want 100", got)
	}
}

func TestScoreRequiresEveryPillar(t *testing.T) {
	l := testLimits()
	good := model.MarketMetrics{Volume5mUSD: 300_000, PrevVolumeUSD: model.Ptr(float64(100_000))}
	goodBubble := model.BubbleReport{HolderCount: model.Ptr(1000), Top10Pct: model.Ptr(float64(12)), InsiderPct: model.Ptr(float64(3)), MaxClusterPct: model.Ptr(float64(8))}
	goodVirality := model.ViralityReport{Mentions15m: model.Ptr(40)}

	cases := []struct {
		name   string
		kols   int
		market model.MarketMetrics
		bubble model.BubbleReport
		vir    model.ViralityReport
		want   int
	}{
		{"too few KOLs", 2, good, goodBubble, goodVirality, 70},
		{"volume flat", 3, model.MarketMetrics{Volume5mUSD: 100_000, PrevVolumeUSD: model.Ptr(float64(100_000))}, goodBubble, goodVirality, 80},
		{"concentrated cluster", 3, good, model.BubbleReport{MaxClusterPct: model.Ptr(float64(30))}, goodVirality, 70},
		{"no virality", 3, good, goodBubble, model.ViralityReport{Mentions15m: model.Ptr(2)}, 80},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Score(tc.kols, tc.market, tc.bubble, tc.vir, l); got != tc.want {
				t.Fatalf("Score = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestVolumeSurgeIgnoresMissingBaseline(t *testing.T) {
	// A brand new token has no previous window; it must not score +20 by
	// dividing by zero.
	m := model.MarketMetrics{Volume5mUSD: 500_000, PrevVolumeUSD: model.Ptr(float64(0))}
	if surge := m.VolumeSurgePct(); surge != 0 {
		t.Fatalf("VolumeSurgePct with no baseline = %v, want 0", surge)
	}
}

func TestGateSecurityRejectsUnsafeContracts(t *testing.T) {
	limits := testLimits()
	devHold := 2.0
	safe := model.SecurityReport{MintRevoked: model.Ptr(true), FreezeRevoked: model.Ptr(true), Honeypot: model.Ptr(false), LPLockedPct: model.Ptr(float64(95)), BuyTaxPct: model.Ptr(float64(1)), SellTaxPct: model.Ptr(float64(1)), DevHoldPct: &devHold}
	if err := gateSecurity(&safe, limits); err != nil {
		t.Fatalf("clean contract rejected: %v", err)
	}

	unsafe := []struct {
		name string
		mod  func(*model.SecurityReport)
	}{
		{"live mint authority", func(s *model.SecurityReport) { s.MintRevoked = model.Ptr(false) }},
		{"live freeze authority", func(s *model.SecurityReport) { s.FreezeRevoked = model.Ptr(false) }},
		{"honeypot", func(s *model.SecurityReport) { s.Honeypot = model.Ptr(true) }},
		{"sell tax 9%", func(s *model.SecurityReport) { s.SellTaxPct = model.Ptr(float64(9)) }},
		{"unlocked LP", func(s *model.SecurityReport) { s.LPLockedPct = model.Ptr(float64(40)) }},
		{"dev holds 15%", func(s *model.SecurityReport) { v := 15.0; s.DevHoldPct = &v }},
		{"dev holding unknown", func(s *model.SecurityReport) { s.DevHoldPct = nil }},
	}
	for _, tc := range unsafe {
		t.Run(tc.name, func(t *testing.T) {
			s := safe
			tc.mod(&s)
			if err := gateSecurity(&s, limits); err == nil {
				t.Fatal("unsafe contract passed the security gate")
			}
		})
	}
}

func TestClaimHoldsCooldownAcrossSequentialEvents(t *testing.T) {
	e := &Engine{inflight: map[string]time.Time{}}
	now := time.Now()
	if !e.claim("MINT", now) {
		t.Fatal("first event for a token was rejected")
	}
	// A later event from a second KOL must not re-buy the same token.
	if e.claim("MINT", now.Add(5*time.Second)) {
		t.Fatal("token re-claimed inside the cooldown window")
	}
	if !e.claim("MINT", now.Add(31*time.Second)) {
		t.Fatal("token still blocked after the cooldown expired")
	}
	if !e.claim("OTHER", now.Add(31*time.Second)) {
		t.Fatal("an unrelated token was blocked by another token's cooldown")
	}
}

func TestGateMarketRejectsStaleToken(t *testing.T) {
	limits := testLimits()
	old := model.MarketMetrics{Token: analysisMint, Chain: model.ChainSolana, CreatedAt: time.Now().Add(-48 * time.Hour), ObservedAt: time.Now(), LiquidityUSD: 1e6, Volume5mUSD: 1e6, PriceUSD: 1}
	if err := gateMarket(&old, analysisMint, model.ChainSolana, time.Now(), limits); err == nil {
		t.Fatal("48h old token passed the age gate")
	}
}
