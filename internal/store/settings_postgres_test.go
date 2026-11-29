package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime/debug"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"nerau/internal/model"
)

const settingsPostgresApprovalEnv = "NERAU_SETTINGS_POSTGRES_TEST_APPROVED"

// Reading the dedicated approval flag is the only operation allowed before the
// skip. The journal helper then independently requires a nerau_test_ database URL
// and owns a fresh fixture schema. Passing false never migrates the journal.
func settingsPostgresStore(t *testing.T) (*Postgres, context.Context) {
	t.Helper()
	if !settingsPostgresApproved(os.Getenv) {
		t.Skip("explicit settings PostgreSQL approval absent; real database settings acceptance unrun")
	}
	return journalIntegrationStore(t, false)
}

func settingsPostgresApproved(lookup func(string) string) bool {
	return lookup(settingsPostgresApprovalEnv) == "1"
}

// This control neither reads the environment nor opens a database. In
// particular, truthy spellings must not accidentally authorize fixture creation.
func TestSettingsPostgresApprovalControl(t *testing.T) {
	for _, value := range []string{"", "0", "true", "yes", "01", "1 ", " 1", "1"} {
		t.Run(fmt.Sprintf("value_%q", value), func(t *testing.T) {
			calls := 0
			approved := settingsPostgresApproved(func(key string) string {
				calls++
				if key != settingsPostgresApprovalEnv {
					t.Fatalf("approval check attempted to read another environment variable")
				}
				return value
			})
			if approved != (value == "1") || calls != 1 {
				t.Fatalf("approval = %v after %d reads", approved, calls)
			}
		})
	}
}

