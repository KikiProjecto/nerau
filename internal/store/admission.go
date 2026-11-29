package store

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"nerau/internal/model"
)

//go:embed migrations/0002_buy_admission.sql
var buyAdmissionMigration string

type AuthorizationDecision string
type PreparationDecision string

const (
	NewAuthorization      AuthorizationDecision = "new_authorization"
	ExistingAuthorization AuthorizationDecision = "existing_authorization"
	PreparationClaimed    PreparationDecision   = "preparation_claimed"
	PreparationExisting   PreparationDecision   = "preparation_existing"
)

// TenantID must come from the server's authenticated tenant mapping, not an
// order payload. The journal's configured operator is checked independently.
type BuyAdmissionRequest struct {
	TenantID   int64
	Candidate  model.AdmissionCandidate
	Intent     model.OrderIntent
	Projection OrderProjection
}

// This is descriptive metadata. Neither readback nor NewAuthorization is a
// signer/send capability. PreparationClaimed and FenceRecorded are distinct
// fresh decisions; uncertain responses to either require reconciliation.
type BuyAuthorization struct {
	ID                 string
	TenantID           int64
	OrderID            string
	OwnerGeneration    model.AdmissionOwnerGeneration
	PreparationClaimed bool
}

type admissionBinding struct {
	Snapshot        model.AdmissionSettings
	Intent          model.OrderIntent
	Projection      OrderProjection
	EvidenceDigest  string
	OwnerGeneration model.AdmissionOwnerGeneration
}

func (b admissionBinding) encode() ([]byte, string, error) {
	_, err := model.CaptureAdmission(model.AdmissionCapture{Snapshot: b.Snapshot, Intent: b.Intent, EvidenceDigest: b.EvidenceDigest, OwnerGeneration: b.OwnerGeneration})
	if err != nil {
		return nil, "", err
	}
	if err := b.Projection.validate(model.SideBuy); err != nil {
		return nil, "", err
	}
	b.Snapshot.Settings.UpdatedAt = time.Time{}
	quote := *b.Projection.USDQuote
	quote.ObservedAt = quote.ObservedAt.UTC()
	b.Projection.USDQuote = &quote
	blob, err := json.Marshal(b)
	if err != nil {
		return nil, "", ErrJournalConflict
	}
	sum := sha256.Sum256(append([]byte("nerau/buy-authorization/v1\n"), blob...))
	return blob, hex.EncodeToString(sum[:]), nil
}

func (j *OrderJournal) admissionBinding(request BuyAdmissionRequest) (admissionBinding, error) {
	b := admissionBinding{Snapshot: request.Candidate.Snapshot(), Intent: request.Intent, Projection: request.Projection, EvidenceDigest: request.Candidate.EvidenceDigest(), OwnerGeneration: request.Candidate.OwnerGeneration()}
	if j == nil || request.TenantID == 0 || request.TenantID != b.Snapshot.Settings.ChatID || j.identity.OperatorID <= 0 || request.Intent.Identity.OperatorID != j.identity.OperatorID {
		return admissionBinding{}, ErrJournalConflict
	}
	scope, err := journalScope(b.Intent.Identity)
	if err != nil || scope != j.scope || b.Intent.Identity.Network != j.identity.Network {
		return admissionBinding{}, ErrJournalConflict
	}
	if err := request.Candidate.Check(model.AdmissionCapture{Snapshot: b.Snapshot, Intent: b.Intent, EvidenceDigest: b.EvidenceDigest, OwnerGeneration: b.OwnerGeneration}); err != nil {
		return admissionBinding{}, err
	}
	blob, _, err := b.encode()
	if err != nil {
		return admissionBinding{}, err
	}
	// Decode the frozen bytes to avoid retaining the caller's quote pointer.
	var frozen admissionBinding
	if json.Unmarshal(blob, &frozen) != nil {
		return admissionBinding{}, ErrJournalConflict
	}
	return frozen, nil
}

