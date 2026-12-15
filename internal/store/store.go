// Package store holds the two persistence layers: Redis for hot state
// (KOL buy windows, dedupe, signal cache) and Postgres for permanent
// records (trades, user settings, PnL).
package store

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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
		_ = client.Close()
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

//go:embed migrations/0001_order_journal.sql
var orderJournalMigration string

// MigrateOrderJournal is an explicit operator/test action. NewPostgres does
// NOT call it. It must first be rehearsed against a disposable database;
// adding this method does not authorize migration execution or live wiring.
func (p *Postgres) MigrateOrderJournal(ctx context.Context) error {
	if p == nil || p.pool == nil {
		return ErrJournalOwner
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return journalDBError(err)
	}
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = tx.Rollback(c)
	}()
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(5639994051534475844)`); err != nil {
		return journalDBError(err)
	}
	if _, err = tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS nerau_store_migrations(component TEXT NOT NULL,version INTEGER NOT NULL,checksum TEXT NOT NULL,PRIMARY KEY(component,version))`); err != nil {
		return journalDBError(err)
	}
	sum := sha256.Sum256([]byte(orderJournalMigration))
	checksum := hex.EncodeToString(sum[:])
	var existing string
	err = tx.QueryRow(ctx, `SELECT checksum FROM nerau_store_migrations WHERE component='order_journal' AND version=1 FOR UPDATE`).Scan(&existing)
	if err == nil && existing != checksum {
		return ErrJournalConflict
	}
	if errors.Is(err, pgx.ErrNoRows) {
		if _, err = tx.Exec(ctx, orderJournalMigration); err != nil {
			return journalDBError(err)
		}
		if _, err = tx.Exec(ctx, `INSERT INTO nerau_store_migrations(component,version,checksum) VALUES('order_journal',1,$1)`, checksum); err != nil {
			return journalDBError(err)
		}
	} else if err != nil {
		return journalDBError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return ErrJournalCommitUnknown
	}
	return nil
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
    price_sol  DOUBLE PRECISION NOT NULL DEFAULT 0,
    price_usd  DOUBLE PRECISION NOT NULL DEFAULT 0,
    usd_quote  JSONB,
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
ALTER TABLE trades ADD COLUMN IF NOT EXISTS price_sol DOUBLE PRECISION NOT NULL DEFAULT 0;
ALTER TABLE trades ADD COLUMN IF NOT EXISTS usd_quote JSONB;

CREATE INDEX IF NOT EXISTS trades_token_idx ON trades (token, created_at DESC);

