package store

import (
	"context"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"nerau/internal/model"
)

type settingsTestRow struct {
	value model.Settings
	err   error
}

func (r settingsTestRow) Scan(dest ...any) error {
	if len(dest) != 8 {
		return fmt.Errorf("expected eight result columns, got %d", len(dest))
	}
	*dest[0].(*bool) = r.value.EngineRunning
	*dest[1].(*float64) = r.value.AutoBuyAmount
	*dest[2].(*float64) = r.value.SlippagePct
	*dest[3].(*float64) = r.value.JitoTipSOL
	*dest[4].(*int) = r.value.MinScore
	*dest[5].(*int) = r.value.MaxTokenAgeMin
	*dest[6].(*int) = r.value.MinKOLs
	*dest[7].(*time.Time) = r.value.UpdatedAt
	return r.err
}

type settingsTestCall struct {
	method, query string
	args          []any
}

type settingsTestDB struct {
	mu      sync.Mutex
	calls   []settingsTestCall
	queryFn func(context.Context, string, ...any) pgx.Row
	execFn  func(context.Context, string, ...any) (pgconn.CommandTag, error)
}

func (d *settingsTestDB) QueryRow(ctx context.Context, query string, args ...any) pgx.Row {
	d.record("query", query, args)
	if d.queryFn == nil {
		return settingsTestRow{err: errors.New("unexpected query")}
	}
	return d.queryFn(ctx, query, args...)
}

func (d *settingsTestDB) Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	d.record("exec", query, args)
	if d.execFn == nil {
		return pgconn.CommandTag{}, errors.New("unexpected exec")
	}
	return d.execFn(ctx, query, args...)
}

func (d *settingsTestDB) record(method, query string, args []any) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.calls = append(d.calls, settingsTestCall{method: method, query: query, args: append([]any(nil), args...)})
}

func (d *settingsTestDB) snapshot() []settingsTestCall {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]settingsTestCall(nil), d.calls...)
}

func settingsTestValue() model.Settings {
	return model.Settings{ChatID: 42, EngineRunning: false, AutoBuyAmount: 0.02,
		SlippagePct: 2, JitoTipSOL: 0.0002, MinScore: 99, MaxTokenAgeMin: 7,
		MinKOLs: 8, UpdatedAt: time.Unix(123, 0)}
}

func settingsConflictAssignment(query string) string {
	_, tail, ok := strings.Cut(query, ` ON CONFLICT (chat_id) DO UPDATE SET `)
	if !ok {
		return ""
	}
	assignment, _, ok := strings.Cut(tail, `, updated_at = NOW() RETURNING `)
	if !ok {
		return ""
	}
	return assignment
}

func TestSettingsUpdateUsesOneSelectedParameterizedAssignment(t *testing.T) {
	for _, tc := range []struct {
		name, assignment string
		update           model.SettingUpdate
		args             []any
	}{
		{"buy", `auto_buy_amount = EXCLUDED.auto_buy_amount`, model.SettingUpdate{Field: model.SettingBuy, Value: 0.05}, []any{int64(42), true, 0.05, float64(5), 0.005, 85, 1440, 3}},
		{"slip", `slippage_pct = EXCLUDED.slippage_pct`, model.SettingUpdate{Field: model.SettingSlippage, Value: 2}, []any{int64(42), true, 0.1, float64(2), 0.005, 85, 1440, 3}},
		{"tip", `jito_tip_sol = EXCLUDED.jito_tip_sol`, model.SettingUpdate{Field: model.SettingTip, Value: 0.001}, []any{int64(42), true, 0.1, float64(5), 0.001, 85, 1440, 3}},
		{"score", `min_score = EXCLUDED.min_score`, model.SettingUpdate{Field: model.SettingMinScore, Value: 55}, []any{int64(42), true, 0.1, float64(5), 0.005, 55, 1440, 3}},
		{"pause", `engine_running = EXCLUDED.engine_running`, model.SettingUpdate{Field: model.SettingEngineRunning}, []any{int64(42), false, 0.1, float64(5), 0.005, 85, 1440, 3}},
		{"resume", `engine_running = EXCLUDED.engine_running`, model.SettingUpdate{Field: model.SettingEngineRunning, Running: true}, []any{int64(42), true, 0.1, float64(5), 0.005, 85, 1440, 3}},
		{"toggle", `engine_running = NOT settings.engine_running`, model.SettingUpdate{Field: model.SettingEngineToggle}, []any{int64(42), false, 0.1, float64(5), 0.005, 85, 1440, 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := settingsTestValue()
			db := &settingsTestDB{queryFn: func(context.Context, string, ...any) pgx.Row { return settingsTestRow{value: want} }}
			got, err := updateSetting(context.Background(), db, 42, tc.update)
			if err != nil || got != want {
				t.Fatalf("UpdateSetting = %+v, %v; want authoritative row %+v", got, err, want)
			}
			calls := db.snapshot()
			if len(calls) != 1 || calls[0].method != "query" || !reflect.DeepEqual(calls[0].args, tc.args) {
				t.Fatalf("expected one parameterized update: %+v", calls)
			}
			if assignment := settingsConflictAssignment(calls[0].query); assignment != tc.assignment {
				t.Fatalf("conflict updates %q, want only %q", assignment, tc.assignment)
			}
			if !strings.HasPrefix(calls[0].query, "INSERT INTO settings ") || !strings.Contains(calls[0].query, "VALUES ($1,$2,$3,$4,$5,$6,$7,$8,NOW())") || !strings.HasSuffix(calls[0].query, settingsProjection) {
				t.Fatalf("unexpected statement shape: %s", calls[0].query)
			}
		})
	}
}

