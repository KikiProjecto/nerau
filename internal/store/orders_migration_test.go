package store

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"

	"nerau/internal/model"
)

func journalVerifyExact(t *testing.T, ctx context.Context, j *OrderJournal, r JournalRecord, signature byte, output, debit, credit model.OrderAmount) JournalRecord {
	t.Helper()
	var err error
	r, err = j.Prepare(ctx, r.Attempt.Intent.Identity.OrderID, r.Revision, journalPreparation(t, r.Attempt.Intent, signature))
	if err != nil {
		t.Fatal(err)
	}
	r, decision, err := j.FenceBeforeSend(ctx, r.Attempt.Intent.Identity.OrderID, r.Revision)
	if err != nil || decision != FenceRecorded {
		t.Fatal("exact fixture fence failed", err)
	}
	e := journalEvidence(t, r, false)
	e.InputRaw, e.OutputRaw, e.SOLDebitLamports, e.SOLCreditLamports = r.Attempt.Intent.Bounds.InputRaw, output, debit, credit
	bindStoreReceiptFixture(t, r.Attempt.Intent, r.Attempt.Prepared, &e)
	r, err = j.RecordEvidence(ctx, r.Attempt.Intent.Identity.OrderID, r.Revision, e, time.Now().UTC().Truncate(time.Microsecond))
	if err != nil {
		t.Fatal("exact fixture evidence failed", err)
	}
	r, err = j.ApplyOutcome(ctx, r.Attempt.Intent.Identity.OrderID, r.Revision)
	if err != nil {
		t.Fatal("exact fixture accounting failed", err)
	}
	return r
}

func TestJournalPostgresExactIntegerRoundTrip(t *testing.T) {
	p, ctx := journalIntegrationStore(t, true)
	i, projection := journalIntegrationIntent(t, model.SideBuy, "exact-integer-buy", 127, 128)
	const input model.OrderAmount = 9007199254740993
	const quantity model.OrderAmount = 9007199254740995
	i.Bounds.InputRaw, i.Bounds.MinOutputRaw, i.Bounds.MaxSOLDebitLamports = input, quantity, input+i.Bounds.MaxFeeLamports
	j, err := p.OpenOrderJournal(ctx, i.Identity)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close(ctx)
	r, err := j.CreateIntent(ctx, i, projection)
	if err != nil {
		t.Fatal(err)
	}
	buy := journalVerifyExact(t, ctx, j, r, 129, quantity, input+100, 0)
	var rawQuantity, rawCost string
	if err := p.pool.QueryRow(ctx, `SELECT journal_quantity_raw::text,journal_cost_lamports::text FROM positions WHERE id=$1`, buy.PositionID).Scan(&rawQuantity, &rawCost); err != nil || rawQuantity != "9007199254740995" || rawCost != "9007199254741093" {
		t.Fatal("database rounded exact position units", err)
	}
	sell := i
	sell.Identity.OrderID, sell.Identity.OriginID = "exact-integer-sell", "event:exact-integer-sell"
	sell.Side = model.SideSell
	sell.Bounds = model.OrderBounds{InputRaw: quantity, MinOutputRaw: input + 201, MaxSOLDebitLamports: 200, MaxFeeLamports: 100}
	sell.Position = model.OrderPosition{ID: buy.PositionID, Generation: i.Identity.OrderID, QuantityRaw: quantity, CostLamports: input + 100}
	r, err = j.CreateIntent(ctx, sell, projection)
	if err != nil {
		t.Fatal(err)
	}
	journalVerifyExact(t, ctx, j, r, 130, input+201, 100, input+201)
	pnl, err := p.PnL(ctx, i.Identity.OperatorID)
	if err != nil || pnl.Buys != 1 || pnl.Sells != 1 || pnl.NetSOL != 1e-9 {
		t.Fatal("native aggregate lost one-lamport net above float precision", pnl, err)
	}
	realized, err := p.RealizedPnL(ctx, i.Identity.OperatorID, time.Time{})
	if err != nil || realized != 1e-9 {
		t.Fatal("native realized aggregate lost one lamport", realized, err)
	}
	var maximum string
	if err := p.pool.QueryRow(ctx, `SELECT '18446744073709551615'::nerau_order_raw::text`).Scan(&maximum); err != nil || maximum != "18446744073709551615" {
		t.Fatal("uint64 domain maximum changed", err)
	}
	for _, invalid := range []string{"18446744073709551616", "-1", "0.1", "NaN"} {
		if err := p.pool.QueryRow(ctx, `SELECT $1::numeric::nerau_order_raw::text`, invalid).Scan(&maximum); err == nil {
			t.Fatal("invalid canonical integer accepted", invalid)
		}
	}
}