// Opt-in execution creates only the fixture schema supplied by the existing
// guarded helper. It does not exercise application startup, crash recovery,
// indeterminate transport failures, duplicate Telegram delivery or trading.
func TestSettingsPostgresIntegration(t *testing.T) {
	p, parent := settingsPostgresStore(t)
	var version, isolation string
	if err := p.pool.QueryRow(parent, `SELECT current_setting('server_version'), current_setting('transaction_isolation')`).Scan(&version, &isolation); err != nil {
		t.Fatal("cannot read disposable PostgreSQL acceptance metadata")
	}
	t.Logf("PostgreSQL=%s isolation=%s pgx=%s", version, isolation, settingsPostgresDriverVersion())
	if isolation != "read committed" {
		t.Fatal("these schedules require the adapter's read-committed statement snapshots")
	}
	// The journal fixture pool has eight slots. A separate actor pool inherits
	// its isolated search_path but holds all 17 toggle actors simultaneously.
	cfg := p.pool.Config()
	cfg.MaxConns, cfg.MinConns = 20, 0
	actors, err := pgxpool.NewWithConfig(parent, cfg)
	if err != nil {
		t.Fatal("cannot construct disposable settings actor pool")
	}
	t.Cleanup(actors.Close)

	t.Run("fresh_default_initialization_and_repeated_load", func(t *testing.T) {
		c := settingsPostgresCase(t, parent, actors, 2)
		id := int64(-72101)
		var count int
		if err := c.conns[1].QueryRow(c.ctx, `SELECT count(*) FROM settings WHERE chat_id=$1`, id).Scan(&count); err != nil || count != 0 {
			t.Fatal("fresh initialization requires an absent synthetic tenant")
		}
		got, err := loadSettings(c.ctx, c.conns[0], id)
		if err != nil {
			t.Fatal("uncontended default initialization failed")
		}
		want := model.DefaultSettings(id)
		stored := settingsPostgresLoad(t, c.ctx, c.conns[1], id)
		settingsPostgresWant(t, got, want)
		settingsPostgresWant(t, stored, want)
		if !got.UpdatedAt.Equal(stored.UpdatedAt) {
			t.Fatal("fresh initialization did not return the exact stored timestamp")
		}
		again, err := loadSettings(c.ctx, c.conns[1], id)
		if err != nil {
			t.Fatal("repeated default settings load failed")
		}
		after := settingsPostgresLoad(t, c.ctx, c.conns[0], id)
		settingsPostgresWant(t, again, want)
		settingsPostgresWant(t, after, want)
		if !again.UpdatedAt.Equal(stored.UpdatedAt) || !after.UpdatedAt.Equal(stored.UpdatedAt) {
			t.Fatal("repeated load replaced the original stored timestamp")
		}
		if err := c.conns[0].QueryRow(c.ctx, `SELECT count(*) FROM settings WHERE chat_id=$1`, id).Scan(&count); err != nil || count != 1 {
			t.Fatal("fresh and repeated loads did not leave exactly one row")
		}
	})

	t.Run("first_use_toggle_inserts_paused_defaults", func(t *testing.T) {
		c := settingsPostgresCase(t, parent, actors, 2)
		id := int64(-72102)
		var count int
		if err := c.conns[1].QueryRow(c.ctx, `SELECT count(*) FROM settings WHERE chat_id=$1`, id).Scan(&count); err != nil || count != 0 {
			t.Fatal("first-use toggle requires an absent synthetic tenant")
		}
		// Do not initialize through loadSettings before the toggle. The INSERT
		// branch must apply one toggle to the default true state itself.
		got := settingsPostgresUpdate(t, c.ctx, c.conns[0], id, model.SettingUpdate{Field: model.SettingEngineToggle})
		want := model.DefaultSettings(id)
		want.EngineRunning = false
		stored := settingsPostgresLoad(t, c.ctx, c.conns[1], id)
		settingsPostgresWant(t, got, want)
		settingsPostgresWant(t, stored, want)
		if !got.UpdatedAt.Equal(stored.UpdatedAt) {
			t.Fatal("first-use toggle RETURNING did not report the stored timestamp")
		}
		if err := c.conns[1].QueryRow(c.ctx, `SELECT count(*) FROM settings WHERE chat_id=$1`, id).Scan(&count); err != nil || count != 1 {
			t.Fatal("first-use toggle did not leave exactly one paused row")
		}
	})

	t.Run("first_use_explicit_pause_and_repeat_persist_paused", func(t *testing.T) {
		c := settingsPostgresCase(t, parent, actors, 2)
		id := int64(-72103)
		var count int
		if err := c.conns[1].QueryRow(c.ctx, `SELECT count(*) FROM settings WHERE chat_id=$1`, id).Scan(&count); err != nil || count != 0 {
			t.Fatal("first-use explicit pause requires an absent synthetic tenant")
		}
		pause := model.SettingUpdate{Field: model.SettingEngineRunning, Running: false}
		want := model.DefaultSettings(id)
		want.EngineRunning = false
		got := settingsPostgresUpdate(t, c.ctx, c.conns[0], id, pause)
		stored := settingsPostgresLoad(t, c.ctx, c.conns[1], id)
		settingsPostgresWant(t, got, want)
		settingsPostgresWant(t, stored, want)
		if !got.UpdatedAt.Equal(stored.UpdatedAt) {
			t.Fatal("first-use pause RETURNING did not report the stored timestamp")
		}
		again := settingsPostgresUpdate(t, c.ctx, c.conns[1], id, pause)
		after := settingsPostgresLoad(t, c.ctx, c.conns[0], id)
		settingsPostgresWant(t, again, want)
		settingsPostgresWant(t, after, want)
		// A repeated explicit write may refresh updated_at. Its RETURNING must
		// match that write's persisted row; no timestamp-idempotence is assumed.
		if !again.UpdatedAt.Equal(after.UpdatedAt) {
			t.Fatal("repeated pause RETURNING did not report the stored timestamp")
		}
		if err := c.conns[0].QueryRow(c.ctx, `SELECT count(*) FROM settings WHERE chat_id=$1`, id).Scan(&count); err != nil || count != 1 {
			t.Fatal("first and repeated explicit pause did not leave exactly one paused row")
		}
	})

	for _, first := range []string{"pause", "buy"} {
		t.Run("existing_row_first_"+first, func(t *testing.T) {
			c := settingsPostgresCase(t, parent, actors, 4)
			id := int64(-72001)
			initial := settingsPostgresCustom(id, true)
			settingsPostgresSeed(t, c.ctx, c.conns[3], initial)
			updates := []model.SettingUpdate{
				{Field: model.SettingEngineRunning, Running: false},
				{Field: model.SettingMinScore, Value: 55},
				{Field: model.SettingBuy, Value: 0.05},
			}
			if first == "buy" {
				updates[0], updates[2] = updates[2], updates[0]
			}
			tx := c.begin(t, 0)
			firstValue := settingsPostgresUpdate(t, c.ctx, tx, id, updates[0])
			settingsPostgresWant(t, firstValue, settingsPostgresApply(t, initial, updates[0]))
			second := c.start(func() (model.Settings, error) { return updateSetting(c.ctx, c.conns[1], id, updates[1]) })
			c.awaitBlocked(t, 3, 1)
			third := c.start(func() (model.Settings, error) { return updateSetting(c.ctx, c.conns[2], id, updates[2]) })
			c.awaitBlocked(t, 3, 2)
			if err := tx.Commit(c.ctx); err != nil {
				t.Fatal("first settings transaction did not commit")
			}
			for i, result := range []<-chan settingsPostgresResult{second, third} {
				got := c.result(t, result)
				// Each queued statement must see the committed lock holder and
				// its own delta. Their relative winning order is not assumed.
				want := settingsPostgresApply(t, initial, updates[0], updates[i+1])
				if got.SlippagePct != want.SlippagePct || got.JitoTipSOL != want.JitoTipSOL || got.MaxTokenAgeMin != want.MaxTokenAgeMin || got.MinKOLs != want.MinKOLs {
					t.Fatalf("RETURNING lost unrelated custom fields: %+v", got)
				}
				settingsPostgresSelected(t, got, updates[0])
				settingsPostgresSelected(t, got, updates[i+1])
			}
			want := settingsPostgresApply(t, initial, updates...)
			settingsPostgresWant(t, settingsPostgresLoad(t, c.ctx, c.conns[3], id), want)
		})
	}

	t.Run("read_miss_conflicting_custom_insert_fresh_select", func(t *testing.T) {
		c := settingsPostgresCase(t, parent, actors, 2)
		id := int64(-72002)
		missed, inserted := make(chan struct{}), make(chan struct{})
		db := &settingsPostgresMissDB{settingsDB: c.conns[0], ctx: c.ctx, missed: missed, inserted: inserted}
		reader := c.start(func() (model.Settings, error) { return loadSettings(c.ctx, db, id) })
		c.signal(t, missed)
		want := settingsPostgresCustom(id, false)
		settingsPostgresSeed(t, c.ctx, c.conns[1], want)
		want = settingsPostgresLoad(t, c.ctx, c.conns[1], id)
		close(inserted)
		got := c.result(t, reader)
		settingsPostgresWant(t, got, want)
		if !got.UpdatedAt.Equal(want.UpdatedAt) || db.selects != 2 || db.inserts != 1 || db.insertedRows != 0 {
			t.Fatalf("wanted SELECT/miss, conflicting DO NOTHING, fresh SELECT with stored timestamp; selects=%d inserts=%d rows=%d timestamp=%v", db.selects, db.inserts, db.insertedRows, got.UpdatedAt)
		}
		settingsPostgresWant(t, settingsPostgresLoad(t, c.ctx, c.conns[1], id), want)
	})

	for _, first := range []string{"buy", "score"} {
		t.Run("concurrent_first_use_first_"+first, func(t *testing.T) {
			c := settingsPostgresCase(t, parent, actors, 3)
			id := int64(-72003)
			if first == "score" {
				id = -72013
			}
			var before int
			if err := c.conns[2].QueryRow(c.ctx, `SELECT count(*) FROM settings WHERE chat_id=$1`, id).Scan(&before); err != nil || before != 0 {
				t.Fatal("first-use schedule requires an absent synthetic tenant")
			}
			updates := []model.SettingUpdate{{Field: model.SettingBuy, Value: 0.05}, {Field: model.SettingMinScore, Value: 55}}
			if first == "score" {
				updates[0], updates[1] = updates[1], updates[0]
			}
			tx := c.begin(t, 0)
			settingsPostgresUpdate(t, c.ctx, tx, id, updates[0])
			other := c.start(func() (model.Settings, error) { return updateSetting(c.ctx, c.conns[1], id, updates[1]) })
			c.awaitBlocked(t, 2, 1)
			if err := tx.Commit(c.ctx); err != nil {
				t.Fatal("first-use settings transaction did not commit")
			}
			want := settingsPostgresApply(t, model.DefaultSettings(id), updates...)
			got := c.result(t, other)
			settingsPostgresWant(t, got, want)
			stored := settingsPostgresLoad(t, c.ctx, c.conns[2], id)
			settingsPostgresWant(t, stored, want)
			if !got.UpdatedAt.Equal(stored.UpdatedAt) {
				t.Fatal("first-use RETURNING timestamp differs from stored value")
			}
			var count int
			if err := c.conns[2].QueryRow(c.ctx, `SELECT count(*) FROM settings WHERE chat_id=$1`, id).Scan(&count); err != nil || count != 1 {
				t.Fatal("concurrent first use did not leave exactly one row")
			}
		})
	}

	for _, n := range []int{16, 17} {
		t.Run(fmt.Sprintf("concurrent_%d_toggles", n), func(t *testing.T) {
			c := settingsPostgresCase(t, parent, actors, n+1)
			id := int64(-72004)
			initial := settingsPostgresCustom(id, true)
			settingsPostgresSeed(t, c.ctx, c.conns[n], initial)
			ready, release := make(chan struct{}, n), make(chan struct{})
			results := make([]<-chan settingsPostgresResult, n)
			for i := range n {
				results[i] = c.start(func() (model.Settings, error) {
					ready <- struct{}{}
					select {
					case <-release:
					case <-c.ctx.Done():
						return model.Settings{}, c.ctx.Err()
					}
					return updateSetting(c.ctx, c.conns[i], id, model.SettingUpdate{Field: model.SettingEngineToggle})
				})
			}
			for range n {
				c.signal(t, ready)
			}
			close(release)
			states := map[bool]int{}
			for _, result := range results {
				got := c.result(t, result)
				want := initial
				want.EngineRunning = got.EngineRunning
				settingsPostgresWant(t, got, want)
				states[got.EngineRunning]++
			}
			want := initial
			want.EngineRunning = n%2 == 0
			settingsPostgresWant(t, settingsPostgresLoad(t, c.ctx, c.conns[n], id), want)
			// A true starting value yields false, true, false, ... at the
			// statement serialization points. Do not infer order from which
			// goroutine returns first or from client clock timestamps.
			if states[false] != (n+1)/2 || states[true] != n/2 {
				t.Fatalf("toggle RETURNING values do not match serialized parity: %v", states)
			}
		})
	}

	t.Run("explicit_pause_resume_and_authoritative_returning", func(t *testing.T) {
		c := settingsPostgresCase(t, parent, actors, 2)
		id := int64(-72005)
		want := settingsPostgresCustom(id, true)
		settingsPostgresSeed(t, c.ctx, c.conns[0], want)
		for i, update := range []model.SettingUpdate{
			{Field: model.SettingEngineRunning}, {Field: model.SettingEngineRunning},
			{Field: model.SettingBuy, Value: 0.05}, {Field: model.SettingMinScore, Value: 55},
			{Field: model.SettingEngineRunning, Running: true}, {Field: model.SettingEngineRunning, Running: true},
			{Field: model.SettingSlippage, Value: 4}, {Field: model.SettingTip, Value: 0.001},
		} {
			want = settingsPostgresApply(t, want, update)
			got := settingsPostgresUpdate(t, c.ctx, c.conns[i%2], id, update)
			stored := settingsPostgresLoad(t, c.ctx, c.conns[(i+1)%2], id)
			settingsPostgresWant(t, got, want)
			settingsPostgresWant(t, stored, want)
			if !got.UpdatedAt.Equal(stored.UpdatedAt) {
				t.Fatal("RETURNING did not report the stored timestamp")
			}
		}
	})

	t.Run("tenant_isolation_existing_and_absent", func(t *testing.T) {
		c := settingsPostgresCase(t, parent, actors, 3)
		idA, idB := int64(-72006), int64(-72007)
		wantA, wantB := settingsPostgresCustom(idA, false), model.DefaultSettings(idB)
		settingsPostgresSeed(t, c.ctx, c.conns[2], wantA)
		updateA := model.SettingUpdate{Field: model.SettingBuy, Value: 0.05}
		updateB := model.SettingUpdate{Field: model.SettingMinScore, Value: 55}
		ready, release := make(chan struct{}, 2), make(chan struct{})
		start := func(conn *pgxpool.Conn, id int64, update model.SettingUpdate) <-chan settingsPostgresResult {
			return c.start(func() (model.Settings, error) {
				ready <- struct{}{}
				select {
				case <-release:
				case <-c.ctx.Done():
					return model.Settings{}, c.ctx.Err()
				}
				return updateSetting(c.ctx, conn, id, update)
			})
		}
		a, b := start(c.conns[0], idA, updateA), start(c.conns[1], idB, updateB)
		c.signal(t, ready)
		c.signal(t, ready)
		close(release)
		wantA, wantB = settingsPostgresApply(t, wantA, updateA), settingsPostgresApply(t, wantB, updateB)
		settingsPostgresWant(t, c.result(t, a), wantA)
		settingsPostgresWant(t, c.result(t, b), wantB)
		settingsPostgresWant(t, settingsPostgresLoad(t, c.ctx, c.conns[2], idA), wantA)
		settingsPostgresWant(t, settingsPostgresLoad(t, c.ctx, c.conns[2], idB), wantB)
	})

	t.Run("precanceled_existing_and_absent_no_effect", func(t *testing.T) {
		c := settingsPostgresCase(t, parent, actors, 2)
		id, absent := int64(-72008), int64(-72009)
		settingsPostgresSeed(t, c.ctx, c.conns[1], settingsPostgresCustom(id, false))
		before := settingsPostgresLoad(t, c.ctx, c.conns[1], id)
		ctx, cancel := context.WithCancel(c.ctx)
		cancel()
		for _, chatID := range []int64{id, absent} {
			for _, call := range []func() (model.Settings, error){
				func() (model.Settings, error) {
					return updateSetting(ctx, c.conns[0], chatID, model.SettingUpdate{Field: model.SettingEngineToggle})
				},
				func() (model.Settings, error) { return loadSettings(ctx, c.conns[0], chatID) },
				func() (model.Settings, error) {
					return p.UpdateSetting(ctx, chatID, model.SettingUpdate{Field: model.SettingEngineToggle})
				},
				func() (model.Settings, error) { return p.Settings(ctx, chatID) },
			} {
				got, err := call()
				if !errors.Is(err, context.Canceled) || got != (model.Settings{}) {
					t.Fatalf("pre-canceled operation returned usable state: %+v, %v", got, err)
				}
			}
		}
		after := settingsPostgresLoad(t, c.ctx, c.conns[1], id)
		settingsPostgresWant(t, after, before)
		if !after.UpdatedAt.Equal(before.UpdatedAt) {
			t.Fatal("pre-canceled operation changed timestamp")
		}
		var count int
		if err := c.conns[1].QueryRow(c.ctx, `SELECT count(*) FROM settings WHERE chat_id=$1`, absent).Scan(&count); err != nil || count != 0 {
			t.Fatal("pre-canceled operation initialized the absent tenant")
		}
	})

	t.Run("exported_adapter_round_trip", func(t *testing.T) {
		c := settingsPostgresCase(t, parent, actors, 1)
		id := int64(-72010)
		want := settingsPostgresCustom(id, false)
		settingsPostgresSeed(t, c.ctx, c.conns[0], want)
		got, err := p.UpdateSetting(c.ctx, id, model.SettingUpdate{Field: model.SettingMinScore, Value: 55})
		if err != nil {
			t.Fatal("exported settings update failed")
		}
		want.MinScore = 55
		settingsPostgresWant(t, got, want)
		loaded, err := p.Settings(c.ctx, id)
		if err != nil {
			t.Fatal("exported settings load failed")
		}
		stored := settingsPostgresLoad(t, c.ctx, c.conns[0], id)
		settingsPostgresWant(t, loaded, want)
		settingsPostgresWant(t, stored, want)
		if !got.UpdatedAt.Equal(stored.UpdatedAt) || !loaded.UpdatedAt.Equal(stored.UpdatedAt) {
			t.Fatal("exported adapter did not return the persisted timestamp")
		}
	})
}

func settingsPostgresDriverVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range info.Deps {
			if dep.Path == "github.com/jackc/pgx/v5" {
				return dep.Version
			}
		}
	}
	return "unavailable in test build metadata; record go list -m separately"
}

type settingsPostgresRun struct {
	ctx   context.Context
	conns []*pgxpool.Conn
	pids  []uint32
	wg    sync.WaitGroup
}

type settingsPostgresResult struct {
	value model.Settings
	err   error
}

func settingsPostgresCase(t *testing.T, parent context.Context, pool *pgxpool.Pool, n int) *settingsPostgresRun {
	t.Helper()
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	c := &settingsPostgresRun{ctx: ctx}
	t.Cleanup(func() {
		cancel()
		c.wg.Wait()
		for _, conn := range c.conns {
			conn.Release()
		}
	})
	pids := map[uint32]bool{}
	for range n {
		conn, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatal("cannot acquire independent disposable settings connection")
		}
		c.conns = append(c.conns, conn)
		pid := conn.Conn().PgConn().PID()
		if pids[pid] {
			t.Fatal("competing actors unexpectedly share a PostgreSQL connection")
		}
		pids[pid] = true
		c.pids = append(c.pids, pid)
	}
	return c
}

func (c *settingsPostgresRun) begin(t *testing.T, actor int) pgx.Tx {
	t.Helper()
	tx, err := c.conns[actor].BeginTx(c.ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		t.Fatal("cannot begin disposable settings ordering transaction")
	}
	// Register after the run cleanup so a failed assertion rolls back the lock
	// holder before canceling/joining its competing statements and releasing.
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			t.Error("settings ordering transaction rollback failed")
		}
	})
	return tx
}

