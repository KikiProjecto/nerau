package telegram

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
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
