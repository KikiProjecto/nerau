package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"nerau/internal/model"
)

type admissionRow struct {
	values []any
	err    error
}

func (r admissionRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	if len(dest) != len(r.values) {
		return errors.New("synthetic row shape mismatch")
	}
	for i, value := range r.values {
		out := reflect.ValueOf(dest[i]).Elem()
		if value == nil {
			out.Set(reflect.Zero(out.Type()))
		} else {
			out.Set(reflect.ValueOf(value).Convert(out.Type()))
		}
	}
	return nil
}

// The embedded nil transaction panics on Begin/Commit: these tests exercise
// one transaction's protocol, not a database or its durability semantics.
type admissionTx struct {
	pgx.Tx
	settings          model.AdmissionSettings
	record            *JournalRecord
	binding           *admissionBinding
	authorizationID   string
	claimed           *int64
	legacy            bool
	calls             []string
	failAt            int
	affected          int64
	priorChecksum     string
	admissionChecksum string
	scope             string
}

func (tx *admissionTx) call(query string) error {
	tx.calls = append(tx.calls, query)
	if tx.failAt == len(tx.calls) {
		return errors.New("synthetic database failure")
	}
	return nil
}

func (tx *admissionTx) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	if err := tx.call(query); err != nil {
		return admissionRow{err: err}
	}
	s := tx.settings
	switch {
	case strings.Contains(query, "component='order_journal'"):
		if tx.priorChecksum == "" {
			return admissionRow{err: pgx.ErrNoRows}
		}
		return admissionRow{values: []any{tx.priorChecksum}}
	case strings.Contains(query, "component='buy_admission'"):
		if tx.admissionChecksum == "" {
			return admissionRow{err: pgx.ErrNoRows}
		}
		return admissionRow{values: []any{tx.admissionChecksum}}
	case query == admissionSettingsSelect:
		if !reflect.DeepEqual(args, []any{s.Settings.ChatID}) {
			return admissionRow{err: errors.New("tenant parameter mismatch")}
		}
		return admissionRow{values: []any{s.Settings.EngineRunning, s.Settings.AutoBuyAmount, s.Settings.SlippagePct, s.Settings.JitoTipSOL, s.Settings.MinScore, s.Settings.MaxTokenAgeMin, s.Settings.MinKOLs, s.Settings.UpdatedAt, s.Revision, s.PauseEpoch}}
	case query == journalSelect:
		if len(args) != 2 || args[1] != tx.scope || tx.record != nil && args[0] != tx.record.Attempt.Intent.Identity.OrderID {
			return admissionRow{err: errors.New("journal identity parameter mismatch")}
		}
		if tx.record == nil {
			return admissionRow{err: pgx.ErrNoRows}
		}
		a, _ := json.Marshal(tx.record.Attempt)
		p, _ := json.Marshal(tx.record.Projection)
		return admissionRow{values: []any{a, p, tx.record.Revision, tx.record.TradeID, tx.record.PositionID, nil, tx.record.ReviewRequired}}
	case query == admissionSelect:
		if tx.record == nil || !reflect.DeepEqual(args, []any{tx.record.Attempt.Intent.Identity.OrderID, tx.scope, s.Settings.ChatID}) {
			return admissionRow{err: errors.New("authorization identity parameter mismatch")}
		}
		if tx.binding == nil {
			return admissionRow{err: pgx.ErrNoRows}
		}
		blob, _ := json.Marshal(tx.binding)
		return admissionRow{values: []any{tx.authorizationID, blob, tx.claimed}}
	case strings.HasPrefix(query, "SELECT EXISTS(SELECT 1 FROM positions"):
		return admissionRow{values: []any{tx.legacy}}
	default:
		return admissionRow{err: errors.New("unexpected synthetic query")}
	}
}

