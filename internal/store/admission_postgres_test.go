package store

import (
	"context"
	"errors"
	"net"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"nerau/internal/model"
)

const admissionPostgresApprovalEnv = "NERAU_ADMISSION_POSTGRES_TEST_APPROVED"

func admissionPostgresApproved(lookup func(string) string) bool {
	return lookup(admissionPostgresApprovalEnv) == "1"
}

func admissionPostgresStore(t *testing.T) (*Postgres, context.Context) {
	t.Helper()
	if !admissionPostgresApproved(os.Getenv) {
		t.Skip("dedicated admission PostgreSQL approval absent; no DSN lookup or database operation; SQL acceptance UNRUN")
	}
	p, ctx := journalIntegrationStore(t, true)
	if err := p.MigrateBuyAdmission(ctx); err != nil {
		t.Fatal("explicit disposable admission migration failed")
	}
	if err := p.MigrateBuyAdmission(ctx); err != nil {
		t.Fatal("identical admission migration was not idempotent")
	}
	return p, ctx
}

func TestAdmissionPostgresApprovalControl(t *testing.T) {
	for _, value := range []string{"", "0", "true", "yes", " 1", "1 ", "01", "1"} {
		t.Run("value="+value, func(t *testing.T) {
			calls := 0
			got := admissionPostgresApproved(func(key string) string {
				calls++
				if key != admissionPostgresApprovalEnv {
					t.Fatal("approval check accessed a target or unrelated environment variable")
				}
				return value
			})
			if got != (value == "1") || calls != 1 {
				t.Fatal("admission approval must accept exactly one literal flag before target lookup")
			}
		})
	}
}

func admissionPostgresOwner(t *testing.T, p *Postgres, ctx context.Context, wallet byte, name string) (*OrderJournal, BuyAdmissionRequest) {
	t.Helper()
	intent, projection := journalIntegrationIntent(t, model.SideBuy, name, wallet, wallet+1)
	j, err := p.OpenOrderJournal(ctx, intent.Identity)
	if err != nil {
		t.Fatal("disposable admission owner acquisition failed")
	}
	t.Cleanup(func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := j.Close(closeCtx); err != nil {
			t.Error("disposable admission owner release failed")
		}
	})
	return j, admissionPostgresRequest(t, j, ctx, -701, intent, projection)
}

func admissionPostgresRequest(t *testing.T, j *OrderJournal, ctx context.Context, tenant int64, intent model.OrderIntent, projection OrderProjection) BuyAdmissionRequest {
	t.Helper()
	snapshot, generation, err := j.AdmissionSnapshot(ctx, tenant)
	if err != nil {
		t.Fatal("disposable admission snapshot failed")
	}
	candidate, err := model.CaptureAdmission(model.AdmissionCapture{Snapshot: snapshot, Intent: intent, EvidenceDigest: strings.Repeat("ab", 32), OwnerGeneration: generation})
	if err != nil {
		t.Fatal("disposable candidate capture failed")
	}
	return BuyAdmissionRequest{TenantID: tenant, Candidate: candidate, Intent: intent, Projection: projection}
}

type admissionPostgresResult struct {
	authorization BuyAuthorization
	decision      AuthorizationDecision
	err           error
}

func admissionPostgresStart(c *settingsPostgresRun, call func() (BuyAuthorization, AuthorizationDecision, error)) <-chan admissionPostgresResult {
	ch := make(chan admissionPostgresResult, 1)
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		a, d, err := call()
		ch <- admissionPostgresResult{a, d, err}
	}()
	return ch
}

func admissionPostgresResultOf(t *testing.T, c *settingsPostgresRun, ch <-chan admissionPostgresResult) admissionPostgresResult {
	t.Helper()
	select {
	case r := <-ch:
		return r
	case <-c.ctx.Done():
		t.Fatal("admission actor did not finish before its bounded deadline")
		return admissionPostgresResult{}
	}
}

func admissionPostgresBlockedBy(t *testing.T, c *settingsPostgresRun, observer int, actor, holder uint32) {
	t.Helper()
	if actor == holder || actor == c.pids[observer] || holder == c.pids[observer] {
		t.Fatal("admission schedule requires distinct PostgreSQL server sessions")
	}
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		var blocked bool
		if err := c.conns[observer].QueryRow(c.ctx, `SELECT $2::integer=ANY(pg_blocking_pids($1::integer))`, int32(actor), int32(holder)).Scan(&blocked); err != nil {
			t.Fatal("cannot observe exact admission server lock dependency")
		}
		if blocked {
			return
		}
		select {
		case <-ticker.C:
		case <-c.ctx.Done():
			t.Fatal("admission actor never reached the exact PostgreSQL lock barrier")
		}
	}
}

