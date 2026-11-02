package exec

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func builderWithFloor(t *testing.T, body string, status int) *SolanaBuilder {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return &SolanaBuilder{fees: &tipFloorOracle{http: srv.Client(), url: srv.URL}}
}

func TestTipLamports(t *testing.T) {
	// 0.005 SOL ceiling is the default configured tip and the hard cap.
	for _, tc := range []struct {
		name   string
		body   string
		status int
		tipSOL float64
		want   uint64
	}{
		{"floor below ceiling", `[{"landed_tips_50th_percentile":0.0002}]`, http.StatusOK, 0.005, 200000},
		{"floor above ceiling clamps", `[{"landed_tips_50th_percentile":0.01}]`, http.StatusOK, 0.005, 5000000},
		{"highest median in window", `[{"landed_tips_50th_percentile":0.0001},{"landed_tips_50th_percentile":0.0003}]`, http.StatusOK, 0.005, 300000},
		{"empty window falls back", `[]`, http.StatusOK, 0.005, 5000000},
		{"malformed json falls back", `not json`, http.StatusOK, 0.005, 5000000},
		{"http error falls back", ``, http.StatusInternalServerError, 0.005, 5000000},
		{"zero median falls back", `[{"landed_tips_50th_percentile":0}]`, http.StatusOK, 0.005, 5000000},
		{"negative median falls back", `[{"landed_tips_50th_percentile":-1}]`, http.StatusOK, 0.005, 5000000},
		{"configured tip is hard capped", `[{"landed_tips_50th_percentile":0.000002}]`, http.StatusOK, 0.01, 2000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := builderWithFloor(t, tc.body, tc.status)
			got, err := b.tipLamports(context.Background(), tc.tipSOL)
			if err != nil {
				t.Fatalf("tipLamports: %v", err)
			}
			if got != tc.want {
				t.Fatalf("tip = %d lamports, want %d", got, tc.want)
			}
		})
	}
}

func TestTipLamportsWithoutOracleUsesConfiguredTip(t *testing.T) {
	b := &SolanaBuilder{}
	got, err := b.tipLamports(context.Background(), 0.005)
	if err != nil {
		t.Fatalf("tipLamports: %v", err)
	}
	if got != 5000000 {
		t.Fatalf("tip = %d lamports, want 5000000", got)
	}
}

func TestTipLamportsCapsConfiguredAboveCeiling(t *testing.T) {
	b := &SolanaBuilder{}
	got, err := b.tipLamports(context.Background(), 0.02)
	if err != nil {
		t.Fatalf("tipLamports: %v", err)
	}
	if got != maxTipLamports {
		t.Fatalf("tip = %d lamports, want hard cap %d", got, maxTipLamports)
	}
}