func TestJournalMigrationPopulatedLegacy(t *testing.T) {
	p, ctx := journalIntegrationStore(t, false)
	mint := (solana.PublicKey{121}).String()
	sig := (solana.Signature{122}).String()
	if _, err := p.pool.Exec(ctx, `WITH inserted AS (INSERT INTO trades(chat_id,chain,token,side,signature,amount_sol,pnl_sol,simulated,verified)
	 VALUES(79,'solana',$1,'buy',$2,0.1,0,false,true),
	 (79,'solana',$1,'sell','legacy-simulated',0.15,0.05,true,false) RETURNING id)
	 INSERT INTO positions(chat_id,chain,token,entry_price_usd,quantity,cost_sol,peak_price_usd)
	 VALUES(79,'solana',$1,1,100,0.1,1)`, mint, sig); err != nil {
		t.Fatal("populated legacy fixture failed")
	}
	before, err := p.PnL(ctx, 79)
	if err != nil {
		t.Fatal(err)
	}
	realized, err := p.RealizedPnL(ctx, 79, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	var tradesBefore, positionsBefore string
	if err := p.pool.QueryRow(ctx, `SELECT (SELECT jsonb_agg(to_jsonb(t) ORDER BY id)::text FROM trades t),
	 (SELECT jsonb_agg(to_jsonb(p) ORDER BY id)::text FROM positions p)`).Scan(&tradesBefore, &positionsBefore); err != nil {
		t.Fatal(err)
	}
	if err := p.MigrateOrderJournal(ctx); err != nil {
		t.Fatal("populated legacy migration failed", err)
	}
	if err := p.MigrateOrderJournal(ctx); err != nil {
		t.Fatal("migration replay failed", err)
	}
	after, err := p.PnL(ctx, 79)
	if err != nil || after != before {
		t.Fatalf("migration changed legacy PnL: %v", err)
	}
	got, err := p.RealizedPnL(ctx, 79, time.Time{})
	if err != nil || got != realized {
		t.Fatal("migration changed legacy realized totals")
	}
	var preserved bool
	if err := p.pool.QueryRow(ctx, `SELECT
	 (SELECT jsonb_agg(to_jsonb(t) - ARRAY(SELECT column_name::text FROM information_schema.columns WHERE table_schema=current_schema() AND table_name='trades' AND column_name LIKE 'journal_%') ORDER BY id) FROM trades t)=$1::jsonb
	 AND (SELECT jsonb_agg(to_jsonb(p) - ARRAY(SELECT column_name::text FROM information_schema.columns WHERE table_schema=current_schema() AND table_name='positions' AND column_name LIKE 'journal_%') ORDER BY id) FROM positions p)=$2::jsonb`, tradesBefore, positionsBefore).Scan(&preserved); err != nil || !preserved {
		t.Fatal("migration changed legacy row content", err)
	}
	var imported, adopted, journaled int
	if err := p.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM nerau_order_signatures WHERE signature=$1 AND legacy_trade_id IS NOT NULL AND order_id IS NULL),
	 (SELECT count(*) FROM positions WHERE journal_entry_order_id IS NOT NULL),
	 (SELECT count(*) FROM nerau_order_journal)`, sig).Scan(&imported, &adopted, &journaled); err != nil || imported != 1 || adopted != 0 || journaled != 0 {
		t.Fatal("migration invented attribution or omitted live signature ownership", err)
	}
	i, projection := journalIntegrationIntent(t, model.SideBuy, "legacy-held", 123, 121)
	j, err := p.OpenOrderJournal(ctx, i.Identity)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close(ctx)
	if _, err := j.CreateIntent(ctx, i, projection); !errors.Is(err, ErrJournalHeld) {
		t.Fatal("unattributed legacy position did not hold a new buy", err)
	}
}

func TestJournalMigrationRejectsAmbiguousLegacyAtomically(t *testing.T) {
	for _, fixture := range []struct {
		name       string
		signatures []any
	}{
		{"missing", []any{nil}}, {"blank", []any{"  "}}, {"duplicate", []any{"same-public-signature", "same-public-signature"}},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			p, ctx := journalIntegrationStore(t, false)
			for _, sig := range fixture.signatures {
				if _, err := p.pool.Exec(ctx, `INSERT INTO trades(chat_id,chain,token,side,signature,amount_sol) VALUES(79,'solana','legacy-token','buy',$1,0.1)`, sig); err != nil {
					t.Fatal("legacy fixture failed")
				}
			}
			if err := p.MigrateOrderJournal(ctx); err == nil {
				t.Fatal("ambiguous legacy signatures migrated")
			}
			var unchanged bool
			if err := p.pool.QueryRow(ctx, `SELECT to_regclass('nerau_order_journal') IS NULL AND to_regclass('nerau_store_migrations') IS NULL AND NOT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema=current_schema() AND table_name='trades' AND column_name='journal_order_id')`).Scan(&unchanged); err != nil || !unchanged {
				t.Fatal("failed migration left partial schema", err)
			}
			var rows int
			if err := p.pool.QueryRow(ctx, `SELECT count(*) FROM trades`).Scan(&rows); err != nil || rows != len(fixture.signatures) {
				t.Fatal("failed migration changed legacy data", err)
			}
		})
	}
}

func TestJournalMigrationChecksumMismatch(t *testing.T) {
	p, ctx := journalIntegrationStore(t, true)
	if _, err := p.pool.Exec(ctx, `UPDATE nerau_store_migrations SET checksum='deliberately-wrong' WHERE component='order_journal' AND version=1`); err != nil {
		t.Fatal(err)
	}
	if err := p.MigrateOrderJournal(ctx); !errors.Is(err, ErrJournalConflict) {
		t.Fatal("changed migration checksum was accepted", err)
	}
	var checksum string
	if err := p.pool.QueryRow(ctx, `SELECT checksum FROM nerau_store_migrations WHERE component='order_journal' AND version=1`).Scan(&checksum); err != nil || checksum != "deliberately-wrong" {
		t.Fatal("mismatch silently rewrote migration evidence", err)
	}
}

func TestJournalPostgresOriginBoundaryAndConcurrentApply(t *testing.T) {
	p, ctx := journalIntegrationStore(t, true)
	i, projection := journalIntegrationIntent(t, model.SideBuy, "origin-boundary", 124, 125)
	i.Identity.OriginID = strings.Repeat("a", 256)
	j, err := p.OpenOrderJournal(ctx, i.Identity)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close(ctx)
	r, err := j.CreateIntent(ctx, i, projection)
	if err != nil {
		t.Fatal("valid 256-character origin failed database boundary", err)
	}
	r = journalAdvanceToEvidence(t, ctx, j, r, 126, false)
	type result struct {
		record JournalRecord
		err    error
	}
	results := make(chan result, 2)
	for range 2 {
		go func() {
			record, err := j.ApplyOutcome(ctx, i.Identity.OrderID, r.Revision)
			results <- result{record, err}
		}()
	}
	a, b := <-results, <-results
	if a.err != nil || b.err != nil || a.record.TradeID == 0 || a.record.TradeID != b.record.TradeID || a.record.PositionID == 0 || a.record.PositionID != b.record.PositionID {
		t.Fatal("concurrent accounting did not return one durable effect", a.err, b.err)
	}
	var trades, positions int
	if err := p.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM trades WHERE journal_order_id=$1),(SELECT count(*) FROM positions WHERE journal_entry_order_id=$1)`, i.Identity.OrderID).Scan(&trades, &positions); err != nil || trades != 1 || positions != 1 {
		t.Fatal("concurrent outcome duplicated database effects", err)
	}
}
