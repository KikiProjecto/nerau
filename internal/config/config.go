// Package config loads runtime configuration from the environment.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"

	"nerau/internal/model"
)

// NativePriceMaxAge bounds conversion observations used before new orders.
// Historical entry snapshots retain their original timestamp across restarts.
const NativePriceMaxAge = 30 * time.Second

// Config is the full runtime configuration.
type Config struct {
	Env      string
	LogLevel string
	Redis    Redis
	Postgres Postgres
	Solana   Solana
	APIs     APIs
	Trade    Trade
	Limits   Limits
	Risk     Risk
	AI       AI

	// SeedWallets are KOL addresses inserted into Redis on first boot when
	// the tracked set is empty.
	SeedWallets []string
	// TelegramChatID is the operator chat used for settings and alerts.
	TelegramChatID int64
}

// Redis holds the in-memory state store settings.
type Redis struct {
	Addr     string
	Password string
	DB       int
}

// Postgres holds the permanent store settings.
type Postgres struct {
	DSN     string
	Enabled bool
}

// Solana holds the on-chain data source endpoints.
type Solana struct {
	WSURL          string
	RPCURL         string
	Chain          model.Chain
	ReconnectMinMs int
	ReconnectMaxMs int
}

// APIs holds keyless data-source endpoints. Credentialed data adapters are
// deliberately absent from the runtime, even when legacy keys exist in .env.
type APIs struct {
	DexScreener string
	RugCheck    string
	UseMocks    bool
	Timeout     time.Duration
}

// AI uses the existing Xingchi Responses endpoint for explanations only.
// It is opt-in and has no paid-provider fallback or CLI/tool execution path.
type AI struct {
	Enabled bool
	BaseURL string
	APIKey  string
	Model   string
	Timeout time.Duration
}

// Trade holds execution settings.
type Trade struct {
	Enabled           bool
	DryRun            bool
	SubWallet         string
	PrivateKey        string
	JitoURL           string
	JitoTipFloorURL   string
	JupiterBaseURL    string
	JupiterAPIKey     string
	MaxPriceImpactPct float64
	AmountSOL         float64
	SlippagePct       float64
	TipSOL            float64
}

// Limits are the hard gates used by the analysis engine.
type Limits struct {
	WindowSeconds   int
	MinKOLs         int
	MaxTokenAgeMin  int
	MinLiquidityUSD float64
	MinVolume5mUSD  float64
	VolumeSurgePct  float64
	MinLPLockedPct  float64
	MaxTaxPct       float64
	MaxDevHoldPct   float64
	MaxTop10Pct     float64
	MaxInsiderPct   float64
	MaxClusterPct   float64
	MinMentions15m  int
	MinScore        int
	Workers         int
}

// Risk bounds the autonomous position manager. Every limit is enforced before
// a buy and checked again by the exit loop, so a bad signal cannot outspend the
// account or leave a position unmanaged.
type Risk struct {
	MaxOpenPositions int
	MaxExposureSOL   float64
	MaxDailyLossSOL  float64
	MaxPositionSOL   float64
	StopLossPct      float64
	TakeProfitPct    float64
	TrailingStopPct  float64
	MaxHoldMinutes   int
	MonitorSeconds   int
	StaleDataMinutes int
}

// Telegram holds the Module 5 bot settings.
type Telegram struct {
	Token       string
	AdminChatID int64
}

// Load reads configuration from the process environment, applying defaults
// that match the thresholds documented in nerau.md.
func Load() (*Config, error) {
	return load(true)
}

// LoadWithoutDotEnv reads configuration from the process environment without
// importing values from a project-local .env file.
func LoadWithoutDotEnv() (*Config, error) {
	return load(false)
}

