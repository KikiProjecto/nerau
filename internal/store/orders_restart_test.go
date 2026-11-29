package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nerau/internal/model"
)

const journalRestartMarker = "nerau/server-restart-fixture/v1"

type journalRestartExpected struct {
	OwnerGeneration int64         `json:"owner_generation"`
	PostmasterStart time.Time     `json:"postmaster_start"`
	Accounted       JournalRecord `json:"accounted"`
	Fenced          JournalRecord `json:"fenced"`
}

// This fixture never starts or stops a database. An explicitly approved external
// operator runs prepare, interrupts/restarts its disposable server, then runs
// recover and cleanup against the same owned schema. Ordinary test runs skip it.
func TestJournalPostgresServerRestartFixture(t *testing.T) {
	phase := os.Getenv("NERAU_JOURNAL_RESTART_PHASE")
	if phase == "" {
		t.Skip("explicit external-server restart rehearsal phase absent")
	}
	if phase != "prepare" && phase != "recover" && phase != "cleanup" {
		t.Fatal("restart fixture refuses unknown phase")
	}
	name := os.Getenv("NERAU_JOURNAL_RESTART_SCHEMA")
	if !regexp.MustCompile(`^nerau_journal_restart_[0-9]{1,20}$`).MatchString(name) {
		t.Fatal("restart fixture requires exact disposable owned schema name")
	}
	dsn := os.Getenv("NERAU_TEST_POSTGRES_DSN")
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || !strings.HasPrefix(strings.TrimPrefix(u.Path, "/"), "nerau_test_") {
		t.Fatal("restart fixture refuses missing or non-disposable database URL")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || !strings.HasPrefix(cfg.ConnConfig.Database, "nerau_test_") {
		t.Fatal("restart fixture refuses resolved non-disposable database")
	}
	quoted := pgx.Identifier{name}.Sanitize()
	cfg.ConnConfig.RuntimeParams["search_path"] = quoted
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal("restart fixture pool initialization failed")
	}
	defer pool.Close()
	p := &Postgres{pool: pool}
	if phase == "prepare" {
		journalRestartPrepare(t, ctx, p, quoted)
		return
	}
	expected := journalRestartReadExpected(t, ctx, p)
	if phase == "recover" {
		journalRestartRecover(t, ctx, p, expected)
		return
	}
	// Identity and migration validation above must succeed before this narrowly
	// scoped destructive operation. No other schema or server is touched.
	if _, err := pool.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
		t.Fatal("owned restart fixture cleanup failed")
	}
}

func journalRestartPrepare(t *testing.T, ctx context.Context, p *Postgres, quoted string) {
	t.Helper()
	// Deliberately no IF NOT EXISTS: an existing schema is never reused or reset.
	if _, err := p.pool.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal("restart fixture schema exists or cannot be created")
	}
	keep := false
	defer func() {
		if !keep {
			cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if _, err := p.pool.Exec(cleanup, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
				t.Error("newly created failed restart fixture cleanup failed")
			}
		}
	}()
	if _, err := p.pool.Exec(ctx, schema); err != nil {
		t.Fatal("restart fixture legacy schema creation failed")
	}
	if err := p.MigrateOrderJournal(ctx); err != nil {
		t.Fatal("restart fixture explicit migration failed")
	}
	accountedIntent, projection := journalIntegrationIntent(t, model.SideBuy, "restart-accounted", 150, 151)
	j, err := p.OpenOrderJournal(ctx, accountedIntent.Identity)
	if err != nil {
		t.Fatal("restart fixture ownership failed")
	}
	defer j.Close(ctx)
	rec, err := j.CreateIntent(ctx, accountedIntent, projection)
	if err != nil {
		t.Fatal("restart fixture accounted intent failed")
	}
	rec = journalAdvanceToEvidence(t, ctx, j, rec, 153, false)
	accounted, err := j.ApplyOutcome(ctx, accountedIntent.Identity.OrderID, rec.Revision)
	if err != nil || accounted.TradeID <= 0 || accounted.PositionID <= 0 {
		t.Fatal("restart fixture initial accounting failed")
	}
	fencedIntent, projection := journalIntegrationIntent(t, model.SideBuy, "restart-fenced", 150, 152)
	fenced, err := j.CreateIntent(ctx, fencedIntent, projection)
	if err != nil {
		t.Fatal("restart fixture second intent failed")
	}
	fenced, err = j.Prepare(ctx, fencedIntent.Identity.OrderID, fenced.Revision, journalPreparation(t, fencedIntent, 154))
	if err != nil {
		t.Fatal("restart fixture second preparation failed")
	}
	fenced, decision, err := j.FenceBeforeSend(ctx, fencedIntent.Identity.OrderID, fenced.Revision)
	if err != nil || decision != FenceRecorded {
		t.Fatal("restart fixture committed submission fence failed")
	}
	expected := journalRestartExpected{OwnerGeneration: j.generation, Accounted: accounted, Fenced: fenced}
	if err := p.pool.QueryRow(ctx, `SELECT pg_postmaster_start_time()`).Scan(&expected.PostmasterStart); err != nil {
		t.Fatal("restart fixture server start identity unavailable")
	}
	payload, err := json.Marshal(expected)
	if err != nil {
		t.Fatal("restart fixture public expectation encoding failed")
	}
	if _, err := p.pool.Exec(ctx, `CREATE TABLE nerau_restart_fixture(marker TEXT PRIMARY KEY,snapshot JSONB NOT NULL)`); err != nil {
		t.Fatal("restart fixture expectation table failed")
	}
	if _, err := p.pool.Exec(ctx, `INSERT INTO nerau_restart_fixture(marker,snapshot) VALUES($1,$2)`, journalRestartMarker, payload); err != nil {
		t.Fatal("restart fixture committed expectations failed")
	}
	if err := j.Close(ctx); err != nil {
		t.Fatal("restart fixture ownership release failed")
	}
	keep = true
}