func TestSettingsUpdateValidationBeforeDatabaseCalls(t *testing.T) {
	for _, u := range []model.SettingUpdate{
		{}, {Field: "buy = 0; --", Value: 1}, {Field: model.SettingMinScore, Value: 90.5},
		{Field: model.SettingBuy, Value: math.NaN()}, {Field: model.SettingEngineToggle, Running: true},
	} {
		db := &settingsTestDB{}
		got, err := updateSetting(context.Background(), db, 42, u)
		if err == nil || got != (model.Settings{}) || len(db.snapshot()) != 0 {
			t.Fatalf("invalid update touched storage: %+v, %v, calls=%+v", got, err, db.snapshot())
		}
	}
}

func TestSettingsUpdateScanFailureReturnsNoUsableRow(t *testing.T) {
	failure := errors.New("synthetic scan failure after partial assignment")
	db := &settingsTestDB{queryFn: func(context.Context, string, ...any) pgx.Row {
		return settingsTestRow{value: settingsTestValue(), err: failure}
	}}
	got, err := updateSetting(context.Background(), db, 42, model.SettingUpdate{Field: model.SettingBuy, Value: 0.05})
	if !errors.Is(err, failure) || got != (model.Settings{}) || len(db.snapshot()) != 1 {
		t.Fatalf("failed scan returned success state: %+v, %v", got, err)
	}
}

func TestSettingsToggleCommittedBeforeScanErrorIsNotRetried(t *testing.T) {
	state := settingsTestValue()
	initial := state
	failure := errors.New("synthetic response lost after commit")
	db := &settingsTestDB{queryFn: func(_ context.Context, query string, _ ...any) pgx.Row {
		if settingsConflictAssignment(query) != `engine_running = NOT settings.engine_running` {
			t.Fatalf("unexpected toggle statement: %s", query)
		}
		state.EngineRunning = !state.EngineRunning
		return settingsTestRow{value: state, err: failure}
	}}
	got, err := updateSetting(context.Background(), db, 42, model.SettingUpdate{Field: model.SettingEngineToggle})
	want := initial
	want.EngineRunning = !initial.EngineRunning
	if !errors.Is(err, failure) || got != (model.Settings{}) || state != want || len(db.snapshot()) != 1 {
		t.Fatalf("uncertain toggle retried or returned success: got=%+v err=%v stored=%+v calls=%+v", got, err, state, db.snapshot())
	}
}

