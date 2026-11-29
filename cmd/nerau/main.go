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
		if os.Args[1] == "wallet-study" {
			return walletStudy(os.Args[2:], os.Stdout)
		}
		if os.Args[1] == "inspect" {
			return inspect(os.Args[2:], os.Stdout)
		}
		if os.Args[1] == "research" {
			return research(os.Args[2:])
		}
		return fmt.Errorf("usage: nerau [inspect [--mock] <mint> | research [--mock] | wallet-study --manifest FILE]")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	setupLogging(cfg.LogLevel)
	if err := cfg.Validate(); err != nil {
		return err
	}
	state, err := store.NewRedis(ctx, cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		return err
	}
	defer func() { _ = state.Close() }()

	var pg *store.Postgres
	if cfg.Postgres.Enabled {
		pg, err = store.NewPostgres(ctx, cfg.Postgres.DSN)
		if err != nil {
			return err
		}
		defer pg.Close()
	} else {
		slog.Warn("POSTGRES_ENABLED=false: trades and settings will not be persisted")
	}

	// Only a live run with a persistent ledger has real positions to compare
	// against the wallet; simulated and in-memory runs skip reconciliation.
	var balances pipeline.TokenBalanceReader
	if pg != nil && cfg.Trade.Enabled && !cfg.Trade.DryRun {
		balances, err = exec.NewBalanceReader(cfg.Solana.RPCURL, cfg.Trade.SubWallet)
		if err != nil {
			return err
		}
	}

	api := source.NewAPIClient(cfg.APIs.Timeout)
	sources := source.New(cfg, api)
	if cfg.APIs.UseMocks {
		slog.Warn("USE_MOCK_SOURCES=true: every pillar returns synthetic data")
	}

	advisor, err := ai.New(cfg.AI)
	if err != nil {
		return err
	}
	eng := engine.New(cfg, state, sources.Market, sources.Security, sources.Bubble, sources.Virality, advisor)

	var executor pipeline.Executor = exec.MockExecutor{}
	if cfg.Trade.Enabled {
		var builder exec.TxBuilder
		var verifier exec.FillVerifier
		if !cfg.Trade.DryRun {
			builder, err = exec.NewSolanaBuilder(cfg)
			if err != nil {
				return err
			}
			verifier, err = exec.NewRPCVerifier(cfg.Solana.RPCURL, cfg.Trade.SubWallet)
			if err != nil {
				return err
			}
		}
		executor = exec.NewJitoExecutor(cfg, builder, verifier)
	}
	switch {
	case !cfg.Trade.Enabled:
		slog.Warn("TRADE_ENABLED=false: signals are scored but never executed")
	case cfg.Trade.DryRun:
		slog.Warn("TRADE_DRY_RUN=true: executions are simulated")
	default:
		slog.Warn("LIVE TRADING ARMED", "wallet", cfg.Trade.SubWallet, "amount_sol", cfg.Trade.AmountSOL)
	}

	// The bot needs pipeline telemetry and the pipeline needs the bot as its
	// notifier, so the stats provider resolves the pipeline lazily.
	var pipe *pipeline.Pipeline
	stats := statsFunc(func(ctx context.Context) telegram.Stats {
		if pipe == nil {
			return telegram.Stats{}
		}
		s := pipe.Stats(ctx)
		return telegram.Stats{
			Wallets: s.Wallets, RedisPing: s.RedisPing, PostgresPing: s.PostgresPing,
			Events: s.Events, Signals: s.Signals, Approved: s.Approved, Trades: s.Trades, Uptime: s.Uptime,
		}
	})

	tgCfg := config.TelegramConfig()
	bot := telegram.New(tgCfg.Token, tgCfg.AdminChatID, state, pg, stats)
	bot.SetAnalyzer(eng)
	pipe = pipeline.New(cfg, sources, eng, state, pg, executor, bot, balances)

	errs := make(chan error, 2)
	go func() { errs <- bot.Run(ctx) }()
	go func() { errs <- pipe.Run(ctx) }()

	for i := 0; i < 2; i++ {
		if err := <-errs; err != nil && !errors.Is(err, context.Canceled) {
			return err
		}
	}
	return nil
}

// statsFunc adapts a function to the bot's StatsProvider interface.
type statsFunc func(context.Context) telegram.Stats

// Stats implements telegram.StatsProvider.
func (f statsFunc) Stats(ctx context.Context) telegram.Stats { return f(ctx) }

func setupLogging(level string) {
	var l slog.Level
	if err := l.UnmarshalText([]byte(level)); err != nil {
		l = slog.LevelInfo
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: l})))
}
