package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"nerau/internal/pipeline"
)

// selfTest runs only the explicitly synthetic, socketless pipeline scenario.
// It deliberately does not load the process environment or project .env.
func selfTest(out io.Writer) error {
	report, err := pipeline.RunOfflineSelfTest(context.Background())
	result := struct {
		Mode   string                         `json:"mode"`
		Status string                         `json:"status"`
		Report pipeline.OfflineSelfTestReport `json:"report"`
		Error  string                         `json:"error,omitempty"`
	}{
		Mode:   "offline_synthetic_pipeline",
		Status: "passed",
		Report: report,
	}
	if err != nil {
		result.Status = "failed"
		result.Error = err.Error()
	}
	if encodeErr := json.NewEncoder(out).Encode(result); encodeErr != nil {
		return fmt.Errorf("write self-test result: %w", encodeErr)
	}
	return err
}
