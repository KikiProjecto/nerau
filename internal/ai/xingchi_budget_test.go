package ai

import (
	"context"
	"errors"
	"io"
	"math"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nerau/internal/model"
)

const budgetEndpoint = "https://advisor.invalid/responses"

func budgetCandidate() Candidate {
	return Candidate{Token: "So11111111111111111111111111111111111111112", Chain: model.ChainSolana, Score: 100}
}

func budgetEpoch() time.Time {
	return time.Date(2026, time.December, 23, 0, 0, 0, 0, time.UTC)
}

type budgetTransport func(*http.Request) (*http.Response, error)

func (f budgetTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Method != http.MethodPost || r.URL.String() != budgetEndpoint {
		return nil, errors.New("unexpected offline advisor request")
	}
	return f(r)
}

func budgetAdvisor(now func() time.Time, rt budgetTransport) *Xingchi {
	return &Xingchi{
		endpoint: budgetEndpoint,
		model:    "offline-budget-fixture",
		http:     &http.Client{Transport: rt},
		now:      now,
	}
}

func budgetSuccess() *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Body: io.NopCloser(strings.NewReader(string(envelope("completed",
			`{"summary":"Offline explanation only.","risk_notes":[]}`)))),
	}
}

func TestXingchiBudgetExactMinuteBoundary(t *testing.T) {
	start := budgetEpoch()
	at := start
	clockReads := 0
	var calls atomic.Int32
	x := budgetAdvisor(func() time.Time {
		clockReads++
		return at
	}, func(*http.Request) (*http.Response, error) {
		calls.Add(1)
		return budgetSuccess(), nil
	})
	for i, tc := range []struct {
		name     string
		offset   time.Duration
		accepted bool
		calls    int32
		next     time.Duration
	}{
		{"first", 0, true, 1, time.Minute},
		{"one_nanosecond_before", time.Minute - time.Nanosecond, false, 1, time.Minute},
		{"exact_minute", time.Minute, true, 2, 2 * time.Minute},
		{"repeat_at_minute", time.Minute, false, 2, 2 * time.Minute},
		{"one_nanosecond_before_second", 2*time.Minute - time.Nanosecond, false, 2, 2 * time.Minute},
		{"exact_second_minute", 2 * time.Minute, true, 3, 3 * time.Minute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			at = start.Add(tc.offset)
			advice, err := x.Explain(context.Background(), budgetCandidate())
			if tc.accepted {
				if err != nil || advice == nil {
					t.Fatalf("eligible attempt: advice=%v err=%v", advice, err)
				}
			} else if advice != nil || err == nil || err.Error() != "advisor request budget exhausted" {
				t.Fatalf("early attempt: advice=%v err=%v", advice, err)
			}
			if got := calls.Load(); got != tc.calls {
				t.Fatalf("transport calls=%d want=%d", got, tc.calls)
			}
			if clockReads != i+1 {
				t.Fatalf("clock samples=%d want=%d", clockReads, i+1)
			}
			if want := start.Add(tc.next); !x.next.Equal(want) {
				t.Fatalf("next=%v want=%v", x.next, want)
			}
		})
	}
}

type budgetBody struct {
	io.Reader
	closes atomic.Int32
}

func (b *budgetBody) Close() error {
	b.closes.Add(1)
	return nil
}

type budgetReadFailure struct{}

func (budgetReadFailure) Read([]byte) (int, error) {
	return 0, errors.New("offline body failure detail must not escape")
}