func load(loadDotEnv bool) (*Config, error) {
	if loadDotEnv {
		if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
			// Parser errors may include the contents of the offending line.
			return nil, errors.New("unable to load project .env")
		}
	}
	if err := validateNumericEnvironment(); err != nil {
		return nil, err
	}
	c := &Config{
		Env:      env("NERAU_ENV", "dev"),
		LogLevel: env("NERAU_LOG_LEVEL", "info"),
		Redis: Redis{
			Addr:     env("REDIS_ADDR", "127.0.0.1:6379"),
			Password: env("REDIS_PASSWORD", ""),
			DB:       envInt("REDIS_DB", 0),
		},
		Postgres: Postgres{
			DSN:     env("POSTGRES_DSN", ""),
			Enabled: envBool("POSTGRES_ENABLED", false),
		},
		Solana: Solana{
			WSURL:          env("SOLANA_WS_URL", "wss://api.mainnet-beta.solana.com"),
			RPCURL:         env("SOLANA_RPC_URL", "https://api.mainnet-beta.solana.com"),
			Chain:          model.ChainSolana,
			ReconnectMinMs: envInt("SOLANA_RECONNECT_MIN_MS", 500),
			ReconnectMaxMs: envInt("SOLANA_RECONNECT_MAX_MS", 15000),
		},
		APIs: APIs{
			DexScreener: env("DEXSCREENER_BASE_URL", "https://api.dexscreener.com"),
			RugCheck:    env("RUGCHECK_BASE_URL", "https://api.rugcheck.xyz"),
			UseMocks:    envBool("USE_MOCK_SOURCES", true),
			Timeout:     envDuration("HTTP_TIMEOUT", 4*time.Second),
		},
		AI: AI{
			Enabled: envBool("XINGCHI_AI_ENABLED", false),
			BaseURL: env("XINGCHI_UPSTREAM", "https://api.xingchiapi.com/v1"),
			APIKey:  env("XINGCHI_API_KEY", ""),
			Model:   env("XINGCHI_MODEL", "gpt-6.1-sol"),
			Timeout: envDuration("XINGCHI_TIMEOUT", 8*time.Second),
		},
		Trade: Trade{
			Enabled:           envBool("TRADE_ENABLED", false),
			DryRun:            envBool("TRADE_DRY_RUN", true),
			SubWallet:         env("TRADE_WALLET", ""),
			PrivateKey:        env("TRADE_PRIVATE_KEY", ""),
			JitoURL:           env("JITO_BLOCK_ENGINE_URL", "https://mainnet.block-engine.jito.wtf"),
			JitoTipFloorURL:   env("JITO_TIP_FLOOR_URL", "https://bundles.jito.wtf/api/v1/bundles/tip_floor"),
			JupiterBaseURL:    env("JUPITER_BASE_URL", "https://lite-api.jup.ag"),
			JupiterAPIKey:     env("JUPITER_API_KEY", ""),
			MaxPriceImpactPct: envFloat("JUPITER_MAX_PRICE_IMPACT_PCT", 15),
			AmountSOL:         envFloat("TRADE_AMOUNT_SOL", 0.1),
			SlippagePct:       envFloat("TRADE_SLIPPAGE_PCT", 5),
			TipSOL:            envFloat("TRADE_JITO_TIP_SOL", 0.005),
		},
		Limits: Limits{
			WindowSeconds:   envInt("TRIGGER_WINDOW_SECONDS", 60),
			MinKOLs:         envInt("TRIGGER_MIN_KOLS", 3),
			MaxTokenAgeMin:  envInt("LIMIT_MAX_TOKEN_AGE_MIN", 1440),
			MinLiquidityUSD: envFloat("LIMIT_MIN_LIQUIDITY_USD", 20000),
			MinVolume5mUSD:  envFloat("LIMIT_MIN_VOLUME_5M_USD", 50000),
			VolumeSurgePct:  envFloat("LIMIT_VOLUME_SURGE_PCT", 200),
			MinLPLockedPct:  envFloat("LIMIT_MIN_LP_LOCKED_PCT", 80),
			MaxTaxPct:       envFloat("LIMIT_MAX_TAX_PCT", 5),
			MaxDevHoldPct:   envFloat("LIMIT_MAX_DEV_HOLD_PCT", 10),
			MaxTop10Pct:     envFloat("LIMIT_MAX_TOP10_PCT", 20),
			MaxInsiderPct:   envFloat("LIMIT_MAX_INSIDER_PCT", 5),
			MaxClusterPct:   envFloat("LIMIT_MAX_CLUSTER_PCT", 15),
			MinMentions15m:  envInt("LIMIT_MIN_MENTIONS_15M", 10),
			MinScore:        envInt("LIMIT_MIN_SCORE", 85),
			Workers:         envInt("ANALYSIS_WORKERS", 16),
		},
		Risk: Risk{
			MaxOpenPositions: envInt("RISK_MAX_OPEN_POSITIONS", 5),
			MaxExposureSOL:   envFloat("RISK_MAX_EXPOSURE_SOL", 0.5),
			MaxDailyLossSOL:  envFloat("RISK_MAX_DAILY_LOSS_SOL", 0.25),
			MaxPositionSOL:   envFloat("RISK_MAX_POSITION_SOL", 0.2),
			StopLossPct:      envFloat("RISK_STOP_LOSS_PCT", 20),
			TakeProfitPct:    envFloat("RISK_TAKE_PROFIT_PCT", 50),
			TrailingStopPct:  envFloat("RISK_TRAILING_STOP_PCT", 25),
			MaxHoldMinutes:   envInt("RISK_MAX_HOLD_MINUTES", 30),
			MonitorSeconds:   envInt("RISK_MONITOR_SECONDS", 15),
			StaleDataMinutes: envInt("RISK_STALE_DATA_MINUTES", 10),
		},
		SeedWallets:    envList("SEED_KOL_WALLETS"),
		TelegramChatID: int64(envInt("TELEGRAM_ADMIN_CHAT_ID", 0)),
	}
	return c, nil
}