func (tx *admissionTx) Exec(_ context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	if err := tx.call(query); err != nil {
		return pgconn.CommandTag{}, err
	}
	switch {
	case strings.HasPrefix(query, "INSERT INTO nerau_order_journal"):
		r := JournalRecord{Revision: 1}
		if json.Unmarshal(args[1].([]byte), &r.Attempt) != nil || json.Unmarshal(args[2].([]byte), &r.Projection) != nil {
			return pgconn.CommandTag{}, errors.New("invalid synthetic journal JSON")
		}
		tx.record = &r
	case strings.HasPrefix(query, "INSERT INTO nerau_buy_admissions"):
		var binding admissionBinding
		if err := json.Unmarshal(args[4].([]byte), &binding); err != nil {
			return pgconn.CommandTag{}, err
		}
		if len(args) != 6 || args[0] != binding.Intent.Identity.OrderID || args[1] != tx.scope || args[2] != tx.settings.Settings.ChatID || args[5] != int64(binding.OwnerGeneration) {
			return pgconn.CommandTag{}, errors.New("authorization insert parameter mismatch")
		}
		tx.binding = &binding
		tx.authorizationID = args[3].(string)
	case strings.HasPrefix(query, "INSERT INTO nerau_buy_preparations"):
		if tx.binding == nil || !reflect.DeepEqual(args, []any{int64(tx.binding.OwnerGeneration), tx.binding.Intent.Identity.OrderID, tx.scope, tx.authorizationID, tx.settings.Settings.ChatID}) {
			return pgconn.CommandTag{}, errors.New("preparation identity parameter mismatch")
		}
		if tx.affected == 0 {
			return pgconn.NewCommandTag("UPDATE 0"), nil
		}
		generation := args[0].(int64)
		tx.claimed = &generation
	}
	return pgconn.NewCommandTag("UPDATE 1"), nil
}

func admissionStoreFixture(t *testing.T) (*OrderJournal, BuyAdmissionRequest, *admissionTx) {
	t.Helper()
	attempt, projection := journalFixture(t, model.SideBuy, false)
	scope, err := journalScope(attempt.Intent.Identity)
	if err != nil {
		t.Fatal(err)
	}
	j := &OrderJournal{identity: attempt.Intent.Identity, scope: scope, generation: 3}
	snapshot := model.AdmissionSettings{Settings: model.DefaultSettings(-42), Revision: 9, PauseEpoch: 4}
	candidate, err := model.CaptureAdmission(model.AdmissionCapture{Snapshot: snapshot, Intent: attempt.Intent, EvidenceDigest: strings.Repeat("ab", 32), OwnerGeneration: 3})
	if err != nil {
		t.Fatal(err)
	}
	return j, BuyAdmissionRequest{TenantID: -42, Candidate: candidate, Intent: attempt.Intent, Projection: projection}, &admissionTx{settings: snapshot, affected: 1, scope: scope}
}

func admitFixture(t *testing.T, j *OrderJournal, request BuyAdmissionRequest, tx *admissionTx) (BuyAuthorization, AuthorizationDecision, error) {
	t.Helper()
	b, err := j.admissionBinding(request)
	if err != nil {
		return BuyAuthorization{}, "", err
	}
	return j.admitBuyTx(context.Background(), tx, request, b, false, "")
}

func TestAdmissionStoreNewReadbackAndOneTimeClaim(t *testing.T) {
	j, request, tx := admissionStoreFixture(t)
	a, decision, err := admitFixture(t, j, request, tx)
	if err != nil || decision != NewAuthorization || a.ID == "" || a.PreparationClaimed || tx.record.Attempt.State != model.OrderStateIntent {
		t.Fatalf("new authorization: %+v %s %v", a, decision, err)
	}
	if !strings.HasPrefix(tx.calls[0], settingsInsert) || tx.calls[1] != admissionSettingsSelect || tx.calls[2] != journalSelect {
		t.Fatalf("tenant/order lock sequence: %v", tx.calls)
	}
	before := len(tx.calls)
	tx.settings.Settings.EngineRunning = false
	readback, decision, err := admitFixture(t, j, request, tx)
	if err != nil || decision != ExistingAuthorization || readback != a {
		t.Fatalf("paused descriptive readback: %+v %s %v", readback, decision, err)
	}
	for _, query := range tx.calls[before:] {
		if strings.Contains(query, "INSERT INTO nerau_buy_admissions") || strings.Contains(query, "INSERT INTO nerau_buy_preparations") {
			t.Fatal("readback wrote a new authorization/claim")
		}
	}
	claim, err := j.claimBuyPreparationTx(context.Background(), tx, a, false, a.OrderID)
	if err != nil || claim != PreparationClaimed {
		t.Fatalf("fresh claim: %s %v", claim, err)
	}
	claim, err = j.claimBuyPreparationTx(context.Background(), tx, a, false, a.OrderID)
	if err != nil || claim != PreparationExisting {
		t.Fatalf("duplicate claim became fresh: %s %v", claim, err)
	}
	if tx.record.Attempt.State != model.OrderStateIntent || tx.record.Attempt.SubmissionFenced || string(claim) == string(FenceRecorded) {
		t.Fatal("preparation claimed submission/send state")
	}
}