const admissionSettingsSelect = `SELECT ` + settingsProjection + `, admission_revision, pause_epoch FROM settings WHERE chat_id=$1 FOR UPDATE`

func loadAdmissionSettings(ctx context.Context, tx pgx.Tx, tenant int64) (model.AdmissionSettings, error) {
	if err := ctx.Err(); err != nil {
		return model.AdmissionSettings{}, err
	}
	if tenant == 0 {
		return model.AdmissionSettings{}, ErrJournalConflict
	}
	if _, err := tx.Exec(ctx, settingsInsert+` ON CONFLICT (chat_id) DO NOTHING`, settingsArgs(model.DefaultSettings(tenant))...); err != nil {
		return model.AdmissionSettings{}, journalDBError(err)
	}
	s := model.AdmissionSettings{Settings: model.Settings{ChatID: tenant}}
	err := tx.QueryRow(ctx, admissionSettingsSelect, tenant).Scan(&s.Settings.EngineRunning, &s.Settings.AutoBuyAmount, &s.Settings.SlippagePct, &s.Settings.JitoTipSOL, &s.Settings.MinScore, &s.Settings.MaxTokenAgeMin, &s.Settings.MinKOLs, &s.Settings.UpdatedAt, &s.Revision, &s.PauseEpoch)
	if err != nil {
		return model.AdmissionSettings{}, journalDBError(err)
	}
	if err := s.Validate(); err != nil {
		return model.AdmissionSettings{}, err
	}
	return s, nil
}

// AdmissionSnapshot must be captured before analysis. No runtime caller is
// wired here; the caller must retain the returned generation with the snapshot.
func (j *OrderJournal) AdmissionSnapshot(ctx context.Context, tenant int64) (model.AdmissionSettings, model.AdmissionOwnerGeneration, error) {
	if j == nil || tenant == 0 {
		return model.AdmissionSettings{}, 0, ErrJournalOwner
	}
	var out model.AdmissionSettings
	err := j.run(ctx, func(tx pgx.Tx, _ bool, _ string) error {
		var err error
		out, err = loadAdmissionSettings(ctx, tx, tenant)
		return err
	})
	if err != nil {
		return model.AdmissionSettings{}, 0, err
	}
	return out, model.AdmissionOwnerGeneration(j.generation), nil
}

const admissionSelect = `SELECT a.authorization_id,a.binding,p.owner_generation FROM nerau_buy_admissions a LEFT JOIN nerau_buy_preparations p ON p.authorization_id=a.authorization_id WHERE a.order_id=$1 AND a.scope_key=$2 AND a.tenant_id=$3 FOR UPDATE OF a`

func (j *OrderJournal) loadAuthorization(ctx context.Context, tx pgx.Tx, tenant int64, record JournalRecord) (BuyAuthorization, admissionBinding, error) {
	var id string
	var blob []byte
	var claimed *int64
	err := tx.QueryRow(ctx, admissionSelect, record.Attempt.Intent.Identity.OrderID, j.scope, tenant).Scan(&id, &blob, &claimed)
	if err != nil {
		return BuyAuthorization{}, admissionBinding{}, journalDBError(err)
	}
	var b admissionBinding
	if json.Unmarshal(blob, &b) != nil {
		return BuyAuthorization{}, b, ErrJournalConflict
	}
	_, expected, err := b.encode()
	scope, scopeErr := journalScope(b.Intent.Identity)
	p, _ := json.Marshal(record.Projection)
	bp, _ := json.Marshal(b.Projection)
	if err != nil || scopeErr != nil || scope != j.scope || id != expected || b.Snapshot.Settings.ChatID != tenant || b.Intent != record.Attempt.Intent || string(p) != string(bp) || b.Intent.Identity.OperatorID != j.identity.OperatorID || b.Intent.Identity.Network != j.identity.Network || claimed != nil && *claimed != int64(b.OwnerGeneration) {
		return BuyAuthorization{}, admissionBinding{}, ErrJournalConflict
	}
	return BuyAuthorization{ID: id, TenantID: tenant, OrderID: b.Intent.Identity.OrderID, OwnerGeneration: b.OwnerGeneration, PreparationClaimed: claimed != nil}, b, nil
}

