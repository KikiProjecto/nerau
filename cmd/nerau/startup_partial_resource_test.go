package main

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"testing/synctest"

	"nerau/internal/config"
	"nerau/internal/store"
)

func TestFollowup20261223StartupCleanupPositive(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := startupConfig()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		var mu sync.Mutex
		var events []string
		record := func(event string) {
			mu.Lock()
			defer mu.Unlock()
			events = append(events, event)
		}
		readEvents := func() []string {
			mu.Lock()
			defer mu.Unlock()
			return slices.Clone(events)
		}

		controllerStarted := make(chan struct{})
		pipelineStarted := make(chan struct{})
		releaseController := make(chan struct{})
		releasePipeline := make(chan struct{})
		app := applicationConstructors{
			redis: func(context.Context, config.Redis) (*store.Redis, func(), error) {
				record("redis")
				return &store.Redis{}, func() { record("close redis") }, nil
			},
			postgres: func(context.Context, config.Postgres) (*store.Postgres, func(), error) {
				record("postgres")
				return &store.Postgres{}, func() { record("close postgres") }, nil
			},
			tasks: func(*config.Config, config.Telegram, *store.Redis, *store.Postgres) ([]applicationTask, error) {
				record("assemble")
				return []applicationTask{
					{name: "controller", run: func(ctx context.Context) error {
						record("controller started")
						close(controllerStarted)
						<-ctx.Done()
						<-releaseController
						record("controller joined")
						return ctx.Err()
					}},
					{name: "pipeline", run: func(ctx context.Context) error {
						<-controllerStarted
						record("pipeline started")
						close(pipelineStarted)
						<-ctx.Done()
						<-releasePipeline
						record("pipeline joined")
						return ctx.Err()
					}},
				}, nil
			},
		}

		result := make(chan error, 1)
		go func() { result <- startApplication(ctx, cfg, config.Telegram{}, app) }()
		<-controllerStarted
		<-pipelineStarted
		synctest.Wait()
		if got := readEvents(); !slices.Equal(got, []string{"redis", "postgres", "assemble", "controller started", "pipeline started"}) {
			t.Fatalf("pre-cancel events=%v", got)
		}

		cancel()
		synctest.Wait()
		if len(result) != 0 || slices.Contains(readEvents(), "close redis") || slices.Contains(readEvents(), "close postgres") {
			t.Fatal("startup returned or released resources before workers were released")
		}
		close(releaseController)
		synctest.Wait()
		close(releasePipeline)
		if err := <-result; !errors.Is(err, context.Canceled) {
			t.Fatalf("startup error=%v, want parent cancellation", err)
		}
		want := []string{"redis", "postgres", "assemble", "controller started", "pipeline started", "controller joined", "pipeline joined", "close postgres", "close redis"}
		if got := readEvents(); !slices.Equal(got, want) {
			t.Fatalf("events=%v, want %v", got, want)
		}
	})
}

func TestFollowup20261223StartupRedisErrorCleanup(t *testing.T) {
	cfg := startupConfig()
	failure := errors.New("synthetic Redis acquisition failure")
	var events []string
	postgresCalls, taskCalls, workerCalls := 0, 0, 0
	app := applicationConstructors{
		redis: func(context.Context, config.Redis) (*store.Redis, func(), error) {
			events = append(events, "redis")
			return &store.Redis{}, func() { events = append(events, "close redis") }, failure
		},
		postgres: func(context.Context, config.Postgres) (*store.Postgres, func(), error) {
			postgresCalls++
			return nil, nil, errors.New("unexpected PostgreSQL constructor")
		},
		tasks: func(*config.Config, config.Telegram, *store.Redis, *store.Postgres) ([]applicationTask, error) {
			taskCalls++
			return []applicationTask{{name: "unexpected", run: func(context.Context) error {
				workerCalls++
				return nil
			}}}, nil
		},
	}

	err := startApplication(t.Context(), cfg, config.Telegram{}, app)
	want := []string{"redis", "close redis"}
	if err != failure || !slices.Equal(events, want) || postgresCalls != 0 || taskCalls != 0 || workerCalls != 0 {
		t.Fatalf("events=%v error=%v postgres calls=%d task calls=%d; want %v, original error, and no later calls", events, err, postgresCalls, taskCalls, want)
	}
}

func TestFollowup20261223StartupPostgresErrorCleanup(t *testing.T) {
	cfg := startupConfig()
	failure := errors.New("synthetic PostgreSQL acquisition failure")
	var events []string
	taskCalls, workerCalls := 0, 0
	app := applicationConstructors{
		redis: func(context.Context, config.Redis) (*store.Redis, func(), error) {
			events = append(events, "redis")
			return &store.Redis{}, func() { events = append(events, "close redis") }, nil
		},
		postgres: func(context.Context, config.Postgres) (*store.Postgres, func(), error) {
			events = append(events, "postgres")
			return &store.Postgres{}, func() { events = append(events, "close postgres") }, failure
		},
		tasks: func(*config.Config, config.Telegram, *store.Redis, *store.Postgres) ([]applicationTask, error) {
			taskCalls++
			return []applicationTask{{name: "unexpected", run: func(context.Context) error {
				workerCalls++
				return nil
			}}}, nil
		},
	}

	err := startApplication(t.Context(), cfg, config.Telegram{}, app)
	want := []string{"redis", "postgres", "close postgres", "close redis"}
	if err != failure || !slices.Equal(events, want) || taskCalls != 0 || workerCalls != 0 {
		t.Fatalf("events=%v error=%v task calls=%d; want %v, original error, and no task assembly", events, err, taskCalls, want)
	}
}