func TestOperatorLookupOnlySelectsExistingRow(t *testing.T) {
	const expectedSQL = "SELECT engine_running, auto_buy_amount, slippage_pct, jito_tip_sol, min_score, max_token_age_min, min_kols, updated_at FROM settings WHERE chat_id = $1"
	for _, tc := range []struct {
		name string
		err  error
	}{
		{"existing", nil}, {"missing", pgx.ErrNoRows}, {"partial", errors.New("partial scan")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			row := settingsTestValue()
			db := &settingsTestDB{queryFn: func(context.Context, string, ...any) pgx.Row {
				return settingsTestRow{value: row, err: tc.err}
			}}
			got, err := lookupSettings(t.Context(), db, 42)
			want := row
			if tc.err != nil {
				want = model.Settings{}
			}
			if !errors.Is(err, tc.err) || got != want {
				t.Fatalf("lookup returned %+v, %v", got, err)
			}
			calls := db.snapshot()
			if len(calls) != 1 || calls[0].method != "query" || strings.Join(strings.Fields(calls[0].query), " ") != expectedSQL || !reflect.DeepEqual(calls[0].args, []any{int64(42)}) {
				t.Fatalf("expected one operator SELECT, got %+v", calls)
			}
		})
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	db := &settingsTestDB{}
	if got, err := lookupSettings(ctx, db, 42); got != (model.Settings{}) || !errors.Is(err, context.Canceled) || len(db.snapshot()) != 0 {
		t.Fatalf("canceled lookup returned %+v, %v with %d calls", got, err, len(db.snapshot()))
	}
	for _, pg := range []*Postgres{nil, {}} {
		if got, err := pg.LookupSettings(t.Context(), 42); got != (model.Settings{}) || !errors.Is(err, model.ErrUnavailable) {
			t.Fatalf("unconfigured lookup returned %+v, %v", got, err)
		}
	}
}

func TestSettingsFreshInitializationReturnsReadback(t *testing.T) {
	want := model.DefaultSettings(42)
	want.UpdatedAt = time.Unix(456, 0)
	reads := 0
	db := &settingsTestDB{
		queryFn: func(context.Context, string, ...any) pgx.Row {
			reads++
			if reads == 1 {
				return settingsTestRow{err: pgx.ErrNoRows}
			}
			return settingsTestRow{value: want}
		},
		execFn: func(context.Context, string, ...any) (pgconn.CommandTag, error) {
			return pgconn.NewCommandTag("INSERT 0 1"), nil
		},
	}
	got, err := loadSettings(context.Background(), db, 42)
	if err != nil || got != want || len(db.snapshot()) != 3 {
		t.Fatalf("fresh initialization did not return stored timestamp: %+v, %v", got, err)
	}
}

func TestSettingsLoadExistingNeverInitializes(t *testing.T) {
	want := settingsTestValue()
	db := &settingsTestDB{queryFn: func(context.Context, string, ...any) pgx.Row { return settingsTestRow{value: want} }}
	got, err := loadSettings(context.Background(), db, 42)
	if err != nil || got != want {
		t.Fatalf("Settings = %+v, %v; want %+v", got, err, want)
	}
	if calls := db.snapshot(); len(calls) != 1 || calls[0].method != "query" || !reflect.DeepEqual(calls[0].args, []any{int64(42)}) {
		t.Fatalf("existing row path = %+v", calls)
	}
}

func TestSettingsInitializationConflictPreservesConcurrentWinner(t *testing.T) {
	want := settingsTestValue()
	want.MinScore = 55
	reads := 0
	db := &settingsTestDB{}
	db.queryFn = func(context.Context, string, ...any) pgx.Row {
		reads++
		if reads == 1 {
			return settingsTestRow{err: pgx.ErrNoRows}
		}
		return settingsTestRow{value: want}
	}
	db.execFn = func(_ context.Context, query string, args ...any) (pgconn.CommandTag, error) {
		if !strings.HasSuffix(query, ` ON CONFLICT (chat_id) DO NOTHING`) || strings.Contains(query, "DO UPDATE") {
			t.Errorf("initializer can overwrite a concurrent row: %s", query)
		}
		wantArgs := []any{int64(42), true, 0.1, float64(5), 0.005, 85, 1440, 3}
		if !reflect.DeepEqual(args, wantArgs) {
			t.Errorf("initializer args = %v, want %v", args, wantArgs)
		}
		return pgconn.NewCommandTag("INSERT 0 0"), nil
	}
	got, err := loadSettings(context.Background(), db, 42)
	if err != nil || got != want || got.EngineRunning || got.MinScore != 55 {
		t.Fatalf("initializer hid concurrent winner: %+v, %v", got, err)
	}
	calls := db.snapshot()
	if len(calls) != 3 || calls[0].method != "query" || calls[1].method != "exec" || calls[2].method != "query" || calls[0].query != calls[2].query {
		t.Fatalf("expected SELECT, conflict-safe INSERT, fresh SELECT: %+v", calls)
	}
}

