// Package store holds the two persistence layers: Redis for hot state
// (KOL buy windows, dedupe, signal cache) and Postgres for permanent
// records (trades, user settings, PnL).
package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"nerau/internal/model"
)

// Redis is the in-memory state manager driven by Module 1 and Module 3.
type Redis struct {
	client *redis.Client
}

// NewRedis connects and verifies the connection.
func NewRedis(ctx context.Context, addr, password string, db int) (*Redis, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           db,
		PoolSize:     64,
		MinIdleConns: 8,
	})
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}
	return &Redis{client: client}, nil
}

// Client exposes the raw client for callers that need it.
func (r *Redis) Client() *redis.Client { return r.client }

// Close releases the connection pool.
func (r *Redis) Close() error { return r.client.Close() }

// BuyKey is the sorted-set key holding one token's recent KOL buys.
func BuyKey(token string) string { return "kol_buy:" + token }

const (
	seenPrefix   = "seen:"
	signalPrefix = "signal:"
	walletsKey   = "kol_wallets"
	buyKeyTTL    = 10 * time.Minute
)

// RecordBuy stores a detection and reports whether it is a first sighting.
// Members are wallet addresses, so a wallet buying the same token twice
// updates its score instead of inflating the KOL count.
func (r *Redis) RecordBuy(ctx context.Context, ev model.BuyEvent) (bool, error) {
	pipe := r.client.TxPipeline()

	seen := pipe.SetNX(ctx, seenPrefix+ev.Signature, ev.At.UnixMilli(), time.Hour)
	key := BuyKey(ev.Token)
	pipe.ZAdd(ctx, key, redis.Z{Score: float64(ev.At.UnixMilli()), Member: ev.Wallet})
	pipe.Expire(ctx, key, buyKeyTTL)

	if _, err := pipe.Exec(ctx); err != nil {
		return false, fmt.Errorf("record buy: %w", err)
	}
	return seen.Val(), nil
}

// KOLCount returns the number of distinct KOL wallets that bought the token
// inside the sliding window ending at now.
func (r *Redis) KOLCount(ctx context.Context, token string, window time.Duration, now time.Time) (int64, error) {
	key := BuyKey(token)
	// Drop members that have fallen out of the window so the count stays exact.
	if err := r.client.ZRemRangeByScore(ctx, key, "-inf", fmt.Sprint(now.Add(-window).UnixMilli()-1)).Err(); err != nil {
		return 0, fmt.Errorf("trim window: %w", err)
	}
	n, err := r.client.ZCount(ctx, key, fmt.Sprint(now.Add(-window).UnixMilli()), "+inf").Result()
	if err != nil {
		return 0, fmt.Errorf("count window: %w", err)
	}
	return n, nil
}

// CacheSignal stores the latest verdict for a token.
func (r *Redis) CacheSignal(ctx context.Context, sig model.Signal) error {
	blob, err := json.Marshal(sig)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, signalPrefix+sig.Token, blob, time.Hour).Err()
}

// AddWallet registers a KOL wallet for tracking.
func (r *Redis) AddWallet(ctx context.Context, wallet string) error {
	return r.client.SAdd(ctx, walletsKey, wallet).Err()
}

// RemoveWallet unregisters a KOL wallet.
func (r *Redis) RemoveWallet(ctx context.Context, wallet string) error {
	return r.client.SRem(ctx, walletsKey, wallet).Err()
}

// Wallets lists every tracked KOL wallet.
func (r *Redis) Wallets(ctx context.Context) ([]string, error) {
	return r.client.SMembers(ctx, walletsKey).Result()
}

// Ping reports round-trip latency to Redis, used by /status.
func (r *Redis) Ping(ctx context.Context) (time.Duration, error) {
	start := time.Now()
	err := r.client.Ping(ctx).Err()
	return time.Since(start), err
}

// Postgres holds trades, settings and PnL.
type Postgres struct {
	pool *pgxpool.Pool
}

const schema = `
CREATE TABLE IF NOT EXISTS settings (
    chat_id          BIGINT PRIMARY KEY,
    engine_running   BOOLEAN     NOT NULL DEFAULT TRUE,
    auto_buy_amount  DOUBLE PRECISION NOT NULL DEFAULT 0.1,
    slippage_pct     DOUBLE PRECISION NOT NULL DEFAULT 5,
    jito_tip_sol     DOUBLE PRECISION NOT NULL DEFAULT 0.005,
    min_score        INTEGER     NOT NULL DEFAULT 85,
    max_token_age_min INTEGER    NOT NULL DEFAULT 1440,
    min_kols         INTEGER     NOT NULL DEFAULT 3,
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS trades (
    id         BIGSERIAL PRIMARY KEY,
    chat_id    BIGINT,
    chain      TEXT        NOT NULL,
    token      TEXT        NOT NULL,
    side       TEXT        NOT NULL,
    signature  TEXT,
    bundle_id  TEXT,
    amount_sol DOUBLE PRECISION NOT NULL,
    amount_usd DOUBLE PRECISION NOT NULL DEFAULT 0,
    price_usd  DOUBLE PRECISION NOT NULL DEFAULT 0,
    tip_sol    DOUBLE PRECISION NOT NULL DEFAULT 0,
    score      INTEGER     NOT NULL DEFAULT 0,
    reason     TEXT,
    simulated  BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS trades_token_idx ON trades (token, created_at DESC);
`