func (c *settingsPostgresRun) start(call func() (model.Settings, error)) <-chan settingsPostgresResult {
	result := make(chan settingsPostgresResult, 1)
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		value, err := call()
		result <- settingsPostgresResult{value: value, err: err}
	}()
	return result
}

func (c *settingsPostgresRun) signal(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-c.ctx.Done():
		t.Fatal("settings schedule barrier timed out")
	}
}

func (c *settingsPostgresRun) result(t *testing.T, ch <-chan settingsPostgresResult) model.Settings {
	t.Helper()
	select {
	case result := <-ch:
		if result.err != nil {
			t.Fatal("disposable settings actor failed")
		}
		return result.value
	case <-c.ctx.Done():
		t.Fatal("disposable settings actor timed out")
		return model.Settings{}
	}
}

func (c *settingsPostgresRun) awaitBlocked(t *testing.T, observer, actor int) {
	t.Helper()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		var blocked bool
		pid := c.pids[actor]
		if err := c.conns[observer].QueryRow(c.ctx, `SELECT cardinality(pg_blocking_pids($1)) > 0`, int32(pid)).Scan(&blocked); err != nil {
			t.Fatal("cannot observe disposable settings statement lock barrier")
		}
		if blocked {
			return
		}
		// Time only bounds polling; server-observed lock blocking, not a sleep,
		// establishes that the second SQL statement is actually in flight.
		select {
		case <-ticker.C:
		case <-c.ctx.Done():
			t.Fatal("competing settings statement never reached its PostgreSQL lock barrier")
		}
	}
}

