package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"nerau/internal/config"
	"nerau/internal/engine"
	"nerau/internal/source"
	"nerau/internal/telegram"
)

// research has no ledger, listener, position monitor, advisor, or executor.
func research(args []string) error {
	flags := flag.NewFlagSet("research", flag.ContinueOnError)
	mock := flags.Bool("mock", false, "use explicitly labelled synthetic research fixtures")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("usage: nerau research [--mock]")
	}
	cfg, err := researchConfig(*mock)
	if err != nil {
		return err
	}
	tg := config.TelegramConfig()
	if tg.Token == "" {
		return fmt.Errorf("TELEGRAM_BOT_TOKEN is required for research mode")
	}
	if tg.AdminChatID <= 0 {
		return fmt.Errorf("TELEGRAM_ADMIN_CHAT_ID must be the operator's positive private-chat ID")
	}
	setupLogging(cfg.LogLevel)
	set := source.New(cfg, source.NewAPIClient(cfg.APIs.Timeout))
	eng := engine.New(cfg, nil, set.Market, set.Security, set.Bubble, set.Virality)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return telegram.NewResearch(tg.Token, tg.AdminChatID, eng).Run(ctx)
}

func researchConfig(mock bool) (*config.Config, error) {
	cfg, err := config.LoadWithoutDotEnv()
	if err != nil {
		return nil, err
	}
	cfg.Trade.Enabled, cfg.Trade.DryRun = false, true
	cfg.Trade.PrivateKey, cfg.Trade.SubWallet = "", ""
	cfg.AI.Enabled, cfg.APIs.UseMocks = false, mock
	cfg.Postgres.Enabled = false
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}