// NewPostgres connects and applies the schema.
func NewPostgres(ctx context.Context, dsn string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("pg connect: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("pg ping: %w", err)
	}
	if _, err := pool.Exec(ctx, schema); err != nil {
		pool.Close()
		return nil, fmt.Errorf("pg migrate: %w", err)
	}
	return &Postgres{pool: pool}, nil
}

// Close releases the pool.
func (p *Postgres) Close() { p.pool.Close() }

// Ping reports round-trip latency to Postgres.
func (p *Postgres) Ping(ctx context.Context) (time.Duration, error) {
	start := time.Now()
	err := p.pool.Ping(ctx)
	return time.Since(start), err
}

// Settings loads a chat's settings, creating the defaults on first use.
func (p *Postgres) Settings(ctx context.Context, chatID int64) (model.Settings, error) {
	const q = `SELECT engine_running, auto_buy_amount, slippage_pct, jito_tip_sol,
	                  min_score, max_token_age_min, min_kols, updated_at
	           FROM settings WHERE chat_id = $1`
	var s model.Settings
	s.ChatID = chatID
	err := p.pool.QueryRow(ctx, q, chatID).Scan(
		&s.EngineRunning, &s.AutoBuyAmount, &s.SlippagePct, &s.JitoTipSOL,
		&s.MinScore, &s.MaxTokenAgeMin, &s.MinKOLs, &s.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		s = model.DefaultSettings(chatID)
		return s, p.SaveSettings(ctx, s)
	}
	if err != nil {
		return s, fmt.Errorf("load settings: %w", err)
	}
	return s, nil
}

// SaveSettings upserts a chat's settings.
func (p *Postgres) SaveSettings(ctx context.Context, s model.Settings) error {
	const q = `INSERT INTO settings (chat_id, engine_running, auto_buy_amount, slippage_pct,
	                                jito_tip_sol, min_score, max_token_age_min, min_kols, updated_at)
	           VALUES ($1,$2,$3,$4,$5,$6,$7,$8, NOW())
	           ON CONFLICT (chat_id) DO UPDATE SET
	               engine_running = EXCLUDED.engine_running,
	               auto_buy_amount = EXCLUDED.auto_buy_amount,
	               slippage_pct = EXCLUDED.slippage_pct,
	               jito_tip_sol = EXCLUDED.jito_tip_sol,
	               min_score = EXCLUDED.min_score,
	               max_token_age_min = EXCLUDED.max_token_age_min,
	               min_kols = EXCLUDED.min_kols,
	               updated_at = NOW()`
	_, err := p.pool.Exec(ctx, q, s.ChatID, s.EngineRunning, s.AutoBuyAmount, s.SlippagePct,
		s.JitoTipSOL, s.MinScore, s.MaxTokenAgeMin, s.MinKOLs)
	if err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	return nil
}

// SaveTrade persists a fill for history and PnL tracking.
func (p *Postgres) SaveTrade(ctx context.Context, chatID int64, req model.TradeRequest, res model.TradeResult) error {
	const q = `INSERT INTO trades (chat_id, chain, token, side, signature, bundle_id,
	                              amount_sol, amount_usd, price_usd, tip_sol, score, reason, simulated)
	           VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`
	_, err := p.pool.Exec(ctx, q, chatID, string(res.Chain), res.Token, string(res.Side),
		res.Signature, res.BundleID, res.AmountSOL, res.AmountUSD, res.PriceUSD,
		res.TipSOL, req.Score, req.Reason, res.Simulated)
	if err != nil {
		return fmt.Errorf("save trade: %w", err)
	}
	return nil
}

// PnL summarises realised and open exposure for a chat.
type PnL struct {
	Buys     int     `json:"buys"`
	Sells    int     `json:"sells"`
	SpentSOL float64 `json:"spent_sol"`
	BackSOL  float64 `json:"back_sol"`
	NetSOL   float64 `json:"net_sol"`
}

// PnL computes totals over a chat's trade history.
func (p *Postgres) PnL(ctx context.Context, chatID int64) (PnL, error) {
	const q = `SELECT
	               COUNT(*) FILTER (WHERE side = 'buy'),
	               COUNT(*) FILTER (WHERE side = 'sell'),
	               COALESCE(SUM(amount_sol) FILTER (WHERE side = 'buy'), 0),
	               COALESCE(SUM(amount_sol) FILTER (WHERE side = 'sell'), 0)
	           FROM trades WHERE chat_id = $1`
	var out PnL
	err := p.pool.QueryRow(ctx, q, chatID).Scan(&out.Buys, &out.Sells, &out.SpentSOL, &out.BackSOL)
	if err != nil {
		return out, fmt.Errorf("pnl: %w", err)
	}
	out.NetSOL = out.BackSOL - out.SpentSOL
	return out, nil
}