CREATE TABLE IF NOT EXISTS positions (
    id              BIGSERIAL PRIMARY KEY,
    chat_id         BIGINT NOT NULL,
    chain           TEXT   NOT NULL,
    token           TEXT   NOT NULL,
    entry_price_usd DOUBLE PRECISION NOT NULL,
    entry_price_sol DOUBLE PRECISION NOT NULL DEFAULT 0,
    entry_usd_quote JSONB,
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
ALTER TABLE positions ADD COLUMN IF NOT EXISTS entry_price_sol DOUBLE PRECISION NOT NULL DEFAULT 0;
ALTER TABLE positions ADD COLUMN IF NOT EXISTS entry_usd_quote JSONB;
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

// SaveTrade persists a fill for history and PnL tracking.
func (p *Postgres) SaveTrade(ctx context.Context, chatID int64, req model.TradeRequest, res model.TradeResult) error {
	if err := res.ValidateNative(); err != nil {
		return fmt.Errorf("save trade: %w", err)
	}
	if res.Signature == "" || (!res.Verified && !res.Simulated) || res.Token != req.Token || res.Chain != req.Chain || res.Side != req.Side {
		return fmt.Errorf("save trade: receipt does not establish the requested fill")
	}
	if (res.USDQuote != nil && !res.USDValuationKnown()) || (res.USDQuote == nil && (res.PriceUSD != 0 || res.AmountUSD != 0)) {
		return fmt.Errorf("save trade: inconsistent USD accounting")
	}
	const q = `INSERT INTO trades (chat_id, chain, token, side, signature, bundle_id,
	                              amount_sol, amount_usd, amount_token, price_usd, pnl_sol,
	                              tip_sol, score, reason, simulated, verified,
	                              price_sol, usd_quote, created_at)
	           VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)`
	_, err := p.pool.Exec(ctx, q, chatID, string(res.Chain), res.Token, string(res.Side),
		res.Signature, res.BundleID, res.AmountSOL, res.AmountUSD, res.AmountToken,
		res.PriceUSD, res.PnLSOL, res.TipSOL, req.Score, req.Reason, res.Simulated, res.Verified,
		res.PriceSOL, res.USDQuote, res.At)
	if err != nil {
		return fmt.Errorf("save trade: %w", err)
	}
	return nil
}

// Positions lists every open position for a chat.
func (p *Postgres) Positions(ctx context.Context, chatID int64) ([]model.Position, error) {
	const q = `SELECT id, chat_id, chain, token, entry_price_usd, quantity, cost_sol,
	                  peak_price_usd, opened_at, entry_honeypot, entry_mint_revoked,
	                  entry_freeze_revoked, entry_top10_pct, entry_security_known,
	                  entry_price_sol, entry_usd_quote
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
			&pos.EntryTop10Pct, &pos.EntrySecurityKnown, &pos.EntryPriceSOL, &pos.EntryUSDQuote); err != nil {
			return nil, fmt.Errorf("scan position: %w", err)
		}
		out = append(out, pos)
	}
	return out, rows.Err()
}

// OpenPosition records a new position. It reports false when the token is
// already open, so a duplicate buy intent cannot double the exposure.
func (p *Postgres) OpenPosition(ctx context.Context, pos model.Position) (bool, error) {
	if !pos.PriceBasisKnown() || !model.Finite(pos.Quantity) || pos.Quantity <= 0 || !model.Finite(pos.CostSOL) || pos.CostSOL <= 0 {
		return false, fmt.Errorf("open position: explicit cost basis and positive quantity required")
	}
	const q = `INSERT INTO positions (chat_id, chain, token, entry_price_usd, quantity,
	                                  cost_sol, peak_price_usd, opened_at, entry_honeypot,
	                                  entry_mint_revoked, entry_freeze_revoked,
	                                  entry_top10_pct, entry_security_known,
	                                  entry_price_sol, entry_usd_quote)
	           VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
	           ON CONFLICT (chat_id, chain, token) DO NOTHING`
	tag, err := p.pool.Exec(ctx, q, pos.ChatID, string(pos.Chain), pos.Token, pos.EntryPriceUSD,
		pos.Quantity, pos.CostSOL, pos.PeakPriceUSD, pos.OpenedAt, pos.EntryHoneypot,
		pos.EntryMintRevoked, pos.EntryFreezeRevoked, pos.EntryTop10Pct, pos.EntrySecurityKnown,
		pos.EntryPriceSOL, pos.EntryUSDQuote)
	if err != nil {
		return false, fmt.Errorf("open position: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

// ErrPositionConflict means the store could not confirm the targeted position.
var ErrPositionConflict = errors.New("position mutation did not affect exactly one row")

func checkPositionWrite(tag pgconn.CommandTag, err error, expected string) error {
	if err != nil {
		return err
	}
	// PostgreSQL reports success even for zero rows. Check the whole command
	// tag so a different operation with a count of one cannot stand in for it.
	if tag.String() != expected {
		return ErrPositionConflict
	}
	return nil
}

// UpdatePositionPeak raises a position's high-water price. Retrying a missed
// observation must never lower a higher peak that already reached the store.
func (p *Postgres) UpdatePositionPeak(ctx context.Context, id int64, peak float64) error {
	if !model.Finite(peak) || peak <= 0 {
		return fmt.Errorf("update position peak: invalid price")
	}
	tag, err := p.pool.Exec(ctx, `UPDATE positions SET peak_price_usd = GREATEST(peak_price_usd, $2) WHERE id = $1`, id, peak)
	if err := checkPositionWrite(tag, err, "UPDATE 1"); err != nil {
		return fmt.Errorf("update position peak: %w", err)
	}
	return nil
}

// UpdatePositionQuantity replaces the ledger quantity with the on-chain
// balance after a restart reconciliation.
func (p *Postgres) UpdatePositionQuantity(ctx context.Context, id int64, quantity float64) error {
	if !model.Finite(quantity) || quantity <= 0 {
		return fmt.Errorf("update position quantity: invalid quantity")
	}
	tag, err := p.pool.Exec(ctx, `UPDATE positions SET quantity = $2 WHERE id = $1`, id, quantity)
	if err := checkPositionWrite(tag, err, "UPDATE 1"); err != nil {
		return fmt.Errorf("update position quantity: %w", err)
	}
	return nil
}

// ClosePosition removes a filled position. The realised PnL already lives on
// the sell row in trades, so the value is not stored here.
func (p *Postgres) ClosePosition(ctx context.Context, id int64, _ float64, _ time.Time) error {
	tag, err := p.pool.Exec(ctx, `DELETE FROM positions WHERE id = $1`, id)
	if err := checkPositionWrite(tag, err, "DELETE 1"); err != nil {
		return fmt.Errorf("close position: %w", err)
	}
	return nil
}

// RealizedPnL includes failed-transaction fee expenses exactly once through
// their uniquely linked fee rows. A fee event is never a buy/sell fill.
// JSONB key lookup leaves the explicit journal migration optional: absent
// journal columns become NULL on legacy rows without masking query errors.
func (p *Postgres) RealizedPnL(ctx context.Context, chatID int64, since time.Time) (float64, error) {
	const q = `SELECT
	               COALESCE(SUM(COALESCE(to_jsonb(t)->>'journal_realized_lamports', 'missing journal realized lamports')::numeric)
	                   FILTER (WHERE to_jsonb(t)->>'journal_order_id' IS NOT NULL), 0)::text,
	               COALESCE(SUM(t.pnl_sol)
	                   FILTER (WHERE to_jsonb(t)->>'journal_order_id' IS NULL AND t.side='sell'), 0),
	               COALESCE(SUM(t.pnl_sol)
	                   FILTER (WHERE to_jsonb(t)->>'journal_order_id' IS NULL AND t.side='fee'), 0)
	           FROM trades AS t WHERE t.chat_id=$1 AND t.side IN ('sell','fee') AND t.created_at >= $2`
	var raw string
	var legacySell, legacyFee float64
	if err := p.pool.QueryRow(ctx, q, chatID, since).Scan(&raw, &legacySell, &legacyFee); err != nil {
		return 0, fmt.Errorf("realized pnl: %w", err)
	}
	out, err := projectCanonicalLamports(raw, legacySell+legacyFee)
	if err != nil {
		return 0, fmt.Errorf("realized pnl: %w", err)
	}
	return out, nil
}

// PnL summarises realised and open exposure for a chat.
type PnL struct {
	Buys     int     `json:"buys"`
	Sells    int     `json:"sells"`
	SpentSOL float64 `json:"spent_sol"`
	BackSOL  float64 `json:"back_sol"`
	NetSOL   float64 `json:"net_sol"`
}

// PnL computes totals over a chat's trade history. Optional journal columns
// are read through JSONB keys, retaining compatibility before migration.
func (p *Postgres) PnL(ctx context.Context, chatID int64) (PnL, error) {
	const q = `SELECT
	               COUNT(*) FILTER (WHERE t.side = 'buy'),
	               COUNT(*) FILTER (WHERE t.side = 'sell'),
	               COALESCE(SUM(COALESCE(to_jsonb(t)->>'journal_debit_lamports', 'missing journal debit lamports')::numeric)
	                   FILTER (WHERE to_jsonb(t)->>'journal_order_id' IS NOT NULL), 0)::text,
	               COALESCE(SUM(COALESCE(to_jsonb(t)->>'journal_credit_lamports', 'missing journal credit lamports')::numeric)
	                   FILTER (WHERE to_jsonb(t)->>'journal_order_id' IS NOT NULL), 0)::text,
	               COALESCE(SUM(t.amount_sol)
	                   FILTER (WHERE to_jsonb(t)->>'journal_order_id' IS NULL AND t.side IN ('buy','fee')), 0),
	               COALESCE(SUM(t.amount_sol)
	                   FILTER (WHERE to_jsonb(t)->>'journal_order_id' IS NULL AND t.side = 'sell'), 0)
	           FROM trades AS t WHERE t.chat_id = $1`
	var out PnL
	var debits, credits string
	var legacySpent, legacyBack float64
	err := p.pool.QueryRow(ctx, q, chatID).Scan(&out.Buys, &out.Sells, &debits, &credits, &legacySpent, &legacyBack)
	if err != nil {
		return out, fmt.Errorf("pnl: %w", err)
	}
	out, err = projectJournalPnL(out.Buys, out.Sells, debits, credits, legacySpent, legacyBack)
	if err != nil {
		return PnL{}, fmt.Errorf("pnl: %w", err)
	}
	return out, nil
}
