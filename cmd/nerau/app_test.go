package main

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func waitForAppSignal(t *testing.T, signal <-chan struct{}) {
	t.Helper()
	select {
	case <-signal:
	case <-time.After(5 * time.Second):
		t.Fatal("application task did not reach synchronization point")
	}
}

func TestRunApplicationCancelsAndJoinsSiblingAfterFailure(t *testing.T) {
	failure := errors.New("synthetic component failure")
	started := make(chan struct{})
	canceled := make(chan struct{})
	release := make(chan struct{})
	joined := make(chan error, 1)
	finished := make(chan struct{})
	var siblingRuns atomic.Int32
	var releaseOnce sync.Once
	releaseSibling := func() { releaseOnce.Do(func() { close(release) }) }

	go func() {
		defer close(finished)
		joined <- runApplication(context.Background(),
			applicationTask{name: "failing", run: func(context.Context) error {
				<-started
				return failure
			}},
			applicationTask{name: "sibling", run: func(ctx context.Context) error {
				siblingRuns.Add(1)
				close(started)
				<-ctx.Done()
				close(canceled)
				<-release
				return ctx.Err()
			}},
		)
	}()
	t.Cleanup(func() {
		releaseSibling()
		waitForAppSignal(t, finished)
	})

	waitForAppSignal(t, canceled)
	select {
	case err := <-joined:
		t.Fatalf("application returned before sibling joined: %v", err)
	case <-time.After(50 * time.Millisecond):
	}

	releaseSibling()
	waitForAppSignal(t, finished)
	if err := <-joined; !errors.Is(err, failure) {
		t.Fatalf("runApplication error = %v, want wrapped component failure", err)
	}
	if got := siblingRuns.Load(); got != 1 {
		t.Fatalf("sibling runner count = %d, want 1", got)
	}
}

func TestRunApplicationJoinsTasksBeforeCallerClosesResources(t *testing.T) {
	failure := errors.New("synthetic component failure")
	siblingStarted := make(chan struct{})
	siblingCanceled := make(chan struct{})
	release := make(chan struct{})
	storeClosed := make(chan struct{})
	events := make(chan string, 2)
	returned := make(chan struct{})
	var releaseOnce sync.Once
	releaseSibling := func() { releaseOnce.Do(func() { close(release) }) }

	go func() {
		defer close(returned)
		defer func() {
			events <- "store-close"
			close(storeClosed)
		}()
		_ = runApplication(context.Background(),
			applicationTask{name: "failing", run: func(context.Context) error {
				<-siblingStarted
				return failure
			}},
			applicationTask{name: "sibling", run: func(ctx context.Context) error {
				defer func() { events <- "task-exit" }()
				close(siblingStarted)
				<-ctx.Done()
				close(siblingCanceled)
				<-release
				return ctx.Err()
			}},
		)
	}()
	t.Cleanup(func() {
		releaseSibling()
		waitForAppSignal(t, returned)
	})

	waitForAppSignal(t, siblingCanceled)
	select {
	case <-storeClosed:
		t.Fatal("caller closed resources while a task could still use them")
	case <-time.After(50 * time.Millisecond):
	}

	releaseSibling()
	waitForAppSignal(t, storeClosed)
	first, second := <-events, <-events
	if first != "task-exit" || second != "store-close" {
		t.Fatalf("lifecycle events = [%q %q], want task-exit before store-close", first, second)
	}
}

func TestRunApplicationCancellationJoinsTasks(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	canceled := make(chan struct{})
	release := make(chan struct{})
	joined := make(chan error, 1)
	finished := make(chan struct{})
	var releaseOnce sync.Once
	releaseTask := func() { releaseOnce.Do(func() { close(release) }) }

	go func() {
		defer close(finished)
		joined <- runApplication(ctx,
			applicationTask{name: "first", run: func(taskCtx context.Context) error {
				close(started)
				<-taskCtx.Done()
				close(canceled)
				<-release
				return taskCtx.Err()
			}},
			applicationTask{name: "second", run: func(taskCtx context.Context) error {
				<-started
				<-taskCtx.Done()
				return taskCtx.Err()
			}},
		)
	}()
	t.Cleanup(func() {
		cancel()
		releaseTask()
		waitForAppSignal(t, finished)
	})

	waitForAppSignal(t, started)
	cancel()
	waitForAppSignal(t, canceled)
	select {
	case err := <-joined:
		t.Fatalf("application returned before canceled task joined: %v", err)
	case <-time.After(50 * time.Millisecond):
	}

	releaseTask()
	waitForAppSignal(t, finished)
	if err := <-joined; !errors.Is(err, context.Canceled) {
		t.Fatalf("runApplication error = %v, want context cancellation", err)
	}
}