func TestSettingsLoadFailuresNeverReturnDefaultsOrSuccess(t *testing.T) {
	for _, phase := range []string{"initial read", "initialize", "readback"} {
		t.Run(phase, func(t *testing.T) {
			failure := errors.New("synthetic " + phase + " refusal")
			reads := 0
			db := &settingsTestDB{}
			db.queryFn = func(context.Context, string, ...any) pgx.Row {
				reads++
				if phase == "initial read" || reads > 1 {
					return settingsTestRow{value: settingsTestValue(), err: failure}
				}
				return settingsTestRow{err: pgx.ErrNoRows}
			}
			db.execFn = func(context.Context, string, ...any) (pgconn.CommandTag, error) {
				if phase == "initialize" {
					return pgconn.CommandTag{}, failure
				}
				return pgconn.NewCommandTag("INSERT 0 1"), nil
			}
			got, err := loadSettings(context.Background(), db, 42)
			if !errors.Is(err, failure) || got != (model.Settings{}) {
				t.Fatalf("failed %s returned %+v, %v", phase, got, err)
			}
			wantCalls := map[string]int{"initial read": 1, "initialize": 2, "readback": 3}[phase]
			if len(db.snapshot()) != wantCalls {
				t.Fatalf("failed %s made %d calls, want %d", phase, len(db.snapshot()), wantCalls)
			}
		})
	}
}

func TestSettingsCanceledContextNeverCallsDatabase(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	db := &settingsTestDB{}
	if got, err := loadSettings(ctx, db, 42); !errors.Is(err, context.Canceled) || got != (model.Settings{}) {
		t.Fatalf("canceled load = %+v, %v", got, err)
	}
	if got, err := updateSetting(ctx, db, 42, model.SettingUpdate{Field: model.SettingEngineRunning}); !errors.Is(err, context.Canceled) || got != (model.Settings{}) {
		t.Fatalf("canceled update = %+v, %v", got, err)
	}
	if len(db.snapshot()) != 0 {
		t.Fatalf("canceled operation reached database: %+v", db.snapshot())
	}
}

func TestSettingsUnconfiguredStorageFailsClosed(t *testing.T) {
	for _, p := range []*Postgres{nil, {}} {
		if got, err := p.Settings(context.Background(), 42); err == nil || got != (model.Settings{}) {
			t.Fatalf("unconfigured Settings = %+v, %v", got, err)
		}
		if got, err := p.UpdateSetting(context.Background(), 42, model.SettingUpdate{Field: model.SettingEngineRunning}); err == nil || got != (model.Settings{}) {
			t.Fatalf("unconfigured UpdateSetting = %+v, %v", got, err)
		}
	}
}

func TestSettingsCancellationBetweenInitializationStatementsStopsFurtherCalls(t *testing.T) {
	for _, cancelAfterInsert := range []bool{false, true} {
		t.Run(fmt.Sprint(cancelAfterInsert), func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			db := &settingsTestDB{}
			db.queryFn = func(context.Context, string, ...any) pgx.Row {
				if !cancelAfterInsert {
					cancel()
				}
				return settingsTestRow{err: pgx.ErrNoRows}
			}
			db.execFn = func(context.Context, string, ...any) (pgconn.CommandTag, error) {
				cancel()
				return pgconn.NewCommandTag("INSERT 0 1"), nil
			}
			got, err := loadSettings(ctx, db, 42)
			if !errors.Is(err, context.Canceled) || got != (model.Settings{}) {
				t.Fatalf("canceled initialization returned %+v, %v", got, err)
			}
			wantCalls := 1
			if cancelAfterInsert {
				wantCalls++
			}
			if len(db.snapshot()) != wantCalls {
				t.Fatalf("continued after cancellation: %+v", db.snapshot())
			}
		})
	}
}

