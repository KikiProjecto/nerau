package main

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"nerau/internal/config"
	"nerau/internal/model"
	"nerau/internal/store"
)

func startupConfig() *config.Config {
	return &config.Config{
		Solana:         config.Solana{Chain: model.ChainSolana, ReconnectMinMs: 500, ReconnectMaxMs: 15000},
		TelegramChatID: 7, Redis: config.Redis{Addr: "unused"},
		Postgres: config.Postgres{Enabled: true, DSN: "unused"},
		APIs:     config.APIs{UseMocks: true, Timeout: time.Second},
		Trade:    config.Trade{AmountSOL: 0.1, DryRun: true, SlippagePct: 5},
		Limits: config.Limits{WindowSeconds: 60, MinKOLs: 3, MinScore: 85, MaxTokenAgeMin: 1440,
			MinLiquidityUSD: 20000, MinVolume5mUSD: 50000, MinMentions15m: 10, Workers: 1},
		Risk: config.Risk{MaxOpenPositions: 5, MaxExposureSOL: 0.5, MaxPositionSOL: 0.2, MonitorSeconds: 1},
	}
}

func TestStartupRefusesUnusableConfiguredSettingsBeforeRedis(t *testing.T) {
	for _, tc := range []struct {
		name, field string
		change      func(*config.Trade)
	}{
		{"amount", "TRADE_AMOUNT_SOL", func(x *config.Trade) { x.AmountSOL = 10.01 }},
		{"zero-slippage", "TRADE_SLIPPAGE_PCT", func(x *config.Trade) { x.SlippagePct = 0 }},
		{"high-slippage", "TRADE_SLIPPAGE_PCT", func(x *config.Trade) { x.SlippagePct = 50.01 }},
		{"tip", "TRADE_JITO_TIP_SOL", func(x *config.Trade) { x.TipSOL = 0.101 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := startupConfig()
			cfg.Postgres = config.Postgres{}
			tc.change(&cfg.Trade)
			calls := 0
			app := applicationConstructors{
				redis: func(context.Context, config.Redis) (*store.Redis, func(), error) {
					calls++
					return nil, nil, errors.New("unexpected Redis constructor")
				},
				tasks: func(*config.Config, config.Telegram, *store.Redis, *store.Postgres) ([]applicationTask, error) {
					panic("unexpected assembly")
				},
			}
			err := startApplication(t.Context(), cfg, config.Telegram{}, app)
			if calls != 0 || err == nil || !strings.Contains(err.Error(), tc.field) {
				t.Fatalf("expected %s refusal before acquiring resources, constructor calls=%d err=%v", tc.field, calls, err)
			}
		})
	}
}

func TestStartupRejectsBeforeConstructingResources(t *testing.T) {
	for _, mode := range []string{"canceled", "invalid configuration", "unknown operator", "wrong operator", "missing DSN", "live mock", "missing constructor"} {
		t.Run(mode, func(t *testing.T) {
			cfg := startupConfig()
			tg := config.Telegram{Token: "fixture", AdminChatID: 7}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			app := applicationConstructors{
				redis: func(context.Context, config.Redis) (*store.Redis, func(), error) {
					panic("unexpected Redis constructor")
				},
				postgres: func(context.Context, config.Postgres) (*store.Postgres, func(), error) {
					panic("unexpected Postgres constructor")
				},
				tasks: func(*config.Config, config.Telegram, *store.Redis, *store.Postgres) ([]applicationTask, error) {
					panic("unexpected runtime assembly")
				},
			}
			switch mode {
			case "canceled":
				cancel()
			case "invalid configuration":
				cfg.Risk.MonitorSeconds = 0
			case "unknown operator":
				tg.AdminChatID = 0
			case "wrong operator":
				tg.AdminChatID++
			case "missing DSN":
				cfg.Postgres.DSN = ""
			case "live mock":
				cfg.Trade.Enabled, cfg.Trade.DryRun = true, false
			case "missing constructor":
				app.postgres = nil
			}
			if err := startApplication(ctx, cfg, tg, app); err == nil {
				t.Fatal("invalid startup accepted")
			}
		})
	}
}

func TestStartupClosesOnlyOwnedResourcesAfterJoin(t *testing.T) {
	for _, test := range []struct {
		phase string
		want  []string
	}{
		{"redis failed", []string{"redis"}},
		{"canceled after redis", []string{"redis", "close redis"}},
		{"postgres failed", []string{"redis", "postgres", "close redis"}},
		{"canceled after postgres", []string{"redis", "postgres", "close postgres", "close redis"}},
		{"assembly failed", []string{"redis", "postgres", "assemble", "close postgres", "close redis"}},
		{"worker failed", []string{"redis", "postgres", "assemble", "joined", "close postgres", "close redis"}},
		{"no postgres", []string{"redis", "assemble", "joined", "close redis"}},
	} {
		t.Run(test.phase, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				cfg := startupConfig()
				cfg.Postgres.Enabled = test.phase != "no postgres"
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				failure := errors.New("synthetic failure")
				var events []string
				record := func(event string) { events = append(events, event) }
				started, release := make(chan struct{}), make(chan struct{})
				app := applicationConstructors{
					redis: func(context.Context, config.Redis) (*store.Redis, func(), error) {
						record("redis")
						if test.phase == "redis failed" {
							return nil, nil, failure
						}
						if test.phase == "canceled after redis" {
							cancel()
						}
						return &store.Redis{}, func() { record("close redis") }, nil
					},
					postgres: func(context.Context, config.Postgres) (*store.Postgres, func(), error) {
						record("postgres")
						if test.phase == "postgres failed" {
							return nil, nil, failure
						}
						if test.phase == "canceled after postgres" {
							cancel()
						}
						return &store.Postgres{}, func() { record("close postgres") }, nil
					},
					tasks: func(_ *config.Config, _ config.Telegram, r *store.Redis, pg *store.Postgres) ([]applicationTask, error) {
						record("assemble")
						if r == nil || (pg != nil) != cfg.Postgres.Enabled {
							t.Error("wrong store handles")
						}
						if test.phase == "assembly failed" {
							return nil, failure
						}
						return []applicationTask{
							{name: "controller", run: func(context.Context) error { <-started; return failure }},
							{name: "pipeline", run: func(ctx context.Context) error {
								close(started)
								<-ctx.Done()
								<-release
								record("joined")
								return ctx.Err()
							}},
						}, nil
					},
				}
				result := make(chan error, 1)
				go func() { result <- startApplication(ctx, cfg, config.Telegram{}, app) }()
				synctest.Wait()
				if slices.Contains(test.want, "joined") && (len(result) != 0 || slices.Contains(events, "close redis") || slices.Contains(events, "close postgres")) {
					t.Fatal("resource released before sibling returned")
				}
				close(release)
				wantErr := failure
				if ctx.Err() != nil {
					wantErr = ctx.Err()
				}
				if err := <-result; !errors.Is(err, wantErr) || !slices.Equal(events, test.want) {
					t.Fatalf("events=%v err=%v, want %v and %v", events, err, test.want, wantErr)
				}
			})
		})
	}
}
