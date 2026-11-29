package store

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"nerau/internal/model"
)

func recoveryPtr[T any](v T) *T { return &v }

func recoveryFixture(t *testing.T, side model.Side, state model.OrderState) (*OrderJournal, journalRecoveryRow) {
	t.Helper()
	a, projection := journalFixture(t, side, false)
	a.State = state
	switch state {
	case model.OrderStateIntent:
		a.Prepared = model.OrderPreparation{}
		fallthrough
	case model.OrderStatePrepared, model.OrderStateAbortedNotSent:
		a.SubmissionFenced = false
		a.Evidence = model.OrderEvidence{}
	case model.OrderStateSubmitting, model.OrderStateReconciliationRequired:
		a.Evidence = model.OrderEvidence{}
	}
	if err := a.Validate(); err != nil {
		t.Fatal(err)
	}
	scope, err := journalScope(a.Intent.Identity)
	if err != nil {
		t.Fatal(err)
	}
	j := &OrderJournal{identity: a.Intent.Identity, scope: scope, generation: 7}
	row := journalRecoveryRow{Record: JournalRecord{Revision: 1}, Scope: scope, Token: a.Intent.Token, Side: string(side), State: string(state), Identity: a.Intent.Identity, Fenced: a.SubmissionFenced, Signature: a.Prepared.Signature}
	row.Snapshot, err = json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	row.Projection, err = json.Marshal(projection)
	if err != nil {
		t.Fatal(err)
	}
	if a.Evidence != (model.OrderEvidence{}) {
		row.Record.ObservedAt = time.Date(2026, 11, 21, 1, 0, 0, 0, time.UTC)
	}
	if state == model.OrderStateAccounted {
		row.Record.TradeID = 10
		row.Record.PositionID = 17
	}
	if state != model.OrderStateAccounted && state != model.OrderStateAbortedNotSent {
		recoveryFixtureReservation(t, &row)
	}
	return j, row
}

func recoveryFixtureReservation(t *testing.T, row *journalRecoveryRow) {
	t.Helper()
	var a model.OrderAttempt
	if err := json.Unmarshal(row.Snapshot, &a); err != nil {
		t.Fatal(err)
	}
	i := a.Intent
	row.ReservationScope, row.ReservationToken = recoveryPtr(row.Scope), recoveryPtr(i.Token)
	row.ActiveOrder = recoveryPtr(i.Identity.OrderID)
	if i.Side == model.SideBuy && a.State != model.OrderStateAccounted {
		return
	}
	p := i.Position
	if i.Side == model.SideBuy {
		row.ActiveOrder = nil
		p = model.OrderPosition{ID: row.Record.PositionID, Generation: i.Identity.OrderID, QuantityRaw: a.Evidence.OutputRaw, CostLamports: a.Evidence.SOLDebitLamports}
	}
	row.EntryOrder, row.Generation, row.PositionID = recoveryPtr(p.Generation), recoveryPtr(p.Generation), recoveryPtr(p.ID)
	row.PositionOperator = recoveryPtr(i.Identity.OperatorID)
	row.PositionChain, row.PositionNetwork = recoveryPtr(string(i.Identity.Chain)), recoveryPtr(i.Identity.Network)
	row.PositionGenesis, row.PositionWallet = recoveryPtr(i.Identity.GenesisHash), recoveryPtr(i.Identity.Wallet)
	row.PositionToken, row.PositionGeneration, row.PositionEntry = recoveryPtr(i.Token), recoveryPtr(p.Generation), recoveryPtr(p.Generation)
	row.Quantity, row.Cost, row.Decimals = recoveryPtr(rawOrder(p.QuantityRaw)), recoveryPtr(rawOrder(p.CostLamports)), recoveryPtr(int16(2))
}

