package config

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nerau/internal/model"
)

func validConfig() Config {
	return Config{Redis: Redis{Addr: "localhost:6379"}, APIs: APIs{Timeout: time.Second},
		Solana: Solana{Chain: model.ChainSolana, ReconnectMinMs: 500, ReconnectMaxMs: 15000},
		Limits: Limits{MinKOLs: 3, WindowSeconds: 60, MinScore: 85, MaxTokenAgeMin: 1440, Workers: 4, MinLiquidityUSD: 20000, MinVolume5mUSD: 50000, MinMentions15m: 10, MinLPLockedPct: 80, MaxTaxPct: 5},
		Trade:  Trade{AmountSOL: 0.1}, Risk: Risk{MaxOpenPositions: 5, MaxExposureSOL: 0.5, MaxPositionSOL: 0.2, MonitorSeconds: 15},
	}
}

func TestApplicationSettingsBoundsFollowSelectedSource(t *testing.T) {
	for _, tc := range []struct {
		name              string
		amount, slip, tip float64
		wantErr           bool
	}{
		{"upper", 10, 50, 0.1, false},
		{"zero-tip", 0.01234, 1.75, 0, false},
		{"amount", math.Nextafter(10, 11), 5, 0.005, true},
		{"slippage", 0.1, math.Nextafter(50, 51), 0.005, true},
		{"zero-slippage", 0.1, 0, 0.005, true},
		{"tip", 0.1, 5, math.Nextafter(0.1, 1), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := validConfig()
			c.Trade.AmountSOL, c.Trade.SlippagePct, c.Trade.TipSOL = tc.amount, tc.slip, tc.tip
			if err := c.Validate(); err != nil {
				t.Fatalf("read-only configuration rejected: %v", err)
			}
			if err := c.ValidateApplication(); (err != nil) != tc.wantErr {
				t.Fatalf("configuration-backed startup: err=%v, wantErr=%v", err, tc.wantErr)
			}
			c.Postgres = Postgres{Enabled: true, DSN: "unused"}
			if err := c.ValidateApplication(); err != nil {
				t.Fatalf("unused defaults replaced store admission: %v", err)
			}
			c.Trade.AmountSOL = math.NaN()
			if err := c.ValidateApplication(); err == nil {
				t.Fatal("store selection bypassed common input validation")
			}
		})
	}
}

func TestConfigRejectsNonfiniteAndInvalidSourceSettings(t *testing.T) {
	for _, change := range []func(*Config){
		func(c *Config) { c.Limits.MaxTaxPct = math.NaN() }, func(c *Config) { c.Risk.MaxPositionSOL = math.Inf(1) },
		func(c *Config) { c.Limits.MinLPLockedPct = 101 }, func(c *Config) { c.Limits.MinMentions15m = 0 },
		func(c *Config) { c.APIs.Timeout = 0 }, func(c *Config) { c.Trade.AmountSOL = math.NaN() },
	} {
		c := validConfig()
		change(&c)
		if err := c.Validate(); err == nil {
			t.Fatal("invalid config accepted")
		}
	}
	c := validConfig()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestLiveTradingRequiresPersistentPostgres(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(*Config)
		wantErr bool
	}{
		{
			name: "live trading rejects disabled postgres",
			setup: func(c *Config) {
				c.Trade.Enabled, c.Trade.DryRun = true, false
				c.Trade.PrivateKey, c.Trade.SubWallet = "fixture", "fixture"
				c.APIs.UseMocks = false
			},
			wantErr: true,
		},
		{
			name: "live trading rejects missing DSN",
			setup: func(c *Config) {
				c.Trade.Enabled, c.Trade.DryRun = true, false
				c.Trade.PrivateKey, c.Trade.SubWallet = "fixture", "fixture"
				c.APIs.UseMocks = false
				c.Postgres.Enabled = true
			},
			wantErr: true,
		},
		{
			name: "live trading accepts configured postgres",
			setup: func(c *Config) {
				c.Trade.Enabled, c.Trade.DryRun = true, false
				c.Trade.PrivateKey, c.Trade.SubWallet = "fixture", "fixture"
				c.APIs.UseMocks = false
				c.Postgres.Enabled, c.Postgres.DSN = true, "postgres://fixture"
			},
		},
		{
			name: "dry run remains valid without postgres",
			setup: func(c *Config) {
				c.Trade.Enabled, c.Trade.DryRun = true, true
				c.Trade.PrivateKey, c.Trade.SubWallet = "fixture", "fixture"
			},
		},
		{
			name: "trading disabled remains valid without postgres",
			setup: func(c *Config) {
				c.Trade.Enabled, c.Trade.DryRun = false, false
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := validConfig()
			tt.setup(&c)
			if err := c.Validate(); (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, tt.wantErr)
			}
		})
	}
}

func TestMalformedEnvironmentNeverSilentlyUsesDefaults(t *testing.T) {
	for _, field := range []string{"LIMIT_MAX_TAX_PCT", "RISK_MAX_POSITION_SOL", "TRIGGER_MIN_KOLS", "HTTP_TIMEOUT", "USE_MOCK_SOURCES"} {
		t.Run(field, func(t *testing.T) {
			t.Setenv(field, "malformed-test-value")
			err := validateNumericEnvironment()
			if err == nil || strings.Contains(err.Error(), "malformed-test-value") {
				t.Fatalf("unsafe environment validation=%v", err)
			}
		})
	}
}