func TestAdmissionStoreRejectsStaleAndConflictingBindings(t *testing.T) {
	for name, mutate := range map[string]func(*OrderJournal, *BuyAdmissionRequest, *admissionTx){
		"tenant":     func(_ *OrderJournal, r *BuyAdmissionRequest, _ *admissionTx) { r.TenantID-- },
		"operator":   func(j *OrderJournal, _ *BuyAdmissionRequest, _ *admissionTx) { j.identity.OperatorID++ },
		"network":    func(j *OrderJournal, _ *BuyAdmissionRequest, _ *admissionTx) { j.identity.Network = "devnet" },
		"scope":      func(j *OrderJournal, _ *BuyAdmissionRequest, _ *admissionTx) { j.scope += "different" },
		"intent":     func(_ *OrderJournal, r *BuyAdmissionRequest, _ *admissionTx) { r.Intent.Bounds.MinOutputRaw++ },
		"owner":      func(j *OrderJournal, _ *BuyAdmissionRequest, _ *admissionTx) { j.generation++ },
		"revision":   func(_ *OrderJournal, _ *BuyAdmissionRequest, tx *admissionTx) { tx.settings.Revision++ },
		"epoch-only": func(_ *OrderJournal, _ *BuyAdmissionRequest, tx *admissionTx) { tx.settings.PauseEpoch++ },
		"ABA": func(_ *OrderJournal, _ *BuyAdmissionRequest, tx *admissionTx) {
			tx.settings.Revision += 2
			tx.settings.PauseEpoch += 2
		},
		"paused": func(_ *OrderJournal, _ *BuyAdmissionRequest, tx *admissionTx) {
			tx.settings.Settings.EngineRunning = false
		},
		"unversioned-bounds": func(_ *OrderJournal, _ *BuyAdmissionRequest, tx *admissionTx) {
			tx.settings.Settings.AutoBuyAmount *= 2
		},
		"missing-candidate": func(_ *OrderJournal, r *BuyAdmissionRequest, _ *admissionTx) {
			r.Candidate = model.AdmissionCandidate{}
		},
		"projection":      func(_ *OrderJournal, r *BuyAdmissionRequest, _ *admissionTx) { r.Projection.TokenDecimalsKnown = false },
		"legacy-position": func(_ *OrderJournal, _ *BuyAdmissionRequest, tx *admissionTx) { tx.legacy = true },
	} {
		t.Run(name, func(t *testing.T) {
			j, r, tx := admissionStoreFixture(t)
			mutate(j, &r, tx)
			a, decision, err := admitFixture(t, j, r, tx)
			if err == nil || a != (BuyAuthorization{}) || decision != "" || tx.binding != nil {
				t.Fatalf("invalid admission returned success: %+v %s %v", a, decision, err)
			}
		})
	}
}

func TestAdmissionStoreProjectionFrozenAndConflictingReuse(t *testing.T) {
	j, r, tx := admissionStoreFixture(t)
	b, err := j.admissionBinding(r)
	if err != nil {
		t.Fatal(err)
	}
	price := b.Projection.USDQuote.USDPerSOL
	r.Projection.USDQuote.USDPerSOL++
	if b.Projection.USDQuote.USDPerSOL != price {
		t.Fatal("caller retained mutable projection pointer")
	}
	r.Projection = b.Projection
	a, _, err := admitFixture(t, j, r, tx)
	if err != nil {
		t.Fatal(err)
	}
	quote := *r.Projection.USDQuote
	r.Projection.USDQuote = &quote
	r.Projection.USDQuote.USDPerSOL++
	if got, decision, err := admitFixture(t, j, r, tx); err == nil || got != (BuyAuthorization{}) || decision != "" {
		t.Fatal("same intent identity accepted conflicting projection")
	}
	r.Projection = b.Projection
	tx.binding.EvidenceDigest = strings.Repeat("cd", 32)
	if got, decision, err := admitFixture(t, j, r, tx); err == nil || got != (BuyAuthorization{}) || decision != "" {
		t.Fatal("changed stored binding trusted without content identity")
	}
	if a.PreparationClaimed {
		t.Fatal("new authorization fabricated preparation claim")
	}
}

func TestAdmissionStoreLegacyIntentNeverRetrofitted(t *testing.T) {
	j, r, tx := admissionStoreFixture(t)
	tx.record = &JournalRecord{Attempt: model.OrderAttempt{Intent: r.Intent, State: model.OrderStateIntent}, Projection: r.Projection, Revision: 1}
	a, decision, err := admitFixture(t, j, r, tx)
	if !errors.Is(err, ErrJournalNotFound) || a != (BuyAuthorization{}) || decision != "" || tx.binding != nil {
		t.Fatalf("legacy intent was authorized retroactively: %+v %s %v", a, decision, err)
	}
}

