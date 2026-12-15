package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/PaulSonOfLars/gotgbot/v2"

	"nerau/internal/model"
)

func receivePollingSignal(t *testing.T, signal <-chan struct{}) {
	t.Helper()
	select {
	case <-signal:
	case <-time.After(5 * time.Second):
		t.Fatal("polling lifecycle did not reach synchronization point")
	}
}

func TestRunPollingLifecycleCancellationDuringStartStopsAfterStartReturns(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{})
	releaseStart := make(chan struct{})
	stopped := make(chan struct{})
	result := make(chan error, 1)
	finished := make(chan struct{})
	var stopCalls atomic.Int32
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseStart) }) }

	go func() {
		defer close(finished)
		result <- runPollingLifecycle(ctx, func() error {
			close(started)
			<-releaseStart
			return nil
		}, func() error {
			stopCalls.Add(1)
			close(stopped)
			return nil
		})
	}()
	t.Cleanup(func() {
		cancel()
		release()
		receivePollingSignal(t, finished)
	})
	receivePollingSignal(t, started)
	cancel()
	select {
	case <-stopped:
		t.Fatal("updater stopped before polling startup returned")
	case err := <-result:
		t.Fatalf("lifecycle returned before polling startup completed: %v", err)
	default:
	}
	release()
	receivePollingSignal(t, stopped)
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Fatalf("lifecycle error = %v, want context cancellation", err)
	}
	if got := stopCalls.Load(); got != 1 {
		t.Fatalf("updater stop count = %d, want 1", got)
	}
}

func TestRunPollingLifecycleCanceledBeforeStartDoesNotStartUpdater(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var starts, stops atomic.Int32
	err := runPollingLifecycle(ctx, func() error {
		starts.Add(1)
		return nil
	}, func() error {
		stops.Add(1)
		return nil
	})
	if !errors.Is(err, context.Canceled) || starts.Load() != 0 || stops.Load() != 0 {
		t.Fatalf("lifecycle error=%v starts=%d stops=%d", err, starts.Load(), stops.Load())
	}
}

func TestRunPollingLifecycleStartFailureDoesNotStopUpdater(t *testing.T) {
	startErr := errors.New("synthetic polling start failure")
	var stops atomic.Int32
	err := runPollingLifecycle(context.Background(), func() error {
		return startErr
	}, func() error {
		stops.Add(1)
		return nil
	})
	if !errors.Is(err, startErr) || stops.Load() != 0 {
		t.Fatalf("lifecycle error=%v stops=%d", err, stops.Load())
	}
}

func TestRunPollingLifecyclePreservesUpdaterStopFailure(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	stopErr := errors.New("synthetic updater stop failure")
	err := runPollingLifecycle(ctx, func() error {
		cancel()
		return nil
	}, func() error { return stopErr })
	if err == nil || err.Error() != "telegram updater shutdown failed" {
		t.Fatalf("lifecycle error=%v, want sanitized updater stop failure", err)
	}
}

// Pause after receiving the last update, before it can register its handler.
type pausedDispatcher struct {
	received, register, stopping, finish chan struct{}
}

func (d pausedDispatcher) Start(_ *gotgbot.Bot, updates <-chan json.RawMessage) {
	for range updates {
		close(d.received)
		<-d.register
	}
}

func (d pausedDispatcher) Stop() {
	close(d.stopping)
	<-d.finish
}

func TestJoiningDispatcherWaitsForLastRegistrationAndHandler(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := pausedDispatcher{make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})}
		wrapped := newJoiningDispatcher(d)
		updates := make(chan json.RawMessage, 1)
		updates <- json.RawMessage(`{}`)
		close(updates)
		returned := make(chan struct{})
		go func() { wrapped.Stop(); close(returned) }()
		assertWaiting := func() {
			t.Helper()
			synctest.Wait()
			select {
			case <-d.stopping:
				t.Fatal("dispatcher stopped before the last handler was registered")
			default:
			}
		}
		assertWaiting()
		go wrapped.Start(nil, updates)
		<-d.received
		assertWaiting()
		close(d.register)
		<-d.stopping
		synctest.Wait()
		select {
		case <-returned:
			t.Fatal("shutdown returned while the handler was active")
		default:
		}
		close(d.finish)
		<-returned
	})
}

type pollingClient struct {
	settingCallbackClient
	polling, sending chan struct{}
	fail             bool
}

func (c *pollingClient) RequestWithContext(ctx context.Context, _ string, method string, _ map[string]any, _ *gotgbot.RequestOpts) (json.RawMessage, error) {
	if c.fail {
		return nil, errors.New("private transport details")
	}
	switch method {
	case "deleteWebhook":
		return json.RawMessage(`true`), nil
	case "getUpdates":
		close(c.polling)
	case "sendMessage":
		close(c.sending)
	default:
		return nil, errors.New("unexpected transport request")
	}
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestPollingJoinsUpdaterAndHonorsNotificationCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		c := &pollingClient{polling: make(chan struct{}), sending: make(chan struct{})}
		client := &gotgbot.Bot{BotClient: c}
		b := New("fixture", 7, nil, nil, nil)
		stopped := make(chan error, 1)
		go func() { stopped <- b.poll(ctx, client) }()
		<-c.polling
		synctest.Wait()
		if b.bot.Load() != client {
			t.Fatal("running updater did not publish the initialized client")
		}
		notified := make(chan error, 1)
		go func() { notified <- b.Notify(ctx, model.Notification{Kind: "error", Text: "offline"}) }()
		<-c.sending
		cancel()
		if !errors.Is(<-notified, context.Canceled) || !errors.Is(<-stopped, context.Canceled) || b.bot.Load() != nil || b.handlerContext().Err() == nil {
			t.Fatal("polling or delivery outlived cancellation")
		}
		if err := b.Notify(t.Context(), model.Notification{}); err == nil {
			t.Fatal("delivery reported success after shutdown")
		}
	})
}

func TestPollingFailureDoesNotPublishClientOrReturnTransportDetails(t *testing.T) {
	b := New("fixture", 7, nil, nil, nil)
	client := &gotgbot.Bot{BotClient: &pollingClient{fail: true}}
	if err := b.poll(t.Context(), client); err == nil || err.Error() != "telegram polling failed" || b.bot.Load() != nil {
		t.Fatalf("failed startup: %v", err)
	}
	b.bot.Store(client)
	if err := b.Notify(t.Context(), model.Notification{}); err == nil || err.Error() != "telegram notification delivery failed" {
		t.Fatalf("notification error: %v", err)
	}
}
