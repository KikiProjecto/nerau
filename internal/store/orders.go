package store

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"sync"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"nerau/internal/model"
)

var (
	ErrJournalConflict      = errors.New("order journal identity/evidence conflict")
	ErrJournalStale         = errors.New("order journal stale revision")
	ErrJournalHeld          = errors.New("order journal reconciliation/admission hold")
	ErrJournalOwner         = errors.New("order journal ownership unavailable or lost")
	ErrJournalNotFound      = errors.New("order journal record not found")
	ErrJournalCommitUnknown = errors.New("order journal commit uncertain; reload and reconcile, never resend")
)

// OrderProjection is frozen before submission. Raw units never come from the
// legacy float projections. Buys require a valuation to preserve the existing
// position contract; missing optional security evidence remains unavailable.
type OrderProjection struct {
	TokenDecimalsKnown bool               `json:"token_decimals_known"`
	TokenDecimals      uint8              `json:"token_decimals"`
	USDQuote           *model.NativePrice `json:"usd_quote"`
	EntrySecurityKnown bool               `json:"entry_security_known"`
	EntryHoneypot      bool               `json:"entry_honeypot"`
	EntryMintRevoked   bool               `json:"entry_mint_revoked"`
	EntryFreezeRevoked bool               `json:"entry_freeze_revoked"`
	EntryTop10Pct      float64            `json:"entry_top10_pct"`
}

func (p OrderProjection) validate(side model.Side) error {
	if !p.TokenDecimalsKnown || !model.Finite(p.EntryTop10Pct) || p.EntryTop10Pct < 0 || p.EntryTop10Pct > 100 {
		return fmt.Errorf("%w: explicit token units/security projection required", model.ErrUnavailable)
	}
	if !p.EntrySecurityKnown && (p.EntryHoneypot || p.EntryMintRevoked || p.EntryFreezeRevoked || p.EntryTop10Pct != 0) {
		return fmt.Errorf("%w: security values without an observation", model.ErrUnavailable)
	}
	if p.USDQuote == nil {
		if side == model.SideBuy {
			return fmt.Errorf("%w: buy valuation missing", model.ErrUnavailable)
		}
	} else if !model.Finite(p.USDQuote.USDPerSOL) || p.USDQuote.USDPerSOL <= 0 || p.USDQuote.ObservedAt.IsZero() {
		return fmt.Errorf("%w: valuation invalid", model.ErrUnavailable)
	}
	return nil
}

type JournalRecord struct {
	Attempt        model.OrderAttempt `json:"attempt"`
	Projection     OrderProjection    `json:"projection"`
	Revision       int64              `json:"revision"`
	TradeID        int64              `json:"trade_id"`
	PositionID     int64              `json:"position_id"`
	ObservedAt     time.Time          `json:"observed_at"`
	ReviewRequired bool               `json:"review_required"`
}

type FenceDecision string

const (
	FenceRecorded      FenceDecision = "fence_recorded"
	FenceAlreadyFenced FenceDecision = "already_fenced"
)

// OrderJournal pins one dedicated connection and a session advisory lock. The
// generation is checked inside every transaction. No returned decision is
// standalone external-send permission: executor/owner-loss integration is NOT
// part of this repository. A replay/uncertain commit never grants a new fence.
type OrderJournal struct {
	mu         sync.Mutex
	conn       *pgxpool.Conn
	identity   model.OrderIdentity
	scope      string
	lockKey    int64
	generation int64
	closed     bool
}

func journalScope(id model.OrderIdentity) (string, error) {
	if id.Chain != model.ChainSolana {
		return "", model.ErrUnavailable
	}
	switch id.Network {
	case "mainnet-beta", "devnet", "testnet", "localnet":
	default:
		return "", model.ErrUnavailable
	}
	for _, s := range []string{id.GenesisHash, id.Wallet} {
		v, e := solana.PublicKeyFromBase58(s)
		if e != nil || v == (solana.PublicKey{}) || v.String() != s {
			return "", model.ErrUnavailable
		}
	}
	return string(id.Chain) + ":" + id.GenesisHash + ":" + id.Wallet, nil
}

// OpenOrderJournal has database effects only when explicitly called. Neither
// this method nor MigrateOrderJournal is wired into application startup.
func (p *Postgres) OpenOrderJournal(ctx context.Context, id model.OrderIdentity) (*OrderJournal, error) {
	scope, err := journalScope(id)
	if err != nil {
		return nil, err
	}
	if p == nil || p.pool == nil {
		return nil, ErrJournalOwner
	}
	c, err := p.pool.Acquire(ctx)
	if err != nil {
		return nil, journalDBError(err)
	}
	sum := sha256.Sum256([]byte("nerau/order-owner/v1/" + scope))
	j := &OrderJournal{conn: c, identity: id, scope: scope, lockKey: int64(binary.BigEndian.Uint64(sum[:8]) & math.MaxInt64)}
	var locked bool
	if err = c.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, j.lockKey).Scan(&locked); err != nil || !locked {
		j.discard()
		return nil, ErrJournalOwner
	}
	err = c.QueryRow(ctx, `INSERT INTO nerau_order_wallets(scope_key,chain,genesis_hash,wallet,owner_generation)
	 VALUES($1,$2,$3,$4,1) ON CONFLICT(scope_key) DO UPDATE SET owner_generation=nerau_order_wallets.owner_generation+1 RETURNING owner_generation`, scope, string(id.Chain), id.GenesisHash, id.Wallet).Scan(&j.generation)
	if err != nil {
		j.discard()
		return nil, journalDBError(err)
	}
	return j, nil
}

func (j *OrderJournal) discard() {
	if j.conn != nil && !j.closed {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = j.conn.Conn().Close(ctx)
		j.conn.Release()
	}
	j.closed = true
}

func (j *OrderJournal) Close(ctx context.Context) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.closed {
		return nil
	}
	if j.conn == nil {
		j.closed = true
		return nil
	}
	var unlocked bool
	err := j.conn.QueryRow(ctx, `SELECT pg_advisory_unlock($1)`, j.lockKey).Scan(&unlocked)
	if err != nil || !unlocked {
		j.discard()
		return ErrJournalOwner
	}
	j.conn.Release()
	j.closed = true
	return nil
}

func journalDBError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrJournalNotFound
	}
	var p *pgconn.PgError
	if errors.As(err, &p) && (p.Code == "23505" || p.Code == "23514" || p.Code == "23503" || p.Code == "P0001") {
		return ErrJournalConflict
	}
	// Connection errors may contain a DSN. Never return those details.
	return errors.New("order journal database operation failed; reconcile before retry")
}