func (j *OrderJournal) admitBuyTx(ctx context.Context, tx pgx.Tx, request BuyAdmissionRequest, b admissionBinding, review bool, active string) (BuyAuthorization, AuthorizationDecision, error) {
	current, err := loadAdmissionSettings(ctx, tx, request.TenantID)
	if err != nil {
		return BuyAuthorization{}, "", err
	}
	record, err := loadJournal(ctx, tx, b.Intent.Identity.OrderID, j.scope)
	if err == nil {
		a, stored, err := j.loadAuthorization(ctx, tx, request.TenantID, record)
		if err != nil {
			return BuyAuthorization{}, "", err
		}
		_, expected, e := b.encode()
		_, actual, se := stored.encode()
		if e != nil || se != nil || expected != actual {
			return BuyAuthorization{}, "", ErrJournalConflict
		}
		return a, ExistingAuthorization, nil
	}
	if !errors.Is(err, ErrJournalNotFound) {
		return BuyAuthorization{}, "", err
	}
	if int64(b.OwnerGeneration) != j.generation {
		return BuyAuthorization{}, "", ErrJournalOwner
	}
	if err := request.Candidate.Check(model.AdmissionCapture{Snapshot: current, Intent: b.Intent, EvidenceDigest: b.EvidenceDigest, OwnerGeneration: model.AdmissionOwnerGeneration(j.generation)}); err != nil {
		return BuyAuthorization{}, "", err
	}
	if err := ctx.Err(); err != nil {
		return BuyAuthorization{}, "", err
	}
	if _, err = j.createIntentTx(ctx, tx, b.Intent, b.Projection, review, active); err != nil {
		return BuyAuthorization{}, "", err
	}
	blob, id, err := b.encode()
	if err != nil {
		return BuyAuthorization{}, "", err
	}
	_, err = tx.Exec(ctx, `INSERT INTO nerau_buy_admissions(order_id,scope_key,tenant_id,authorization_id,binding,owner_generation) VALUES($1,$2,$3,$4,$5,$6)`, b.Intent.Identity.OrderID, j.scope, request.TenantID, id, blob, int64(b.OwnerGeneration))
	if err != nil {
		return BuyAuthorization{}, "", journalDBError(err)
	}
	return BuyAuthorization{ID: id, TenantID: request.TenantID, OrderID: b.Intent.Identity.OrderID, OwnerGeneration: b.OwnerGeneration}, NewAuthorization, nil
}

func (j *OrderJournal) AdmitBuy(ctx context.Context, request BuyAdmissionRequest) (BuyAuthorization, AuthorizationDecision, error) {
	b, err := j.admissionBinding(request)
	if err != nil {
		return BuyAuthorization{}, "", err
	}
	var out BuyAuthorization
	var decision AuthorizationDecision
	err = j.run(ctx, func(tx pgx.Tx, review bool, active string) error {
		var e error
		out, decision, e = j.admitBuyTx(ctx, tx, request, b, review, active)
		return e
	})
	if err != nil {
		return BuyAuthorization{}, "", err
	}
	return out, decision, nil
}

// ReadBuyAuthorization is descriptive even while paused or after owner loss.
// It never recreates a candidate or a fresh preparation decision.
func (j *OrderJournal) ReadBuyAuthorization(ctx context.Context, tenant int64, orderID string) (BuyAuthorization, error) {
	if j == nil || tenant == 0 {
		return BuyAuthorization{}, ErrJournalOwner
	}
	var out BuyAuthorization
	err := j.run(ctx, func(tx pgx.Tx, _ bool, _ string) error {
		if _, err := loadAdmissionSettings(ctx, tx, tenant); err != nil {
			return err
		}
		r, err := loadJournal(ctx, tx, orderID, j.scope)
		if err != nil {
			return err
		}
		out, _, err = j.loadAuthorization(ctx, tx, tenant, r)
		return err
	})
	if err != nil {
		return BuyAuthorization{}, err
	}
	return out, nil
}

