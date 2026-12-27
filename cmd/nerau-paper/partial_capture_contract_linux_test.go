package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nerau/internal/source"
)

// TestFollowup20261223PaperPartialCaptureContract uses only the existing inert
// V2 fixture. Expected journal bytes come from its pre-existing literal, never
// from a journal constructor, frame encoder, or digest implementation.
func TestFollowup20261223PaperPartialCaptureContract(t *testing.T) {
	const runID = "paper-v2-valid-001"
	const mint = "So11111111111111111111111111111111111111112"
	const openingFrame = `[1,"OBSERVATION_ONLY","paper-v2-valid-001","0","open",[false],"OBSERVATION_OPEN",["46f3671279a2a6aa1bad298e692a23ea6ebd1f71f3acbd323ce3d264c3a91c20","1577a069db9c6be557524c52d59f466d14dc8aec6f42a77e132780c935fcc462","NO_PAPER_INVENTORY"],"aefc2ba68855ccdd31886e75aa63d2e1d33b97f853cca4765fc4e08f7de80368","6cd0981c79b4b82618dad18cc63bf404bed922d13dcc4910c116a748668b1f9b"]` + "\n"
	golden := v2CLICases["valid"]
	if strings.Count(golden.journal, "\n") != 3 || !strings.HasSuffix(golden.journal, "\n") || !strings.HasPrefix(golden.journal, openingFrame) {
		t.Fatal("pre-existing literal V2 journal no longer matches the frozen oracle")
	}

	totalCalls := 0
	for _, c := range []struct {
		name        string
		captureErr  error
		wantCode    int
		wantJournal string
	}{
		{"complete", nil, 20, golden.journal},
		{"populated_with_error", errors.New(v2CLIKey), 30, openingFrame},
	} {
		// Decode afresh: observationInput rewrites this fixture's identity and
		// endpoint, and sharing a decoded capture could hide cross-case mutation.
		raw, capture := v2CLIFixture(t, "valid")
		if string(raw) != golden.input {
			t.Fatalf("%s: fixture input changed", c.name)
		}
		path := inputFile(t, raw)
		dir := filepath.Join(privateTempDir(t), runID)
		calls := 0
		collector := func(_ context.Context, gotMint, credential string) (source.ObservationCapture, error) {
			calls++
			totalCalls++
			if gotMint != mint || credential != v2CLIKey {
				t.Fatal("unexpected injected collector arguments")
			}
			return capture, c.captureErr
		}
		// runReport injects the dummy loader into runWith, checks exactly one
		// output JSON value, and never invokes main or the environment loader.
		code, report := runReport(t, []string{"capture-hold", "--new", "--input", path, "--journal-dir", dir}, collector)
		if code != c.wantCode || calls != 1 {
			t.Fatalf("%s: exit=%d want=%d collector_calls=%d want=1", c.name, code, c.wantCode, calls)
		}
		for field, want := range map[string]any{
			"action_allowed":        false,
			"contract_version":      float64(2),
			"evidence_policy":       "NORMALIZED_ONLY",
			"source_bytes_retained": false,
			"source_bytes_verified": false,
			"measurement_mode":      "SYNTHETIC_CAPTURE_FIXTURE",
		} {
			if got, present := report[field]; !present || got != want {
				t.Fatalf("%s: field %s is absent or differs from the literal oracle", c.name, field)
			}
		}
		for _, field := range []string{"cash_lamports", "position", "network_fees_lamports", "realized_paper_pnl_lamports"} {
			if value, present := report[field]; !present || value != nil {
				t.Fatalf("%s: %s must be present and JSON null", c.name, field)
			}
		}
		journal, err := os.ReadFile(filepath.Join(dir, "journal.jsonl"))
		if err != nil {
			t.Fatalf("%s: journal read failed: %v", c.name, err)
		}
		// Full byte equality includes every frame terminator and forbids even
		// a partial suffix after the fault's sole opening frame.
		if string(journal) != c.wantJournal {
			t.Fatalf("%s: journal differs from the exact literal bytes", c.name)
		}
		// This scans the decoded/re-encoded report, not raw stdout. The helper
		// independently enforces one JSON value with no trailing output.
		reportBytes, err := json.Marshal(report)
		if err != nil {
			t.Fatalf("%s: report encoding failed: %v", c.name, err)
		}
		if bytes.Contains(reportBytes, []byte(v2CLIKey)) || bytes.Contains(journal, []byte(v2CLIKey)) {
			t.Fatalf("%s: dummy loader/error sentinel was retained", c.name)
		}

		wantFields := map[string]any{
			"result":              "HOLD",
			"durable_ack":         true,
			"state_available":     true,
			"receipt_scope":       "DURABLE_PAPER_RECEIPT",
			"durability_status":   "SYNC_CONFIRMED_CURRENT_PROCESS",
			"journal_head_digest": golden.head,
			"state_digest":        golden.state,
			"observed_status":     "OBSERVED_HOLD",
			"run_closed":          true,
			"run_id":              runID,
			"target_mint":         mint,
			"data_mode":           "SYNTHETIC_CAPTURE_FIXTURE",
		}
		if c.captureErr != nil {
			wantFields = map[string]any{
				"result":            "FAIL",
				"durable_ack":       false,
				"state_available":   false,
				"receipt_scope":     "NO_DURABLE_RECEIPT",
				"durability_status": "DURABILITY_UNKNOWN",
				"state_digest":      nil,
			}
			reasons, ok := report["reason_codes"].([]any)
			if !ok || len(reasons) != 1 || reasons[0] != "INVALID_INPUT_OR_LOG" {
				t.Fatal("populated_with_error: generic capture failure reason changed")
			}
			for _, field := range []string{"observations", "observed_status", "run_closed", "reconciled", "journal_head_digest", "journal_bytes_sha256"} {
				if _, present := report[field]; present {
					t.Fatalf("populated_with_error: unexpected success claim %s", field)
				}
			}
		}
		for field, want := range wantFields {
			if got, present := report[field]; !present || got != want {
				t.Fatalf("%s: field %s is absent or differs from the literal oracle", c.name, field)
			}
		}
	}
	if totalCalls != 2 {
		t.Fatalf("collector_calls=%d want=2 across control and fault", totalCalls)
	}
}