func journalRestartReadExpected(t *testing.T, ctx context.Context, p *Postgres) journalRestartExpected {
	t.Helper()
	sum := sha256.Sum256([]byte(orderJournalMigration))
	var checksum string
	if err := p.pool.QueryRow(ctx, `SELECT checksum FROM nerau_store_migrations WHERE component='order_journal' AND version=1`).Scan(&checksum); err != nil || checksum != hex.EncodeToString(sum[:]) {
		t.Fatal("restart fixture migration identity missing or changed")
	}
	var payload []byte
	if err := p.pool.QueryRow(ctx, `SELECT snapshot FROM nerau_restart_fixture WHERE marker=$1`, journalRestartMarker).Scan(&payload); err != nil {
		t.Fatal("restart fixture identity missing; refusing foreign schema")
	}
	var expected journalRestartExpected
	if err := json.Unmarshal(payload, &expected); err != nil {
		t.Fatal("restart fixture expectation data malformed")
	}
	i1, _ := journalIntegrationIntent(t, model.SideBuy, "restart-accounted", 150, 151)
	i2, _ := journalIntegrationIntent(t, model.SideBuy, "restart-fenced", 150, 152)
	if expected.OwnerGeneration < 1 || expected.PostmasterStart.IsZero() || expected.Accounted.Attempt.Validate() != nil || expected.Fenced.Attempt.Validate() != nil || expected.Accounted.Attempt.Intent != i1 || expected.Fenced.Attempt.Intent != i2 || expected.Accounted.Attempt.State != model.OrderStateAccounted || expected.Fenced.Attempt.State != model.OrderStateSubmitting || expected.Accounted.TradeID <= 0 || expected.Accounted.PositionID <= 0 || expected.Accounted.Revision < 1 || expected.Fenced.Revision < 1 {
		t.Fatal("restart fixture public identities or states mismatch")
	}
	var total, matching int
	if err := p.pool.QueryRow(ctx, `SELECT COUNT(*),COUNT(*) FILTER(WHERE (order_id=$1 AND scope_key=$3) OR(order_id=$2 AND scope_key=$3)) FROM nerau_order_journal`, i1.Identity.OrderID, i2.Identity.OrderID, mustJournalRestartScope(t, i1.Identity)).Scan(&total, &matching); err != nil || total != 2 || matching != 2 {
		t.Fatal("restart fixture contains missing or foreign orders")
	}
	return expected
}

func mustJournalRestartScope(t *testing.T, id model.OrderIdentity) string {
	t.Helper()
	scope, err := journalScope(id)
	if err != nil {
		t.Fatal("restart fixture identity invalid")
	}
	return scope
}

func journalRestartAssertRecord(t *testing.T, got, want JournalRecord) {
	t.Helper()
	if got.Attempt != want.Attempt || got.Revision != want.Revision || got.TradeID != want.TradeID || got.PositionID != want.PositionID || got.ReviewRequired != want.ReviewRequired || !got.ObservedAt.Equal(want.ObservedAt) {
		t.Fatal("restart changed the committed attempt or accounting identity")
	}
	// The quote observation remains public projection data, never a reconstructed
	// source for canonical raw amounts.
	gotQuote, wantQuote := got.Projection.USDQuote, want.Projection.USDQuote
	got.Projection.USDQuote, want.Projection.USDQuote = nil, nil
	if got.Projection != want.Projection || (gotQuote == nil) != (wantQuote == nil) || (gotQuote != nil && (gotQuote.USDPerSOL != wantQuote.USDPerSOL || !gotQuote.ObservedAt.Equal(wantQuote.ObservedAt))) {
		t.Fatal("restart changed the frozen public projection")
	}
}