func TestRecoveryInventoryStatesAndTerminalSelection(t *testing.T) {
	states := []model.OrderState{model.OrderStateIntent, model.OrderStatePrepared, model.OrderStateSubmitting, model.OrderStateReconciliationRequired, model.OrderStateVerifiedOutcome, model.OrderStateAccounted, model.OrderStateAbortedNotSent}
	for _, state := range states {
		t.Run(string(state), func(t *testing.T) {
			j, row := recoveryFixture(t, model.SideBuy, state)
			item, err := j.recoveryItem(row)
			if err != nil || item.Record.Attempt.State != state {
				t.Fatalf("state readback failed: %v", err)
			}
			c := journalRecoveryCursor{Scope: j.scope, Network: j.identity.Network, Generation: j.generation}
			_, err = recoveryPage(c, []JournalRecoveryItem{item}, 1)
			terminal := state == model.OrderStateAccounted || state == model.OrderStateAbortedNotSent
			if terminal != errors.Is(err, ErrJournalConflict) {
				t.Fatalf("terminal filtering mismatch: %v", err)
			}
			item.Record.ReviewRequired = true
			if _, err := recoveryPage(c, []JournalRecoveryItem{item}, 1); err != nil {
				t.Fatalf("sticky terminal hold disappeared: %v", err)
			}
			if state == model.OrderStateAccounted {
				recoveryFixtureReservation(t, &row)
				item, err = j.recoveryItem(row)
				if err != nil || item.Reservation == nil || item.Reservation.ActiveOrder != "" || item.Reservation.Position.Generation != row.Identity.OrderID {
					t.Fatalf("open accounted position lost reservation: %v", err)
				}
				if _, err := recoveryPage(c, []JournalRecoveryItem{item}, 1); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestRecoveryInventoryRoundTripsVersionedReceiptProfile(t *testing.T) {
	j, row := recoveryFixture(t, model.SideBuy, model.OrderStateVerifiedOutcome)
	var attempt model.OrderAttempt
	if err := json.Unmarshal(row.Snapshot, &attempt); err != nil {
		t.Fatal(err)
	}
	bindStoreReceiptFixture(t, attempt.Intent, attempt.Prepared, &attempt.Evidence)
	row.Snapshot, _ = json.Marshal(attempt)
	item, err := j.recoveryItem(row)
	if err != nil || item.Record.Attempt.Evidence.ReceiptProfile.Version != model.OrderReceiptProfileV1 ||
		item.Record.Attempt.Evidence.ReceiptDigest != attempt.Evidence.ReceiptDigest || item.Record.Attempt.Evidence.ReceiptProfile != attempt.Evidence.ReceiptProfile {
		t.Fatalf("recovery changed or dropped durable receipt profile: %+v %v", item.Record.Attempt.Evidence, err)
	}
	var corrupt model.OrderAttempt
	if err := json.Unmarshal(row.Snapshot, &corrupt); err != nil {
		t.Fatal(err)
	}
	corrupt.Evidence.ReceiptProfile.TipLamports++
	row.Snapshot, _ = json.Marshal(corrupt)
	if _, err := j.recoveryItem(row); !errors.Is(err, ErrJournalConflict) {
		t.Fatalf("recovery accepted receipt substitution: %v", err)
	}
}

func TestRecoveryInventoryPreservesExactSellPosition(t *testing.T) {
	j, row := recoveryFixture(t, model.SideSell, model.OrderStateIntent)
	var a model.OrderAttempt
	if err := json.Unmarshal(row.Snapshot, &a); err != nil {
		t.Fatal(err)
	}
	a.Intent.Bounds.InputRaw = model.OrderAmount(math.MaxUint64)
	a.Intent.Position.QuantityRaw = model.OrderAmount(math.MaxUint64)
	a.Intent.Position.CostLamports = model.OrderAmount(math.MaxUint64 - 1)
	row.Snapshot, _ = json.Marshal(a)
	recoveryFixtureReservation(t, &row)
	item, err := j.recoveryItem(row)
	if err != nil || item.Reservation == nil || item.Reservation.Position != a.Intent.Position || item.Record.Attempt.Intent.Bounds.InputRaw != model.OrderAmount(math.MaxUint64) {
		t.Fatalf("integer position identity changed: %+v %v", item, err)
	}
	for _, raw := range []string{"18446744073709551616", "1.0", "01", "-1", "0"} {
		row.Quantity = recoveryPtr(raw)
		if _, err := j.recoveryItem(row); !errors.Is(err, ErrJournalConflict) {
			t.Fatalf("malformed raw quantity accepted: %q", raw)
		}
	}
}

func TestRecoveryInventoryRejectsMalformedOrForeignRecords(t *testing.T) {
	cases := map[string]func(*journalRecoveryRow){
		"snapshot":          func(r *journalRecoveryRow) { r.Snapshot = []byte(`{"intent":`) },
		"projection":        func(r *journalRecoveryRow) { r.Projection = []byte(`{}`) },
		"scope":             func(r *journalRecoveryRow) { r.Scope += ":other" },
		"network":           func(r *journalRecoveryRow) { r.Identity.Network = "devnet" },
		"wallet":            func(r *journalRecoveryRow) { r.Identity.Wallet = (solana.PublicKey{9}).String() },
		"genesis":           func(r *journalRecoveryRow) { r.Identity.GenesisHash = (solana.Hash{9}).String() },
		"operator":          func(r *journalRecoveryRow) { r.Identity.OperatorID++ },
		"id":                func(r *journalRecoveryRow) { r.Identity.OrderID += ":other" },
		"origin":            func(r *journalRecoveryRow) { r.Identity.OriginID += ":other" },
		"token":             func(r *journalRecoveryRow) { r.Token = (solana.PublicKey{9}).String() },
		"side":              func(r *journalRecoveryRow) { r.Side = "buy" },
		"state":             func(r *journalRecoveryRow) { r.State = "SUBMITTING" },
		"fence":             func(r *journalRecoveryRow) { r.Fenced = true },
		"signature":         func(r *journalRecoveryRow) { r.Signature = "other" },
		"revision":          func(r *journalRecoveryRow) { r.Record.Revision = 0 },
		"trade":             func(r *journalRecoveryRow) { r.Record.TradeID = 1 },
		"observation":       func(r *journalRecoveryRow) { r.Record.ObservedAt = time.Date(2026, 11, 21, 1, 0, 0, 0, time.UTC) },
		"reservation_scope": func(r *journalRecoveryRow) { r.ReservationScope = recoveryPtr("foreign") },
		"reservation_missing": func(r *journalRecoveryRow) {
			r.ReservationScope, r.ReservationToken, r.ActiveOrder, r.EntryOrder, r.Generation, r.PositionID = nil, nil, nil, nil, nil, nil
		},
		"reservation_token":   func(r *journalRecoveryRow) { r.ReservationToken = recoveryPtr("foreign") },
		"active_order":        func(r *journalRecoveryRow) { r.ActiveOrder = recoveryPtr("foreign") },
		"position_missing":    func(r *journalRecoveryRow) { r.Quantity = nil },
		"position_generation": func(r *journalRecoveryRow) { r.PositionGeneration = recoveryPtr("foreign") },
		"position_network":    func(r *journalRecoveryRow) { r.PositionNetwork = recoveryPtr("devnet") },
		"position_wallet":     func(r *journalRecoveryRow) { r.PositionWallet = recoveryPtr((solana.PublicKey{9}).String()) },
		"position_operator":   func(r *journalRecoveryRow) { r.PositionOperator = recoveryPtr(int64(9)) },
		"position_quantity":   func(r *journalRecoveryRow) { r.Quantity = recoveryPtr("999") },
		"position_decimals":   func(r *journalRecoveryRow) { r.Decimals = recoveryPtr(int16(256)) },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			j, row := recoveryFixture(t, model.SideSell, model.OrderStateIntent)
			recoveryFixtureReservation(t, &row)
			change(&row)
			item, err := j.recoveryItem(row)
			if !errors.Is(err, ErrJournalConflict) || !reflect.DeepEqual(item, JournalRecoveryItem{}) {
				t.Fatalf("malformed row yielded usable recovery: %+v %v", item, err)
			}
		})
	}
}

func TestRecoveryInventoryPaginationAndBoundCursors(t *testing.T) {
	j, row := recoveryFixture(t, model.SideBuy, model.OrderStateIntent)
	item, err := j.recoveryItem(row)
	if err != nil {
		t.Fatal(err)
	}
	c, err := j.recoveryCursor("", 1)
	if err != nil {
		t.Fatal(err)
	}
	c.Count, c.Revisions, c.Review, c.Active = 2, "2", true, "order-z"
	first, second := item, item
	first.Record.Attempt.Intent.Identity.OrderID = "order-a"
	second.Record.Attempt.Intent.Identity.OrderID = "order-z"
	page, err := recoveryPage(c, []JournalRecoveryItem{first, second}, 1)
	if err != nil || len(page.Items) != 1 || page.NextCursor == "" || !page.ReviewRequired || page.ActiveBuyOrder != "order-z" || page.OwnerGeneration != 7 || !page.RevalidationRequired || !page.WritersMustBePaused {
		t.Fatalf("bounded page/independent wallet metadata failed: %+v %v", page, err)
	}
	next, err := j.recoveryCursor(page.NextCursor, 1)
	if err != nil || next.After != "order-a" || next.Count != 2 || next.Revisions != "2" {
		t.Fatalf("cursor lost snapshot boundary: %+v %v", next, err)
	}
	last, err := recoveryPage(next, []JournalRecoveryItem{second}, 1)
	if err != nil || last.NextCursor != "" || len(last.Items) != 1 || !last.ReviewRequired {
		t.Fatalf("last page lost completeness/hold: %+v %v", last, err)
	}
	empty, err := recoveryPage(next, nil, 1)
	if err != nil || !empty.ReviewRequired || empty.ActiveBuyOrder != "order-z" {
		t.Fatal("wallet hold disappeared with empty row page")
	}
	for _, change := range []func(*journalRecoveryCursor){
		func(v *journalRecoveryCursor) { v.Scope += ":foreign" },
		func(v *journalRecoveryCursor) { v.Network = "devnet" },
		func(v *journalRecoveryCursor) { v.Generation++ },
		func(v *journalRecoveryCursor) { v.After = "invalid id" },
		func(v *journalRecoveryCursor) { v.Count = 0 },
		func(v *journalRecoveryCursor) { v.Revisions = "01" },
		func(v *journalRecoveryCursor) { v.Active = "invalid id" },
	} {
		bad := next
		change(&bad)
		if _, err := j.recoveryCursor(bad.encode(), 1); !errors.Is(err, ErrJournalConflict) {
			t.Fatal("foreign/stale/malformed cursor accepted")
		}
	}
	for _, text := range []string{"!", page.NextCursor + "=", "e30"} {
		if _, err := j.recoveryCursor(text, 1); err == nil {
			t.Fatal("noncanonical cursor accepted")
		}
	}
	for _, limit := range []int{-1, 0, 251} {
		if page, err := j.RecoveryInventory(context.Background(), "", limit); err == nil || !reflect.DeepEqual(page, JournalRecoveryPage{}) {
			t.Fatal("invalid page bound reached database or returned snapshot")
		}
	}
	if _, err := j.recoveryCursor("", 250); err != nil {
		t.Fatal("maximum finite page size rejected")
	}
	if _, err := recoveryPage(next, []JournalRecoveryItem{first}, 1); err == nil {
		t.Fatal("repeated key accepted")
	}
	if _, err := recoveryPage(c, []JournalRecoveryItem{second, first}, 1); err == nil {
		t.Fatal("unsorted keyset accepted")
	}
	if _, err := recoveryPage(c, []JournalRecoveryItem{first, second, second}, 1); err == nil {
		t.Fatal("oversized page silently truncated")
	}
}

func TestRecoveryInventoryRequiresWalletWideHolds(t *testing.T) {
	for _, tc := range []struct {
		name           string
		buys           int64
		buyOrder       string
		uncertainSells int64
		quarantined    bool
		review         bool
		active         string
		wantConflict   bool
	}{
		{name: "empty inventory"},
		{name: "independent sticky wallet hold", review: true},
		{name: "unresolved buy", buys: 1, buyOrder: "buy", active: "buy"},
		{name: "unresolved buy while held", buys: 1, buyOrder: "buy", active: "buy", review: true},
		{name: "missing buy pointer", buys: 1, buyOrder: "buy", wantConflict: true},
		{name: "wrong buy pointer", buys: 1, buyOrder: "buy", active: "other", wantConflict: true},
		{name: "extra unresolved buy", buys: 2, buyOrder: "buy", active: "buy", wantConflict: true},
		{name: "pointer without unresolved buy", active: "buy", wantConflict: true},
		{name: "missing uncertain sell review", uncertainSells: 1, wantConflict: true},
		{name: "uncertain sell with wallet hold", uncertainSells: 1, review: true},
		{name: "quarantined item beyond current page", quarantined: true, wantConflict: true},
		{name: "quarantined item with wallet hold", quarantined: true, review: true},
		{name: "negative buy count", buys: -1, wantConflict: true},
		{name: "negative sell count", uncertainSells: -1, wantConflict: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateRecoveryHolds(tc.buys, tc.buyOrder, tc.uncertainSells, tc.quarantined, tc.review, tc.active)
			if errors.Is(err, ErrJournalConflict) != tc.wantConflict {
				t.Fatalf("wallet-wide hold validation=%v, want conflict=%v", err, tc.wantConflict)
			}
		})
	}
}

func insertRecoveryIntentWithoutWalletPointer(t *testing.T, ctx context.Context, p *Postgres, j *OrderJournal, i model.OrderIntent, projection OrderProjection) {
	t.Helper()
	a := model.OrderAttempt{Intent: i, State: model.OrderStateIntent}
	if err := a.Validate(); err != nil {
		t.Fatal(err)
	}
	blob, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	projected, err := json.Marshal(projection)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		t.Fatal("owned-schema deliberate missing-pointer fixture transaction failed")
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `INSERT INTO nerau_order_journal(order_id,snapshot,projection) VALUES($1,$2,$3)`, i.Identity.OrderID, blob, projected); err != nil {
		t.Fatal("deliberate missing-pointer fixture journal insertion failed")
	}
	if _, err := tx.Exec(ctx, `INSERT INTO nerau_order_reservations(scope_key,token,active_order_id) VALUES($1,$2,$3)`, j.scope, i.Token, i.Identity.OrderID); err != nil {
		t.Fatal("deliberate missing-pointer fixture reservation insertion failed")
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal("missing-pointer fixture rejected by schema; inventory behavior not exercised")
	}
}

func recoveryIntegrationHolding(t *testing.T, ctx context.Context, j *OrderJournal, i model.OrderIntent, projection OrderProjection, signature byte) JournalRecord {
	t.Helper()
	r, err := j.CreateIntent(ctx, i, projection)
	if err != nil {
		t.Fatal("holding intent failed")
	}
	r = journalAdvanceToEvidence(t, ctx, j, r, signature, false)
	r, err = j.ApplyOutcome(ctx, i.Identity.OrderID, r.Revision)
	if err != nil {
		t.Fatal("holding accounting failed")
	}
	return r
}

func TestRecoveryInventoryPostgresRequiredHolds(t *testing.T) {
	t.Run("committed buy missing reverse wallet pointer", func(t *testing.T) {
		p, ctx := journalIntegrationStore(t, true)
		i, projection := journalIntegrationIntent(t, model.SideBuy, "missing-pointer-buy", 210, 211)
		j, err := p.OpenOrderJournal(ctx, i.Identity)
		if err != nil {
			t.Fatal("owner open failed")
		}
		defer j.Close(ctx)
		insertRecoveryIntentWithoutWalletPointer(t, ctx, p, j, i, projection)
		if _, err := j.Load(ctx, i.Identity.OrderID); err != nil {
			t.Fatal("deliberate missing-pointer fixture is not readable")
		}
		if page, err := j.RecoveryInventory(ctx, "", 1); !errors.Is(err, ErrJournalConflict) || !reflect.DeepEqual(page, JournalRecoveryPage{}) {
			t.Fatal("unresolved buy escaped its missing wallet pointer")
		}
	})
	t.Run("wallet pointer references another unresolved buy", func(t *testing.T) {
		p, ctx := journalIntegrationStore(t, true)
		i, projection := journalIntegrationIntent(t, model.SideBuy, "pointer-first-buy", 212, 213)
		j, err := p.OpenOrderJournal(ctx, i.Identity)
		if err != nil {
			t.Fatal("owner open failed")
		}
		defer j.Close(ctx)
		if _, err := j.CreateIntent(ctx, i, projection); err != nil {
			t.Fatal("first pointer fixture failed")
		}
		second, sp := journalIntegrationIntent(t, model.SideBuy, "pointer-second-buy", 212, 214)
		insertRecoveryIntentWithoutWalletPointer(t, ctx, p, j, second, sp)
		if page, err := j.RecoveryInventory(ctx, "", 1); !errors.Is(err, ErrJournalConflict) || !reflect.DeepEqual(page, JournalRecoveryPage{}) {
			t.Fatal("unresolved buy escaped a wallet pointer belonging to another order")
		}
	})
	t.Run("reconciliation sell missing wallet review flag", func(t *testing.T) {
		p, ctx := journalIntegrationStore(t, true)
		i, projection := journalIntegrationIntent(t, model.SideBuy, "sell-review-entry", 215, 216)
		j, err := p.OpenOrderJournal(ctx, i.Identity)
		if err != nil {
			t.Fatal("owner open failed")
		}
		defer j.Close(ctx)
		holding := recoveryIntegrationHolding(t, ctx, j, i, projection, 217)
		sell, sp := journalIntegrationIntent(t, model.SideSell, "sell-review-missing", 215, 216)
		sell.Bounds.InputRaw = holding.Attempt.Evidence.OutputRaw
		sell.Position = model.OrderPosition{ID: holding.PositionID, Generation: i.Identity.OrderID, QuantityRaw: holding.Attempt.Evidence.OutputRaw, CostLamports: holding.Attempt.Evidence.SOLDebitLamports}
		r, err := j.CreateIntent(ctx, sell, sp)
		if err != nil {
			t.Fatal("sell intent fixture failed")
		}
		r, err = j.Prepare(ctx, sell.Identity.OrderID, r.Revision, journalPreparation(t, sell, 218))
		if err != nil {
			t.Fatal("sell preparation fixture failed")
		}
		if _, _, err := j.FenceBeforeSend(ctx, sell.Identity.OrderID, r.Revision); err != nil {
			t.Fatal("sell fence fixture failed")
		}
		if _, err := p.pool.Exec(ctx, `UPDATE nerau_order_journal SET snapshot=jsonb_set(snapshot,'{state}',to_jsonb('RECONCILIATION_REQUIRED'::text)),revision=revision+1 WHERE order_id=$1`, sell.Identity.OrderID); err != nil {
			t.Fatal("owned-schema deliberate missing-review lifecycle fixture rejected")
		}
		if r, err := j.Load(ctx, sell.Identity.OrderID); err != nil || r.ReviewRequired || r.Attempt.State != model.OrderStateReconciliationRequired {
			t.Fatal("deliberate sell-review fixture did not preserve requested lifecycle")
		}
		if page, err := j.RecoveryInventory(ctx, "", 1); !errors.Is(err, ErrJournalConflict) || !reflect.DeepEqual(page, JournalRecoveryPage{}) {
			t.Fatal("uncertain sell escaped its missing wallet review hold")
		}
	})
	t.Run("quarantined terminal row beyond page and lookahead", func(t *testing.T) {
		p, ctx := journalIntegrationStore(t, true)
		i, _ := journalIntegrationIntent(t, model.SideBuy, "review-a", 220, 221)
		j, err := p.OpenOrderJournal(ctx, i.Identity)
		if err != nil {
			t.Fatal("owner open failed")
		}
		defer j.Close(ctx)
		for n, name := range []string{"review-a", "review-b", "review-z"} {
			i, projection := journalIntegrationIntent(t, model.SideBuy, name, 220, byte(221+n))
			recoveryIntegrationHolding(t, ctx, j, i, projection, byte(225+n))
		}
		if _, err := p.pool.Exec(ctx, `UPDATE nerau_order_journal SET review_required=TRUE,revision=revision+1 WHERE order_id='review-z'`); err != nil {
			t.Fatal("owned-schema deliberate row-only quarantine fixture rejected")
		}
		var before int
		if err := p.pool.QueryRow(ctx, `SELECT COUNT(*) FROM nerau_order_journal WHERE scope_key=$1 AND order_id COLLATE "C"<'review-z' COLLATE "C"`, j.scope).Scan(&before); err != nil || before != 2 {
			t.Fatal("quarantine fixture did not lie beyond page and lookahead")
		}
		if page, err := j.RecoveryInventory(ctx, "", 1); !errors.Is(err, ErrJournalConflict) || !reflect.DeepEqual(page, JournalRecoveryPage{}) {
			t.Fatal("off-page quarantine escaped its missing wallet review hold")
		}
	})
}

func TestRecoveryInventoryPostgresIntegration(t *testing.T) {
	p, ctx := journalIntegrationStore(t, true)
	i, projection := journalIntegrationIntent(t, model.SideBuy, "recovery-a-position", 180, 181)
	j, err := p.OpenOrderJournal(ctx, i.Identity)
	if err != nil {
		t.Fatal("owner open failed")
	}
	t.Cleanup(func() { _ = j.Close(ctx) })
	var holding JournalRecord
	for n := 0; n < 2; n++ {
		intent, projected := journalIntegrationIntent(t, model.SideBuy, "recovery-"+strconv.Itoa(n)+"-position", 180, byte(181+n))
		record, err := j.CreateIntent(ctx, intent, projected)
		if err != nil {
			t.Fatal("position intent failed")
		}
		record = journalAdvanceToEvidence(t, ctx, j, record, byte(190+n), false)
		record, err = j.ApplyOutcome(ctx, intent.Identity.OrderID, record.Revision)
		if err != nil {
			t.Fatal("position accounting failed")
		}
		holding = record
	}
	otherIntent, otherProjection := journalIntegrationIntent(t, model.SideBuy, "recovery-foreign", 200, 201)
	other, err := p.OpenOrderJournal(ctx, otherIntent.Identity)
	if err != nil {
		t.Fatal("foreign owner open failed")
	}
	defer other.Close(ctx)
	if _, err := other.CreateIntent(ctx, otherIntent, otherProjection); err != nil {
		t.Fatal("foreign intent failed")
	}
	i.Identity.OrderID, i.Identity.OriginID = "recovery-aborted", "event:recovery-aborted"
	i.Token = (solana.PublicKey{183}).String()
	aborted, err := j.CreateIntent(ctx, i, projection)
	if err != nil {
		t.Fatal("abort fixture failed")
	}
	if _, err := j.AbortNotSent(ctx, i.Identity.OrderID, aborted.Revision); err != nil {
		t.Fatal("abort failed")
	}
	i.Identity.OrderID, i.Identity.OriginID = "recovery-z-unknown", "event:recovery-z-unknown"
	unknown, err := j.CreateIntent(ctx, i, projection)
	if err != nil {
		t.Fatal("unknown intent failed")
	}
	unknown, err = j.Prepare(ctx, i.Identity.OrderID, unknown.Revision, journalPreparation(t, i, 195))
	if err != nil {
		t.Fatal("unknown preparation failed")
	}
	unknown, _, err = j.FenceBeforeSend(ctx, i.Identity.OrderID, unknown.Revision)
	if err != nil {
		t.Fatal("unknown fence failed")
	}
	first, err := j.RecoveryInventory(ctx, "", 1)
	if err != nil || len(first.Items) != 1 || first.NextCursor == "" {
		t.Fatalf("first recovery page failed: %v", err)
	}
	cursor := ""
	seen := map[string]bool{}
	for {
		page, err := j.RecoveryInventory(ctx, cursor, 1)
		if err != nil || len(page.Items) != 1 || page.ActiveBuyOrder != i.Identity.OrderID {
			t.Fatalf("scoped inventory page failed: %+v %v", page, err)
		}
		id := page.Items[0].Record.Attempt.Intent.Identity.OrderID
		if seen[id] || id == "recovery-foreign" || id == "recovery-aborted" || page.Items[0].Reservation == nil {
			t.Fatal("inventory repeated/leaked/dropped reservation")
		}
		seen[id] = true
		cursor = page.NextCursor
		if cursor == "" {
			break
		}
	}
	if len(seen) != 3 {
		t.Fatal("recovery inventory omitted outstanding order or held position")
	}
	unknown, err = j.RequireReconciliation(ctx, i.Identity.OrderID, unknown.Revision)
	if err != nil {
		t.Fatal("reconciliation fixture failed")
	}
	if page, err := j.RecoveryInventory(ctx, first.NextCursor, 1); !errors.Is(err, ErrJournalStale) || !reflect.DeepEqual(page, JournalRecoveryPage{}) {
		t.Fatal("changed inventory accepted old cursor or returned partial page")
	}
	sell, sp := journalIntegrationIntent(t, model.SideSell, "recovery-review-sell", 180, 182)
	sell.Bounds.InputRaw = holding.Attempt.Evidence.OutputRaw
	sell.Position = model.OrderPosition{ID: holding.PositionID, Generation: holding.Attempt.Intent.Identity.OrderID, QuantityRaw: holding.Attempt.Evidence.OutputRaw, CostLamports: holding.Attempt.Evidence.SOLDebitLamports}
	sr, err := j.CreateIntent(ctx, sell, sp)
	if err != nil {
		t.Fatal("held position sell fixture failed")
	}
	sr, err = j.Prepare(ctx, sell.Identity.OrderID, sr.Revision, journalPreparation(t, sell, 196))
	if err != nil {
		t.Fatal("sell preparation failed")
	}
	sr, _, err = j.FenceBeforeSend(ctx, sell.Identity.OrderID, sr.Revision)
	if err != nil {
		t.Fatal("sell fence failed")
	}
	if _, err := j.RequireReconciliation(ctx, sell.Identity.OrderID, sr.Revision); err != nil {
		t.Fatal("sticky review fixture failed")
	}
	held, err := j.RecoveryInventory(ctx, "", 1)
	if err != nil || !held.ReviewRequired {
		t.Fatal("wallet review hold missing")
	}
	generation := held.OwnerGeneration
	if err := j.Close(ctx); err != nil {
		t.Fatal("owner close failed")
	}
	j, err = p.OpenOrderJournal(ctx, i.Identity)
	if err != nil {
		t.Fatal("owner reopen failed")
	}
	if _, err := j.RecoveryInventory(ctx, held.NextCursor, 1); !errors.Is(err, ErrJournalConflict) {
		t.Fatal("previous owner cursor accepted")
	}
	reopened, err := j.RecoveryInventory(ctx, "", 250)
	if err != nil || !reopened.ReviewRequired || reopened.OwnerGeneration <= generation || len(reopened.Items) != 3 || reopened.NextCursor != "" || reopened.ActiveBuyOrder != i.Identity.OrderID {
		t.Fatalf("reopened inventory lost ownership/hold/records: %+v %v", reopened, err)
	}
}

func journalDecodeRecoveryRow(t *testing.T, fixture journalDecodeCase) (*OrderJournal, journalRecoveryRow) {
	t.Helper()
	a := fixture.ExpectedAttempt
	scope, err := journalScope(a.Intent.Identity)
	if err != nil {
		t.Fatal(err)
	}
	j := &OrderJournal{identity: a.Intent.Identity, scope: scope, generation: 7}
	row := journalRecoveryRow{Record: JournalRecord{Revision: 1}, Scope: scope, Token: a.Intent.Token, Side: string(a.Intent.Side), State: string(a.State), Identity: a.Intent.Identity, Fenced: a.SubmissionFenced, Signature: a.Prepared.Signature}
	if a.Evidence != (model.OrderEvidence{}) {
		row.Record.ObservedAt = time.Date(2026, 11, 21, 1, 0, 0, 0, time.UTC)
	}
	if a.State == model.OrderStateAccounted {
		row.Record.TradeID, row.Record.PositionID = 10, 17
	}
	row.Snapshot, err = json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	if a.State != model.OrderStateAccounted && a.State != model.OrderStateAbortedNotSent {
		recoveryFixtureReservation(t, &row)
	}
	row.Snapshot = append([]byte(nil), fixture.Snapshot...)
	row.Projection = append([]byte(nil), fixture.Projection...)
	return j, row
}

func TestJournalRecoveryStrictDecode(t *testing.T) {
	for _, fixture := range journalDecodeCases(t) {
		t.Run(fixture.Name, func(t *testing.T) {
			j, row := journalDecodeRecoveryRow(t, fixture)
			item, err := j.recoveryItem(row)
			if fixture.WantConflict {
				if !errors.Is(err, ErrJournalConflict) || !reflect.DeepEqual(item, JournalRecoveryItem{}) {
					t.Fatal("recovery decode published a malformed item")
				}
			} else {
				want := row.Record
				want.Attempt = fixture.ExpectedAttempt
				want.Projection = fixture.ExpectedProjection
				if err != nil || !reflect.DeepEqual(item.Record, want) {
					t.Fatalf("recovery record changed: %v", err)
				}
				if row.ReservationScope != nil {
					if item.Reservation == nil || item.Reservation.Token != fixture.ExpectedAttempt.Intent.Token || item.Reservation.ActiveOrder != fixture.ExpectedAttempt.Intent.Identity.OrderID {
						t.Fatal("recovery reservation identity changed")
					}
					if fixture.ExpectedAttempt.Intent.Side == model.SideSell && item.Reservation.Position != fixture.ExpectedAttempt.Intent.Position {
						t.Fatal("recovery exact sell position changed")
					}
				} else if item.Reservation != nil {
					t.Fatal("recovery fabricated a reservation")
				}
			}
		})
	}
}

// Only the real row-loop's four operations are available; no connection can be reached.
type journalDecodeRows struct {
	pgx.Rows
	t              *testing.T
	rows           []journalRecoveryRow
	index          int
	scanFailure    int
	iterationError error
	closes         int
}

func (rows *journalDecodeRows) Close()     { rows.closes++ }
func (rows *journalDecodeRows) Next() bool { rows.index++; return rows.index < len(rows.rows) }
func (rows *journalDecodeRows) Err() error { return rows.iterationError }
func (rows *journalDecodeRows) Scan(dest ...any) error {
	if rows.index == rows.scanFailure {
		return pgx.ErrNoRows
	}
	if rows.index < 0 || rows.index >= len(rows.rows) {
		rows.t.Fatal("Scan outside row lifetime")
	}
	row := rows.rows[rows.index]
	var at *time.Time
	if !row.Record.ObservedAt.IsZero() {
		observed := row.Record.ObservedAt
		at = &observed
	}
	values := []any{row.Snapshot, row.Projection, row.Record.Revision, row.Record.TradeID, row.Record.PositionID, at, row.Record.ReviewRequired,
		row.Identity.OrderID, row.Scope, row.Identity.Chain, row.Identity.Network, row.Identity.GenesisHash, row.Identity.Wallet, row.Identity.OperatorID, row.Identity.OriginID, row.Token, row.Side, row.State, row.Fenced, row.Signature,
		row.ReservationScope, row.ReservationToken, row.ActiveOrder, row.EntryOrder, row.Generation, row.PositionID,
		row.PositionOperator, row.PositionChain, row.PositionNetwork, row.PositionGenesis, row.PositionWallet, row.PositionToken, row.PositionGeneration, row.PositionEntry, row.Quantity, row.Cost, row.Decimals}
	if len(dest) != len(values) {
		rows.t.Fatal("row scan column membership changed")
	}
	for i, value := range values {
		pointer := reflect.ValueOf(dest[i])
		source := reflect.ValueOf(value)
		if pointer.Kind() != reflect.Pointer || !pointer.Elem().CanSet() || !source.Type().AssignableTo(pointer.Elem().Type()) {
			rows.t.Fatalf("row scan type changed at column %d", i)
		}
		pointer.Elem().Set(source)
	}
	return nil
}

func TestJournalRecoveryRowsWithholdsPartial(t *testing.T) {
	fixture := journalDecodeCases(t)[0]
	j, first := journalDecodeRecoveryRow(t, fixture)
	secondFixture := fixture
	secondFixture.ExpectedAttempt.Intent.Identity.OrderID = "journal-fixture:2"
	var err error
	secondFixture.Snapshot, err = json.Marshal(secondFixture.ExpectedAttempt)
	if err != nil {
		t.Fatal(err)
	}
	_, second := journalDecodeRecoveryRow(t, secondFixture)
	second.Record.Revision = 2
	for _, name := range []string{"empty", "two_valid_ordered", "invalid_second_snapshot", "invalid_second_projection", "second_scan_error", "iteration_error_after_first", "review_mismatch_after_first"} {
		t.Run(name, func(t *testing.T) {
			rows := &journalDecodeRows{t: t, rows: []journalRecoveryRow{first, second}, index: -1, scanFailure: -1}
			wantCount := 0
			var wantError error
			switch name {
			case "empty":
				rows.rows = nil
			case "two_valid_ordered":
				wantCount = 2
			case "invalid_second_snapshot":
				rows.rows[1].Snapshot = []byte(`{}`)
				wantError = ErrJournalConflict
			case "invalid_second_projection":
				rows.rows[1].Projection = []byte(`{}`)
				wantError = ErrJournalConflict
			case "second_scan_error":
				rows.scanFailure = 1
				wantError = ErrJournalNotFound
			case "iteration_error_after_first":
				rows.rows = rows.rows[:1]
				rows.iterationError = &pgconn.PgError{Code: "23514"}
				wantError = ErrJournalConflict
			case "review_mismatch_after_first":
				rows.rows[1].Record.ReviewRequired = true
				wantError = ErrJournalConflict
			}
			items, err := j.readRecoveryItems(rows, false)
			if wantError != nil {
				if !errors.Is(err, wantError) || items != nil {
					t.Fatal("failed row loop returned a valid prefix or wrong error")
				}
			} else {
				if err != nil || items == nil || len(items) != wantCount {
					t.Fatalf("valid row loop changed: %v", err)
				}
				if wantCount == 2 {
					for i, want := range []journalDecodeCase{fixture, secondFixture} {
						expected := rows.rows[i].Record
						expected.Attempt = want.ExpectedAttempt
						expected.Projection = want.ExpectedProjection
						reservation := &JournalRecoveryReservation{Token: want.ExpectedAttempt.Intent.Token, ActiveOrder: want.ExpectedAttempt.Intent.Identity.OrderID}
						if !reflect.DeepEqual(items[i], JournalRecoveryItem{Record: expected, Reservation: reservation}) {
							t.Fatal("valid row order or metadata changed")
						}
					}
				}
			}
			if rows.closes != 0 {
				t.Fatal("row helper took caller Close ownership")
			}
			rows.Close()
			if rows.closes != 1 {
				t.Fatal("caller could not close rows")
			}
		})
	}
}