func (j *OrderJournal) claimBuyPreparationTx(ctx context.Context, tx pgx.Tx, authorization BuyAuthorization, review bool, active string) (PreparationDecision, error) {
	if _, err := loadAdmissionSettings(ctx, tx, authorization.TenantID); err != nil {
		return "", err
	}
	r, err := loadJournal(ctx, tx, authorization.OrderID, j.scope)
	if err != nil {
		return "", err
	}
	a, _, err := j.loadAuthorization(ctx, tx, authorization.TenantID, r)
	if err != nil {
		return "", err
	}
	if a.ID != authorization.ID || a.OwnerGeneration != authorization.OwnerGeneration || int64(a.OwnerGeneration) != j.generation {
		return "", ErrJournalOwner
	}
	if a.PreparationClaimed {
		return PreparationExisting, nil
	}
	if review || r.ReviewRequired || active != a.OrderID || r.Attempt.State != model.OrderStateIntent || r.Attempt.SubmissionFenced {
		return "", ErrJournalHeld
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	tag, err := tx.Exec(ctx, `INSERT INTO nerau_buy_preparations(owner_generation,order_id,scope_key,authorization_id,tenant_id) VALUES($1,$2,$3,$4,$5) ON CONFLICT(authorization_id) DO NOTHING`, j.generation, a.OrderID, j.scope, a.ID, a.TenantID)
	if err != nil {
		return "", journalDBError(err)
	}
	if tag.RowsAffected() != 1 {
		return "", ErrJournalStale
	}
	return PreparationClaimed, nil
}

func (j *OrderJournal) ClaimBuyPreparation(ctx context.Context, authorization BuyAuthorization) (PreparationDecision, error) {
	if j == nil || authorization.TenantID == 0 || authorization.ID == "" || authorization.OrderID == "" {
		return "", ErrJournalOwner
	}
	var decision PreparationDecision
	err := j.run(ctx, func(tx pgx.Tx, review bool, active string) error {
		var err error
		decision, err = j.claimBuyPreparationTx(ctx, tx, authorization, review, active)
		return err
	})
	if err != nil {
		return "", err
	}
	return decision, nil
}

// Migration is explicit and not called by startup or AdmitBuy. Its source and
// offline tests cannot establish PostgreSQL behavior or authorize execution.
func (p *Postgres) MigrateBuyAdmission(ctx context.Context) error {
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
	if err = migrateBuyAdmissionTx(ctx, tx); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return ErrJournalCommitUnknown
	}
	return nil
}

func migrateBuyAdmissionTx(ctx context.Context, tx pgx.Tx) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(5639994051534475844)`); err != nil {
		return journalDBError(err)
	}
	var prior string
	if err := tx.QueryRow(ctx, `SELECT checksum FROM nerau_store_migrations WHERE component='order_journal' AND version=1 FOR UPDATE`).Scan(&prior); err != nil {
		return journalDBError(err)
	}
	sum := sha256.Sum256([]byte(orderJournalMigration))
	if prior != hex.EncodeToString(sum[:]) {
		return ErrJournalConflict
	}
	sum = sha256.Sum256([]byte(buyAdmissionMigration))
	checksum := hex.EncodeToString(sum[:])
	var existing string
	err := tx.QueryRow(ctx, `SELECT checksum FROM nerau_store_migrations WHERE component='buy_admission' AND version=1 FOR UPDATE`).Scan(&existing)
	if err == nil && existing != checksum {
		return ErrJournalConflict
	}
	if errors.Is(err, pgx.ErrNoRows) {
		if _, err = tx.Exec(ctx, buyAdmissionMigration); err != nil {
			return journalDBError(err)
		}
		if _, err = tx.Exec(ctx, `INSERT INTO nerau_store_migrations(component,version,checksum) VALUES('buy_admission',1,$1)`, checksum); err != nil {
			return journalDBError(err)
		}
	} else if err != nil {
		return journalDBError(err)
	}
	return nil
}