func (j *OrderJournal) run(ctx context.Context, f func(pgx.Tx, bool, string) error) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.closed || j.conn == nil || j.conn.Conn().IsClosed() {
		return ErrJournalOwner
	}
	tx, err := j.conn.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return journalDBError(err)
	}
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = tx.Rollback(c)
	}()
	var generation int64
	var review, locked bool
	var active string
	err = tx.QueryRow(ctx, `SELECT owner_generation,review_required,COALESCE(active_buy_order,'') FROM nerau_order_wallets WHERE scope_key=$1 FOR UPDATE`, j.scope).Scan(&generation, &review, &active)
	if err != nil {
		return journalDBError(err)
	}
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_locks WHERE locktype='advisory' AND pid=pg_backend_pid() AND granted AND classid::bigint=$1 AND objid::bigint=$2 AND objsubid=1)`, j.lockKey>>32, j.lockKey&0xffffffff).Scan(&locked)
	if err != nil {
		return journalDBError(err)
	}
	if generation != j.generation || !locked {
		return ErrJournalOwner
	}
	if err = f(tx, review, active); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		j.discard()
		return ErrJournalCommitUnknown
	}
	return nil
}

const journalSelect = `SELECT snapshot,projection,revision,COALESCE(trade_id,0),COALESCE(position_id,0),observed_at,review_required FROM nerau_order_journal WHERE order_id=$1 AND scope_key=$2 FOR UPDATE`

func loadJournal(ctx context.Context, tx pgx.Tx, id, scope string) (JournalRecord, error) {
	var r JournalRecord
	var a, p []byte
	var at *time.Time
	if err := tx.QueryRow(ctx, journalSelect, id, scope).Scan(&a, &p, &r.Revision, &r.TradeID, &r.PositionID, &at, &r.ReviewRequired); err != nil {
		return r, journalDBError(err)
	}
	attempt, projection, err := decodeJournalPayload(a, p)
	if err != nil {
		return JournalRecord{}, err
	}
	r.Attempt, r.Projection = attempt, projection
	if at != nil {
		r.ObservedAt = *at
	}
	return r, nil
}

func saveJournal(ctx context.Context, tx pgx.Tx, old JournalRecord, next *JournalRecord) error {
	if err := old.Attempt.ValidateTransition(next.Attempt); err != nil {
		return err
	}
	if next.Revision == math.MaxInt64 {
		return ErrJournalConflict
	}
	a, err := json.Marshal(next.Attempt)
	if err != nil {
		return err
	}
	var at *time.Time
	if !next.ObservedAt.IsZero() {
		at = &next.ObservedAt
	}
	tag, err := tx.Exec(ctx, `UPDATE nerau_order_journal SET snapshot=$1,revision=revision+1,review_required=$2,observed_at=$3,trade_id=NULLIF($4,0),position_id=NULLIF($5,0) WHERE order_id=$6 AND revision=$7`, a, next.ReviewRequired, at, next.TradeID, next.PositionID, next.Attempt.Intent.Identity.OrderID, old.Revision)
	if err != nil {
		return journalDBError(err)
	}
	if tag.RowsAffected() != 1 {
		return ErrJournalStale
	}
	next.Revision = old.Revision + 1
	return nil
}

func (j *OrderJournal) Load(ctx context.Context, id string) (JournalRecord, error) {
	var out JournalRecord
	err := j.run(ctx, func(tx pgx.Tx, _ bool, _ string) error {
		var e error
		out, e = loadJournal(ctx, tx, id, j.scope)
		return e
	})
	if err != nil {
		return JournalRecord{}, err
	}
	return out, nil
}

func (j *OrderJournal) CreateIntent(ctx context.Context, i model.OrderIntent, p OrderProjection) (JournalRecord, error) {
	a := model.OrderAttempt{Intent: i, State: model.OrderStateIntent}
	if err := a.Validate(); err != nil {
		return JournalRecord{}, err
	}
	if err := p.validate(i.Side); err != nil {
		return JournalRecord{}, err
	}
	scope, _ := journalScope(i.Identity)
	if scope != j.scope || i.Identity.Network != j.identity.Network {
		return JournalRecord{}, ErrJournalConflict
	}
	var out JournalRecord
	err := j.run(ctx, func(tx pgx.Tx, review bool, active string) error {
		var err error
		out, err = j.createIntentTx(ctx, tx, i, p, review, active)
		return err
	})
	if err != nil {
		return JournalRecord{}, err
	}
	return out, nil
}

// The caller owns the journal transaction and has validated intent and scope.
func (j *OrderJournal) createIntentTx(ctx context.Context, tx pgx.Tx, i model.OrderIntent, p OrderProjection, review bool, active string) (JournalRecord, error) {
	a := model.OrderAttempt{Intent: i, State: model.OrderStateIntent}
	r, e := loadJournal(ctx, tx, i.Identity.OrderID, j.scope)
	if e == nil {
		b, _ := json.Marshal(p)
		old, _ := json.Marshal(r.Projection)
		if r.Attempt.Intent != i || string(b) != string(old) {
			return JournalRecord{}, ErrJournalConflict
		}
		return r, nil
	}
	if !errors.Is(e, ErrJournalNotFound) {
		return JournalRecord{}, e
	}
	if i.Side == model.SideBuy && (review || active != "") {
		return JournalRecord{}, ErrJournalHeld
	}
	if _, e = tx.Exec(ctx, `INSERT INTO nerau_order_mints(chain,token) VALUES($1,$2) ON CONFLICT DO NOTHING`, string(i.Identity.Chain), i.Token); e != nil {
		return JournalRecord{}, journalDBError(e)
	}
	if _, e = tx.Exec(ctx, `SELECT 1 FROM nerau_order_mints WHERE chain=$1 AND token=$2 FOR UPDATE`, string(i.Identity.Chain), i.Token); e != nil {
		return JournalRecord{}, journalDBError(e)
	}
	var legacy bool
	e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM positions WHERE chain=$1 AND token=$2 AND (journal_entry_order_id IS NULL OR (chat_id=$3 AND $4='buy')))`, string(i.Identity.Chain), i.Token, i.Identity.OperatorID, string(i.Side)).Scan(&legacy)
	if e != nil {
		return JournalRecord{}, journalDBError(e)
	}
	if legacy {
		return JournalRecord{}, ErrJournalHeld
	}
	blob, _ := json.Marshal(a)
	projection, _ := json.Marshal(p)
	_, e = tx.Exec(ctx, `INSERT INTO nerau_order_journal(order_id,snapshot,projection) VALUES($1,$2,$3)`, i.Identity.OrderID, blob, projection)
	if e != nil {
		return JournalRecord{}, journalDBError(e)
	}
	if i.Side == model.SideBuy {
		_, e = tx.Exec(ctx, `INSERT INTO nerau_order_reservations(scope_key,token,active_order_id) VALUES($1,$2,$3)`, j.scope, i.Token, i.Identity.OrderID)
		if e == nil {
			_, e = tx.Exec(ctx, `UPDATE nerau_order_wallets SET active_buy_order=$1 WHERE scope_key=$2`, i.Identity.OrderID, j.scope)
		}
	} else {
		if e = j.matchPosition(ctx, tx, i, p); e != nil {
			return JournalRecord{}, e
		}
		var tag pgconn.CommandTag
		tag, e = tx.Exec(ctx, `UPDATE nerau_order_reservations SET active_order_id=$1 WHERE scope_key=$2 AND token=$3 AND position_id=$4 AND generation=$5 AND active_order_id IS NULL`, i.Identity.OrderID, j.scope, i.Token, i.Position.ID, i.Position.Generation)
		if e == nil && tag.RowsAffected() != 1 {
			return JournalRecord{}, ErrJournalHeld
		}
	}
	if e != nil {
		return JournalRecord{}, journalDBError(e)
	}
	return JournalRecord{Attempt: a, Projection: p, Revision: 1}, nil
}

