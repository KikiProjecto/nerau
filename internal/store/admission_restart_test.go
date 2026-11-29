package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nerau/internal/model"
)

const admissionRestartMarker = "nerau/admission-server-restart-fixture/v1"

var admissionRestartSchema = regexp.MustCompile(`^nerau_admission_restart_[0-9]{1,20}$`)

type admissionRestartExpected struct {
	Marker            string                 `json:"marker"`
	Schema            string                 `json:"schema"`
	PostmasterStart   time.Time              `json:"postmaster_start"`
	JournalChecksum   string                 `json:"journal_checksum"`
	AdmissionChecksum string                 `json:"admission_checksum"`
	Capture           model.AdmissionCapture `json:"capture"`
	Projection        OrderProjection        `json:"projection"`
	Authorization     BuyAuthorization       `json:"authorization"`
	Record            JournalRecord          `json:"record"`
}

var errAdmissionRestartNotApproved = errors.New("dedicated admission restart approval absent")

func admissionRestartInput(lookup func(string) string) (phase, name, dsn string, err error) {
	if !admissionPostgresApproved(lookup) {
		return "", "", "", errAdmissionRestartNotApproved
	}
	phase = lookup("NERAU_ADMISSION_RESTART_PHASE")
	if phase == "" {
		return "", "", "", errAdmissionRestartNotApproved
	}
	if phase != "prepare" && phase != "recover" && phase != "cleanup" {
		return "", "", "", errors.New("invalid admission restart phase")
	}
	name = lookup("NERAU_ADMISSION_RESTART_SCHEMA")
	if !admissionRestartSchema.MatchString(name) {
		return "", "", "", errors.New("invalid dedicated admission restart schema")
	}
	dsn = lookup("NERAU_TEST_POSTGRES_DSN")
	u, parseErr := url.Parse(dsn)
	if parseErr != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || !strings.HasPrefix(strings.TrimPrefix(u.Path, "/"), "nerau_test_") {
		return "", "", "", errors.New("admission restart requires a dedicated disposable database URL")
	}
	return phase, name, dsn, nil
}

func TestAdmissionRestartApprovalAndInputControl(t *testing.T) {
	for _, value := range []string{"", "0", "true", " 1", "1 "} {
		_, _, _, err := admissionRestartInput(func(key string) string {
			if key != admissionPostgresApprovalEnv {
				t.Fatal("unapproved restart accessed phase, schema or DSN")
			}
			return value
		})
		if !errors.Is(err, errAdmissionRestartNotApproved) {
			t.Fatal("restart approval failed closed incorrectly")
		}
	}
	for _, phase := range []string{"", "wrong", "prepare", "recover", "cleanup"} {
		for _, name := range []string{"public", "nerau_journal_restart_1", "nerau_admission_restart_1;DROP", "nerau_admission_restart_1"} {
			lookups := []string{}
			p, n, _, err := admissionRestartInput(func(key string) string {
				lookups = append(lookups, key)
				return map[string]string{admissionPostgresApprovalEnv: "1", "NERAU_ADMISSION_RESTART_PHASE": phase, "NERAU_ADMISSION_RESTART_SCHEMA": name, "NERAU_TEST_POSTGRES_DSN": "postgres://fixture.invalid/nerau_test_admission"}[key]
			})
			valid := (phase == "prepare" || phase == "recover" || phase == "cleanup") && name == "nerau_admission_restart_1"
			if (err == nil) != valid || valid && (p != phase || n != name) {
				t.Fatal("restart phase/schema validation mismatch")
			}
			if !valid {
				for _, key := range lookups {
					if key == "NERAU_TEST_POSTGRES_DSN" {
						t.Fatal("invalid restart phase/schema read a target")
					}
				}
			}
		}
	}
	for _, dsn := range []string{"", "postgres://fixture.invalid/production", "https://fixture.invalid/nerau_test_x"} {
		_, _, _, err := admissionRestartInput(func(key string) string {
			return map[string]string{admissionPostgresApprovalEnv: "1", "NERAU_ADMISSION_RESTART_PHASE": "prepare", "NERAU_ADMISSION_RESTART_SCHEMA": "nerau_admission_restart_1", "NERAU_TEST_POSTGRES_DSN": dsn}[key]
		})
		if err == nil {
			t.Fatal("invalid disposable target shape accepted")
		}
	}
}

