package pipeline

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"nerau/internal/model"
)

type lifecycleWallets struct{}

func (lifecycleWallets) Wallets(context.Context) ([]string, error)   { return nil, nil }
func (lifecycleWallets) AddWallet(context.Context, string) error     { return nil }
func (lifecycleWallets) Ping(context.Context) (time.Duration, error) { return 0, nil }

type lifecycleListener struct {
	started, stopped, release, finished chan struct{}
	stop                                <-chan struct{}
	err                                 error
}

func (l *lifecycleListener) Run(ctx context.Context, _ []string, _ chan<- model.BuyEvent) error {
	close(l.started)
	select {
	case <-ctx.Done():
	case <-l.stop:
	}
	close(l.stopped)
	<-l.release
	close(l.finished)
	return l.err
}

type lifecyclePositions struct {
	*memPositions
	entered, canceled, release chan struct{}
	enteredOnce, canceledOnce  sync.Once
}

func (s *lifecyclePositions) Positions(ctx context.Context, _ int64) ([]model.Position, error) {
	s.enteredOnce.Do(func() { close(s.entered) })
	<-ctx.Done()
	s.canceledOnce.Do(func() { close(s.canceled) })
	<-s.release
	return nil, ctx.Err()
}

func lifecycleWait(t *testing.T, signal <-chan struct{}) {
	t.Helper()
	select {
	case <-signal:
	case <-time.After(5 * time.Second):
		t.Fatal("pipeline fixture did not reach synchronization point")
	}
}

func TestPipelineRunJoinsListenerBeforeReturning(t *testing.T) {
	p, _, _ := buyAccountingPipeline(true)
	p.state = lifecycleWallets{}
	l := &lifecycleListener{started: make(chan struct{}), stopped: make(chan struct{}), release: make(chan struct{}), finished: make(chan struct{})}
	p.sources.Listener = l
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	finished := make(chan struct{})
	var release sync.Once
	go func() { defer close(finished); done <- p.Run(ctx) }()
	t.Cleanup(func() { cancel(); release.Do(func() { close(l.release) }); lifecycleWait(t, finished) })
	lifecycleWait(t, l.started)
	cancel()
	lifecycleWait(t, l.stopped)
	select {
	case err := <-done:
		t.Fatalf("Run returned before listener released its resources: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	release.Do(func() { close(l.release) })
	lifecycleWait(t, finished)
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("Run error = %v", err)
	}
	lifecycleWait(t, l.finished)
}

func TestPipelineRunJoinsMonitorOnCancellationOrListenerExit(t *testing.T) {
	for _, outcome := range []string{"canceled", "listener error", "listener nil"} {
		t.Run(outcome, func(t *testing.T) {
			p, _, _ := buyAccountingPipeline(true)
			p.cfg.Risk.MonitorSeconds = 1
			p.state = lifecycleWallets{}
			stop := make(chan struct{})
			l := &lifecycleListener{started: make(chan struct{}), stopped: make(chan struct{}), release: make(chan struct{}), finished: make(chan struct{}), stop: stop}
			failure := errors.New("synthetic listener failure")
			if outcome == "listener error" {
				l.err = failure
			}
			p.sources.Listener = l
			s := &lifecyclePositions{memPositions: newMemPositions(), entered: make(chan struct{}), canceled: make(chan struct{}), release: make(chan struct{})}
			p.positions = s
			ctx, cancel := context.WithCancel(context.Background())
			done, finished := make(chan error, 1), make(chan struct{})
			var releaseListener, releaseMonitor sync.Once
			go func() { defer close(finished); done <- p.Run(ctx) }()
			t.Cleanup(func() {
				cancel()
				releaseListener.Do(func() { close(l.release) })
				releaseMonitor.Do(func() { close(s.release) })
				lifecycleWait(t, finished)
			})
			lifecycleWait(t, l.started)
			lifecycleWait(t, s.entered)
			if outcome == "canceled" {
				cancel()
			} else {
				close(stop)
			}
			releaseListener.Do(func() { close(l.release) })
			lifecycleWait(t, s.canceled)
			select {
			case err := <-done:
				t.Fatalf("Run returned while monitor still held a dependency: %v", err)
			case <-time.After(50 * time.Millisecond):
			}
			releaseMonitor.Do(func() { close(s.release) })
			lifecycleWait(t, finished)
			err := <-done
			if outcome == "canceled" && !errors.Is(err, context.Canceled) || outcome == "listener error" && !errors.Is(err, failure) || outcome == "listener nil" && (err == nil || errors.Is(err, context.Canceled)) {
				t.Fatalf("Run lost termination cause: %v", err)
			}
			lifecycleWait(t, l.finished)
		})
	}
}