func TestLoadWithoutDotEnvIgnoresFileAndUsesProcessEnvironment(t *testing.T) {
	withCleanEnvironment(t,
		"NERAU_ENV", "REDIS_ADDR", "TRIGGER_MIN_KOLS", "REDIS_DB", "SOLANA_RECONNECT_MIN_MS", "SOLANA_RECONNECT_MAX_MS",
		"TRIGGER_WINDOW_SECONDS", "LIMIT_MAX_TOKEN_AGE_MIN", "LIMIT_MIN_MENTIONS_15M", "LIMIT_MIN_SCORE", "ANALYSIS_WORKERS",
		"RISK_MAX_OPEN_POSITIONS", "RISK_MAX_HOLD_MINUTES", "RISK_MONITOR_SECONDS", "RISK_STALE_DATA_MINUTES",
		"TELEGRAM_ADMIN_CHAT_ID", "JUPITER_MAX_PRICE_IMPACT_PCT", "TRADE_AMOUNT_SOL", "TRADE_SLIPPAGE_PCT",
		"TRADE_JITO_TIP_SOL", "LIMIT_MIN_LIQUIDITY_USD", "LIMIT_MIN_VOLUME_5M_USD", "LIMIT_VOLUME_SURGE_PCT",
		"LIMIT_MIN_LP_LOCKED_PCT", "LIMIT_MAX_TAX_PCT", "LIMIT_MAX_DEV_HOLD_PCT", "LIMIT_MAX_TOP10_PCT",
		"LIMIT_MAX_INSIDER_PCT", "LIMIT_MAX_CLUSTER_PCT", "RISK_MAX_EXPOSURE_SOL", "RISK_MAX_DAILY_LOSS_SOL",
		"RISK_MAX_POSITION_SOL", "RISK_STOP_LOSS_PCT", "RISK_TAKE_PROFIT_PCT", "RISK_TRAILING_STOP_PCT",
		"HTTP_TIMEOUT", "XINGCHI_TIMEOUT", "USE_MOCK_SOURCES", "TRADE_ENABLED", "TRADE_DRY_RUN",
		"POSTGRES_ENABLED", "XINGCHI_AI_ENABLED",
	)
	previousDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	workDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(workDir, ".env"), []byte("NERAU_ENV=dotenv-sentinel\nREDIS_ADDR=dotenv-sentinel\nTRIGGER_MIN_KOLS=invalid-sentinel\n"), 0o600); err != nil {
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
	if err := os.Setenv("NERAU_ENV", "process-env"); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadWithoutDotEnv()
	if err != nil {
		t.Fatalf("LoadWithoutDotEnv() error = %v", err)
	}
	if cfg.Env != "process-env" || cfg.Redis.Addr != "127.0.0.1:6379" || cfg.Limits.MinKOLs != 3 {
		t.Fatal("loader read project .env or ignored process environment")
	}
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "TRIGGER_MIN_KOLS") || strings.Contains(err.Error(), "invalid-sentinel") {
		t.Fatalf("Load() did not preserve its dotenv behavior with a redacted validation error: %v", err)
	}
}

func withCleanEnvironment(t *testing.T, names ...string) {
	t.Helper()
	type value struct {
		value   string
		present bool
	}
	previous := make(map[string]value, len(names))
	for _, name := range names {
		v, ok := os.LookupEnv(name)
		previous[name] = value{value: v, present: ok}
		if err := os.Unsetenv(name); err != nil {
			t.Fatalf("unset %s: %v", name, err)
		}
	}
	t.Cleanup(func() {
		for name, v := range previous {
			var err error
			if v.present {
				err = os.Setenv(name, v.value)
			} else {
				err = os.Unsetenv(name)
			}
			if err != nil {
				t.Errorf("restore %s: %v", name, err)
			}
		}
	})
}

func TestConfigRejectsUnsupportedChainAndOverflowingDurations(t *testing.T) {
	for name, mutate := range map[string]func(*Config){
		"wrong chain":            func(c *Config) { c.Solana.Chain = "other" },
		"unset chain":            func(c *Config) { c.Solana.Chain = "" },
		"missing DSN":            func(c *Config) { c.Postgres = Postgres{Enabled: true, DSN: " "} },
		"reconnect zero":         func(c *Config) { c.Solana.ReconnectMinMs = 0 },
		"reconnect reversed":     func(c *Config) { c.Solana.ReconnectMaxMs = 1 },
		"backoff multiplication": func(c *Config) { c.Solana.ReconnectMaxMs = math.MaxInt },
		"trigger":                func(c *Config) { c.Limits.WindowSeconds = math.MaxInt },
		"token age":              func(c *Config) { c.Limits.MaxTokenAgeMin = math.MaxInt },
		"monitor":                func(c *Config) { c.Risk.MonitorSeconds = math.MaxInt },
		"hold":                   func(c *Config) { c.Risk.MaxHoldMinutes = math.MaxInt },
		"stale":                  func(c *Config) { c.Risk.StaleDataMinutes = math.MaxInt },
		"endpoint":               func(c *Config) { c.Trade.JupiterBaseURL = "https://private-marker@example.invalid" },
	} {
		t.Run(name, func(t *testing.T) {
			c := validConfig()
			mutate(&c)
			if err := c.Validate(); err == nil || strings.Contains(err.Error(), "private-marker") {
				t.Fatalf("unsafe validation result: %v", err)
			}
		})
	}
}