func TestAdmissionStoreEveryStatementFailureReturnsNoDecision(t *testing.T) {
	j, r, tx := admissionStoreFixture(t)
	if _, _, err := admitFixture(t, j, r, tx); err != nil {
		t.Fatal(err)
	}
	count := len(tx.calls)
	for at := 1; at <= count; at++ {
		j, r, tx := admissionStoreFixture(t)
		tx.failAt = at
		a, decision, err := admitFixture(t, j, r, tx)
		if err == nil || a != (BuyAuthorization{}) || decision != "" {
			t.Fatalf("statement %d produced usable decision: %+v %s %v", at, a, decision, err)
		}
	}
	j, r, tx = admissionStoreFixture(t)
	b, err := j.admissionBinding(r)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if a, decision, err := j.admitBuyTx(ctx, tx, r, b, false, ""); err == nil || a != (BuyAuthorization{}) || decision != "" || len(tx.calls) != 0 {
		t.Fatal("canceled admission touched transaction")
	}
}

func TestAdmissionStoreClaimRefusalsAndReadback(t *testing.T) {
	for name, mutate := range map[string]func(*OrderJournal, *BuyAuthorization, *admissionTx){
		"stale-owner":   func(j *OrderJournal, _ *BuyAuthorization, _ *admissionTx) { j.generation++ },
		"wrong-id":      func(_ *OrderJournal, a *BuyAuthorization, _ *admissionTx) { a.ID = strings.Repeat("cd", 32) },
		"wrong-owner":   func(_ *OrderJournal, a *BuyAuthorization, _ *admissionTx) { a.OwnerGeneration++ },
		"review":        func(_ *OrderJournal, _ *BuyAuthorization, tx *admissionTx) { tx.record.ReviewRequired = true },
		"affected-zero": func(_ *OrderJournal, _ *BuyAuthorization, tx *admissionTx) { tx.affected = 0 },
	} {
		t.Run(name, func(t *testing.T) {
			j, r, tx := admissionStoreFixture(t)
			a, _, err := admitFixture(t, j, r, tx)
			if err != nil {
				t.Fatal(err)
			}
			mutate(j, &a, tx)
			decision, err := j.claimBuyPreparationTx(context.Background(), tx, a, false, a.OrderID)
			if err == nil || decision != "" {
				t.Fatalf("invalid claim became fresh: %s %v", decision, err)
			}
		})
	}
	j, r, tx := admissionStoreFixture(t)
	a, _, err := admitFixture(t, j, r, tx)
	if err != nil {
		t.Fatal(err)
	}
	before := len(tx.calls)
	tx.failAt = before + 5
	if decision, err := j.claimBuyPreparationTx(context.Background(), tx, a, false, a.OrderID); err == nil || decision != "" {
		t.Fatal("claim statement failure yielded winner")
	}
	if tx.claimed != nil {
		t.Fatal("failed synthetic claim changed state")
	}
	tx.failAt = 0
	generation := int64(a.OwnerGeneration)
	tx.claimed = &generation
	if decision, err := j.claimBuyPreparationTx(context.Background(), tx, a, false, a.OrderID); err != nil || decision != PreparationExisting {
		t.Fatal("readback of a previously claimed attempt yielded fresh permission")
	}
}

