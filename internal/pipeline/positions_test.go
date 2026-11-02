package pipeline

import (
	"testing"
	"time"

	"nerau/internal/config"
	"nerau/internal/model"
)

func testRisk() config.Risk {
	return config.Risk{
		MaxOpenPositions: 3,
		MaxExposureSOL:   1,
		MaxDailyLossSOL:  0.2,
		MaxPositionSOL:   0.3,
		StopLossPct:      20,
		TakeProfitPct:    50,
		TrailingStopPct:  25,
		MaxHoldMinutes:   30,
		MonitorSeconds:   15,
	}
}

func TestCheckBuyEnforcesCaps(t *testing.T) {
	r := testRisk()
	open := []model.Position{{Token: "A", Chain: model.ChainSolana, CostSOL: 0.3}}
	if err := checkBuy(nil, 0, 0.1, model.ChainSolana, "X", r); err != nil {
		t.Fatalf("first clean buy rejected: %v", err)
	}

	exposure := r
	exposure.MaxOpenPositions = 5
	cases := []struct {
		name      string
		positions []model.Position
		daily     float64
		amount    float64
		token     string
		risk      config.Risk
	}{
		{"zero amount", nil, 0, 0, "X", r},
		{"above per-position cap", nil, 0, 0.4, "X", r},
		{"duplicate token", open, 0, 0.1, "A", r},
		{"position count cap", []model.Position{
			{Token: "A", Chain: model.ChainSolana, CostSOL: 0.3},
			{Token: "B", Chain: model.ChainSolana, CostSOL: 0.3},
			{Token: "C", Chain: model.ChainSolana, CostSOL: 0.3},
		}, 0, 0.01, "X", r},
		{"exposure cap", []model.Position{
			{Token: "A", Chain: model.ChainSolana, CostSOL: 0.3},
			{Token: "B", Chain: model.ChainSolana, CostSOL: 0.3},
			{Token: "C", Chain: model.ChainSolana, CostSOL: 0.3},
		}, 0, 0.2, "X", exposure},
		{"daily loss cap", nil, -0.2, 0.1, "X", r},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := checkBuy(tc.positions, tc.daily, tc.amount, model.ChainSolana, tc.token, tc.risk); err == nil {
				t.Fatal("unsafe buy passed the risk gate")
			}
		})
	}
}

func TestExitDecisionOrdering(t *testing.T) {
	r := testRisk()
	now := time.Now()
	entry := model.Position{EntryPriceUSD: 1, PeakPriceUSD: 1, OpenedAt: now}

	cases := []struct {
		name  string
		pos   model.Position
		price float64
		want  string
	}{
		{"stop loss", entry, 0.79, "stop loss"},
		{"take profit", entry, 1.5, "take profit"},
		{"trailing stop", model.Position{EntryPriceUSD: 1, PeakPriceUSD: 2, OpenedAt: now}, 1.4, "trailing stop"},
		{"max hold", model.Position{EntryPriceUSD: 1, PeakPriceUSD: 1, OpenedAt: now.Add(-31 * time.Minute)}, 1, "max hold time"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reason, exit := exitDecision(tc.pos, tc.price, now, r)
			if !exit || reason != tc.want {
				t.Fatalf("exitDecision = (%q, %t), want (%q, true)", reason, exit, tc.want)
			}
		})
	}

	if reason, exit := exitDecision(entry, 1.2, now, r); exit {
		t.Fatalf("healthy position triggered exit %q", reason)
	}
	if reason, exit := exitDecision(entry, 0, now, r); exit {
		t.Fatalf("missing price triggered exit %q", reason)
	}
}
