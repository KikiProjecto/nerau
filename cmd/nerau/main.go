// Command nerau runs the meme coin sniper bot described in nerau.md.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"nerau/internal/ai"
	"nerau/internal/config"
	"nerau/internal/engine"
	"nerau/internal/exec"
	"nerau/internal/pipeline"
	"nerau/internal/source"
	"nerau/internal/store"
	"nerau/internal/telegram"
)

func main() {
	if err := run(); err != nil && !errors.Is(err, context.Canceled) {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) > 1 {
		if os.Args[1] == "self-test" {
			if len(os.Args) != 2 {
				return fmt.Errorf("usage: nerau self-test")
			}
			return selfTest(os.Stdout)
		}
		if os.Args[1] == "wallet-study" {
			return walletStudy(os.Args[2:], os.Stdout)
		}
		if os.Args[1] == "inspect" {
			return inspect(os.Args[2:], os.Stdout)
		}
		if os.Args[1] == "research" {
			return research(os.Args[2:])
		}
		if os.Args[1] == "apis" {
			return apis(os.Args[2:], os.Stdout)
		}
		return fmt.Errorf("usage: nerau [self-test | inspect [--mock] <mint> | research [--mock] | wallet-study --manifest FILE | apis list|request|check]")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	setupLogging(cfg.LogLevel)
	return startApplication(ctx, cfg, config.TelegramConfig(), productionConstructors())
}

// The application acquires stores only after configuration has passed, and
// releases them in reverse order after runApplication has joined both tasks.
type applicationConstructors struct {
	redis    func(context.Context, config.Redis) (*store.Redis, func(), error)
	postgres func(context.Context, config.Postgres) (*store.Postgres, func(), error)
	tasks    func(*config.Config, config.Telegram, *store.Redis, *store.Postgres) ([]applicationTask, error)
}

func productionConstructors() applicationConstructors {
	return applicationConstructors{
		redis: func(ctx context.Context, c config.Redis) (*store.Redis, func(), error) {
			r, err := store.NewRedis(ctx, c.Addr, c.Password, c.DB)
			if err != nil {
				return nil, nil, errors.New("Redis initialization failed")
			}
			return r, func() {
				if err := r.Close(); err != nil {
					slog.Error("Redis shutdown failed")
				}
			}, nil
		},
		postgres: func(ctx context.Context, c config.Postgres) (*store.Postgres, func(), error) {
			pg, err := store.NewPostgres(ctx, c.DSN)
			if err != nil {
				return nil, nil, errors.New("Postgres initialization failed")
			}
			return pg, pg.Close, nil
		},
		tasks: assembleTasks,
	}
}

func startApplication(ctx context.Context, cfg *config.Config, tg config.Telegram, makeApp applicationConstructors) error {
	if ctx == nil || cfg == nil || makeApp.redis == nil || makeApp.tasks == nil || (cfg.Postgres.Enabled && makeApp.postgres == nil) {
		return errors.New("incomplete application configuration")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := cfg.ValidateApplication(); err != nil {
		return err
	}
	if tg.Token != "" && (tg.AdminChatID <= 0 || tg.AdminChatID != cfg.TelegramChatID) {
		return errors.New("Telegram requires a matching private operator chat")
	}
	state, closeRedis, err := makeApp.redis(ctx, cfg.Redis)
	if closeRedis != nil {
		defer closeRedis()
	}
	if err != nil {
		return err
	}
	if state == nil || closeRedis == nil {
		return errors.New("incomplete Redis resource")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	var pg *store.Postgres
	if cfg.Postgres.Enabled {
		var closePG func()
		pg, closePG, err = makeApp.postgres(ctx, cfg.Postgres)
		if closePG != nil {
			defer closePG()
		}
		if err != nil {
			return err
		}
		if pg == nil || closePG == nil {
			return errors.New("incomplete Postgres resource")
		}
		if err := ctx.Err(); err != nil {
			return err
		}
	} else {
		slog.Warn("POSTGRES_ENABLED=false: trades and settings will not be persisted")
	}
	tasks, err := makeApp.tasks(cfg, tg, state, pg)
	if err != nil {
		return err
	}
	return runApplication(ctx, tasks...)
}

func assembleTasks(cfg *config.Config, tgCfg config.Telegram, state *store.Redis, pg *store.Postgres) ([]applicationTask, error) {
	var err error
	// Only a live run with a persistent ledger has real positions to compare
	// against the wallet; simulated and in-memory runs skip reconciliation.
	var balances pipeline.TokenBalanceReader
	if pg != nil && cfg.Trade.Enabled && !cfg.Trade.DryRun {
		balances, err = exec.NewBalanceReader(cfg.Solana.RPCURL, cfg.Trade.SubWallet)
		if err != nil {
			return nil, err
		}
	}

	var api *source.APIClient
	if !cfg.APIs.UseMocks {
		api = source.NewAPIClient(cfg.APIs.Timeout)
	}
	sources := source.New(cfg, api)
	if cfg.APIs.UseMocks {
		slog.Warn("USE_MOCK_SOURCES=true: every pillar returns synthetic data")
	}

	advisor, err := ai.New(cfg.AI)
	if err != nil {
		return nil, err
	}
	eng := engine.New(cfg, state, sources.Market, sources.Security, sources.Bubble, sources.Virality, advisor)

	var executor pipeline.Executor = exec.MockExecutor{}
	if cfg.Trade.Enabled {
		var builder exec.TxBuilder
		var verifier exec.FillVerifier
		if !cfg.Trade.DryRun {
			builder, err = exec.NewSolanaBuilder(cfg)
			if err != nil {
				return nil, err
			}
			verifier, err = exec.NewRPCVerifier(cfg.Solana.RPCURL, cfg.Trade.SubWallet)
			if err != nil {
				return nil, err
			}
		}
		executor = exec.NewJitoExecutor(cfg, builder, verifier)
	}
	switch {
	case !cfg.Trade.Enabled:
		slog.Warn("TRADE_ENABLED=false: mock execution uses an isolated in-memory ledger")
	case cfg.Trade.DryRun:
		slog.Warn("TRADE_DRY_RUN=true: executions are simulated")
	default:
		slog.Warn("live configuration selected, Jupiter V1 signing remains refused")
	}

	// Complete the mutual reference before either application task can run.
	var view struct{ telegram.StatsProvider }
	bot := telegram.New(tgCfg.Token, tgCfg.AdminChatID, state, pg, &view)
	bot.SetAnalyzer(eng)
	pipe := pipeline.New(cfg, sources, eng, state, pg, executor, bot, balances)
	view.StatsProvider = pipe

	return []applicationTask{
		{name: "telegram", run: bot.Run},
		{name: "pipeline", run: pipe.Run},
	}, nil
}

func setupLogging(level string) {
	var l slog.Level
	if err := l.UnmarshalText([]byte(level)); err != nil {
		l = slog.LevelInfo
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: l})))
}