func journalRestartRecover(t *testing.T, ctx context.Context, p *Postgres, expected journalRestartExpected) {
	t.Helper()
	var started time.Time
	if err := p.pool.QueryRow(ctx, `SELECT pg_postmaster_start_time()`).Scan(&started); err != nil || !started.After(expected.PostmasterStart) {
		t.Fatal("restart recovery requires a newer PostgreSQL server process")
	}
	i := expected.Accounted.Attempt.Intent
	j, err := p.OpenOrderJournal(ctx, i.Identity)
	if err != nil {
		t.Fatal("restart ownership acquisition failed")
	}
	defer j.Close(ctx)
	if j.generation != expected.OwnerGeneration+1 {
		t.Fatal("restart owner generation did not advance exactly once")
	}
	accounted, err := j.Load(ctx, i.Identity.OrderID)
	if err != nil {
		t.Fatal("restart lost the accounted attempt")
	}
	journalRestartAssertRecord(t, accounted, expected.Accounted)
	id := expected.Fenced.Attempt.Intent.Identity.OrderID
	fenced, err := j.Load(ctx, id)
	if err != nil {
		t.Fatal("restart lost the outstanding attempt")
	}
	journalRestartAssertRecord(t, fenced, expected.Fenced)
	if _, decision, err := j.FenceBeforeSend(ctx, id, fenced.Revision); err != nil || decision != FenceAlreadyFenced {
		t.Fatal("server restart granted another submission fence")
	}
	replay, err := j.ApplyOutcome(ctx, i.Identity.OrderID, accounted.Revision)
	if err != nil {
		t.Fatal("server restart prevented accounted replay")
	}
	journalRestartAssertRecord(t, replay, expected.Accounted)
	page, err := j.RecoveryInventory(ctx, "", 10)
	if err != nil || len(page.Items) != 2 || page.NextCursor != "" || page.ActiveBuyOrder != id || page.OwnerGeneration != j.generation || page.ReviewRequired {
		t.Fatal("server restart lost recovery inventory or active-buy hold")
	}
	seenAccounted, seenFenced := false, false
	for _, item := range page.Items {
		switch item.Record.Attempt.Intent.Identity.OrderID {
		case i.Identity.OrderID:
			seenAccounted = item.Reservation != nil && item.Reservation.ActiveOrder == "" && item.Reservation.EntryOrder == i.Identity.OrderID && item.Reservation.Position.ID == accounted.PositionID && item.Reservation.Position.Generation == i.Identity.OrderID && item.Reservation.Position.QuantityRaw == accounted.Attempt.Evidence.OutputRaw && item.Reservation.Position.CostLamports == accounted.Attempt.Evidence.SOLDebitLamports
		case id:
			seenFenced = item.Reservation != nil && item.Reservation.ActiveOrder == id && item.Record.Attempt.SubmissionFenced
		}
	}
	if !seenAccounted || !seenFenced {
		t.Fatal("server restart lost exact position reservation or sticky submission reservation")
	}
	blocked, projection := journalIntegrationIntent(t, model.SideBuy, "restart-must-stay-blocked", 150, 155)
	if _, err := j.CreateIntent(ctx, blocked, projection); !errors.Is(err, ErrJournalHeld) {
		t.Fatal("server restart cleared wallet-wide buy hold")
	}
	var trades, positions, reservations, orders int
	if err := p.pool.QueryRow(ctx, `SELECT (SELECT COUNT(*) FROM trades),(SELECT COUNT(*) FROM positions),(SELECT COUNT(*) FROM nerau_order_reservations),(SELECT COUNT(*) FROM nerau_order_journal)`).Scan(&trades, &positions, &reservations, &orders); err != nil || trades != 1 || positions != 1 || reservations != 2 || orders != 2 {
		t.Fatal("server restart or replay changed exact accounting effect counts")
	}
	var quantity, cost, generation string
	var positionID int64
	if err := p.pool.QueryRow(ctx, `SELECT id,journal_quantity_raw::text,journal_cost_lamports::text,journal_generation FROM positions WHERE journal_entry_order_id=$1`, i.Identity.OrderID).Scan(&positionID, &quantity, &cost, &generation); err != nil || positionID != accounted.PositionID || quantity != "600" || cost != "1100" || generation != i.Identity.OrderID {
		t.Fatal("server restart altered canonical integer position identity or amounts")
	}
}