func (j *OrderJournal) matchPosition(ctx context.Context, tx pgx.Tx, i model.OrderIntent, p OrderProjection) error {
	var quantity, cost, generation string
	var decimals int16
	err := tx.QueryRow(ctx, `SELECT journal_quantity_raw::text,journal_cost_lamports::text,journal_generation,journal_token_decimals FROM positions WHERE id=$1 AND chat_id=$2 AND chain=$3 AND token=$4 AND journal_wallet=$5 AND journal_genesis_hash=$6 AND journal_network=$7 AND journal_entry_order_id IS NOT NULL FOR UPDATE`, i.Position.ID, i.Identity.OperatorID, string(i.Identity.Chain), i.Token, i.Identity.Wallet, i.Identity.GenesisHash, i.Identity.Network).Scan(&quantity, &cost, &generation, &decimals)
	if err != nil {
		return journalDBError(err)
	}
	if quantity != strconv.FormatUint(uint64(i.Position.QuantityRaw), 10) || cost != strconv.FormatUint(uint64(i.Position.CostLamports), 10) || generation != i.Position.Generation || decimals != int16(p.TokenDecimals) {
		return ErrJournalConflict
	}
	return nil
}

func (j *OrderJournal) mutate(ctx context.Context, id string, revision int64, f func(pgx.Tx, JournalRecord, bool, string) (JournalRecord, error)) (JournalRecord, error) {
	var out JournalRecord
	err := j.run(ctx, func(tx pgx.Tx, review bool, active string) error {
		old, e := loadJournal(ctx, tx, id, j.scope)
		if e != nil {
			return e
		}
		if revision != old.Revision {
			return ErrJournalStale
		}
		next, e := f(tx, old, review, active)
		if e != nil {
			return e
		}
		if e = saveJournal(ctx, tx, old, &next); e != nil {
			return e
		}
		out = next
		return nil
	})
	if err != nil {
		return JournalRecord{}, err
	}
	return out, nil
}

func (j *OrderJournal) Prepare(ctx context.Context, id string, revision int64, p model.OrderPreparation) (JournalRecord, error) {
	return j.mutate(ctx, id, revision, func(tx pgx.Tx, r JournalRecord, review bool, active string) (JournalRecord, error) {
		if r.Attempt.Intent.Side == model.SideBuy && (review || active != id) {
			return r, ErrJournalHeld
		}
		next := r
		next.Attempt.State = model.OrderStatePrepared
		next.Attempt.Prepared = p
		if err := r.Attempt.ValidateTransition(next.Attempt); err != nil {
			return r, err
		}
		_, err := tx.Exec(ctx, `INSERT INTO nerau_order_signatures(chain,signature,order_id) VALUES($1,$2,$3) ON CONFLICT(chain,signature) DO NOTHING`, string(r.Attempt.Intent.Identity.Chain), p.Signature, id)
		if err != nil {
			return r, journalDBError(err)
		}
		var owner string
		err = tx.QueryRow(ctx, `SELECT COALESCE(order_id,'') FROM nerau_order_signatures WHERE chain=$1 AND signature=$2 FOR UPDATE`, string(r.Attempt.Intent.Identity.Chain), p.Signature).Scan(&owner)
		if err != nil {
			return r, journalDBError(err)
		}
		if owner != id {
			return r, ErrJournalConflict
		}
		return next, nil
	})
}

func (j *OrderJournal) FenceBeforeSend(ctx context.Context, id string, revision int64) (JournalRecord, FenceDecision, error) {
	var out JournalRecord
	var decision FenceDecision
	err := j.run(ctx, func(tx pgx.Tx, review bool, active string) error {
		r, e := loadJournal(ctx, tx, id, j.scope)
		if e != nil {
			return e
		}
		if r.Attempt.SubmissionFenced {
			out = r
			decision = FenceAlreadyFenced
			return nil
		}
		if revision != r.Revision {
			return ErrJournalStale
		}
		if r.ReviewRequired || (r.Attempt.Intent.Side == model.SideBuy && (review || active != id)) {
			return ErrJournalHeld
		}
		next := r
		next.Attempt.State = model.OrderStateSubmitting
		next.Attempt.SubmissionFenced = true
		if e = saveJournal(ctx, tx, r, &next); e != nil {
			return e
		}
		out = next
		decision = FenceRecorded
		return nil
	})
	if err != nil {
		return JournalRecord{}, "", err
	}
	return out, decision, nil
}

func (j *OrderJournal) AbortNotSent(ctx context.Context, id string, revision int64) (JournalRecord, error) {
	return j.mutate(ctx, id, revision, func(tx pgx.Tx, r JournalRecord, _ bool, _ string) (JournalRecord, error) {
		next := r
		next.Attempt.State = model.OrderStateAbortedNotSent
		if e := r.Attempt.ValidateTransition(next.Attempt); e != nil {
			return r, e
		}
		if e := j.releaseClaim(ctx, tx, r, false); e != nil {
			return r, e
		}
		if r.Attempt.Intent.Side == model.SideBuy {
			tag, e := tx.Exec(ctx, `UPDATE nerau_order_wallets SET active_buy_order=NULL WHERE scope_key=$1 AND active_buy_order=$2`, j.scope, id)
			if e != nil {
				return r, journalDBError(e)
			}
			if tag.RowsAffected() != 1 {
				return r, ErrJournalConflict
			}
		}
		return next, nil
	})
}

