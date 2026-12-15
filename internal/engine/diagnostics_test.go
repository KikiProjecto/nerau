package engine

import (
	"context"
	"strings"
	"testing"
	"time"

	"nerau/internal/model"
)

func TestDiagnosticsShowEveryMissingSafetyFieldWithoutApproving(t *testing.T) {
	e := completeEngine(t, &testAdvisor{})
	e.security = securityFixture{report: &model.SecurityReport{}}
	e.bubble = holderFixture{report: &model.BubbleReport{}}
	e.virality = viralityFixture{report: &model.ViralityReport{DexPaid: model.Ptr(true)}}
	sig, err := e.Analyze(context.Background(), analysisMint, model.ChainSolana, 0, model.Settings{})
	if err != nil || sig.Approved || sig.Score != 0 || len(sig.Checks) != 5 {
		t.Fatalf("unsafe result: %+v %v", sig, err)
	}
	missing := strings.Join(sig.MissingEvidence, "|")
	for _, field := range []string{"mint authority", "freeze authority", "honeypot", "buy tax", "sell tax", "LP lock", "creator holding", "top-ten", "insider", "linked-cluster", "holder owner", "independent mentions"} {
		if !strings.Contains(missing, field) {
			t.Errorf("missing diagnostic %q: %s", field, missing)
		}
	}
	if !strings.Contains(strings.Join(sig.RiskNotes, "|"), "paid boost is advertising") {
		t.Fatal("boost misrepresented as demand")
	}
	for _, c := range sig.Checks[2:] {
		if c.Status != "unavailable" {
			t.Fatalf("missing evidence reported as %s", c.Status)
		}
	}
}

func TestMarketFreshnessRejectsStaleOrFutureEvidence(t *testing.T) {
	for _, offset := range []time.Duration{-time.Minute, time.Hour} {
		e := completeEngine(t, &testAdvisor{})
		e.market.(marketFixture).report.ObservedAt = time.Now().UTC().Add(offset)
		sig, err := e.Analyze(context.Background(), analysisMint, model.ChainSolana, 3, model.Settings{})
		if err != nil || sig.Approved || sig.Checks[1].Status != "unavailable" {
			t.Fatalf("bad freshness passed: %+v %v", sig, err)
		}
	}
	e := completeEngine(t, &testAdvisor{})
	e.market.(marketFixture).report.ObservedAt = time.Time{}
	sig, err := e.Analyze(context.Background(), analysisMint, model.ChainSolana, 3, model.Settings{})
	if err != nil || sig.Approved || sig.Checks[1].Status != "unavailable" {
		t.Fatal("missing retrieval timestamp bypassed freshness gate")
	}
}
