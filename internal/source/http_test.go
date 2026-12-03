package source

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nerau/internal/model"
)

type cooldownRoundTripper func(*http.Request) (*http.Response, error)

func (f cooldownRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

type cooldownWaitContext struct {
	context.Context
	once    sync.Once
	waiting chan struct{}
	release chan struct{}
}

func (c *cooldownWaitContext) Done() <-chan struct{} {
	c.once.Do(func() {
		close(c.waiting)
		<-c.release
	})
	return c.Context.Done()
}

func TestHTTPQueuedRequestRechecksCooldown(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	entered := make(chan struct{})
	respond := make(chan struct{})
	var calls atomic.Int32
	c := NewAPIClient(0)
	c.HTTP.Transport = cooldownRoundTripper(func(r *http.Request) (*http.Response, error) {
		if calls.Add(1) == 1 {
			close(entered)
			select {
			case <-respond:
			case <-r.Context().Done():
				return nil, r.Context().Err()
			}
			return &http.Response{StatusCode: 429, Header: http.Header{"Retry-After": {"60"}}, Body: io.NopCloser(strings.NewReader(""))}, nil
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("{}"))}, nil
	})
	first := make(chan error, 1)
	go func() {
		var out any
		first <- c.getJSON(ctx, "https://example.invalid/first", nil, &out)
	}()
	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal("first transport did not start")
	}
	queuedCtx := &cooldownWaitContext{Context: ctx, waiting: make(chan struct{}), release: make(chan struct{})}
	defer func() {
		select {
		case <-queuedCtx.release:
		default:
			close(queuedCtx.release)
		}
	}()
	queued := make(chan error, 1)
	go func() {
		var out any
		queued <- c.getJSON(queuedCtx, "https://example.invalid/queued", nil, &out)
	}()
	select {
	case <-queuedCtx.waiting:
	case <-ctx.Done():
		t.Fatal("queued request did not reserve its slot")
	}
	close(respond)
	if err := <-first; !errors.Is(err, model.ErrUnavailable) {
		t.Fatalf("first error=%v", err)
	}
	close(queuedCtx.release)
	select {
	case err := <-queued:
		if !errors.Is(err, model.ErrUnavailable) {
			t.Fatalf("queued error=%v, calls=%d", err, calls.Load())
		}
	case <-ctx.Done():
		t.Fatal("queued request did not finish")
	}
	if calls.Load() != 1 {
		t.Fatalf("queued request reached transport after cooldown: calls=%d", calls.Load())
	}
}

func TestHTTPConcurrentCooldownCannotBeShortened(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	entered := []chan struct{}{make(chan struct{}), make(chan struct{})}
	respond := []chan struct{}{make(chan struct{}), make(chan struct{})}
	var calls atomic.Int32
	c := NewAPIClient(0)
	c.HTTP.Transport = cooldownRoundTripper(func(r *http.Request) (*http.Response, error) {
		i := int(calls.Add(1)) - 1
		close(entered[i])
		select {
		case <-respond[i]:
		case <-r.Context().Done():
			return nil, r.Context().Err()
		}
		return &http.Response{StatusCode: 429, Header: http.Header{"Retry-After": {[]string{"60", "1"}[i]}}, Body: io.NopCloser(strings.NewReader(""))}, nil
	})
	errs := []chan error{make(chan error, 1), make(chan error, 1)}
	for i := range 2 {
		c.mu.Lock()
		c.next["example.invalid"] = time.Time{}
		c.mu.Unlock()
		go func() {
			var out any
			errs[i] <- c.getJSON(ctx, "https://example.invalid", nil, &out)
		}()
		select {
		case <-entered[i]:
		case <-ctx.Done():
			t.Fatal("concurrent transport did not start")
		}
	}
	close(respond[0])
	if err := <-errs[0]; !errors.Is(err, model.ErrUnavailable) {
		t.Fatalf("first error=%v", err)
	}
	c.mu.Lock()
	before := c.blocked["example.invalid"]
	c.mu.Unlock()
	close(respond[1])
	if err := <-errs[1]; !errors.Is(err, model.ErrUnavailable) {
		t.Fatalf("second error=%v", err)
	}
	c.mu.Lock()
	after := c.blocked["example.invalid"]
	c.mu.Unlock()
	if !after.Equal(before) {
		t.Fatalf("shorter response changed cooldown: before=%s after=%s", before, after)
	}
}