func settingsPostgresCustom(id int64, running bool) model.Settings {
	return model.Settings{ChatID: id, EngineRunning: running, AutoBuyAmount: 0.02,
		SlippagePct: 2, JitoTipSOL: 0.0002, MinScore: 99, MaxTokenAgeMin: 7, MinKOLs: 8,
		UpdatedAt: time.Date(2001, 2, 3, 4, 5, 6, 123000000, time.UTC)}
}

func settingsPostgresSeed(t *testing.T, ctx context.Context, db settingsDB, s model.Settings) {
	t.Helper()
	args := append(settingsArgs(s), s.UpdatedAt)
	_, err := db.Exec(ctx, `INSERT INTO settings (chat_id,engine_running,auto_buy_amount,slippage_pct,jito_tip_sol,min_score,max_token_age_min,min_kols,updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (chat_id) DO UPDATE SET engine_running=EXCLUDED.engine_running,auto_buy_amount=EXCLUDED.auto_buy_amount,
		slippage_pct=EXCLUDED.slippage_pct,jito_tip_sol=EXCLUDED.jito_tip_sol,min_score=EXCLUDED.min_score,
		max_token_age_min=EXCLUDED.max_token_age_min,min_kols=EXCLUDED.min_kols,updated_at=EXCLUDED.updated_at`, args...)
	if err != nil {
		t.Fatal("cannot seed synthetic settings row in owned fixture schema")
	}
}