func admissionPostgresCounts(t *testing.T, ctx context.Context, p *Postgres, j *OrderJournal, orders, authorizations, claims int) {
	t.Helper()
	var gotOrders, gotAuth, gotClaims, reservations, mints, trades, positions int
	var active string
	err := p.pool.QueryRow(ctx, `SELECT (SELECT COUNT(*) FROM nerau_order_journal),
 (SELECT COUNT(*) FROM nerau_buy_admissions),(SELECT COUNT(*) FROM nerau_buy_preparations),
 (SELECT COUNT(*) FROM nerau_order_reservations),(SELECT COUNT(*) FROM nerau_order_mints),
 (SELECT COUNT(*) FROM trades),(SELECT COUNT(*) FROM positions),
 COALESCE((SELECT active_buy_order FROM nerau_order_wallets WHERE scope_key=$1),'')`, j.scope).
		Scan(&gotOrders, &gotAuth, &gotClaims, &reservations, &mints, &trades, &positions, &active)
	if err != nil || gotOrders != orders || gotAuth != authorizations || gotClaims != claims || reservations != orders || mints != orders || trades != 0 || positions != 0 || (orders == 0 && active != "") || (orders == 1 && active != j.identity.OrderID) {
		t.Fatal("admission schedule changed exact durable order/authorization/claim/hold effects")
	}
}

func admissionPostgresAdmit(t *testing.T, ctx context.Context, j *OrderJournal, r BuyAdmissionRequest) BuyAuthorization {
	t.Helper()
	a, d, err := j.AdmitBuy(ctx, r)
	if err != nil || d != NewAuthorization || a.ID == "" || a.PreparationClaimed {
		t.Fatal("expected one committed new authorization without preparation claim")
	}
	return a
}

