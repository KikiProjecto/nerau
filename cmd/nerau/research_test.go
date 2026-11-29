package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResearchConfigurationCannotArmTradingOrUseWallet(t *testing.T) {
	t.Setenv("TRADE_ENABLED", "true")
	t.Setenv("TRADE_DRY_RUN", "false")
	t.Setenv("TRADE_PRIVATE_KEY", "must-not-be-used")
	t.Setenv("TRADE_WALLET", "must-not-be-used")
	t.Setenv("POSTGRES_ENABLED", "true")
	t.Setenv("POSTGRES_DSN", "")
	t.Setenv("XINGCHI_AI_ENABLED", "true")
	t.Setenv("XINGCHI_API_KEY", "")
	t.Setenv("USE_MOCK_SOURCES", "true")
	cfg, err := researchConfig(false)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Trade.Enabled || !cfg.Trade.DryRun || cfg.Trade.PrivateKey != "" || cfg.Trade.SubWallet != "" || cfg.AI.Enabled || cfg.APIs.UseMocks || cfg.Postgres.Enabled {
		t.Fatal("research configuration retained an executable or synthetic-data path")
	}
}

func TestResearchConfigurationDoesNotReadProjectDotEnv(t *testing.T) {
	t.Setenv("NERAU_ENV", "")
	previousDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	workDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(workDir, ".env"), []byte("NERAU_ENV=dotenv-sentinel\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(workDir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(previousDir); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})

	cfg, err := researchConfig(false)
	if err != nil {
		t.Fatalf("researchConfig() error = %v", err)
	}
	if cfg.Env != "dev" {
		t.Fatalf("research config Env = %q, want default from process environment rather than .env", cfg.Env)
	}
}

func TestResearchRequiresPrivateAdministratorBeforePolling(t *testing.T) {
	t.Setenv("TELEGRAM_BOT_TOKEN", "fixture-do-not-contact")
	for _, id := range []string{"0", "-123"} {
		t.Setenv("TELEGRAM_ADMIN_CHAT_ID", id)
		if err := research(nil); err == nil {
			t.Fatal("research started without a private operator ID")
		}
	}
}
