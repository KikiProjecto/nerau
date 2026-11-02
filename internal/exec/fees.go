package exec

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"
)

const (
	tipFloorTimeout = 3 * time.Second

	// maxTipLamports is the hard ceiling on any Jito tip the builder will send,
	// regardless of the configured value or what the public floor reports.
	maxTipLamports = 5_000_000
)

// tipFloorOracle reads the public Jito tip floor. Jito reports tips in SOL; the
// response is an unordered window, so the highest median in the window is used
// and the caller's ceiling still applies.
type tipFloorOracle struct {
	http *http.Client
	url  string
}

type tipFloorEntry struct {
	P50 float64 `json:"landed_tips_50th_percentile"`
}

func (o *tipFloorOracle) tipLamports(ctx context.Context) (uint64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, o.url, nil)
	if err != nil {
		return 0, err
	}
	res, err := o.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return 0, err
	}
	if res.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("tip floor status %d: %.200s", res.StatusCode, body)
	}
	var entries []tipFloorEntry
	if err := json.Unmarshal(body, &entries); err != nil {
		return 0, fmt.Errorf("tip floor decode: %w", err)
	}
	if len(entries) == 0 {
		return 0, fmt.Errorf("tip floor returned no entries")
	}
	var medianSOL float64
	for _, e := range entries {
		if e.P50 > medianSOL {
			medianSOL = e.P50
		}
	}
	lamports := medianSOL * 1e9
	if math.IsNaN(lamports) || math.IsInf(lamports, 0) || lamports >= float64(math.MaxUint64) {
		return 0, fmt.Errorf("tip floor median %v SOL is out of range", medianSOL)
	}
	tip := uint64(math.Round(lamports))
	if tip == 0 {
		return 0, fmt.Errorf("tip floor median is zero")
	}
	return tip, nil
}