func TestXingchiBudgetFailureRetainsAttempt(t *testing.T) {
	for _, tc := range []struct {
		name      string
		wantError string
		wantCalls int32
		badMetric bool
		endpoint  string
		transport error
		status    int
		body      io.Reader
	}{
		{name: "invalid_evidence", wantError: "advisor evidence invalid", badMetric: true},
		{name: "invalid_endpoint", wantError: "advisor endpoint invalid", endpoint: "%invalid-endpoint"},
		{name: "transport", wantError: "advisor transport unavailable", wantCalls: 1, transport: errors.New("offline transport detail must not escape")},
		{name: "http_429", wantError: "advisor HTTP 429", wantCalls: 1, status: http.StatusTooManyRequests},
		{name: "http_503", wantError: "advisor HTTP 503", wantCalls: 1, status: http.StatusServiceUnavailable},
		{name: "body_read", wantError: "advisor response exceeds limit or is unreadable", wantCalls: 1, status: http.StatusOK, body: budgetReadFailure{}},
		{name: "oversized", wantError: "advisor response exceeds limit or is unreadable", wantCalls: 1, status: http.StatusOK, body: strings.NewReader(strings.Repeat("x", 64*1024+1))},
		{name: "invalid_response", wantError: "advisor response incomplete or malformed", wantCalls: 1, status: http.StatusOK, body: strings.NewReader(`{"status":"completed"}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			start := budgetEpoch()
			at := start
			clockReads := 0
			var calls atomic.Int32
			var responseBody *budgetBody
			x := budgetAdvisor(func() time.Time {
				clockReads++
				return at
			}, func(*http.Request) (*http.Response, error) {
				if n := calls.Add(1); n == 1 && tc.wantCalls == 1 {
					if tc.transport != nil {
						return nil, tc.transport
					}
					reader := tc.body
					if reader == nil {
						reader = strings.NewReader("offline error body must not escape")
					}
					responseBody = &budgetBody{Reader: reader}
					return &http.Response{StatusCode: tc.status, Body: responseBody}, nil
				}
				return budgetSuccess(), nil
			})
			c := budgetCandidate()
			if tc.badMetric {
				c.Metrics = map[string]float64{"nonfinite": math.NaN()}
			}
			if tc.endpoint != "" {
				x.endpoint = tc.endpoint
			}
			advice, err := x.Explain(context.Background(), c)
			if advice != nil || err == nil || err.Error() != tc.wantError {
				t.Fatalf("fault: advice=%v err=%v want=%q", advice, err, tc.wantError)
			}
			if calls.Load() != tc.wantCalls || clockReads != 1 || !x.next.Equal(start.Add(time.Minute)) {
				t.Fatalf("fault reservation: calls=%d clock=%d next=%v", calls.Load(), clockReads, x.next)
			}
			if responseBody != nil && responseBody.closes.Load() != 1 {
				t.Fatalf("response body closes=%d want=1", responseBody.closes.Load())
			}

			// Repair only the fixture input, not the spent reservation.
			x.endpoint = budgetEndpoint
			at = start.Add(time.Minute - time.Nanosecond)
			advice, err = x.Explain(context.Background(), budgetCandidate())
			if advice != nil || err == nil || err.Error() != "advisor request budget exhausted" || calls.Load() != tc.wantCalls {
				t.Fatalf("failure refunded or retried: advice=%v err=%v calls=%d", advice, err, calls.Load())
			}
			at = start.Add(time.Minute)
			advice, err = x.Explain(context.Background(), budgetCandidate())
			if err != nil || advice == nil || calls.Load() != tc.wantCalls+1 || clockReads != 3 || !x.next.Equal(start.Add(2*time.Minute)) {
				t.Fatalf("fresh attempt: advice=%v err=%v calls=%d clock=%d next=%v", advice, err, calls.Load(), clockReads, x.next)
			}
		})
	}
}

func TestXingchiBudgetInvalidIdentityDoesNotReserve(t *testing.T) {
	for _, tc := range []struct {
		name  string
		chain model.Chain
		token string
	}{
		{"missing_chain", "", budgetCandidate().Token},
		{"unsupported_chain", model.Chain("unsupported"), budgetCandidate().Token},
		{"missing_mint", model.ChainSolana, ""},
		{"invalid_mint", model.ChainSolana, "not-a-mint"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			clockReads := 0
			x := budgetAdvisor(func() time.Time {
				clockReads++
				return budgetEpoch()
			}, func(*http.Request) (*http.Response, error) {
				calls.Add(1)
				return budgetSuccess(), nil
			})
			c := budgetCandidate()
			c.Chain, c.Token = tc.chain, tc.token
			if advice, err := x.Explain(context.Background(), c); advice != nil || err == nil {
				t.Fatalf("invalid identity accepted: advice=%v err=%v", advice, err)
			}
			if calls.Load() != 0 || clockReads != 0 || !x.next.IsZero() {
				t.Fatalf("identity consumed reservation: calls=%d clock=%d next=%v", calls.Load(), clockReads, x.next)
			}
			if advice, err := x.Explain(context.Background(), budgetCandidate()); err != nil || advice == nil || calls.Load() != 1 || clockReads != 1 {
				t.Fatalf("valid candidate lost budget: advice=%v err=%v calls=%d clock=%d", advice, err, calls.Load(), clockReads)
			}
		})
	}
}

type budgetResult struct {
	advice *model.Advice
	err    error
}

func awaitBudgetResult(t *testing.T, results <-chan budgetResult) budgetResult {
	t.Helper()
	select {
	case result := <-results:
		return result
	case <-time.After(5 * time.Second):
		t.Fatal("offline advisor worker did not join before fixture deadline")
		return budgetResult{}
	}
}

func TestXingchiBudgetCancellationRetainsAttempt(t *testing.T) {
	start := budgetEpoch()
	at := start
	var calls atomic.Int32
	entered := make(chan struct{})
	abort := make(chan struct{})
	x := budgetAdvisor(func() time.Time { return at }, func(r *http.Request) (*http.Response, error) {
		if calls.Add(1) == 1 {
			close(entered)
			select {
			case <-r.Context().Done():
				return nil, r.Context().Err()
			case <-abort:
				return nil, errors.New("offline cancellation fixture aborted")
			}
		}
		return budgetSuccess(), nil
	})
	ctx, cancel := context.WithCancel(context.Background())
	var workers sync.WaitGroup
	workers.Add(1)
	results := make(chan budgetResult, 1)
	go func() {
		defer workers.Done()
		advice, err := x.Explain(ctx, budgetCandidate())
		results <- budgetResult{advice, err}
	}()
	defer func() { cancel(); close(abort); workers.Wait() }()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("request never reached injected transport")
	}
	cancel()
	result := awaitBudgetResult(t, results)
	if result.advice != nil || result.err == nil || result.err.Error() != "advisor transport unavailable" || calls.Load() != 1 {
		t.Fatalf("cancellation: advice=%v err=%v calls=%d", result.advice, result.err, calls.Load())
	}
	if advice, err := x.Explain(context.Background(), budgetCandidate()); advice != nil || err == nil || err.Error() != "advisor request budget exhausted" || calls.Load() != 1 {
		t.Fatalf("cancellation refunded slot: advice=%v err=%v calls=%d", advice, err, calls.Load())
	}
	at = start.Add(time.Minute)
	if advice, err := x.Explain(context.Background(), budgetCandidate()); err != nil || advice == nil || calls.Load() != 2 || !x.next.Equal(start.Add(2*time.Minute)) {
		t.Fatalf("post-cancellation attempt: advice=%v err=%v calls=%d next=%v", advice, err, calls.Load(), x.next)
	}
}

func TestXingchiBudgetConcurrentSingleAttempt(t *testing.T) {
	const count = 32
	start := budgetEpoch()
	var calls, clockReads atomic.Int32
	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	var releaseOnce sync.Once
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	x := budgetAdvisor(func() time.Time {
		clockReads.Add(1)
		return start
	}, func(r *http.Request) (*http.Response, error) {
		calls.Add(1)
		select {
		case entered <- struct{}{}:
		default:
		}
		select {
		case <-release:
			return budgetSuccess(), nil
		case <-r.Context().Done():
			return nil, r.Context().Err()
		}
	})
	ready := make(chan struct{})
	results := make(chan budgetResult, count)
	var workers sync.WaitGroup
	for i := 0; i < count; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-ready
			advice, err := x.Explain(ctx, budgetCandidate())
			results <- budgetResult{advice, err}
		}()
	}
	defer func() {
		cancel()
		releaseOnce.Do(func() { close(release) })
		workers.Wait()
	}()
	close(ready)
	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal("no concurrent caller reached injected transport")
	}
	// The successful attempt cannot complete before all 31 refusals are seen.
	for i := 0; i < count-1; i++ {
		result := awaitBudgetResult(t, results)
		if result.advice != nil || result.err == nil || result.err.Error() != "advisor request budget exhausted" {
			t.Fatalf("concurrent refusal: advice=%v err=%v", result.advice, result.err)
		}
	}
	if calls.Load() != 1 || clockReads.Load() != count || !x.next.Equal(start.Add(time.Minute)) {
		t.Fatalf("concurrent reservation: calls=%d clock=%d next=%v", calls.Load(), clockReads.Load(), x.next)
	}
	releaseOnce.Do(func() { close(release) })
	result := awaitBudgetResult(t, results)
	if result.err != nil || result.advice == nil {
		t.Fatalf("winning attempt: advice=%v err=%v", result.advice, result.err)
	}
	if advice, err := x.Explain(ctx, budgetCandidate()); advice != nil || err == nil || err.Error() != "advisor request budget exhausted" || calls.Load() != 1 || clockReads.Load() != count+1 {
		t.Fatalf("completion refunded slot: advice=%v err=%v calls=%d clock=%d", advice, err, calls.Load(), clockReads.Load())
	}
}