// envList splits a comma-separated environment variable into trimmed values.
func envList(k string) []string {
	raw := os.Getenv(k)
	if raw == "" {
		return nil
	}
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if v := strings.TrimSpace(part); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// TelegramConfig reads the bot credentials separately so the rest of the
// system can boot without them.
func TelegramConfig() Telegram {
	return Telegram{
		Token:       env("TELEGRAM_BOT_TOKEN", ""),
		AdminChatID: int64(envInt("TELEGRAM_ADMIN_CHAT_ID", 0)),
	}
}

// ValidateApplication adds the full pipeline's admission checks. Research
// and inspection never use operator execution settings. When PostgreSQL is
// enabled, admission checks its actual row instead of these three defaults.
func (c *Config) ValidateApplication() error {
	if err := c.Validate(); err != nil {
		return err
	}
	if c.Postgres.Enabled {
		return nil
	}
	for _, bound := range []struct {
		name  string
		field model.SettingField
		value float64
	}{
		{"TRADE_AMOUNT_SOL", model.SettingBuy, c.Trade.AmountSOL},
		{"TRADE_SLIPPAGE_PCT", model.SettingSlippage, c.Trade.SlippagePct},
		{"TRADE_JITO_TIP_SOL", model.SettingTip, c.Trade.TipSOL},
	} {
		if err := (model.SettingUpdate{Field: bound.field, Value: bound.value}).Validate(); err != nil {
			return fmt.Errorf("%s outside operator admission bounds", bound.name)
		}
	}
	return nil
}

// Validate fails fast on configurations that cannot work, rather than
// silently running a sniper bot with a broken safety gate.
func (c *Config) Validate() error {
	if c.Solana.Chain != model.ChainSolana {
		return errors.New("Solana is the only supported chain")
	}
	// The listener doubles the current delay before applying the maximum.
	if c.Solana.ReconnectMinMs < 1 || c.Solana.ReconnectMinMs > c.Solana.ReconnectMaxMs || int64(c.Solana.ReconnectMaxMs) > math.MaxInt64/int64(2*time.Millisecond) {
		return errors.New("invalid Solana reconnect interval bounds")
	}
	if c.Postgres.Enabled && strings.TrimSpace(c.Postgres.DSN) == "" {
		return errors.New("POSTGRES_ENABLED requires a configured POSTGRES_DSN")
	}
	// IEEE NaN passes ordinary comparison checks; reject it before any bounds.
	for name, value := range map[string]float64{
		"LIMIT_MIN_LIQUIDITY_USD": c.Limits.MinLiquidityUSD, "LIMIT_MIN_VOLUME_5M_USD": c.Limits.MinVolume5mUSD,
		"LIMIT_VOLUME_SURGE_PCT": c.Limits.VolumeSurgePct, "LIMIT_MIN_LP_LOCKED_PCT": c.Limits.MinLPLockedPct,
		"LIMIT_MAX_TAX_PCT": c.Limits.MaxTaxPct, "LIMIT_MAX_DEV_HOLD_PCT": c.Limits.MaxDevHoldPct,
		"LIMIT_MAX_TOP10_PCT": c.Limits.MaxTop10Pct, "LIMIT_MAX_INSIDER_PCT": c.Limits.MaxInsiderPct, "LIMIT_MAX_CLUSTER_PCT": c.Limits.MaxClusterPct,
		"TRADE_AMOUNT_SOL": c.Trade.AmountSOL, "TRADE_SLIPPAGE_PCT": c.Trade.SlippagePct, "TRADE_JITO_TIP_SOL": c.Trade.TipSOL, "JUPITER_MAX_PRICE_IMPACT_PCT": c.Trade.MaxPriceImpactPct,
		"RISK_MAX_EXPOSURE_SOL": c.Risk.MaxExposureSOL, "RISK_MAX_POSITION_SOL": c.Risk.MaxPositionSOL, "RISK_MAX_DAILY_LOSS_SOL": c.Risk.MaxDailyLossSOL,
		"RISK_STOP_LOSS_PCT": c.Risk.StopLossPct, "RISK_TAKE_PROFIT_PCT": c.Risk.TakeProfitPct, "RISK_TRAILING_STOP_PCT": c.Risk.TrailingStopPct,
	} {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("%s must be finite", name)
		}
	}
	if c.Limits.MinLiquidityUSD <= 0 || c.Limits.MinVolume5mUSD <= 0 || c.Limits.VolumeSurgePct < 0 || c.Limits.MinMentions15m < 1 || c.Limits.MinLPLockedPct < 0 || c.Limits.MinLPLockedPct > 100 {
		return fmt.Errorf("invalid liquidity, volume, mentions or LP gate bounds")
	}
	if c.APIs.Timeout <= 0 || c.APIs.Timeout > time.Minute {
		return fmt.Errorf("HTTP_TIMEOUT must be >0 and <=1m")
	}
	if err := c.AI.Validate(); err != nil {
		return err
	}
	if c.Limits.MinKOLs < 1 {
		return fmt.Errorf("TRIGGER_MIN_KOLS must be >= 1, got %d", c.Limits.MinKOLs)
	}
	if c.Limits.WindowSeconds < 1 || int64(c.Limits.WindowSeconds) > math.MaxInt64/int64(time.Second) {
		return errors.New("TRIGGER_WINDOW_SECONDS must be a positive representable duration")
	}
	if c.Limits.MinScore < 0 || c.Limits.MinScore > 100 {
		return fmt.Errorf("LIMIT_MIN_SCORE must be 0..100, got %d", c.Limits.MinScore)
	}
	if c.Limits.MaxTokenAgeMin < 1 || int64(c.Limits.MaxTokenAgeMin) > math.MaxInt64/int64(time.Minute) {
		return errors.New("LIMIT_MAX_TOKEN_AGE_MIN must be a positive representable duration")
	}
	if c.Limits.MaxTaxPct < 0 || c.Limits.MaxTaxPct > 100 {
		return fmt.Errorf("LIMIT_MAX_TAX_PCT must be 0..100, got %v", c.Limits.MaxTaxPct)
	}
	for name, pct := range map[string]float64{
		"LIMIT_MAX_DEV_HOLD_PCT": c.Limits.MaxDevHoldPct,
		"LIMIT_MAX_TOP10_PCT":    c.Limits.MaxTop10Pct,
		"LIMIT_MAX_INSIDER_PCT":  c.Limits.MaxInsiderPct,
		"LIMIT_MAX_CLUSTER_PCT":  c.Limits.MaxClusterPct,
	} {
		if pct < 0 || pct > 100 {
			return fmt.Errorf("%s must be 0..100, got %v", name, pct)
		}
	}
	if c.Limits.Workers < 1 || c.Limits.Workers > 1024 {
		return fmt.Errorf("ANALYSIS_WORKERS must be 1..1024, got %d", c.Limits.Workers)
	}
	if c.Redis.Addr == "" {
		return fmt.Errorf("REDIS_ADDR is required")
	}
	if c.Trade.Enabled && c.Trade.PrivateKey == "" {
		return fmt.Errorf("TRADE_ENABLED=true but TRADE_PRIVATE_KEY is empty")
	}
	if c.Trade.Enabled && c.Trade.SubWallet == "" {
		return fmt.Errorf("TRADE_ENABLED=true but TRADE_WALLET is empty")
	}
	if c.Trade.Enabled && !c.Trade.DryRun && c.APIs.UseMocks {
		return fmt.Errorf("refusing to arm live trading (TRADE_DRY_RUN=false) while USE_MOCK_SOURCES=true")
	}
	if c.Trade.Enabled && !c.Trade.DryRun && (!c.Postgres.Enabled || strings.TrimSpace(c.Postgres.DSN) == "") {
		return fmt.Errorf("live trading requires enabled Postgres with a DSN")
	}
	if c.Trade.AmountSOL <= 0 {
		return fmt.Errorf("TRADE_AMOUNT_SOL must be > 0, got %v", c.Trade.AmountSOL)
	}
	if c.Trade.SlippagePct < 0 || c.Trade.SlippagePct > 100 {
		return fmt.Errorf("TRADE_SLIPPAGE_PCT must be 0..100, got %v", c.Trade.SlippagePct)
	}
	if c.Trade.MaxPriceImpactPct < 0 || c.Trade.MaxPriceImpactPct > 100 {
		return fmt.Errorf("JUPITER_MAX_PRICE_IMPACT_PCT must be 0..100, got %v", c.Trade.MaxPriceImpactPct)
	}
	// Endpoint checks are independent of the Jupiter V1 pre-sign refusal.
	for name, raw := range map[string]string{
		"JUPITER_BASE_URL":      c.Trade.JupiterBaseURL,
		"JITO_BLOCK_ENGINE_URL": c.Trade.JitoURL,
		"JITO_TIP_FLOOR_URL":    c.Trade.JitoTipFloorURL,
	} {
		if raw == "" {
			continue
		}
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
			return fmt.Errorf("%s must be an https URL without user information", name)
		}
	}
	if c.Trade.TipSOL < 0 {
		return fmt.Errorf("TRADE_JITO_TIP_SOL must be >= 0, got %v", c.Trade.TipSOL)
	}
	if err := c.Risk.validate(); err != nil {
		return err
	}
	return nil
}