func settingsPostgresLoad(t *testing.T, ctx context.Context, db settingsDB, id int64) model.Settings {
	t.Helper()
	// Read directly: an assertion must never initialize a missing row itself.
	s, err := scanSettings(db.QueryRow(ctx, `SELECT `+settingsProjection+` FROM settings WHERE chat_id=$1`, id), id)
	if err != nil {
		t.Fatal("cannot read stored synthetic settings row")
	}
	return s
}

func settingsPostgresUpdate(t *testing.T, ctx context.Context, db settingsDB, id int64, update model.SettingUpdate) model.Settings {
	t.Helper()
	s, err := updateSetting(ctx, db, id, update)
	if err != nil {
		t.Fatal("disposable settings update failed")
	}
	return s
}

func settingsPostgresApply(t *testing.T, initial model.Settings, updates ...model.SettingUpdate) model.Settings {
	t.Helper()
	for _, update := range updates {
		var err error
		initial, err = update.Apply(initial)
		if err != nil {
			t.Fatal("invalid synthetic settings delta")
		}
	}
	return initial
}

func settingsPostgresWant(t *testing.T, got, want model.Settings) {
	t.Helper()
	if got.UpdatedAt.IsZero() {
		t.Fatal("settings read/RETURNING omitted the database timestamp")
	}
	got.UpdatedAt, want.UpdatedAt = time.Time{}, time.Time{}
	if got != want {
		t.Fatalf("settings = %+v, want %+v", got, want)
	}
}