func TestRunApplicationRejectsUnexpectedNormalReturn(t *testing.T) {
	siblingCanceled := make(chan struct{})
	started := make(chan struct{})
	err := runApplication(context.Background(),
		applicationTask{name: "stopped", run: func(context.Context) error {
			<-started
			return nil
		}},
		applicationTask{name: "sibling", run: func(ctx context.Context) error {
			close(started)
			<-ctx.Done()
			close(siblingCanceled)
			return ctx.Err()
		}},
	)
	if err == nil || !strings.Contains(err.Error(), `application task "stopped" stopped unexpectedly`) {
		t.Fatalf("runApplication error = %v, want unexpected-stop error", err)
	}
	waitForAppSignal(t, siblingCanceled)
}

func TestRunApplicationDoesNotHideUnexpectedCancellation(t *testing.T) {
	siblingStarted := make(chan struct{})
	siblingCanceled := make(chan struct{})
	release := make(chan struct{})
	returned := make(chan error, 1)
	finished := make(chan struct{})
	var releaseOnce sync.Once
	releaseSibling := func() { releaseOnce.Do(func() { close(release) }) }
	go func() {
		defer close(finished)
		returned <- runApplication(context.Background(),
			applicationTask{name: "stopped", run: func(context.Context) error {
				<-siblingStarted
				return context.Canceled
			}},
			applicationTask{name: "sibling", run: func(ctx context.Context) error {
				close(siblingStarted)
				<-ctx.Done()
				close(siblingCanceled)
				<-release
				return ctx.Err()
			}},
		)
	}()
	t.Cleanup(func() {
		releaseSibling()
		waitForAppSignal(t, finished)
	})

	waitForAppSignal(t, siblingCanceled)
	select {
	case err := <-returned:
		t.Fatalf("application returned before sibling joined: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	releaseSibling()
	waitForAppSignal(t, finished)
	err := <-returned
	if err == nil || errors.Is(err, context.Canceled) {
		t.Fatalf("runApplication error = %v, want non-cancellation unexpected-stop error", err)
	}
}

func TestRunApplicationReturnsFirstTaskFailureNotSiblingFailure(t *testing.T) {
	primary := errors.New("primary failure")
	siblingFailure := errors.New("failure during sibling shutdown")
	siblingStarted := make(chan struct{})
	err := runApplication(context.Background(),
		applicationTask{name: "sibling", run: func(ctx context.Context) error {
			close(siblingStarted)
			<-ctx.Done()
			return siblingFailure
		}},
		applicationTask{name: "primary", run: func(context.Context) error {
			<-siblingStarted
			return primary
		}},
	)
	if !errors.Is(err, primary) || errors.Is(err, siblingFailure) {
		t.Fatalf("runApplication error = %v, want first primary failure only", err)
	}
}

func TestRunApplicationRejectsInvalidTaskSet(t *testing.T) {
	var started atomic.Int32
	if err := runApplication(context.Background()); err == nil {
		t.Fatal("runApplication accepted an empty task set")
	}
	if err := runApplication(context.Background(),
		applicationTask{name: "would-start", run: func(context.Context) error {
			started.Add(1)
			return nil
		}},
		applicationTask{name: "missing"},
	); err == nil {
		t.Fatal("runApplication accepted a task without a runner")
	}
	if got := started.Load(); got != 0 {
		t.Fatalf("started %d task(s) for invalid task definitions, want 0", got)
	}
	if err := runApplication(context.Background(), applicationTask{run: func(context.Context) error {
		started.Add(1)
		return nil
	}}); err == nil {
		t.Fatal("runApplication accepted a task without a name")
	}
	if got := started.Load(); got != 0 {
		t.Fatalf("started %d task(s) for invalid task definitions, want 0", got)
	}
}

func TestRunApplicationDoesNotStartTasksForCanceledParent(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var started atomic.Int32
	err := runApplication(ctx, applicationTask{name: "must-not-start", run: func(context.Context) error {
		started.Add(1)
		return nil
	}})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("runApplication error = %v, want parent cancellation", err)
	}
	if got := started.Load(); got != 0 {
		t.Fatalf("started %d task(s) for canceled parent, want 0", got)
	}
}

func TestRunApplicationRejectsNilContext(t *testing.T) {
	if err := runApplication(nil, applicationTask{name: "task", run: func(context.Context) error {
		return nil
	}}); err == nil {
		t.Fatal("runApplication accepted a nil context")
	}
}