func (a AI) Validate() error {
	if !a.Enabled {
		return nil
	}
	u, err := url.Parse(a.BaseURL)
	if err != nil || u.Scheme != "https" || u.Hostname() != "api.xingchiapi.com" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || strings.TrimRight(u.Path, "/") != "/v1" || u.Port() != "" {
		return fmt.Errorf("XINGCHI_UPSTREAM must be the Xingchi HTTPS /v1 endpoint")
	}
	if strings.TrimSpace(a.APIKey) == "" || strings.ContainsAny(a.APIKey, "\r\n") || strings.TrimSpace(a.Model) == "" || a.Timeout <= 0 || a.Timeout > 30*time.Second {
		return fmt.Errorf("Xingchi requires an environment key, model and timeout >0 and <=30s")
	}
	return nil
}

func (r Risk) validate() error {
	if r.MaxOpenPositions < 1 {
		return fmt.Errorf("RISK_MAX_OPEN_POSITIONS must be >= 1, got %d", r.MaxOpenPositions)
	}
	if r.MaxExposureSOL <= 0 {
		return fmt.Errorf("RISK_MAX_EXPOSURE_SOL must be > 0, got %v", r.MaxExposureSOL)
	}
	if r.MaxPositionSOL <= 0 || r.MaxPositionSOL > r.MaxExposureSOL {
		return fmt.Errorf("RISK_MAX_POSITION_SOL must be > 0 and <= RISK_MAX_EXPOSURE_SOL, got %v", r.MaxPositionSOL)
	}
	if r.MaxDailyLossSOL < 0 {
		return fmt.Errorf("RISK_MAX_DAILY_LOSS_SOL must be >= 0, got %v", r.MaxDailyLossSOL)
	}
	if r.StopLossPct < 0 || r.StopLossPct >= 100 {
		return fmt.Errorf("RISK_STOP_LOSS_PCT must be 0..99, got %v", r.StopLossPct)
	}
	if r.TakeProfitPct < 0 {
		return fmt.Errorf("RISK_TAKE_PROFIT_PCT must be >= 0, got %v", r.TakeProfitPct)
	}
	if r.TrailingStopPct < 0 || r.TrailingStopPct >= 100 {
		return fmt.Errorf("RISK_TRAILING_STOP_PCT must be 0..99, got %v", r.TrailingStopPct)
	}
	if r.MaxHoldMinutes < 0 || int64(r.MaxHoldMinutes) > math.MaxInt64/int64(time.Minute) {
		return errors.New("RISK_MAX_HOLD_MINUTES must be a nonnegative representable duration")
	}
	if r.MonitorSeconds < 1 || int64(r.MonitorSeconds) > math.MaxInt64/int64(time.Second) {
		return errors.New("RISK_MONITOR_SECONDS must be a positive representable duration")
	}
	if r.StaleDataMinutes < 0 || int64(r.StaleDataMinutes) > math.MaxInt64/int64(time.Minute) {
		return errors.New("RISK_STALE_DATA_MINUTES must be a nonnegative representable duration")
	}
	return nil
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func envInt(k string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(k)); err == nil {
		return v
	}
	return def
}