func TestSettingsAtomicStatementOracleTogglesLatestRow(t *testing.T) {
	state := settingsTestValue()
	state.EngineRunning = true
	var stateMu sync.Mutex
	ready, start := make(chan struct{}, 2), make(chan struct{})
	db := &settingsTestDB{}
	db.queryFn = func(ctx context.Context, query string, _ ...any) pgx.Row {
		if assignment := settingsConflictAssignment(query); assignment != `engine_running = NOT settings.engine_running` {
			return settingsTestRow{err: fmt.Errorf("toggle used snapshot expression %q", assignment)}
		}
		ready <- struct{}{}
		select {
		case <-start:
		case <-ctx.Done():
			return settingsTestRow{err: ctx.Err()}
		}
		stateMu.Lock()
		defer stateMu.Unlock()
		state.EngineRunning = !state.EngineRunning
		return settingsTestRow{value: state}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	results := make(chan settingsTestRow, 2)
	for i := 0; i < 2; i++ {
		go func() {
			s, err := updateSetting(ctx, db, 42, model.SettingUpdate{Field: model.SettingEngineToggle})
			results <- settingsTestRow{value: s, err: err}
		}()
	}
	for i := 0; i < 2; i++ {
		select {
		case <-ready:
		case <-ctx.Done():
			t.Fatal("toggle statements did not reach gate")
		}
	}
	close(start)
	states := map[bool]int{}
	for i := 0; i < 2; i++ {
		select {
		case result := <-results:
			if result.err != nil {
				t.Fatal(result.err)
			}
			states[result.value.EngineRunning]++
		case <-ctx.Done():
			t.Fatal("toggle statement did not finish")
		}
	}
	stateMu.Lock()
	defer stateMu.Unlock()
	if !state.EngineRunning || states[false] != 1 || states[true] != 1 || len(db.snapshot()) != 2 {
		t.Fatalf("toggles did not serialize against current value: state=%+v results=%v", state, states)
	}
}

func TestSettingsAtomicStatementOracleKeepsConcurrentPauseAndScore(t *testing.T) {
	state := settingsTestValue()
	state.EngineRunning = true
	var stateMu sync.Mutex
	buyEntered, releaseBuy := make(chan struct{}), make(chan struct{})
	db := &settingsTestDB{}
	db.queryFn = func(ctx context.Context, query string, args ...any) pgx.Row {
		assignment := settingsConflictAssignment(query)
		if assignment == `auto_buy_amount = EXCLUDED.auto_buy_amount` {
			close(buyEntered)
			select {
			case <-releaseBuy:
			case <-ctx.Done():
				return settingsTestRow{err: ctx.Err()}
			}
		}
		stateMu.Lock()
		defer stateMu.Unlock()
		switch assignment {
		case `auto_buy_amount = EXCLUDED.auto_buy_amount`:
			state.AutoBuyAmount = args[2].(float64)
		case `engine_running = EXCLUDED.engine_running`:
			state.EngineRunning = args[1].(bool)
		case `min_score = EXCLUDED.min_score`:
			state.MinScore = args[5].(int)
		default:
			return settingsTestRow{err: fmt.Errorf("unexpected atomic assignment %q", assignment)}
		}
		return settingsTestRow{value: state}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	buyResult := make(chan error, 1)
	go func() {
		_, err := updateSetting(ctx, db, 42, model.SettingUpdate{Field: model.SettingBuy, Value: 0.05})
		buyResult <- err
	}()
	select {
	case <-buyEntered:
	case <-ctx.Done():
		t.Fatal("buy statement did not reach gate")
	}
	for _, u := range []model.SettingUpdate{{Field: model.SettingEngineRunning}, {Field: model.SettingMinScore, Value: 55}} {
		if _, err := updateSetting(ctx, db, 42, u); err != nil {
			t.Fatal(err)
		}
	}
	close(releaseBuy)
	select {
	case err := <-buyResult:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("buy statement did not finish")
	}
	stateMu.Lock()
	defer stateMu.Unlock()
	if state.EngineRunning || state.MinScore != 55 || state.AutoBuyAmount != 0.05 || state.MaxTokenAgeMin != 7 || state.MinKOLs != 8 {
		t.Fatalf("unrelated update overwrote committed values: %+v", state)
	}
	if len(db.snapshot()) != 3 {
		t.Fatalf("expected three atomic statements, got %+v", db.snapshot())
	}
}