func admissionRestartChecksum(source string) string {
	sum := sha256.Sum256([]byte(source))
	return hex.EncodeToString(sum[:])
}

func admissionRestartRequest(expected admissionRestartExpected) (BuyAdmissionRequest, error) {
	candidate, err := model.CaptureAdmission(expected.Capture)
	return BuyAdmissionRequest{TenantID: expected.Capture.Snapshot.Settings.ChatID, Candidate: candidate, Intent: expected.Capture.Intent, Projection: expected.Projection}, err
}

func admissionRestartValidate(expected admissionRestartExpected, name string) error {
	if expected.Marker != admissionRestartMarker || expected.Schema != name || !admissionRestartSchema.MatchString(name) || expected.PostmasterStart.IsZero() || expected.JournalChecksum != admissionRestartChecksum(orderJournalMigration) || expected.AdmissionChecksum != admissionRestartChecksum(buyAdmissionMigration) || expected.Capture.OwnerGeneration < 1 || expected.Capture.OwnerGeneration == model.AdmissionOwnerGeneration(math.MaxInt64) {
		return errors.New("admission restart marker identity/checksum invalid")
	}
	request, err := admissionRestartRequest(expected)
	if err != nil || request.TenantID != -801 || request.Intent.Identity.OrderID != "admission-restart-authorized" || request.Intent.Identity.OriginID != "event:admission-restart-authorized" || request.Intent.Side != model.SideBuy || request.Intent.Identity.OperatorID != 7 || request.Intent.Identity.Network != "localnet" {
		return errors.New("admission restart candidate identity invalid")
	}
	binding := admissionBinding{Snapshot: expected.Capture.Snapshot, Intent: request.Intent, Projection: expected.Projection, EvidenceDigest: expected.Capture.EvidenceDigest, OwnerGeneration: expected.Capture.OwnerGeneration}
	_, id, err := binding.encode()
	a := expected.Authorization
	if err != nil || a.ID != id || a.TenantID != request.TenantID || a.OrderID != request.Intent.Identity.OrderID || a.OwnerGeneration != expected.Capture.OwnerGeneration || !a.PreparationClaimed || expected.Record.Attempt.Intent != request.Intent || expected.Record.Attempt.Validate() != nil || expected.Record.Attempt.State != model.OrderStateIntent || expected.Record.Attempt.SubmissionFenced || expected.Record.Revision != 1 || expected.Record.TradeID != 0 || expected.Record.PositionID != 0 || expected.Record.ReviewRequired || !expected.Record.ObservedAt.IsZero() {
		return errors.New("admission restart authorization/journal/claim binding invalid")
	}
	one, _ := json.Marshal(expected.Projection)
	two, _ := json.Marshal(expected.Record.Projection)
	if !bytes.Equal(one, two) {
		return errors.New("admission restart projection changed")
	}
	return nil
}