func envFloat(k string, def float64) float64 {
	if v, err := strconv.ParseFloat(os.Getenv(k), 64); err == nil {
		return v
	}
	return def
}

func envBool(k string, def bool) bool {
	if v, err := strconv.ParseBool(os.Getenv(k)); err == nil {
		return v
	}
	return def
}

func envDuration(k string, def time.Duration) time.Duration {
	if v, err := time.ParseDuration(os.Getenv(k)); err == nil {
		return v
	}
	return def
}

// Reject malformed settings rather than silently reverting a tighter operator
// limit to a wider default. Error messages deliberately omit raw values.
func validateNumericEnvironment() error {
	integers := []string{"REDIS_DB", "SOLANA_RECONNECT_MIN_MS", "SOLANA_RECONNECT_MAX_MS", "TRIGGER_WINDOW_SECONDS", "TRIGGER_MIN_KOLS", "LIMIT_MAX_TOKEN_AGE_MIN", "LIMIT_MIN_MENTIONS_15M", "LIMIT_MIN_SCORE", "ANALYSIS_WORKERS", "RISK_MAX_OPEN_POSITIONS", "RISK_MAX_HOLD_MINUTES", "RISK_MONITOR_SECONDS", "RISK_STALE_DATA_MINUTES", "TELEGRAM_ADMIN_CHAT_ID"}
	floats := []string{"JUPITER_MAX_PRICE_IMPACT_PCT", "TRADE_AMOUNT_SOL", "TRADE_SLIPPAGE_PCT", "TRADE_JITO_TIP_SOL", "LIMIT_MIN_LIQUIDITY_USD", "LIMIT_MIN_VOLUME_5M_USD", "LIMIT_VOLUME_SURGE_PCT", "LIMIT_MIN_LP_LOCKED_PCT", "LIMIT_MAX_TAX_PCT", "LIMIT_MAX_DEV_HOLD_PCT", "LIMIT_MAX_TOP10_PCT", "LIMIT_MAX_INSIDER_PCT", "LIMIT_MAX_CLUSTER_PCT", "RISK_MAX_EXPOSURE_SOL", "RISK_MAX_DAILY_LOSS_SOL", "RISK_MAX_POSITION_SOL", "RISK_STOP_LOSS_PCT", "RISK_TAKE_PROFIT_PCT", "RISK_TRAILING_STOP_PCT"}
	for _, name := range integers {
		if raw := os.Getenv(name); raw != "" {
			if _, err := strconv.Atoi(raw); err != nil {
				return fmt.Errorf("%s must be an integer", name)
			}
		}
	}
	for _, name := range floats {
		if raw := os.Getenv(name); raw != "" {
			value, err := strconv.ParseFloat(raw, 64)
			if err != nil || !model.Finite(value) {
				return fmt.Errorf("%s must be a finite number", name)
			}
		}
	}
	for _, name := range []string{"HTTP_TIMEOUT", "XINGCHI_TIMEOUT"} {
		if raw := os.Getenv(name); raw != "" {
			if _, err := time.ParseDuration(raw); err != nil {
				return fmt.Errorf("%s must be a duration", name)
			}
		}
	}
	for _, name := range []string{"USE_MOCK_SOURCES", "TRADE_ENABLED", "TRADE_DRY_RUN", "POSTGRES_ENABLED", "XINGCHI_AI_ENABLED"} {
		if raw := os.Getenv(name); raw != "" {
			if _, err := strconv.ParseBool(raw); err != nil {
				return fmt.Errorf("%s must be a boolean", name)
			}
		}
	}
	return nil
}
