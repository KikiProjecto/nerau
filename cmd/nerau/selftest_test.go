package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

func TestSelfTestIsSocketlessAndExercisesBuyAndExit(t *testing.T) {
	// Any attempt to load process configuration would reject this setting.
	t.Setenv("TRIGGER_MIN_KOLS", "invalid")

	var output bytes.Buffer
	if err := selfTest(&output); err != nil {
		t.Fatalf("selfTest() error = %v; output=%s", err, output.String())
	}
	var result struct {
		Mode   string `json:"mode"`
		Status string `json:"status"`
		Report struct {
			Events         uint64  `json:"events"`
			Signals        uint64  `json:"signals"`
			Approved       uint64  `json:"approved"`
			Trades         uint64  `json:"trades"`
			Score          int     `json:"score"`
			RealizedPnLSOL float64 `json:"realized_pnl_sol"`
			BuyRequests    int     `json:"buy_requests"`
			SellRequests   int     `json:"sell_requests"`
			OpenPositions  int     `json:"open_positions"`
			ExitReason     string  `json:"exit_reason"`
			ExecutionMode  string  `json:"execution_mode"`
			MissingTaxHeld bool    `json:"missing_tax_held"`
			PausedBuyHeld  bool    `json:"paused_buy_held"`
		} `json:"report"`
	}
	if err := json.Unmarshal(output.Bytes(), &result); err != nil {
		t.Fatalf("invalid self-test JSON: %v; output=%s", err, output.String())
	}
	if result.Mode != "offline_synthetic_pipeline" || result.Status != "passed" {
		t.Fatalf("unexpected self-test status: %+v", result)
	}
	r := result.Report
	if r.Events != 10 || r.Signals != 3 || r.Approved != 1 || r.Trades != 1 || r.Score != 100 || r.RealizedPnLSOL != 0.1 || !r.MissingTaxHeld || !r.PausedBuyHeld ||
		r.BuyRequests != 1 || r.SellRequests != 1 || r.OpenPositions != 0 || r.ExitReason != "take profit" || r.ExecutionMode != "simulated" {
		t.Fatalf("unexpected self-test report: %+v", result.Report)
	}
}

type failingSelfTestWriter struct{}

func (failingSelfTestWriter) Write([]byte) (int, error) {
	return 0, errors.New("synthetic output failure")
}

func TestSelfTestReportsOutputFailure(t *testing.T) {
	if err := selfTest(failingSelfTestWriter{}); err == nil || !strings.Contains(err.Error(), "write self-test result") {
		t.Fatalf("selfTest output failure = %v", err)
	}
}

func TestSelfTestRejectsExtraCLIArgumentsBeforeLoadingConfiguration(t *testing.T) {
	previous := os.Args
	os.Args = []string{"nerau", "self-test", "unexpected"}
	t.Cleanup(func() { os.Args = previous })
	if err := run(); err == nil || !strings.Contains(err.Error(), "usage: nerau self-test") {
		t.Fatalf("extra CLI arguments accepted: %v", err)
	}
}

var _ io.Writer = failingSelfTestWriter{}