func settingsPostgresSelected(t *testing.T, s model.Settings, update model.SettingUpdate) {
	t.Helper()
	want := settingsPostgresApply(t, s, update)
	if s != want {
		t.Fatalf("RETURNING omitted committed field %s: %+v", update.Field, s)
	}
}

// This seam gates the result of a real initial SELECT after Scan established a
// miss. The conflicting INSERT, DO NOTHING, and fresh SELECT all execute real
// PostgreSQL statements on two distinct acquired connections.
type settingsPostgresMissDB struct {
	settingsDB
	ctx          context.Context
	missed       chan struct{}
	inserted     <-chan struct{}
	selects      int
	inserts      int
	insertedRows int64
}

func (d *settingsPostgresMissDB) QueryRow(ctx context.Context, query string, args ...any) pgx.Row {
	d.selects++
	row := d.settingsDB.QueryRow(ctx, query, args...)
	if d.selects == 1 {
		return settingsPostgresMissRow{Row: row, db: d}
	}
	return row
}

func (d *settingsPostgresMissDB) Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	d.inserts++
	tag, err := d.settingsDB.Exec(ctx, query, args...)
	d.insertedRows = tag.RowsAffected()
	return tag, err
}

type settingsPostgresMissRow struct {
	pgx.Row
	db *settingsPostgresMissDB
}

func (r settingsPostgresMissRow) Scan(dest ...any) error {
	err := r.Row.Scan(dest...)
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	close(r.db.missed)
	select {
	case <-r.db.inserted:
		return err
	case <-r.db.ctx.Done():
		return r.db.ctx.Err()
	}
}