func (j *OrderJournal) RequireReconciliation(ctx context.Context, id string, revision int64) (JournalRecord, error) {
	return j.mutate(ctx, id, revision, func(tx pgx.Tx, r JournalRecord, _ bool, _ string) (JournalRecord, error) {
		next := r
		next.Attempt.State = model.OrderStateReconciliationRequired
		if err := r.Attempt.ValidateTransition(next.Attempt); err != nil {
			return r, err
		}
		if r.Attempt.Intent.Side == model.SideSell {
			if _, err := tx.Exec(ctx, `UPDATE nerau_order_wallets SET review_required=TRUE WHERE scope_key=$1`, j.scope); err != nil {
				return r, journalDBError(err)
			}
		}
		return next, nil
	})
}

func (j *OrderJournal) RecordEvidence(ctx context.Context, id string, revision int64, e model.OrderEvidence, at time.Time) (JournalRecord, error) {
	if at.IsZero() || at.After(time.Now()) {
		return JournalRecord{}, model.ErrUnavailable
	}
	at = at.UTC().Truncate(time.Microsecond)
	var out JournalRecord
	conflict := false
	err := j.run(ctx, func(tx pgx.Tx, _ bool, _ string) error {
		r, err := loadJournal(ctx, tx, id, j.scope)
		if err != nil {
			return err
		}
		quarantine := func() error {
			blob, marshalErr := json.Marshal(e)
			if marshalErr != nil {
				return marshalErr
			}
			if _, err = tx.Exec(ctx, `INSERT INTO nerau_order_conflicts(order_id,claim,observed_at) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, id, blob, at); err != nil {
				return journalDBError(err)
			}
			if _, err = tx.Exec(ctx, `UPDATE nerau_order_wallets SET review_required=TRUE WHERE scope_key=$1`, j.scope); err != nil {
				return journalDBError(err)
			}
			next := r
			next.ReviewRequired = true
			q := r.Attempt
			q.State = model.OrderStateReconciliationRequired
			if r.Attempt.ValidateTransition(q) == nil {
				next.Attempt = q
			}
			if err = saveJournal(ctx, tx, r, &next); err != nil {
				return err
			}
			out = next
			conflict = true
			return nil
		}

		hasEvidence := r.Attempt.Evidence != (model.OrderEvidence{}) || !r.ObservedAt.IsZero()
		sameEvidence := hasEvidence && r.Attempt.Evidence == e && !r.ObservedAt.IsZero() && r.ObservedAt.Equal(at)
		if hasEvidence && !sameEvidence {
			// A conflicting claim is a safety event even when its caller's
			// revision is stale; never let the stale check hide the conflict.
			return quarantine()
		}
		if sameEvidence {
			if r.Attempt.State != model.OrderStateReconciliationRequired || r.ReviewRequired {
				out = r
				return nil
			}
			if revision != r.Revision {
				return ErrJournalStale
			}
			next := r
			next.Attempt.State = model.OrderStateVerifiedOutcome
			if err = r.Attempt.ValidateTransition(next.Attempt); err != nil {
				return err
			}
			if err = saveJournal(ctx, tx, r, &next); err != nil {
				return err
			}
			out = next
			return nil
		}
		if revision != r.Revision {
			return ErrJournalStale
		}
		next := r
		next.Attempt.State = model.OrderStateVerifiedOutcome
		next.Attempt.Evidence = e
		next.ObservedAt = at
		if err = r.Attempt.ValidateTransition(next.Attempt); err != nil {
			return quarantine()
		}
		if err = saveJournal(ctx, tx, r, &next); err != nil {
			return err
		}
		out = next
		return nil
	})
	if err != nil {
		return JournalRecord{}, err
	}
	if conflict {
		return out, ErrJournalConflict
	}
	return out, nil
}

type journalAccounting struct {
	NativeNet, NativePnL                                          string
	AmountSOL, AmountToken, PriceSOL, PnLSOL, AmountUSD, PriceUSD float64
}

func deriveOrderAccounting(a model.OrderAttempt, p OrderProjection) (journalAccounting, error) {
	var out journalAccounting
	if err := a.Validate(); err != nil {
		return out, err
	}
	if a.State != model.OrderStateVerifiedOutcome && a.State != model.OrderStateAccounted {
		return out, model.ErrUnavailable
	}
	if err := p.validate(a.Intent.Side); err != nil {
		return out, err
	}
	e := a.Evidence
	net := new(big.Int).Sub(new(big.Int).SetUint64(uint64(e.SOLCreditLamports)), new(big.Int).SetUint64(uint64(e.SOLDebitLamports)))
	pnl := new(big.Int)
	if e.Outcome == model.OrderOutcomeFailed {
		pnl.Set(net)
		out.AmountSOL = float64(e.FeeLamports) / 1e9
	} else {
		raw := e.OutputRaw
		if a.Intent.Side == model.SideSell {
			raw = e.InputRaw
			pnl.Sub(net, new(big.Int).SetUint64(uint64(a.Intent.Position.CostLamports)))
			out.AmountSOL = ratFloat(net, 1e9)
		} else {
			out.AmountSOL = float64(e.SOLDebitLamports) / 1e9
		}
		out.AmountToken = float64(raw) / math.Pow10(int(p.TokenDecimals))
		out.PriceSOL = out.AmountSOL / out.AmountToken
	}
	out.NativeNet, out.NativePnL = net.String(), pnl.String()
	out.PnLSOL = ratFloat(pnl, 1e9)
	if p.USDQuote != nil {
		out.AmountUSD = out.AmountSOL * p.USDQuote.USDPerSOL
		out.PriceUSD = out.PriceSOL * p.USDQuote.USDPerSOL
	}
	if p.USDQuote != nil && ((out.AmountSOL != 0 && out.AmountUSD == 0) ||
		(out.PriceSOL != 0 && out.PriceUSD == 0)) {
		return journalAccounting{}, model.ErrUnavailable
	}
	for _, v := range []float64{out.AmountSOL, out.AmountToken, out.PriceSOL, out.PnLSOL, out.AmountUSD, out.PriceUSD} {
		if !model.Finite(v) {
			return journalAccounting{}, model.ErrUnavailable
		}
	}
	return out, nil
}

func ratFloat(n *big.Int, d int64) float64 {
	v, _ := new(big.Rat).SetFrac(n, big.NewInt(d)).Float64()
	return v
}

func (j *OrderJournal) releaseClaim(ctx context.Context, tx pgx.Tx, r JournalRecord, closedPosition bool) error {
	i := r.Attempt.Intent
	var err error
	if i.Side == model.SideBuy || closedPosition {
		_, err = tx.Exec(ctx, `DELETE FROM nerau_order_reservations WHERE scope_key=$1 AND token=$2 AND active_order_id=$3`, j.scope, i.Token, i.Identity.OrderID)
	} else {
		_, err = tx.Exec(ctx, `UPDATE nerau_order_reservations SET active_order_id=NULL WHERE scope_key=$1 AND token=$2 AND active_order_id=$3`, j.scope, i.Token, i.Identity.OrderID)
	}
	if err != nil {
		return journalDBError(err)
	}
	return nil
}

// ApplyOutcome commits the unique accounting event, position effect and
// ACCOUNTED state together. Failed transactions are fee events, never fills.
// Public legacy float fields are projections; canonical integers remain exact.
func (j *OrderJournal) ApplyOutcome(ctx context.Context, id string, revision int64) (JournalRecord, error) {
	var out JournalRecord
	err := j.run(ctx, func(tx pgx.Tx, _ bool, _ string) error {
		r, err := loadJournal(ctx, tx, id, j.scope)
		if err != nil {
			return err
		}
		if r.ReviewRequired {
			return ErrJournalHeld
		}
		if r.Attempt.State == model.OrderStateAccounted {
			out = r
			return nil
		}
		if revision != r.Revision {
			return ErrJournalStale
		}
		if r.ObservedAt.IsZero() {
			return model.ErrUnavailable
		}
		next := r
		next.Attempt.State = model.OrderStateAccounted
		if err = r.Attempt.ValidateTransition(next.Attempt); err != nil {
			return err
		}
		v, err := deriveOrderAccounting(r.Attempt, r.Projection)
		if err != nil {
			return err
		}
		i, e := r.Attempt.Intent, r.Attempt.Evidence
		var reservationID string
		err = tx.QueryRow(ctx, `SELECT active_order_id FROM nerau_order_reservations WHERE scope_key=$1 AND token=$2 FOR UPDATE`, j.scope, i.Token).Scan(&reservationID)
		if err != nil {
			return journalDBError(err)
		}
		if reservationID != id {
			return ErrJournalHeld
		}
		if i.Side == model.SideSell {
			if err = j.matchPosition(ctx, tx, i, r.Projection); err != nil {
				return err
			}
		}
		if r.Projection.USDQuote != nil && r.Projection.USDQuote.ObservedAt.After(r.ObservedAt) {
			return model.ErrUnavailable
		}
		if _, err = tx.Exec(ctx, `SELECT set_config('nerau.order_writer',$1,true)`, id); err != nil {
			return journalDBError(err)
		}
		side := string(i.Side)
		if e.Outcome == model.OrderOutcomeFailed {
			side = "fee"
		}
		err = tx.QueryRow(ctx, `INSERT INTO trades(chat_id,chain,token,side,signature,amount_sol,amount_usd,amount_token,price_sol,price_usd,usd_quote,pnl_sol,verified,created_at,journal_order_id,journal_outcome,journal_input_raw,journal_output_raw,journal_debit_lamports,journal_credit_lamports,journal_fee_lamports,journal_realized_lamports)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17::numeric,$18::numeric,$19::numeric,$20::numeric,$21::numeric,$22::numeric) RETURNING id`, i.Identity.OperatorID, string(i.Identity.Chain), i.Token, side, e.Signature, v.AmountSOL, v.AmountUSD, v.AmountToken, v.PriceSOL, v.PriceUSD, r.Projection.USDQuote, v.PnLSOL, e.Outcome == model.OrderOutcomeFilled, r.ObservedAt, id, string(e.Outcome), rawOrder(e.InputRaw), rawOrder(e.OutputRaw), rawOrder(e.SOLDebitLamports), rawOrder(e.SOLCreditLamports), rawOrder(e.FeeLamports), v.NativePnL).Scan(&next.TradeID)
		if err != nil {
			return journalDBError(err)
		}
		if e.Outcome == model.OrderOutcomeFilled && i.Side == model.SideBuy {
			p := r.Projection
			err = tx.QueryRow(ctx, `INSERT INTO positions(chat_id,chain,token,entry_price_usd,entry_price_sol,entry_usd_quote,quantity,cost_sol,peak_price_usd,opened_at,entry_honeypot,entry_mint_revoked,entry_freeze_revoked,entry_top10_pct,entry_security_known,journal_entry_order_id,journal_generation,journal_network,journal_genesis_hash,journal_wallet,journal_quantity_raw,journal_cost_lamports,journal_token_decimals)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$4,$9,$10,$11,$12,$13,$14,$15,$15,$16,$17,$18,$19::numeric,$20::numeric,$21) RETURNING id`, i.Identity.OperatorID, string(i.Identity.Chain), i.Token, v.PriceUSD, v.PriceSOL, p.USDQuote, v.AmountToken, v.AmountSOL, r.ObservedAt, p.EntryHoneypot, p.EntryMintRevoked, p.EntryFreezeRevoked, p.EntryTop10Pct, p.EntrySecurityKnown, id, i.Identity.Network, i.Identity.GenesisHash, i.Identity.Wallet, rawOrder(e.OutputRaw), rawOrder(e.SOLDebitLamports), int16(p.TokenDecimals)).Scan(&next.PositionID)
			if err != nil {
				return journalDBError(err)
			}
			_, err = tx.Exec(ctx, `UPDATE nerau_order_reservations SET active_order_id=NULL,position_id=$1,generation=$2,entry_order_id=$2 WHERE scope_key=$3 AND token=$4 AND active_order_id=$2`, next.PositionID, id, j.scope, i.Token)
		} else {
			closed := e.Outcome == model.OrderOutcomeFilled && i.Side == model.SideSell
			if closed {
				next.PositionID = i.Position.ID
				var tag pgconn.CommandTag
				tag, err = tx.Exec(ctx, `DELETE FROM positions WHERE id=$1 AND journal_generation=$2`, i.Position.ID, i.Position.Generation)
				if err == nil && tag.RowsAffected() != 1 {
					return ErrJournalConflict
				}
			}
			if err == nil {
				err = j.releaseClaim(ctx, tx, r, closed)
			}
		}
		if err != nil {
			return journalDBError(err)
		}
		if err = saveJournal(ctx, tx, r, &next); err != nil {
			return err
		}
		if i.Side == model.SideBuy {
			tag, clearErr := tx.Exec(ctx, `UPDATE nerau_order_wallets SET active_buy_order=NULL WHERE scope_key=$1 AND active_buy_order=$2`, j.scope, id)
			if clearErr != nil {
				return journalDBError(clearErr)
			}
			if tag.RowsAffected() != 1 {
				return ErrJournalConflict
			}
		}
		out = next
		return nil
	})
	if err != nil {
		return JournalRecord{}, err
	}
	return out, nil
}

func projectCanonicalLamports(raw string, legacySOL float64) (float64, error) {
	if !model.Finite(legacySOL) {
		return 0, model.ErrUnavailable
	}
	lamports, ok := new(big.Int).SetString(raw, 10)
	if !ok {
		return 0, model.ErrUnavailable
	}
	value := new(big.Rat).SetFrac(lamports, big.NewInt(1_000_000_000))
	if legacy := new(big.Rat).SetFloat64(legacySOL); legacy != nil {
		value.Add(value, legacy)
	}
	result, _ := value.Float64()
	if !model.Finite(result) {
		return 0, model.ErrUnavailable
	}
	return result, nil
}

func projectJournalPnL(buys, sells int, debits, credits string, legacySpent, legacyBack float64) (PnL, error) {
	if !model.Finite(legacySpent) || !model.Finite(legacyBack) {
		return PnL{}, model.ErrUnavailable
	}
	debitRaw, ok := new(big.Int).SetString(debits, 10)
	if !ok {
		return PnL{}, model.ErrUnavailable
	}
	creditRaw, ok := new(big.Int).SetString(credits, 10)
	if !ok {
		return PnL{}, model.ErrUnavailable
	}
	debit := new(big.Rat).SetFrac(debitRaw, big.NewInt(1_000_000_000))
	credit := new(big.Rat).SetFrac(creditRaw, big.NewInt(1_000_000_000))
	if legacy := new(big.Rat).SetFloat64(legacySpent); legacy != nil {
		debit.Add(debit, legacy)
	}
	if legacy := new(big.Rat).SetFloat64(legacyBack); legacy != nil {
		credit.Add(credit, legacy)
	}
	net := new(big.Rat).Sub(credit, debit)
	spentSOL, _ := debit.Float64()
	backSOL, _ := credit.Float64()
	netSOL, _ := net.Float64()
	if !model.Finite(spentSOL) || !model.Finite(backSOL) || !model.Finite(netSOL) {
		return PnL{}, model.ErrUnavailable
	}
	return PnL{Buys: buys, Sells: sells, SpentSOL: spentSOL, BackSOL: backSOL, NetSOL: netSOL}, nil
}

func rawOrder(n model.OrderAmount) string { return strconv.FormatUint(uint64(n), 10) }

type JournalRecoveryReservation struct {
	Token         string              `json:"token"`
	ActiveOrder   string              `json:"active_order"`
	EntryOrder    string              `json:"entry_order"`
	Position      model.OrderPosition `json:"position"`
	TokenDecimals uint8               `json:"token_decimals"`
}

type JournalRecoveryItem struct {
	Record      JournalRecord               `json:"record"`
	Reservation *JournalRecoveryReservation `json:"reservation"`
}

type JournalRecoveryPage struct {
	ScopeKey             string                `json:"scope_key"`
	Network              string                `json:"network"`
	OwnerGeneration      int64                 `json:"owner_generation"`
	ReviewRequired       bool                  `json:"review_required"`
	ActiveBuyOrder       string                `json:"active_buy_order"`
	Items                []JournalRecoveryItem `json:"items"`
	NextCursor           string                `json:"next_cursor"`
	RevalidationRequired bool                  `json:"revalidation_required"`
	WritersMustBePaused  bool                  `json:"writers_must_be_paused"`
}

type journalRecoveryCursor struct {
	Scope      string `json:"scope"`
	Network    string `json:"network"`
	Generation int64  `json:"generation"`
	After      string `json:"after"`
	Count      int64  `json:"count"`
	Revisions  string `json:"revisions"`
	Review     bool   `json:"review"`
	Active     string `json:"active"`
}

func (c journalRecoveryCursor) encode() string {
	b, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(b)
}

func (j *OrderJournal) recoveryCursor(text string, limit int) (journalRecoveryCursor, error) {
	if j == nil || limit < 1 || limit > 250 || j.generation < 1 {
		return journalRecoveryCursor{}, model.ErrUnavailable
	}
	scope, err := journalScope(j.identity)
	if err != nil || scope != j.scope {
		return journalRecoveryCursor{}, ErrJournalConflict
	}
	if text == "" {
		return journalRecoveryCursor{Scope: j.scope, Network: j.identity.Network, Generation: j.generation}, nil
	}
	if len(text) > 2048 {
		return journalRecoveryCursor{}, model.ErrUnavailable
	}
	b, err := base64.RawURLEncoding.DecodeString(text)
	var c journalRecoveryCursor
	if err != nil || json.Unmarshal(b, &c) != nil || c.encode() != text || c.Scope != j.scope || c.Network != j.identity.Network || c.Generation != j.generation || c.Count < 1 || !recoveryOrderID(c.After) || (c.Active != "" && !recoveryOrderID(c.Active)) {
		return journalRecoveryCursor{}, ErrJournalConflict
	}
	n, ok := new(big.Int).SetString(c.Revisions, 10)
	if !ok || n.Sign() < 1 || n.String() != c.Revisions || n.Cmp(big.NewInt(c.Count)) < 0 {
		return journalRecoveryCursor{}, ErrJournalConflict
	}
	return c, nil
}

func recoveryOrderID(s string) bool {
	if len(s) < 1 || len(s) > 128 {
		return false
	}
	for _, c := range s {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '.' || c == '_' || c == '-' || c == ':') {
			return false
		}
	}
	return true
}

type journalRecoveryRow struct {
	Record                               JournalRecord
	Snapshot, Projection                 []byte
	Scope, Token, Side, State, Signature string
	Identity                             model.OrderIdentity
	Fenced                               bool
	ReservationScope, ReservationToken   *string
	ActiveOrder, EntryOrder, Generation  *string
	PositionID, PositionOperator         *int64
	PositionChain, PositionNetwork       *string
	PositionGenesis, PositionWallet      *string
	PositionToken, PositionGeneration    *string
	PositionEntry, Quantity, Cost        *string
	Decimals                             *int16
}

func (j *OrderJournal) recoveryItem(row journalRecoveryRow) (JournalRecoveryItem, error) {
	r := row.Record
	attempt, projection, err := decodeJournalPayload(row.Snapshot, row.Projection)
	if err != nil {
		return JournalRecoveryItem{}, err
	}
	r.Attempt, r.Projection = attempt, projection
	i := r.Attempt.Intent
	scope, err := journalScope(i.Identity)
	if err != nil || scope != j.scope || row.Scope != j.scope || i.Identity.Network != j.identity.Network || row.Identity != i.Identity || row.Token != i.Token || row.Side != string(i.Side) || row.State != string(r.Attempt.State) || row.Fenced != r.Attempt.SubmissionFenced || row.Signature != r.Attempt.Prepared.Signature || r.Revision < 1 || r.TradeID < 0 || r.PositionID < 0 {
		return JournalRecoveryItem{}, ErrJournalConflict
	}
	hasEvidence := r.Attempt.Evidence != (model.OrderEvidence{})
	if hasEvidence == r.ObservedAt.IsZero() || (r.Attempt.State == model.OrderStateAccounted && r.TradeID == 0) || (r.Attempt.State != model.OrderStateAccounted && (r.TradeID != 0 || r.PositionID != 0)) {
		return JournalRecoveryItem{}, ErrJournalConflict
	}
	out := JournalRecoveryItem{Record: r}
	if row.ReservationScope == nil {
		if row.ReservationToken != nil || row.ActiveOrder != nil || row.EntryOrder != nil || row.Generation != nil || row.PositionID != nil {
			return JournalRecoveryItem{}, ErrJournalConflict
		}
		if r.Attempt.State != model.OrderStateAccounted && r.Attempt.State != model.OrderStateAbortedNotSent {
			return JournalRecoveryItem{}, ErrJournalConflict
		}
		return out, nil
	}
	if *row.ReservationScope != j.scope || row.ReservationToken == nil || *row.ReservationToken != i.Token {
		return JournalRecoveryItem{}, ErrJournalConflict
	}
	rsv := &JournalRecoveryReservation{Token: i.Token}
	if row.ActiveOrder != nil {
		rsv.ActiveOrder = *row.ActiveOrder
		if rsv.ActiveOrder != i.Identity.OrderID || r.Attempt.State == model.OrderStateAccounted || r.Attempt.State == model.OrderStateAbortedNotSent {
			return JournalRecoveryItem{}, ErrJournalConflict
		}
	}
	if row.PositionID == nil {
		if rsv.ActiveOrder == "" || i.Side != model.SideBuy || row.EntryOrder != nil || row.Generation != nil || row.Quantity != nil || row.Cost != nil || row.Decimals != nil {
			return JournalRecoveryItem{}, ErrJournalConflict
		}
	} else {
		if row.EntryOrder == nil || row.Generation == nil || *row.EntryOrder != *row.Generation || row.PositionOperator == nil || row.PositionChain == nil || row.PositionNetwork == nil || row.PositionGenesis == nil || row.PositionWallet == nil || row.PositionToken == nil || row.PositionGeneration == nil || row.PositionEntry == nil || row.Quantity == nil || row.Cost == nil || row.Decimals == nil || *row.Decimals < 0 || *row.Decimals > 255 {
			return JournalRecoveryItem{}, ErrJournalConflict
		}
		quantity, qe := strconv.ParseUint(*row.Quantity, 10, 64)
		cost, ce := strconv.ParseUint(*row.Cost, 10, 64)
		if qe != nil || ce != nil || quantity == 0 || cost == 0 || strconv.FormatUint(quantity, 10) != *row.Quantity || strconv.FormatUint(cost, 10) != *row.Cost || *row.PositionID <= 0 || *row.PositionOperator != i.Identity.OperatorID || *row.PositionChain != string(i.Identity.Chain) || *row.PositionNetwork != i.Identity.Network || *row.PositionGenesis != i.Identity.GenesisHash || *row.PositionWallet != i.Identity.Wallet || *row.PositionToken != i.Token || *row.PositionGeneration != *row.Generation || *row.PositionEntry != *row.EntryOrder {
			return JournalRecoveryItem{}, ErrJournalConflict
		}
		rsv.EntryOrder = *row.EntryOrder
		rsv.Position = model.OrderPosition{ID: *row.PositionID, Generation: *row.Generation, QuantityRaw: model.OrderAmount(quantity), CostLamports: model.OrderAmount(cost)}
		rsv.TokenDecimals = uint8(*row.Decimals)
		if rsv.TokenDecimals != r.Projection.TokenDecimals {
			return JournalRecoveryItem{}, ErrJournalConflict
		}
		if rsv.ActiveOrder == "" {
			if i.Side != model.SideBuy || r.Attempt.State != model.OrderStateAccounted || r.Attempt.Evidence.Outcome != model.OrderOutcomeFilled || rsv.EntryOrder != i.Identity.OrderID || r.PositionID != rsv.Position.ID || rsv.Position.QuantityRaw != r.Attempt.Evidence.OutputRaw || rsv.Position.CostLamports != r.Attempt.Evidence.SOLDebitLamports {
				return JournalRecoveryItem{}, ErrJournalConflict
			}
		} else if i.Side != model.SideSell || rsv.Position != i.Position {
			return JournalRecoveryItem{}, ErrJournalConflict
		}
	}
	out.Reservation = rsv
	return out, nil
}

func recoveryPage(c journalRecoveryCursor, items []JournalRecoveryItem, limit int) (JournalRecoveryPage, error) {
	if limit < 1 || limit > 250 || len(items) > limit+1 {
		return JournalRecoveryPage{}, model.ErrUnavailable
	}
	previous := c.After
	for _, item := range items {
		a := item.Record.Attempt
		id := a.Intent.Identity.OrderID
		if id <= previous || ((a.State == model.OrderStateAccounted || a.State == model.OrderStateAbortedNotSent) && !item.Record.ReviewRequired && item.Reservation == nil && id != c.Active) {
			return JournalRecoveryPage{}, ErrJournalConflict
		}
		previous = id
	}
	out := JournalRecoveryPage{ScopeKey: c.Scope, Network: c.Network, OwnerGeneration: c.Generation, ReviewRequired: c.Review, ActiveBuyOrder: c.Active, Items: items, RevalidationRequired: true, WritersMustBePaused: true}
	if len(items) > limit {
		out.Items = items[:limit:limit]
		c.After = out.Items[limit-1].Record.Attempt.Intent.Identity.OrderID
		out.NextCursor = c.encode()
	}
	return out, nil
}

func validateRecoveryHolds(buys int64, buyOrder string, uncertainSells int64, quarantined, review bool, active string) error {
	if buys < 0 || buys > 1 || uncertainSells < 0 || (buys == 0 && (buyOrder != "" || active != "")) || (buys == 1 && (!recoveryOrderID(buyOrder) || active != buyOrder)) || ((uncertainSells > 0 || quarantined) && !review) {
		return ErrJournalConflict
	}
	return nil
}

// RecoveryInventory reads one bounded page without changing orders or holds.
// All writers must remain paused across pages, and admission must revalidate
// the complete inventory. Cursor freshness checks are not authenticated
// clearance, recovery completion, or permission to sign or submit an order.
func (j *OrderJournal) RecoveryInventory(ctx context.Context, cursor string, limit int) (JournalRecoveryPage, error) {
	c, err := j.recoveryCursor(cursor, limit)
	if err != nil {
		return JournalRecoveryPage{}, err
	}
	var out JournalRecoveryPage
	err = j.run(ctx, func(tx pgx.Tx, review bool, active string) error {
		var count int64
		var revisions string
		var foreignNetwork bool
		var buys, uncertainSells int64
		var buyOrder string
		var quarantined bool
		if err := tx.QueryRow(ctx, `SELECT COUNT(*),COALESCE(SUM(revision),0)::text,COALESCE(BOOL_OR(network<>$2),FALSE),
		 COUNT(*) FILTER (WHERE side='buy' AND state NOT IN ('ACCOUNTED','ABORTED_NOT_SENT')),
		 COALESCE(MIN(order_id) FILTER (WHERE side='buy' AND state NOT IN ('ACCOUNTED','ABORTED_NOT_SENT')),''),
		 COUNT(*) FILTER (WHERE side='sell' AND state='RECONCILIATION_REQUIRED'),COALESCE(BOOL_OR(review_required),FALSE)
		 FROM nerau_order_journal WHERE scope_key=$1`, j.scope, j.identity.Network).Scan(&count, &revisions, &foreignNetwork, &buys, &buyOrder, &uncertainSells, &quarantined); err != nil {
			return journalDBError(err)
		}
		if foreignNetwork {
			return ErrJournalConflict
		}
		if err := validateRecoveryHolds(buys, buyOrder, uncertainSells, quarantined, review, active); err != nil {
			return err
		}
		var invalidReservation bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM nerau_order_reservations r LEFT JOIN nerau_order_journal o ON o.order_id=COALESCE(r.active_order_id,r.entry_order_id) WHERE r.scope_key=$1 AND (o.order_id IS NULL OR o.scope_key<>r.scope_key OR o.network<>$2 OR o.token<>r.token))
		 OR EXISTS(SELECT 1 FROM positions p LEFT JOIN nerau_order_reservations r ON r.scope_key=$1 AND r.position_id=p.id AND r.token=p.token AND r.entry_order_id=p.journal_entry_order_id AND r.generation=p.journal_generation
		 WHERE p.chain=$3 AND p.journal_genesis_hash=$4 AND p.journal_wallet=$5 AND p.journal_entry_order_id IS NOT NULL AND (p.journal_network<>$2 OR r.position_id IS NULL))`, j.scope, j.identity.Network, string(j.identity.Chain), j.identity.GenesisHash, j.identity.Wallet).Scan(&invalidReservation); err != nil {
			return journalDBError(err)
		}
		if invalidReservation {
			return ErrJournalConflict
		}
		if cursor != "" && (c.Count != count || c.Revisions != revisions || c.Review != review || c.Active != active) {
			return ErrJournalStale
		}
		if active != "" {
			var valid bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM nerau_order_journal WHERE order_id=$1 AND scope_key=$2 AND network=$3 AND side='buy' AND state NOT IN ('ACCOUNTED','ABORTED_NOT_SENT'))`, active, j.scope, j.identity.Network).Scan(&valid); err != nil {
				return journalDBError(err)
			}
			if !valid {
				return ErrJournalConflict
			}
		}
		rows, err := tx.Query(ctx, `SELECT o.snapshot,o.projection,o.revision,COALESCE(o.trade_id,0),COALESCE(o.position_id,0),o.observed_at,o.review_required,
		 o.order_id,o.scope_key,o.chain,o.network,o.genesis_hash,o.wallet,o.operator_id,o.origin_id,o.token,o.side,o.state,o.submission_fenced,COALESCE(o.signature,''),
		 r.scope_key,r.token,r.active_order_id,r.entry_order_id,r.generation,r.position_id,
		 p.chat_id,p.chain,p.journal_network,p.journal_genesis_hash,p.journal_wallet,p.token,p.journal_generation,p.journal_entry_order_id,p.journal_quantity_raw::text,p.journal_cost_lamports::text,p.journal_token_decimals
		 FROM nerau_order_journal o LEFT JOIN nerau_order_reservations r ON r.scope_key=o.scope_key AND COALESCE(r.active_order_id,r.entry_order_id)=o.order_id
		 LEFT JOIN positions p ON p.id=r.position_id
		 WHERE o.scope_key=$1 AND o.network=$2 AND o.order_id COLLATE "C">$3 COLLATE "C"
		 AND (o.state NOT IN ('ACCOUNTED','ABORTED_NOT_SENT') OR o.review_required OR r.scope_key IS NOT NULL OR o.order_id=$4)
		 ORDER BY o.order_id COLLATE "C" LIMIT $5`, j.scope, j.identity.Network, c.After, active, limit+1)
		if err != nil {
			return journalDBError(err)
		}
		defer rows.Close()
		items, err := j.readRecoveryItems(rows, review)
		if err != nil {
			return err
		}
		c.Count, c.Revisions, c.Review, c.Active = count, revisions, review, active
		out, err = recoveryPage(c, items, limit)
		return err
	})
	if err != nil {
		return JournalRecoveryPage{}, err
	}
	return out, nil
}

func (j *OrderJournal) readRecoveryItems(rows pgx.Rows, review bool) ([]JournalRecoveryItem, error) {
	items := make([]JournalRecoveryItem, 0)
	for rows.Next() {
		var row journalRecoveryRow
		var at *time.Time
		if err := rows.Scan(&row.Snapshot, &row.Projection, &row.Record.Revision, &row.Record.TradeID, &row.Record.PositionID, &at, &row.Record.ReviewRequired,
			&row.Identity.OrderID, &row.Scope, &row.Identity.Chain, &row.Identity.Network, &row.Identity.GenesisHash, &row.Identity.Wallet, &row.Identity.OperatorID, &row.Identity.OriginID, &row.Token, &row.Side, &row.State, &row.Fenced, &row.Signature,
			&row.ReservationScope, &row.ReservationToken, &row.ActiveOrder, &row.EntryOrder, &row.Generation, &row.PositionID,
			&row.PositionOperator, &row.PositionChain, &row.PositionNetwork, &row.PositionGenesis, &row.PositionWallet, &row.PositionToken, &row.PositionGeneration, &row.PositionEntry, &row.Quantity, &row.Cost, &row.Decimals); err != nil {
			return nil, journalDBError(err)
		}
		if at != nil {
			row.Record.ObservedAt = *at
		}
		item, err := j.recoveryItem(row)
		if err != nil {
			return nil, err
		}
		if row.Record.ReviewRequired && !review {
			return nil, ErrJournalConflict
		}
		items = append(items, item)
	}
	if rows.Err() != nil {
		return nil, journalDBError(rows.Err())
	}
	return items, nil
}