func TestHTTPWaitAdmissionBoundaries(t *testing.T) {
	u, err := url.Parse("https://example.invalid")
	if err != nil {
		t.Fatal(err)
	}
	t.Run("expired cooldown", func(t *testing.T) {
		c := NewAPIClient(0)
		c.blocked[u.Host] = time.Now().Add(-time.Second)
		if err := c.wait(context.Background(), u); err != nil {
			t.Fatalf("expired cooldown rejected: %v", err)
		}
	})
	t.Run("exhausted budget", func(t *testing.T) {
		c := NewAPIClient(0)
		c.next[u.Host] = time.Now().Add(time.Hour)
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := c.wait(ctx, u); !errors.Is(err, model.ErrUnavailable) {
			t.Fatalf("budget error=%v", err)
		}
	})
	t.Run("already canceled", func(t *testing.T) {
		c := NewAPIClient(0)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if err := c.wait(ctx, u); !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled error=%v", err)
		}
		if len(c.next) != 0 {
			t.Fatal("canceled request reserved a slot")
		}
	})
	t.Run("canceled queued request", func(t *testing.T) {
		c := NewAPIClient(0)
		base, cancel := context.WithCancel(context.Background())
		ctx := &cooldownWaitContext{Context: base, waiting: make(chan struct{}), release: make(chan struct{})}
		defer cancel()
		done := make(chan error, 1)
		go func() { done <- c.wait(ctx, u) }()
		<-ctx.waiting
		cancel()
		close(ctx.release)
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled error=%v", err)
		}
	})
}

func TestJSONBodyRejectsIncompleteTrailingAndOversizedResponses(t *testing.T) {
	for _, body := range []string{"", `{"a":`, `{} {}`, `{} trailing`, strings.Repeat(" ", 1<<20) + `{}`} {
		var got map[string]any
		if err := decodeJSONBody(strings.NewReader(body), &got); err == nil {
			t.Fatalf("accepted malformed or oversized response, length %d", len(body))
		}
	}
	var got map[string]any
	if err := decodeJSONBody(strings.NewReader("{}\n "), &got); err != nil {
		t.Fatal(err)
	}
}

func TestJSONBodyRejectsDuplicateObjectKeysAtEveryDepth(t *testing.T) {
	for name, body := range map[string]string{
		"top-level duplicate":    `{"status":"safe","status":"unsafe"}`,
		"escaped-equivalent":     `{"mintAuthority":null,"mint\u0041uthority":"authority"}`,
		"case-aliased safety key": `{"mintAuthority":null,"MintAuthority":"authority"}`,
		"nested safety field":    `{"result":{"token":{"honeypot":false,"honeypot":true}}}`,
		"array object":           `[{"id":1,"id":2}]`,
	} {
		t.Run(name, func(t *testing.T) {
			var got any
			if err := decodeJSONBody(strings.NewReader(body), &got); err == nil {
				t.Fatalf("accepted duplicate JSON keys in %s", body)
			}
		})
	}
}

func TestJSONBodyAllowsSameObjectKeyInSeparateObjects(t *testing.T) {
	var got map[string]any
	if err := decodeJSONBody(strings.NewReader(`{"left":{"id":1},"right":{"id":2}}`), &got); err != nil {
		t.Fatalf("rejected non-duplicate nested keys: %v", err)
	}
}

func TestHTTPCooldownAvoidsRepeatedCalls(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(429)
	}))
	defer srv.Close()
	c := NewAPIClient(time.Second)
	for range 2 {
		var out any
		if err := c.getJSON(context.Background(), srv.URL, nil, &out); !errors.Is(err, model.ErrUnavailable) {
			t.Fatalf("error=%v", err)
		}
	}
	if requests.Load() != 1 {
		t.Fatalf("made %d calls during cooldown", requests.Load())
	}
}

func TestHTTPDoesNotFollowRedirectOrEchoCredentials(t *testing.T) {
	var calls atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); w.Write([]byte(`{}`)) }))
	defer target.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, 302) }))
	defer srv.Close()
	var out any
	err := NewAPIClient(time.Second).getJSON(context.Background(), srv.URL+"/opaque-test-credential?key=opaque-test-credential", map[string]string{"Authorization": "Bearer opaque-test-credential"}, &out)
	if err == nil || strings.Contains(err.Error(), "opaque-test-credential") || calls.Load() != 0 {
		t.Fatalf("unsafe redirect/error: %v calls=%d", err, calls.Load())
	}
}

func TestHTTPCancellationIsBounded(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var out any
	if err := NewAPIClient(time.Second).getJSON(ctx, "https://example.invalid", nil, &out); !errors.Is(err, context.Canceled) {
		t.Fatalf("error=%v", err)
	}
}
