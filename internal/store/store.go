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
    amount_token DOUBLE PRECISION NOT NULL DEFAULT 0,
    price_usd  DOUBLE PRECISION NOT NULL DEFAULT 0,
    pnl_sol    DOUBLE PRECISION NOT NULL DEFAULT 0,
    tip_sol    DOUBLE PRECISION NOT NULL DEFAULT 0,
    score      INTEGER     NOT NULL DEFAULT 0,
    reason     TEXT,
    simulated  BOOLEAN     NOT NULL DEFAULT FALSE,
    verified   BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE trades ADD COLUMN IF NOT EXISTS amount_token DOUBLE PRECISION NOT NULL DEFAULT 0;
ALTER TABLE trades ADD COLUMN IF NOT EXISTS pnl_sol DOUBLE PRECISION NOT NULL DEFAULT 0;
ALTER TABLE trades ADD COLUMN IF NOT EXISTS verified BOOLEAN NOT NULL DEFAULT FALSE;

CREATE INDEX IF NOT EXISTS trades_token_idx ON trades (token, created_at DESC);

CREATE TABLE IF NOT EXISTS positions (
    id              BIGSERIAL PRIMARY KEY,
    chat_id         BIGINT NOT NULL,
    chain           TEXT   NOT NULL,
    token           TEXT   NOT NULL,
    entry_price_usd DOUBLE PRECISION NOT NULL,
    quantity        DOUBLE PRECISION NOT NULL,
    cost_sol        DOUBLE PRECISION NOT NULL,
    peak_price_usd  DOUBLE PRECISION NOT NULL,
    opened_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (chat_id, chain, token)
);

ALTER TABLE positions ADD COLUMN IF NOT EXISTS entry_honeypot BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE positions ADD COLUMN IF NOT EXISTS entry_mint_revoked BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE positions ADD COLUMN IF NOT EXISTS entry_freeze_revoked BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE positions ADD COLUMN IF NOT EXISTS entry_top10_pct DOUBLE PRECISION NOT NULL DEFAULT 0;
ALTER TABLE positions ADD COLUMN IF NOT EXISTS entry_security_known BOOLEAN NOT NULL DEFAULT FALSE;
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
	                              amount_sol, amount_usd, amount_token, price_usd, pnl_sol,
	                              tip_sol, score, reason, simulated, verified)
	           VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`
	_, err := p.pool.Exec(ctx, q, chatID, string(res.Chain), res.Token, string(res.Side),
		res.Signature, res.BundleID, res.AmountSOL, res.AmountUSD, res.AmountToken,
		res.PriceUSD, res.PnLSOL, res.TipSOL, req.Score, req.Reason, res.Simulated, res.Verified)
	if err != nil {
		return fmt.Errorf("save trade: %w", err)
	}
	return nil
}

// Positions lists every open position for a chat.
func (p *Postgres) Positions(ctx context.Context, chatID int64) ([]model.Position, error) {
	const q = `SELECT id, chat_id, chain, token, entry_price_usd, quantity, cost_sol,
	                  peak_price_usd, opened_at, entry_honeypot, entry_mint_revoked,
	                  entry_freeze_revoked, entry_top10_pct, entry_security_known
	           FROM positions WHERE chat_id = $1 ORDER BY opened_at`
	rows, err := p.pool.Query(ctx, q, chatID)
	if err != nil {
		return nil, fmt.Errorf("list positions: %w", err)
	}
	defer rows.Close()

	var out []model.Position
	for rows.Next() {
		var pos model.Position
		if err := rows.Scan(&pos.ID, &pos.ChatID, &pos.Chain, &pos.Token, &pos.EntryPriceUSD,
			&pos.Quantity, &pos.CostSOL, &pos.PeakPriceUSD, &pos.OpenedAt,
			&pos.EntryHoneypot, &pos.EntryMintRevoked, &pos.EntryFreezeRevoked,
			&pos.EntryTop10Pct, &pos.EntrySecurityKnown); err != nil {
			return nil, fmt.Errorf("scan position: %w", err)
		}
		out = append(out, pos)
	}
	return out, rows.Err()
}

// OpenPosition records a new position. It reports false when the token is
// already open, so a duplicate buy intent cannot double the exposure.
func (p *Postgres) OpenPosition(ctx context.Context, pos model.Position) (bool, error) {
	const q = `INSERT INTO positions (chat_id, chain, token, entry_price_usd, quantity,
	                                  cost_sol, peak_price_usd, opened_at, entry_honeypot,
	                                  entry_mint_revoked, entry_freeze_revoked,
	                                  entry_top10_pct, entry_security_known)
	           VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
	           ON CONFLICT (chat_id, chain, token) DO NOTHING`
	tag, err := p.pool.Exec(ctx, q, pos.ChatID, string(pos.Chain), pos.Token, pos.EntryPriceUSD,
		pos.Quantity, pos.CostSOL, pos.PeakPriceUSD, pos.OpenedAt, pos.EntryHoneypot,
		pos.EntryMintRevoked, pos.EntryFreezeRevoked, pos.EntryTop10Pct, pos.EntrySecurityKnown)
	if err != nil {
		return false, fmt.Errorf("open position: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

// UpdatePositionPeak raises a position's high-water price.
func (p *Postgres) UpdatePositionPeak(ctx context.Context, id int64, peak float64) error {
	_, err := p.pool.Exec(ctx, `UPDATE positions SET peak_price_usd = $2 WHERE id = $1`, id, peak)
	if err != nil {
		return fmt.Errorf("update position peak: %w", err)
	}
	return nil
}

// UpdatePositionQuantity replaces the ledger quantity with the on-chain
// balance after a restart reconciliation.
func (p *Postgres) UpdatePositionQuantity(ctx context.Context, id int64, quantity float64) error {
	_, err := p.pool.Exec(ctx, `UPDATE positions SET quantity = $2 WHERE id = $1`, id, quantity)
	if err != nil {
		return fmt.Errorf("update position quantity: %w", err)
	}
	return nil
}

// ClosePosition removes a filled position. The realised PnL already lives on
// the sell row in trades, so the value is not stored here.
func (p *Postgres) ClosePosition(ctx context.Context, id int64, _ float64, _ time.Time) error {
	_, err := p.pool.Exec(ctx, `DELETE FROM positions WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("close position: %w", err)
	}
	return nil
}

// RealizedPnL sums the realised PnL of sells since the given instant.
func (p *Postgres) RealizedPnL(ctx context.Context, chatID int64, since time.Time) (float64, error) {
	const q = `SELECT COALESCE(SUM(pnl_sol), 0) FROM trades
	           WHERE chat_id = $1 AND side = 'sell' AND created_at >= $2`
	var pnl float64
	if err := p.pool.QueryRow(ctx, q, chatID, since).Scan(&pnl); err != nil {
		return 0, fmt.Errorf("realized pnl: %w", err)
	}
	return pnl, nil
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