func TestAdmissionRestartMarkerControl(t *testing.T) {
	intent, projection := journalIntegrationIntent(t, model.SideBuy, "admission-restart-authorized", 190, 191)
	capture := model.AdmissionCapture{Snapshot: model.AdmissionSettings{Settings: model.DefaultSettings(-801)}, Intent: intent, EvidenceDigest: strings.Repeat("ab", 32), OwnerGeneration: 1}
	b := admissionBinding{Snapshot: capture.Snapshot, Intent: intent, Projection: projection, EvidenceDigest: capture.EvidenceDigest, OwnerGeneration: capture.OwnerGeneration}
	_, id, err := b.encode()
	if err != nil {
		t.Fatal("pure restart marker fixture invalid")
	}
	e := admissionRestartExpected{Marker: admissionRestartMarker, Schema: "nerau_admission_restart_1", PostmasterStart: time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC), JournalChecksum: admissionRestartChecksum(orderJournalMigration), AdmissionChecksum: admissionRestartChecksum(buyAdmissionMigration), Capture: capture, Projection: projection,
		Authorization: BuyAuthorization{ID: id, TenantID: -801, OrderID: intent.Identity.OrderID, OwnerGeneration: 1, PreparationClaimed: true}, Record: JournalRecord{Attempt: model.OrderAttempt{Intent: intent, State: model.OrderStateIntent}, Projection: projection, Revision: 1}}
	if err := admissionRestartValidate(e, e.Schema); err != nil {
		t.Fatal("valid pure restart marker refused")
	}
	mutations := []func(*admissionRestartExpected){
		func(e *admissionRestartExpected) { e.Marker = journalRestartMarker },
		func(e *admissionRestartExpected) { e.Schema = "public" },
		func(e *admissionRestartExpected) { e.PostmasterStart = time.Time{} },
		func(e *admissionRestartExpected) { e.JournalChecksum = strings.Repeat("0", 64) },
		func(e *admissionRestartExpected) { e.AdmissionChecksum = strings.Repeat("0", 64) },
		func(e *admissionRestartExpected) { e.Capture.OwnerGeneration++ },
		func(e *admissionRestartExpected) { e.Capture.Snapshot.PauseEpoch++ },
		func(e *admissionRestartExpected) { e.Capture.Snapshot.Settings.EngineRunning = false },
		func(e *admissionRestartExpected) { e.Authorization.TenantID++ },
		func(e *admissionRestartExpected) { e.Authorization.ID = strings.Repeat("cd", 32) },
		func(e *admissionRestartExpected) { e.Authorization.PreparationClaimed = false },
		func(e *admissionRestartExpected) { e.Record.Revision++ },
		func(e *admissionRestartExpected) { e.Record.TradeID++ },
		func(e *admissionRestartExpected) { e.Record.Attempt.Intent.Bounds.InputRaw++ },
		func(e *admissionRestartExpected) { e.Record.Projection.TokenDecimals++ },
	}
	for index, mutate := range mutations {
		changed := e
		mutate(&changed)
		if err := admissionRestartValidate(changed, e.Schema); err == nil {
			t.Fatalf("restart marker mutation %d accepted", index)
		}
	}
}

// A separately approved operator owns the external server stop/restart. This
// fixture neither controls a server nor accepts an owner reopen as a restart.
func TestAdmissionPostgresServerRestartFixture(t *testing.T) {
	phase, name, dsn, err := admissionRestartInput(os.Getenv)
	if errors.Is(err, errAdmissionRestartNotApproved) {
		t.Skip("dedicated admission restart approval/phase absent; target not read; external restart UNRUN")
	}
	if err != nil {
		t.Fatal("admission restart refused input before database access")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || !strings.HasPrefix(cfg.ConnConfig.Database, "nerau_test_") {
		t.Fatal("admission restart refuses resolved non-disposable database")
	}
	quoted := pgx.Identifier{name}.Sanitize()
	cfg.ConnConfig.RuntimeParams["search_path"] = quoted
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal("admission restart pool creation failed")
	}
	defer pool.Close()
	p := &Postgres{pool: pool}
	if phase == "prepare" {
		admissionRestartPrepare(t, ctx, p, name, quoted)
		return
	}
	expected, recovered := admissionRestartRead(t, ctx, p, name)
	if phase == "recover" {
		if recovered != 0 {
			t.Fatal("admission restart already recovered; never replay recovery automatically")
		}
		admissionRestartRecover(t, ctx, p, expected)
		return
	}
	admissionRestartCleanup(t, ctx, p, expected, quoted)
}