func TestAdmissionMigrationSourceGuards(t *testing.T) {
	for _, fragment := range []string{
		"admission_revision BIGINT NOT NULL DEFAULT 0", "pause_epoch BIGINT NOT NULL DEFAULT 0", "pause_epoch<=admission_revision",
		"NEW.chat_id IS DISTINCT FROM OLD.chat_id", "NEW.admission_revision IS DISTINCT FROM OLD.admission_revision", "NEW.pause_epoch IS DISTINCT FROM OLD.pause_epoch",
		"OLD.admission_revision=9223372036854775807", "NEW.admission_revision:=OLD.admission_revision+1", "NEW.pause_epoch:=OLD.pause_epoch+1",
		"BEFORE TRUNCATE ON settings", "BEFORE INSERT OR UPDATE OR DELETE ON settings", "BEFORE TRUNCATE ON nerau_buy_admissions",
		"order_id TEXT PRIMARY KEY REFERENCES nerau_order_journal(order_id)", "authorization_id TEXT UNIQUE NOT NULL", "authorization_id TEXT PRIMARY KEY REFERENCES nerau_buy_admissions(authorization_id)",
		"NEW.binding->'Intent' IS DISTINCT FROM journal.snapshot->'intent'", "NEW.binding->'Projection' IS DISTINCT FROM journal.projection",
		"BEFORE TRUNCATE ON nerau_buy_preparations", "NEW.owner_generation<>owner.owner_generation", "settings.admission_revision",
		"IF NOT tenant_settings.engine_running", "IS DISTINCT FROM tenant_settings.pause_epoch", "IS DISTINCT FROM tenant_settings.admission_revision",
		"TG_OP<>'INSERT'", "owner.active_buy_order IS DISTINCT FROM NEW.order_id", "owner.review_required OR journal.review_required",
	} {
		if !strings.Contains(buyAdmissionMigration, fragment) {
			t.Fatalf("missing migration source invariant: %s", fragment)
		}
	}
	start := strings.Index(buyAdmissionMigration, "changed:=ROW(")
	end := strings.Index(buyAdmissionMigration, "running_changed:=")
	if start < 0 || end <= start || strings.Contains(buyAdmissionMigration[start:end], "updated_at") {
		t.Fatal("metadata participates in execution revision")
	}
	for _, field := range []string{"engine_running", "auto_buy_amount", "slippage_pct", "jito_tip_sol", "min_score", "max_token_age_min", "min_kols"} {
		if !strings.Contains(buyAdmissionMigration[start:end], "NEW."+field) || !strings.Contains(buyAdmissionMigration[start:end], "OLD."+field) {
			t.Fatal("unversioned execution field", field)
		}
	}
	wallet := strings.Index(buyAdmissionMigration, "INTO STRICT owner FROM nerau_order_wallets")
	tenant := strings.Index(buyAdmissionMigration, "INTO STRICT tenant_settings FROM settings")
	order := strings.Index(buyAdmissionMigration, "INTO STRICT journal FROM nerau_order_journal")
	claim := strings.Index(buyAdmissionMigration, "INTO STRICT saved_admission FROM nerau_buy_admissions")
	if wallet < 0 || tenant <= wallet || order <= tenant || claim <= order {
		t.Fatal("migration trigger lock order changed")
	}
}

func TestAdmissionMigrationChecksumAndFailureProtocol(t *testing.T) {
	prior := sha256.Sum256([]byte(orderJournalMigration))
	next := sha256.Sum256([]byte(buyAdmissionMigration))
	validPrior, validNext := hex.EncodeToString(prior[:]), hex.EncodeToString(next[:])
	for _, tc := range []struct {
		name, prior, next string
		wantErr           bool
		calls             int
	}{
		{"new", validPrior, "", false, 5}, {"readback", validPrior, validNext, false, 3},
		{"missing-prerequisite", "", "", true, 2}, {"changed-prerequisite", "wrong", "", true, 2},
		{"changed-migration", validPrior, "wrong", true, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tx := &admissionTx{priorChecksum: tc.prior, admissionChecksum: tc.next}
			err := migrateBuyAdmissionTx(context.Background(), tx)
			if (err != nil) != tc.wantErr || len(tx.calls) != tc.calls {
				t.Fatalf("migration protocol: %v %v", err, tx.calls)
			}
		})
	}
	for at := 1; at <= 5; at++ {
		tx := &admissionTx{priorChecksum: validPrior, failAt: at}
		if err := migrateBuyAdmissionTx(context.Background(), tx); err == nil {
			t.Fatal("migration statement failure ignored", at)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	tx := &admissionTx{}
	if err := migrateBuyAdmissionTx(ctx, tx); err == nil || len(tx.calls) != 0 {
		t.Fatal("canceled migration touched transaction")
	}
}

func TestAdmissionStorePublicNilHandlesFailClosed(t *testing.T) {
	var j *OrderJournal
	_, r, _ := admissionStoreFixture(t)
	if a, d, err := j.AdmitBuy(context.Background(), r); err == nil || a != (BuyAuthorization{}) || d != "" {
		t.Fatal("nil journal admitted")
	}
	if _, owner, err := j.AdmissionSnapshot(context.Background(), -42); err == nil || owner != 0 {
		t.Fatal("nil snapshot owner accepted")
	}
	if a, err := j.ReadBuyAuthorization(context.Background(), -42, "x"); err == nil || a != (BuyAuthorization{}) {
		t.Fatal("nil readback accepted")
	}
	if d, err := j.ClaimBuyPreparation(context.Background(), BuyAuthorization{}); err == nil || d != "" {
		t.Fatal("nil claim accepted")
	}
	var p *Postgres
	if p.MigrateBuyAdmission(context.Background()) == nil {
		t.Fatal("nil migration accepted")
	}
}