// Every subtest opts in before invoking the DSN-reading schema helper. The
// goroutines below compete on independent server sessions, not only j.mu.
func TestAdmissionPostgresIntegration(t *testing.T) {
	t.Run("pause_before_admit_zero_effects", func(t *testing.T) {
		p, ctx := admissionPostgresStore(t)
		j, request := admissionPostgresOwner(t, p, ctx, 170, "admission-pause-first")
		c := settingsPostgresCase(t, ctx, p.pool, 2)
		tx := c.begin(t, 0)
		if _, err := updateSetting(c.ctx, tx, request.TenantID, model.SettingUpdate{Field: model.SettingEngineRunning, Running: false}); err != nil {
			t.Fatal("pause lock-holder failed")
		}
		result := admissionPostgresStart(c, func() (BuyAuthorization, AuthorizationDecision, error) { return j.AdmitBuy(c.ctx, request) })
		admissionPostgresBlockedBy(t, c, 1, j.conn.Conn().PgConn().PID(), c.pids[0])
		if err := tx.Commit(c.ctx); err != nil {
			t.Fatal("pause commit failed")
		}
		r := admissionPostgresResultOf(t, c, result)
		if r.err == nil || r.authorization != (BuyAuthorization{}) || r.decision != "" {
			t.Fatal("admission won after server-ordered committed pause")
		}
		admissionPostgresCounts(t, ctx, p, j, 0, 0, 0)
		s, _, err := j.AdmissionSnapshot(ctx, request.TenantID)
		if err != nil || s.Settings.EngineRunning || s.Revision != 1 || s.PauseEpoch != 1 {
			t.Fatal("committed pause or its counters were lost")
		}
	})
	t.Run("authorize_before_pause_descriptive_readback_and_separate_claim", func(t *testing.T) {
		p, ctx := admissionPostgresStore(t)
		j, request := admissionPostgresOwner(t, p, ctx, 172, "admission-authorize-first")
		c := settingsPostgresCase(t, ctx, p.pool, 3)
		tx := c.begin(t, 0)
		if _, err := tx.Exec(c.ctx, `LOCK TABLE nerau_buy_admissions IN SHARE MODE`); err != nil {
			t.Fatal("authorization INSERT lock barrier setup failed")
		}
		result := admissionPostgresStart(c, func() (BuyAuthorization, AuthorizationDecision, error) { return j.AdmitBuy(c.ctx, request) })
		ownerPID := j.conn.Conn().PgConn().PID()
		admissionPostgresBlockedBy(t, c, 2, ownerPID, c.pids[0])
		paused := c.start(func() (model.Settings, error) {
			return updateSetting(c.ctx, c.conns[1], request.TenantID, model.SettingUpdate{Field: model.SettingEngineRunning, Running: false})
		})
		admissionPostgresBlockedBy(t, c, 2, c.pids[1], ownerPID)
		if err := tx.Commit(c.ctx); err != nil {
			t.Fatal("authorization lock release failed")
		}
		r := admissionPostgresResultOf(t, c, result)
		if r.err != nil || r.decision != NewAuthorization || r.authorization.PreparationClaimed {
			t.Fatal("server-ordered authorization did not commit before pause")
		}
		if c.result(t, paused).EngineRunning {
			t.Fatal("ordered pause did not persist")
		}
		read, err := j.ReadBuyAuthorization(ctx, request.TenantID, request.Intent.Identity.OrderID)
		if err != nil || read != r.authorization {
			t.Fatal("paused descriptive authorization readback changed")
		}
		if a, d, err := j.AdmitBuy(ctx, request); err != nil || d != ExistingAuthorization || a != read {
			t.Fatal("paused replay became a new authorization")
		}
		if d, err := j.ClaimBuyPreparation(ctx, read); err != nil || d != PreparationClaimed {
			t.Fatal("separate same-owner in-flight preparation claim failed")
		}
		if d, err := j.ClaimBuyPreparation(ctx, read); err != nil || d != PreparationExisting {
			t.Fatal("preparation replay granted another fresh claim")
		}
		admissionPostgresCounts(t, ctx, p, j, 1, 1, 1)
	})
	t.Run("pause_resume_ABA_refuses_captured_candidate", func(t *testing.T) {
		p, ctx := admissionPostgresStore(t)
		j, request := admissionPostgresOwner(t, p, ctx, 174, "admission-aba")
		for _, running := range []bool{false, true} {
			if _, err := p.UpdateSetting(ctx, request.TenantID, model.SettingUpdate{Field: model.SettingEngineRunning, Running: running}); err != nil {
				t.Fatal("ABA settings transition failed")
			}
		}
		s, _, err := j.AdmissionSnapshot(ctx, request.TenantID)
		if err != nil || !s.Settings.EngineRunning || s.Revision != 2 || s.PauseEpoch != 2 {
			t.Fatal("ABA did not preserve monotonically increasing counters")
		}
		if a, d, err := j.AdmitBuy(ctx, request); err == nil || a != (BuyAuthorization{}) || d != "" {
			t.Fatal("ABA accepted stale captured analysis")
		}
		admissionPostgresCounts(t, ctx, p, j, 0, 0, 0)
	})
	t.Run("no_op_effective_and_timestamp_revision_counters", func(t *testing.T) {
		p, ctx := admissionPostgresStore(t)
		j, request := admissionPostgresOwner(t, p, ctx, 176, "admission-counters")
		initial := request.Candidate.Snapshot()
		steps := []struct {
			u     model.SettingUpdate
			rev   model.SettingsRevision
			epoch model.PauseEpoch
		}{
			{model.SettingUpdate{Field: model.SettingEngineRunning, Running: true}, 0, 0},
			{model.SettingUpdate{Field: model.SettingBuy, Value: initial.Settings.AutoBuyAmount}, 0, 0},
			{model.SettingUpdate{Field: model.SettingBuy, Value: 0.031}, 1, 0},
			{model.SettingUpdate{Field: model.SettingEngineRunning, Running: false}, 2, 1},
			{model.SettingUpdate{Field: model.SettingEngineRunning, Running: false}, 2, 1},
			{model.SettingUpdate{Field: model.SettingEngineRunning, Running: true}, 3, 2},
		}
		for _, step := range steps {
			if _, err := p.UpdateSetting(ctx, request.TenantID, step.u); err != nil {
				t.Fatal("counter settings update failed")
			}
			s, _, err := j.AdmissionSnapshot(ctx, request.TenantID)
			if err != nil || s.Revision != step.rev || s.PauseEpoch != step.epoch {
				t.Fatal("no-op or effective update changed wrong counters")
			}
		}
		if _, err := p.pool.Exec(ctx, `UPDATE settings SET updated_at=updated_at+INTERVAL '1 second' WHERE chat_id=$1`, request.TenantID); err != nil {
			t.Fatal("timestamp-only update failed")
		}
		s, _, err := j.AdmissionSnapshot(ctx, request.TenantID)
		if err != nil || s.Revision != 3 || s.PauseEpoch != 2 {
			t.Fatal("timestamp-only update changed counters")
		}
		admissionPostgresCounts(t, ctx, p, j, 0, 0, 0)
	})
	for _, claim := range []bool{false, true} {
		name := "authorization_INSERT_rollback"
		if claim {
			name = "preparation_INSERT_rollback"
		}
		t.Run(name, func(t *testing.T) {
			p, ctx := admissionPostgresStore(t)
			j, request := admissionPostgresOwner(t, p, ctx, 178, "admission-rollback")
			var a BuyAuthorization
			table := "nerau_buy_admissions"
			if claim {
				a = admissionPostgresAdmit(t, ctx, j, request)
				table = "nerau_buy_preparations"
			}
			if _, err := p.pool.Exec(ctx, `CREATE FUNCTION admission_fixture_fail() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'inert admission fixture INSERT failure'; END $$`); err != nil {
				t.Fatal("rollback fault function setup failed")
			}
			if _, err := p.pool.Exec(ctx, `CREATE TRIGGER admission_fixture_fail BEFORE INSERT ON `+pgx.Identifier{table}.Sanitize()+` FOR EACH ROW EXECUTE FUNCTION admission_fixture_fail()`); err != nil {
				t.Fatal("rollback fault trigger setup failed")
			}
			if claim {
				if d, err := j.ClaimBuyPreparation(ctx, a); err == nil || d != "" {
					t.Fatal("failed claim INSERT returned a usable decision")
				}
				admissionPostgresCounts(t, ctx, p, j, 1, 1, 0)
			} else {
				if a, d, err := j.AdmitBuy(ctx, request); err == nil || a != (BuyAuthorization{}) || d != "" {
					t.Fatal("failed authorization INSERT returned a usable decision")
				}
				admissionPostgresCounts(t, ctx, p, j, 0, 0, 0)
			}
			if _, err := p.pool.Exec(ctx, `DROP TRIGGER admission_fixture_fail ON `+pgx.Identifier{table}.Sanitize()); err != nil {
				t.Fatal("rollback fault removal failed")
			}
			if claim {
				if d, err := j.ClaimBuyPreparation(ctx, a); err != nil || d != PreparationClaimed {
					t.Fatal("rolled-back claim left a sticky claim")
				}
				admissionPostgresCounts(t, ctx, p, j, 1, 1, 1)
			} else {
				admissionPostgresAdmit(t, ctx, j, request)
				admissionPostgresCounts(t, ctx, p, j, 1, 1, 0)
			}
		})
	}
	for _, claim := range []bool{false, true} {
		name := "authorization_COMMIT_response_lost"
		if claim {
			name = "preparation_COMMIT_response_lost"
		}
		t.Run(name, func(t *testing.T) {
			p, ctx := admissionPostgresStore(t)
			cfg := p.pool.Config()
			cfg.MaxConns = 1
			var wrapped atomic.Pointer[faultCommitConn]
			cfg.ConnConfig.AfterNetConnect = func(_ context.Context, _ *pgconn.Config, conn net.Conn) (net.Conn, error) {
				wire := &faultCommitConn{Conn: conn}
				wrapped.Store(wire)
				return wire, nil
			}
			pool, err := pgxpool.NewWithConfig(ctx, cfg)
			if err != nil {
				t.Fatal("admission fault pool creation failed")
			}
			t.Cleanup(pool.Close)
			j, request := admissionPostgresOwner(t, &Postgres{pool: pool}, ctx, 180, "admission-commit-loss")
			var a BuyAuthorization
			if claim {
				a = admissionPostgresAdmit(t, ctx, j, request)
			}
			wire := wrapped.Load()
			if wire == nil {
				t.Fatal("admission COMMIT transport wrapper absent")
			}
			wire.armed.Store(true)
			if claim {
				if d, err := j.ClaimBuyPreparation(ctx, a); !errors.Is(err, ErrJournalCommitUnknown) || d != "" {
					t.Fatal("lost claim COMMIT response granted a usable decision")
				}
			} else if a, d, err := j.AdmitBuy(ctx, request); !errors.Is(err, ErrJournalCommitUnknown) || a != (BuyAuthorization{}) || d != "" {
				t.Fatal("lost authorization COMMIT response granted a usable decision")
			}
			if !wire.committed.Load() || !j.closed {
				t.Fatal("actual COMMIT was not consumed or uncertain owner was not discarded")
			}
			if a, d, err := j.AdmitBuy(ctx, request); !errors.Is(err, ErrJournalOwner) || a != (BuyAuthorization{}) || d != "" {
				t.Fatal("discarded owner remained usable")
			}
			faultOwnerReleaseBarrier(t, ctx, p.pool, j.lockKey)
			reopened, err := p.OpenOrderJournal(ctx, request.Intent.Identity)
			if err != nil {
				t.Fatal("admission owner reacquisition failed")
			}
			defer reopened.Close(ctx)
			if reopened.generation != j.generation+1 {
				t.Fatal("reacquired owner did not advance generation exactly once")
			}
			read, err := reopened.ReadBuyAuthorization(ctx, request.TenantID, request.Intent.Identity.OrderID)
			if err != nil || read.ID == "" || read.PreparationClaimed != claim || int64(read.OwnerGeneration) != j.generation {
				t.Fatal("lost COMMIT durable authorization/claim readback mismatch")
			}
			if got, d, err := reopened.AdmitBuy(ctx, request); err != nil || d != ExistingAuthorization || got != read {
				t.Fatal("lost-response reconciliation became a fresh authorization")
			}
			if d, err := reopened.ClaimBuyPreparation(ctx, read); !errors.Is(err, ErrJournalOwner) || d != "" {
				t.Fatal("prior-generation readback became a fresh or existing preparation capability")
			}
			fresh := admissionPostgresRequest(t, reopened, ctx, request.TenantID, request.Intent, request.Projection)
			if a, d, err := reopened.AdmitBuy(ctx, fresh); !errors.Is(err, ErrJournalConflict) || a != (BuyAuthorization{}) || d != "" {
				t.Fatal("lost response was rebound as a new-generation authorization")
			}
			claims := 0
			if claim {
				claims = 1
			}
			admissionPostgresCounts(t, ctx, p, reopened, 1, 1, claims)
		})
	}
	for _, terminate := range []bool{false, true} {
		name := "server_generation_loss_refuses"
		if terminate {
			name = "exact_owner_backend_loss_refuses"
		}
		t.Run(name, func(t *testing.T) {
			p, ctx := admissionPostgresStore(t)
			j, request := admissionPostgresOwner(t, p, ctx, 182, "admission-owner-loss")
			a := admissionPostgresAdmit(t, ctx, j, request)
			if terminate {
				var killed bool
				if err := p.pool.QueryRow(ctx, `SELECT pg_terminate_backend($1)`, int32(j.conn.Conn().PgConn().PID())).Scan(&killed); err != nil || !killed {
					t.Fatal("exact fixture-owned backend could not be terminated")
				}
			} else if _, err := p.pool.Exec(ctx, `UPDATE nerau_order_wallets SET owner_generation=owner_generation+1 WHERE scope_key=$1`, j.scope); err != nil {
				t.Fatal("fixture generation-loss injection failed")
			}
			if d, err := j.ClaimBuyPreparation(ctx, a); err == nil || d != "" || !terminate && !errors.Is(err, ErrJournalOwner) {
				t.Fatal("lost owner granted preparation")
			}
			if got, d, err := j.AdmitBuy(ctx, request); err == nil || got != (BuyAuthorization{}) || d != "" {
				t.Fatal("lost owner granted authorization")
			}
			if terminate {
				j.mu.Lock()
				j.discard()
				j.mu.Unlock()
				faultOwnerReleaseBarrier(t, ctx, p.pool, j.lockKey)
			}
			admissionPostgresCounts(t, ctx, p, j, 1, 1, 0)
		})
	}
	t.Run("conflicts_tenant_intent_projection_evidence_and_claim_identity", func(t *testing.T) {
		p, ctx := admissionPostgresStore(t)
		j, request := admissionPostgresOwner(t, p, ctx, 184, "admission-conflicts")
		a := admissionPostgresAdmit(t, ctx, j, request)
		cases := []BuyAdmissionRequest{request, request, request, request, request}
		cases[0].TenantID--
		cases[1].Intent.Bounds.MinOutputRaw++
		quote := *request.Projection.USDQuote
		quote.USDPerSOL++
		cases[2].Projection.USDQuote = &quote
		capture := model.AdmissionCapture{Snapshot: request.Candidate.Snapshot(), Intent: request.Intent, EvidenceDigest: strings.Repeat("cd", 32), OwnerGeneration: request.Candidate.OwnerGeneration()}
		var err error
		cases[3].Candidate, err = model.CaptureAdmission(capture)
		if err != nil {
			t.Fatal("conflicting candidate fixture invalid")
		}
		capture.Intent = cases[1].Intent
		capture.EvidenceDigest = request.Candidate.EvidenceDigest()
		cases[1].Candidate, err = model.CaptureAdmission(capture)
		if err != nil {
			t.Fatal("coherent conflicting intent fixture invalid")
		}
		capture.Intent = request.Intent
		capture.Snapshot.Settings.ChatID--
		cases[4].TenantID = capture.Snapshot.Settings.ChatID
		cases[4].Candidate, err = model.CaptureAdmission(capture)
		if err != nil {
			t.Fatal("coherent other-tenant fixture invalid")
		}
		for _, conflict := range cases {
			if got, d, err := j.AdmitBuy(ctx, conflict); err == nil || got != (BuyAuthorization{}) || d != "" {
				t.Fatal("conflicting admission returned authorization")
			}
		}
		if got, err := j.ReadBuyAuthorization(ctx, request.TenantID-1, request.Intent.Identity.OrderID); err == nil || got != (BuyAuthorization{}) {
			t.Fatal("other tenant read an authorization")
		}
		badClaims := []BuyAuthorization{a, a, a, a}
		badClaims[0].TenantID--
		badClaims[1].ID = strings.Repeat("ef", 32)
		badClaims[2].OrderID += "-other"
		badClaims[3].OwnerGeneration++
		for _, bad := range badClaims {
			if d, err := j.ClaimBuyPreparation(ctx, bad); err == nil || d != "" {
				t.Fatal("conflicting preparation identity granted a decision")
			}
		}
		if read, err := j.ReadBuyAuthorization(ctx, request.TenantID, request.Intent.Identity.OrderID); err != nil || read != a {
			t.Fatal("conflict changed original authorization")
		}
		admissionPostgresCounts(t, ctx, p, j, 1, 1, 0)
	})
	t.Run("SQL_history_and_counter_guards_rollback", func(t *testing.T) {
		p, ctx := admissionPostgresStore(t)
		j, request := admissionPostgresOwner(t, p, ctx, 186, "admission-sql-guards")
		a := admissionPostgresAdmit(t, ctx, j, request)
		if d, err := j.ClaimBuyPreparation(ctx, a); err != nil || d != PreparationClaimed {
			t.Fatal("SQL guard initial claim failed")
		}
		statements := []string{
			`UPDATE settings SET admission_revision=admission_revision+1`,
			`UPDATE settings SET pause_epoch=pause_epoch+1`,
			`UPDATE settings SET chat_id=chat_id-1`,
			`DELETE FROM settings`,
			`TRUNCATE settings CASCADE`,
			`UPDATE nerau_buy_admissions SET authorization_id=authorization_id`,
			`DELETE FROM nerau_buy_admissions`,
			`TRUNCATE nerau_buy_admissions CASCADE`,
			`UPDATE nerau_buy_preparations SET tenant_id=tenant_id`,
			`DELETE FROM nerau_buy_preparations`,
			`TRUNCATE nerau_buy_preparations`,
		}
		for _, statement := range statements {
			tx, err := p.pool.Begin(ctx)
			if err != nil {
				t.Fatal("SQL guard fault transaction failed")
			}
			_, execErr := tx.Exec(ctx, statement)
			rollbackErr := tx.Rollback(ctx)
			var serverErr *pgconn.PgError
			if !errors.As(execErr, &serverErr) || serverErr.Code != "P0001" || rollbackErr != nil {
				t.Fatal("SQL guard did not reject with the expected trigger exception and rollback")
			}
		}
		read, err := j.ReadBuyAuthorization(ctx, request.TenantID, request.Intent.Identity.OrderID)
		a.PreparationClaimed = true
		if err != nil || read != a {
			t.Fatal("guard rejection changed immutable authorization or claim")
		}
		s, _, err := j.AdmissionSnapshot(ctx, request.TenantID)
		if err != nil || s.Revision != 0 || s.PauseEpoch != 0 || !s.Settings.EngineRunning {
			t.Fatal("SQL guard rejection changed settings history")
		}
		admissionPostgresCounts(t, ctx, p, j, 1, 1, 1)
	})
}