func admissionRestartPrepare(t *testing.T, ctx context.Context, p *Postgres, name, quoted string) {
	t.Helper()
	if _, err := p.pool.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal("admission restart schema exists or cannot be created; never reused")
	}
	keep := false
	defer func() {
		if !keep {
			cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if _, err := p.pool.Exec(cleanup, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
				t.Error("failed newly-owned admission restart schema cleanup failed")
			}
		}
	}()
	if _, err := p.pool.Exec(ctx, schema); err != nil {
		t.Fatal("admission restart legacy schema initialization failed")
	}
	if p.MigrateOrderJournal(ctx) != nil || p.MigrateBuyAdmission(ctx) != nil {
		t.Fatal("admission restart explicit migrations failed")
	}
	intent, projection := journalIntegrationIntent(t, model.SideBuy, "admission-restart-authorized", 190, 191)
	j, err := p.OpenOrderJournal(ctx, intent.Identity)
	if err != nil {
		t.Fatal("admission restart owner acquisition failed")
	}
	defer j.Close(ctx)
	r := admissionPostgresRequest(t, j, ctx, -801, intent, projection)
	a := admissionPostgresAdmit(t, ctx, j, r)
	if decision, err := j.ClaimBuyPreparation(ctx, a); err != nil || decision != PreparationClaimed {
		t.Fatal("admission restart initial durable preparation claim failed")
	}
	a, err = j.ReadBuyAuthorization(ctx, r.TenantID, intent.Identity.OrderID)
	if err != nil || !a.PreparationClaimed {
		t.Fatal("admission restart initial claim readback failed")
	}
	record, err := j.Load(ctx, intent.Identity.OrderID)
	if err != nil {
		t.Fatal("admission restart initial journal readback failed")
	}
	e := admissionRestartExpected{Marker: admissionRestartMarker, Schema: name, JournalChecksum: admissionRestartChecksum(orderJournalMigration), AdmissionChecksum: admissionRestartChecksum(buyAdmissionMigration), Capture: model.AdmissionCapture{Snapshot: r.Candidate.Snapshot(), Intent: r.Intent, EvidenceDigest: r.Candidate.EvidenceDigest(), OwnerGeneration: r.Candidate.OwnerGeneration()}, Projection: projection, Authorization: a, Record: record}
	if err := p.pool.QueryRow(ctx, `SELECT pg_postmaster_start_time()`).Scan(&e.PostmasterStart); err != nil || admissionRestartValidate(e, name) != nil {
		t.Fatal("admission restart public expectations invalid")
	}
	payload, err := json.Marshal(e)
	if err != nil {
		t.Fatal("admission restart expectation encoding failed")
	}
	if _, err := p.pool.Exec(ctx, `CREATE TABLE nerau_admission_restart_fixture(marker TEXT PRIMARY KEY,payload JSONB NOT NULL,payload_sha256 TEXT NOT NULL,recovered_generation BIGINT NOT NULL DEFAULT 0)`); err != nil {
		t.Fatal("admission restart marker table creation failed")
	}
	if _, err := p.pool.Exec(ctx, `INSERT INTO nerau_admission_restart_fixture(marker,payload,payload_sha256) VALUES($1,$2,$3)`, admissionRestartMarker, payload, admissionRestartChecksum(string(payload))); err != nil {
		t.Fatal("admission restart committed marker persistence failed")
	}
	if err := j.Close(ctx); err != nil {
		t.Fatal("admission restart initial owner release failed")
	}
	admissionRestartRead(t, ctx, p, name)
	keep = true
}

func admissionRestartRead(t *testing.T, ctx context.Context, p *Postgres, name string) (admissionRestartExpected, int64) {
	t.Helper()
	tx, err := p.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
	if err != nil {
		t.Fatal("admission restart validation transaction failed")
	}
	defer tx.Rollback(ctx)
	return admissionRestartReadTx(t, ctx, tx, name)
}

