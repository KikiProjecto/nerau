package source

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"nerau/internal/model"
)

// APIClient bounds response size, time and request rate for public providers.
// No error includes a request URL or provider-controlled response body.
type APIClient struct {
	HTTP    *http.Client
	mu      sync.Mutex
	next    map[string]time.Time
	blocked map[string]time.Time
}

func NewAPIClient(timeout time.Duration) *APIClient {
	return &APIClient{HTTP: &http.Client{
		Timeout: timeout,
		// Never forward authorization or RPC URL credentials across redirects.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport: &http.Transport{
			MaxIdleConns: 128, MaxIdleConnsPerHost: 32,
			IdleConnTimeout: 90 * time.Second, ForceAttemptHTTP2: true,
		},
	}, next: make(map[string]time.Time), blocked: make(map[string]time.Time)}
}

func (c *APIClient) getJSON(ctx context.Context, endpoint string, headers map[string]string, out any) error {
	return c.requestJSON(ctx, http.MethodGet, endpoint, headers, nil, out)
}

func (c *APIClient) postJSON(ctx context.Context, endpoint string, headers map[string]string, body, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("encode JSON request: %w", err)
	}
	return c.requestJSON(ctx, http.MethodPost, endpoint, headers, payload, out)
}

func (c *APIClient) requestJSON(ctx context.Context, method, endpoint string, headers map[string]string, body []byte, out any) error {
	if c == nil || c.HTTP == nil {
		return fmt.Errorf("%w: HTTP client not configured", model.ErrUnavailable)
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Hostname() == "" || !secureRPCURL(u) {
		return fmt.Errorf("%w: endpoint must use HTTPS or loopback HTTP", model.ErrUnavailable)
	}
	if c.HTTP.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.HTTP.Timeout)
		defer cancel()
	}
	if err := c.wait(ctx, u); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("%w: invalid HTTP request", model.ErrUnavailable)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		if v != "" {
			req.Header.Set(k, v)
		}
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("%w: HTTP transport failed", model.ErrUnavailable)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode == http.StatusTooManyRequests {
		c.mu.Lock()
		if c.blocked == nil {
			c.blocked = make(map[string]time.Time)
		}
		if until := retryAt(res.Header.Get("Retry-After"), time.Now()); until.After(c.blocked[u.Host]) {
			c.blocked[u.Host] = until
		}
		c.mu.Unlock()
	}
	if res.StatusCode/100 != 2 {
		return fmt.Errorf("%w: HTTP %d", model.ErrUnavailable, res.StatusCode)
	}
	if err := decodeJSONBody(res.Body, out); err != nil {
		return fmt.Errorf("%w: %w", model.ErrUnavailable, err)
	}
	return nil
}

// wait reserves a per-origin request slot. Loopback is unpaced for local
// fixtures. A 429 opens a short circuit; callers do not hammer or retry it.
func (c *APIClient) wait(ctx context.Context, u *url.URL) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	now := time.Now()
	if c.blocked[u.Host].After(now) {
		c.mu.Unlock()
		return fmt.Errorf("%w: provider rate-limit cooldown", model.ErrUnavailable)
	}
	if u.Scheme == "http" && secureRPCURL(u) {
		c.mu.Unlock()
		return ctx.Err()
	}
	if c.next == nil {
		c.next = make(map[string]time.Time)
	}
	when := c.next[u.Host]
	if when.Before(now) {
		when = now
	}
	if deadline, ok := ctx.Deadline(); ok && when.After(deadline) {
		c.mu.Unlock()
		return fmt.Errorf("%w: provider request budget exhausted", model.ErrUnavailable)
	}
	c.next[u.Host] = when.Add(500 * time.Millisecond)
	c.mu.Unlock()
	timer := time.NewTimer(time.Until(when))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		c.mu.Lock()
		defer c.mu.Unlock()
		if err := ctx.Err(); err != nil {
			return err
		}
		if c.blocked[u.Host].After(time.Now()) {
			return fmt.Errorf("%w: provider rate-limit cooldown", model.ErrUnavailable)
		}
		return nil
	}
}

func retryAt(header string, now time.Time) time.Time {
	delay := time.Second
	if n, err := strconv.Atoi(header); err == nil && n > 0 {
		delay = time.Duration(min(n, 60)) * time.Second
	} else if at, err := http.ParseTime(header); err == nil && at.After(now) {
		delay = min(at.Sub(now), time.Minute)
	}
	return now.Add(delay)
}

func decodeJSONBody(body io.Reader, out any) error {
	const maxResponseBytes = 1 << 20
	data, err := io.ReadAll(io.LimitReader(body, maxResponseBytes+1))
	if err != nil {
		return fmt.Errorf("read JSON response failed")
	}
	if len(data) > maxResponseBytes {
		return fmt.Errorf("JSON response exceeds %d bytes", maxResponseBytes)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(out); err != nil {
		return fmt.Errorf("malformed JSON response")
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return fmt.Errorf("response contains trailing data")
	}
	return nil
}