func admissionRestartReadTx(t *testing.T, ctx context.Context, tx pgx.Tx, name string) (admissionRestartExpected, int64) {
	t.Helper()
	var payload []byte
	var checksum string
	var recovered int64
	if err := tx.QueryRow(ctx, `SELECT payload,payload_sha256,recovered_generation FROM nerau_admission_restart_fixture WHERE marker=$1`, admissionRestartMarker).Scan(&payload, &checksum, &recovered); err != nil || len(payload) > 1<<20 {
		t.Fatal("admission restart marker missing or oversized; foreign schema refused")
	}
	var e admissionRestartExpected
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&e) != nil || decoder.Decode(new(any)) != io.EOF || admissionRestartValidate(e, name) != nil {
		t.Fatal("admission restart marker malformed or identity changed")
	}
	intent, projection := journalIntegrationIntent(t, model.SideBuy, "admission-restart-authorized", 190, 191)
	wantProjection, _ := json.Marshal(projection)
	actualProjection, _ := json.Marshal(e.Projection)
	if e.Capture.Intent != intent || !bytes.Equal(wantProjection, actualProjection) || e.Capture.OwnerGeneration != 1 || e.Capture.EvidenceDigest != strings.Repeat("ab", 32) {
		t.Fatal("admission restart marker is not this fixture's exact synthetic identity")
	}
	defaultSnapshot := model.AdmissionSettings{Settings: model.DefaultSettings(-801)}
	actualSnapshot := e.Capture.Snapshot
	defaultSnapshot.Settings.UpdatedAt, actualSnapshot.Settings.UpdatedAt = time.Time{}, time.Time{}
	if defaultSnapshot != actualSnapshot {
		t.Fatal("admission restart original settings are not the exact fixture defaults")
	}
	canonical, err := json.Marshal(e)
	if err != nil || admissionRestartChecksum(string(canonical)) != checksum {
		t.Fatal("admission restart public payload checksum changed")
	}
	for _, migration := range []struct{ component, checksum string }{{"order_journal", e.JournalChecksum}, {"buy_admission", e.AdmissionChecksum}} {
		var actual string
		if err := tx.QueryRow(ctx, `SELECT checksum FROM nerau_store_migrations WHERE component=$1 AND version=1`, migration.component).Scan(&actual); err != nil || actual != migration.checksum {
			t.Fatal("admission restart database migration identity changed")
		}
	}
	wantGeneration := int64(e.Capture.OwnerGeneration)
	if recovered != 0 {
		if recovered != wantGeneration+1 {
			t.Fatal("admission restart marker recovery generation invalid")
		}
		wantGeneration = recovered
	}
	scope, err := journalScope(e.Capture.Intent.Identity)
	if err != nil {
		t.Fatal("admission restart scope invalid")
	}
	tables := map[string]int{"settings": 1, "trades": 0, "positions": 0, "nerau_store_migrations": 2, "nerau_order_wallets": 1, "nerau_order_mints": 1, "nerau_order_journal": 1, "nerau_order_reservations": 1, "nerau_order_signatures": 0, "nerau_order_conflicts": 0, "nerau_buy_admissions": 1, "nerau_buy_preparations": 1, "nerau_admission_restart_fixture": 1}
	var tableCount int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM pg_class WHERE relnamespace=current_schema()::regnamespace AND relkind IN ('r','p','v','m','f')`).Scan(&tableCount); err != nil || tableCount != len(tables) {
		t.Fatal("admission restart schema contains missing or foreign relations")
	}
	for table, count := range tables {
		var actual int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM "+pgx.Identifier{table}.Sanitize()).Scan(&actual); err != nil || actual != count {
			t.Fatal("admission restart fixture has missing or foreign rows")
		}
	}
	var generation int64
	var active string
	var review bool
	if err := tx.QueryRow(ctx, `SELECT owner_generation,COALESCE(active_buy_order,''),review_required FROM nerau_order_wallets WHERE scope_key=$1`, scope).Scan(&generation, &active, &review); err != nil || generation != wantGeneration || active != e.Authorization.OrderID || review {
		t.Fatal("admission restart owner or sticky buy hold changed")
	}
	var s model.AdmissionSettings
	s.Settings.ChatID = e.Authorization.TenantID
	if err := tx.QueryRow(ctx, `SELECT `+settingsProjection+`,admission_revision,pause_epoch FROM settings WHERE chat_id=$1`, s.Settings.ChatID).Scan(&s.Settings.EngineRunning, &s.Settings.AutoBuyAmount, &s.Settings.SlippagePct, &s.Settings.JitoTipSOL, &s.Settings.MinScore, &s.Settings.MaxTokenAgeMin, &s.Settings.MinKOLs, &s.Settings.UpdatedAt, &s.Revision, &s.PauseEpoch); err != nil {
		t.Fatal("admission restart settings readback failed")
	}
	want := e.Capture.Snapshot
	if !s.Settings.UpdatedAt.Equal(want.Settings.UpdatedAt) {
		t.Fatal("admission restart settings timestamp changed")
	}
	s.Settings.UpdatedAt, want.Settings.UpdatedAt = time.Time{}, time.Time{}
	if s != want {
		t.Fatal("admission restart settings/counters changed")
	}
	r, err := loadJournal(ctx, tx, e.Authorization.OrderID, scope)
	if err != nil {
		t.Fatal("admission restart durable journal missing")
	}
	journalRestartAssertRecord(t, r, e.Record)
	probe := &OrderJournal{scope: scope, identity: e.Capture.Intent.Identity}
	a, _, err := probe.loadAuthorization(ctx, tx, e.Authorization.TenantID, r)
	if err != nil || a != e.Authorization {
		t.Fatal("admission restart authorization/claim changed")
	}
	for _, table := range []string{"nerau_buy_admissions", "nerau_buy_preparations"} {
		var id, order, storedScope string
		var tenant, owner int64
		if err := tx.QueryRow(ctx, "SELECT authorization_id,order_id,scope_key,tenant_id,owner_generation FROM "+pgx.Identifier{table}.Sanitize()).Scan(&id, &order, &storedScope, &tenant, &owner); err != nil || id != a.ID || order != a.OrderID || storedScope != scope || tenant != a.TenantID || owner != int64(a.OwnerGeneration) {
			t.Fatal("admission restart full persisted authorization/claim identity changed")
		}
	}
	var token, order string
	if err := tx.QueryRow(ctx, `SELECT token,active_order_id FROM nerau_order_reservations WHERE scope_key=$1`, scope).Scan(&token, &order); err != nil || token != e.Capture.Intent.Token || order != a.OrderID {
		t.Fatal("admission restart exact reservation changed")
	}
	var chain string
	if err := tx.QueryRow(ctx, `SELECT chain,token FROM nerau_order_mints`).Scan(&chain, &token); err != nil || chain != string(e.Capture.Intent.Identity.Chain) || token != e.Capture.Intent.Token {
		t.Fatal("admission restart exact mint identity changed")
	}
	return e, recovered
}

func admissionRestartCleanup(t *testing.T, ctx context.Context, p *Postgres, e admissionRestartExpected, quoted string) {
	t.Helper()
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		t.Fatal("admission restart cleanup transaction failed")
	}
	defer tx.Rollback(ctx)
	scope, err := journalScope(e.Capture.Intent.Identity)
	if err != nil {
		t.Fatal("admission restart cleanup scope invalid")
	}
	sum := sha256.Sum256([]byte("nerau/order-owner/v1/" + scope))
	lockKey := int64(binary.BigEndian.Uint64(sum[:8]) & math.MaxInt64)
	var owned bool
	if err := tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock($1)`, lockKey).Scan(&owned); err != nil || !owned {
		t.Fatal("admission restart cleanup refuses an active journal owner")
	}
	if _, err := tx.Exec(ctx, `LOCK TABLE settings,trades,positions,nerau_store_migrations,nerau_order_wallets,nerau_order_mints,nerau_order_journal,nerau_order_reservations,nerau_order_signatures,nerau_order_conflicts,nerau_buy_admissions,nerau_buy_preparations,nerau_admission_restart_fixture IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatal("admission restart cleanup could not freeze fixture contents")
	}
	verified, _ := admissionRestartReadTx(t, ctx, tx, e.Schema)
	if !reflect.DeepEqual(verified, e) {
		t.Fatal("admission restart cleanup marker changed after validation")
	}
	if _, err := tx.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE"); err != nil || tx.Commit(ctx) != nil {
		t.Fatal("verified owned admission restart schema cleanup failed or is uncertain; reconcile before retry")
	}
}

func admissionRestartRecover(t *testing.T, ctx context.Context, p *Postgres, e admissionRestartExpected) {
	t.Helper()
	var started time.Time
	if err := p.pool.QueryRow(ctx, `SELECT pg_postmaster_start_time()`).Scan(&started); err != nil || !started.After(e.PostmasterStart) {
		t.Fatal("admission recovery requires a newer PostgreSQL server process")
	}
	j, err := p.OpenOrderJournal(ctx, e.Capture.Intent.Identity)
	if err != nil {
		t.Fatal("admission restart new owner acquisition failed")
	}
	defer j.Close(ctx)
	if j.generation != int64(e.Capture.OwnerGeneration)+1 {
		t.Fatal("admission restart owner generation did not advance exactly once")
	}
	r, err := j.Load(ctx, e.Authorization.OrderID)
	if err != nil {
		t.Fatal("admission restart journal not recovered")
	}
	journalRestartAssertRecord(t, r, e.Record)
	a, err := j.ReadBuyAuthorization(ctx, e.Authorization.TenantID, e.Authorization.OrderID)
	if err != nil || a != e.Authorization {
		t.Fatal("admission restart descriptive authorization/claim not preserved")
	}
	request, err := admissionRestartRequest(e)
	if err != nil {
		t.Fatal("admission restart candidate could not be reconstructed")
	}
	if got, d, err := j.AdmitBuy(ctx, request); err != nil || d != ExistingAuthorization || got != a {
		t.Fatal("restart readback became a fresh authorization")
	}
	if d, err := j.ClaimBuyPreparation(ctx, a); !errors.Is(err, ErrJournalOwner) || d != "" {
		t.Fatal("restart prior-generation preparation claim became usable")
	}
	fresh := admissionPostgresRequest(t, j, ctx, a.TenantID, request.Intent, request.Projection)
	if got, d, err := j.AdmitBuy(ctx, fresh); !errors.Is(err, ErrJournalConflict) || got != (BuyAuthorization{}) || d != "" {
		t.Fatal("new generation retroactively rebound original authorization")
	}
	if tag, err := p.pool.Exec(ctx, `UPDATE nerau_admission_restart_fixture SET recovered_generation=$1 WHERE marker=$2 AND recovered_generation=0`, j.generation, admissionRestartMarker); err != nil || tag.RowsAffected() != 1 {
		t.Fatal("admission restart recovery receipt not persisted exactly once")
	}
	if err := j.Close(ctx); err != nil {
		t.Fatal("admission restart recovered owner release failed")
	}
	actual, recovered := admissionRestartRead(t, ctx, p, e.Schema)
	if recovered != int64(e.Capture.OwnerGeneration)+1 || !reflect.DeepEqual(actual, e) {
		t.Fatal("admission restart changed full committed expectations")
	}
}
