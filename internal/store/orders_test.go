package store

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"
	"net"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"nerau/internal/model"
)

// Public byte patterns are identity fixtures, never keys or signed payloads.
func journalFixture(t *testing.T, side model.Side, failed bool) (model.OrderAttempt, OrderProjection) {
	t.Helper()
	i := model.OrderIntent{Identity: model.OrderIdentity{Chain: model.ChainSolana, Network: "localnet", GenesisHash: (solana.Hash{1}).String(), Wallet: (solana.PublicKey{2}).String(), OperatorID: 7, OrderID: "journal-fixture", OriginID: "event:fixture"}, Token: (solana.PublicKey{3}).String(), Side: side, Bounds: model.OrderBounds{InputRaw: 1000, MinOutputRaw: 100, MaxSOLDebitLamports: 1200, MaxFeeLamports: 200}}
	if side == model.SideSell {
		i.Position = model.OrderPosition{ID: 17, Generation: "entry-order", QuantityRaw: 1000, CostLamports: 9000}
	}
	d, _ := i.Digest()
	p := model.OrderPreparation{IntentDigest: d, Signature: (solana.Signature{4}).String(), MessageDigest: strings.Repeat("ab", 32), RecentBlockhash: (solana.Hash{5}).String(), LastValidBlockHeight: 100}
	pd, _ := p.Digest()
	e := model.OrderEvidence{PreparationDigest: pd, Signature: p.Signature, Outcome: model.OrderOutcomeFilled, Commitment: "finalized", Slot: 42, InputRaw: 1000, OutputRaw: 600, NativeDeltaObserved: true, SOLDebitLamports: 1100, FeeLamports: 100}
	if side == model.SideSell {
		e.SOLDebitLamports, e.SOLCreditLamports = 100, 600
	}
	if failed {
		e.Outcome, e.FailureDigest = model.OrderOutcomeFailed, strings.Repeat("cd", 32)
		e.InputRaw, e.OutputRaw, e.SOLDebitLamports, e.SOLCreditLamports = 0, 0, 100, 0
	}
	a := model.OrderAttempt{Intent: i, State: model.OrderStateVerifiedOutcome, SubmissionFenced: true, Prepared: p, Evidence: e}
	if err := a.Validate(); err != nil {
		t.Fatal(err)
	}
	return a, OrderProjection{TokenDecimalsKnown: true, TokenDecimals: 2, USDQuote: &model.NativePrice{USDPerSOL: 100, ObservedAt: time.Date(2026, 11, 21, 0, 0, 0, 0, time.UTC)}}
}

func TestJournalCanonicalAccounting(t *testing.T) {
	for _, tc := range []struct {
		side     model.Side
		failed   bool
		net, pnl string
		tokens   float64
	}{
		{model.SideBuy, false, "-1100", "0", 6},
		{model.SideSell, false, "500", "-8500", 10},
		{model.SideBuy, true, "-100", "-100", 0},
		{model.SideSell, true, "-100", "-100", 0},
	} {
		a, p := journalFixture(t, tc.side, tc.failed)
		got, err := deriveOrderAccounting(a, p)
		if err != nil {
			t.Fatal(err)
		}
		if got.NativeNet != tc.net || got.NativePnL != tc.pnl || got.AmountToken != tc.tokens {
			t.Fatalf("accounting=%+v, want net=%s pnl=%s tokens=%v", got, tc.net, tc.pnl, tc.tokens)
		}
		if tc.failed && (got.AmountToken != 0 || got.PriceSOL != 0 || got.PriceUSD != 0) {
			t.Fatal("native fee event acquired a token fill or price")
		}
	}
}

func TestJournalRequiresExplicitDecimalsAndBuyValuation(t *testing.T) {
	a, p := journalFixture(t, model.SideBuy, false)
	p.TokenDecimalsKnown = false
	if _, err := deriveOrderAccounting(a, p); err == nil {
		t.Fatal("missing decimals accepted")
	}
	p.TokenDecimalsKnown, p.USDQuote = true, nil
	if _, err := deriveOrderAccounting(a, p); err == nil {
		t.Fatal("buy without frozen valuation accepted")
	}
}

func TestJournalProjectionRejectsUnavailableOrMalformedValuation(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*OrderProjection)
	}{
		{"unknown decimals", func(p *OrderProjection) { p.TokenDecimalsKnown = false }},
		{"buy quote absent", func(p *OrderProjection) { p.USDQuote = nil }},
		{"quote zero", func(p *OrderProjection) { p.USDQuote.USDPerSOL = 0 }},
		{"quote negative", func(p *OrderProjection) { p.USDQuote.USDPerSOL = -1 }},
		{"quote NaN", func(p *OrderProjection) { p.USDQuote.USDPerSOL = math.NaN() }},
		{"quote infinite", func(p *OrderProjection) { p.USDQuote.USDPerSOL = math.Inf(1) }},
		{"quote observation missing", func(p *OrderProjection) { p.USDQuote.ObservedAt = time.Time{} }},
		{"security percent NaN", func(p *OrderProjection) { p.EntrySecurityKnown, p.EntryTop10Pct = true, math.NaN() }},
		{"security percent over range", func(p *OrderProjection) { p.EntrySecurityKnown, p.EntryTop10Pct = true, 101 }},
		{"security fact without observation", func(p *OrderProjection) { p.EntryMintRevoked = true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, p := journalFixture(t, model.SideBuy, false)
			tc.edit(&p)
			if _, err := deriveOrderAccounting(a, p); err == nil {
				t.Fatal("unavailable or malformed accounting projection accepted")
			}
		})
	}
	a, p := journalFixture(t, model.SideBuy, false)
	p.USDQuote.USDPerSOL = 1e-320
	if _, err := deriveOrderAccounting(a, p); err == nil {
		t.Fatal("positive USD amount that underflowed to zero was accepted")
	}
	a, p = journalFixture(t, model.SideSell, false)
	p.USDQuote = nil
	got, err := deriveOrderAccounting(a, p)
	if err != nil {
		t.Fatal(err)
	}
	if got.AmountUSD != 0 || got.PriceUSD != 0 || got.NativePnL != "-8500" {
		t.Fatal("absent optional sell quote fabricated USD or lost native loss")
	}
}

func TestJournalCanonicalAccountingRetainsFullIntegerRange(t *testing.T) {
	t.Run("large buy", func(t *testing.T) {
		a, p := journalFixture(t, model.SideBuy, false)
		a.Intent.Bounds.InputRaw = math.MaxUint64 - 200
		a.Intent.Bounds.MaxSOLDebitLamports = math.MaxUint64
		a.Evidence.InputRaw, a.Evidence.SOLDebitLamports = math.MaxUint64-200, math.MaxUint64-100
		a.Prepared = journalPreparation(t, a.Intent, 9)
		a.Evidence.PreparationDigest, _ = a.Prepared.Digest()
		a.Evidence.Signature = a.Prepared.Signature
		got, err := deriveOrderAccounting(a, p)
		if err != nil || got.NativeNet != "-18446744073709551515" || got.NativePnL != "0" {
			t.Fatalf("full-range buy accounting lost integer units: %+v %v", got, err)
		}
	})
	t.Run("sell loss exceeds int64 and uint64", func(t *testing.T) {
		a, p := journalFixture(t, model.SideSell, false)
		a.Intent.Bounds.InputRaw, a.Intent.Position.QuantityRaw = math.MaxUint64, math.MaxUint64
		a.Intent.Bounds.MinOutputRaw, a.Intent.Bounds.MaxSOLDebitLamports = 1, math.MaxUint64
		a.Intent.Position.CostLamports = math.MaxUint64
		a.Prepared = journalPreparation(t, a.Intent, 10)
		a.Evidence.PreparationDigest, _ = a.Prepared.Digest()
		a.Evidence.Signature = a.Prepared.Signature
		a.Evidence.InputRaw, a.Evidence.OutputRaw = math.MaxUint64, 1
		a.Evidence.SOLDebitLamports, a.Evidence.SOLCreditLamports = math.MaxUint64, 1
		got, err := deriveOrderAccounting(a, p)
		if err != nil || got.NativeNet != "-18446744073709551614" || got.NativePnL != "-36893488147419103229" {
			t.Fatalf("full-range signed loss overflowed: %+v %v", got, err)
		}
	})
	t.Run("failed sell never realizes the retained basis", func(t *testing.T) {
		a, p := journalFixture(t, model.SideSell, true)
		a.Intent.Bounds.MaxSOLDebitLamports, a.Intent.Bounds.MaxFeeLamports = math.MaxUint64, math.MaxUint64
		a.Intent.Position.CostLamports = math.MaxUint64
		a.Prepared = journalPreparation(t, a.Intent, 11)
		a.Evidence.PreparationDigest, _ = a.Prepared.Digest()
		a.Evidence.Signature = a.Prepared.Signature
		a.Evidence.SOLDebitLamports, a.Evidence.FeeLamports = math.MaxUint64, math.MaxUint64
		got, err := deriveOrderAccounting(a, p)
		if err != nil || got.NativeNet != "-18446744073709551615" || got.NativePnL != "-18446744073709551615" || got.AmountToken != 0 {
			t.Fatalf("failed sell fabricated a fill or charged basis: %+v %v", got, err)
		}
	})
}

func TestJournalNativeLossAndMissingEvidence(t *testing.T) {
	for _, tc := range []struct {
		name      string
		credit    model.OrderAmount
		net, pnl  string
		amountSOL float64
	}{
		{"zero net proceeds", 100, "0", "-9000", 0},
		{"negative net proceeds", 50, "-50", "-9050", -0.00000005},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, p := journalFixture(t, model.SideSell, false)
			a.Intent.Bounds.MinOutputRaw = 1
			a.Prepared = journalPreparation(t, a.Intent, 12)
			a.Evidence.PreparationDigest, _ = a.Prepared.Digest()
			a.Evidence.Signature = a.Prepared.Signature
			a.Evidence.SOLCreditLamports, a.Evidence.OutputRaw = tc.credit, tc.credit
			got, err := deriveOrderAccounting(a, p)
			if err != nil || got.NativeNet != tc.net || got.NativePnL != tc.pnl || math.Abs(got.AmountSOL-tc.amountSOL) > 1e-20 {
				t.Fatalf("native loss mislabeled: %+v %v", got, err)
			}
		})
	}
	for _, mutate := range []func(*model.OrderAttempt){
		func(a *model.OrderAttempt) { a.SubmissionFenced = false },
		func(a *model.OrderAttempt) { a.Evidence.NativeDeltaObserved = false },
		func(a *model.OrderAttempt) { a.Evidence.Signature = (solana.Signature{13}).String() },
		func(a *model.OrderAttempt) { a.Evidence.SOLDebitLamports = 1 },
	} {
		a, p := journalFixture(t, model.SideBuy, false)
		mutate(&a)
		if _, err := deriveOrderAccounting(a, p); err == nil {
			t.Fatal("unbound or unavailable execution evidence became accounting")
		}
	}
}

func TestJournalPnLProjectsCanonicalLamportsBeforeFloat(t *testing.T) {
	// Adjacent integer lamport totals around the float64 exactness boundary
	// would be rounded before subtraction by a float-backed SQL SUM.
	got, err := projectJournalPnL(1, 1, "9007199254740993", "9007199254740992", 0, 0)
	if err != nil || got.NetSOL != -1e-9 {
		t.Fatalf("canonical integer PnL lost a one-lamport difference: %+v %v", got, err)
	}
	legacy, err := projectJournalPnL(1, 1, "1100", "600", 0.25, 0.5)
	if err != nil || math.Abs(legacy.SpentSOL-0.2500011) > 1e-15 || math.Abs(legacy.BackSOL-0.5000006) > 1e-15 || math.Abs(legacy.NetSOL-0.2499995) > 1e-15 {
		t.Fatalf("legacy float rows were not combined with exact journal rows: %+v %v", legacy, err)
	}
	if _, err := projectCanonicalLamports("not-an-integer", 0); err == nil {
		t.Fatal("malformed canonical realized PnL accepted")
	}
}

func TestJournalNumericCodecPreservesCanonicalIntegers(t *testing.T) {
	codec := pgtype.NewMap()
	for _, raw := range []string{"0", "9007199254740993", "18446744073709551615", "-36893488147419103230"} {
		var value pgtype.Numeric
		if err := value.Scan(raw); err != nil {
			t.Fatal(err)
		}
		for _, format := range []int16{pgtype.TextFormatCode, pgtype.BinaryFormatCode} {
			encoded, err := codec.Encode(pgtype.NumericOID, format, value, nil)
			if err != nil {
				t.Fatal(err)
			}
			var restored pgtype.Numeric
			if err := codec.Scan(pgtype.NumericOID, format, encoded, &restored); err != nil {
				t.Fatal(err)
			}
			decimal, err := restored.Value()
			actual, ok := new(big.Rat).SetString(fmt.Sprint(decimal))
			want, _ := new(big.Rat).SetString(raw)
			if err != nil || !restored.Valid || restored.NaN || restored.InfinityModifier != pgtype.Finite || !ok || actual.Cmp(want) != 0 {
				t.Fatalf("numeric codec changed exact raw integer %s", raw)
			}
		}
	}
}

func journalPreparation(t *testing.T, intent model.OrderIntent, signature byte) model.OrderPreparation {
	t.Helper()
	d, err := intent.Digest()
	if err != nil {
		t.Fatal(err)
	}
	return model.OrderPreparation{IntentDigest: d, Signature: (solana.Signature{signature}).String(), MessageDigest: strings.Repeat("ab", 32), RecentBlockhash: (solana.Hash{5}).String(), LastValidBlockHeight: 100}
}

func journalEvidence(t *testing.T, prepared JournalRecord, failed bool) model.OrderEvidence {
	t.Helper()
	i, p := prepared.Attempt.Intent, prepared.Attempt.Prepared
	d, err := p.Digest()
	if err != nil {
		t.Fatal(err)
	}
	e := model.OrderEvidence{PreparationDigest: d, Signature: p.Signature, Outcome: model.OrderOutcomeFilled, Commitment: "finalized", Slot: 42, InputRaw: i.Bounds.InputRaw, OutputRaw: 600, NativeDeltaObserved: true, SOLDebitLamports: 1100, FeeLamports: 100}
	if i.Side == model.SideSell {
		e.SOLDebitLamports, e.SOLCreditLamports = 100, 600
	}
	if failed {
		e.Outcome, e.FailureDigest = model.OrderOutcomeFailed, strings.Repeat("cd", 32)
		e.InputRaw, e.OutputRaw, e.SOLDebitLamports, e.SOLCreditLamports = 0, 0, 100, 0
	}
	bindStoreReceiptFixture(t, i, p, &e)
	return e
}

func bindStoreReceiptFixture(t *testing.T, i model.OrderIntent, p model.OrderPreparation, e *model.OrderEvidence) {
	t.Helper()
	intentDigest, err := i.Digest()
	if err != nil {
		t.Fatal(err)
	}
	preparationDigest, err := p.Digest()
	if err != nil {
		t.Fatal(err)
	}
	r := model.OrderReceiptProfile{
		Version: model.OrderReceiptProfileV1, IntentDigest: intentDigest,
		PreparationDigest: preparationDigest, Signature: p.Signature,
		InputRaw: e.InputRaw, InputObserved: true, OutputRaw: e.OutputRaw, OutputObserved: true,
		BaseFeeLamports: e.FeeLamports, BaseFeeObserved: true, PriorityFeeObserved: true,
		TipObserved: true, RentLockedObserved: true, RentReleasedObserved: true,
		WalletBeforeObserved: true, WalletAfterObserved: true,
	}
	minimumDebit := e.FeeLamports
	if e.Outcome == model.OrderOutcomeFilled && i.Side == model.SideBuy && e.InputRaw <= ^model.OrderAmount(0)-minimumDebit {
		minimumDebit += e.InputRaw
	}
	if e.SOLDebitLamports >= minimumDebit {
		r.RentLockedLamports = e.SOLDebitLamports - minimumDebit
	}
	delta := new(big.Int).Sub(new(big.Int).SetUint64(uint64(e.SOLCreditLamports)), new(big.Int).SetUint64(uint64(e.SOLDebitLamports)))
	if delta.Sign() >= 0 {
		r.WalletAfterLamports = model.OrderAmount(delta.Uint64())
	} else {
		r.WalletBeforeLamports = model.OrderAmount(new(big.Int).Neg(delta).Uint64())
	}
	digest, err := r.Digest()
	if err != nil {
		t.Fatal(err)
	}
	e.ReceiptProfile, e.ReceiptDigest = r, digest
}

func journalIntegrationStore(t *testing.T, migrateJournal bool) (*Postgres, context.Context) {
	t.Helper()
	dsn := os.Getenv("NERAU_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("NERAU_TEST_POSTGRES_DSN absent; disposable Postgres integration unrun, database semantics unverified")
	}
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || !strings.HasPrefix(strings.TrimPrefix(u.Path, "/"), "nerau_test_") {
		t.Fatal("integration test requires an explicit disposable nerau_test_ database URL")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || !strings.HasPrefix(cfg.ConnConfig.Database, "nerau_test_") {
		t.Fatal("integration test refuses a non-disposable resolved database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	t.Cleanup(cancel)
	admin, err := pgxpool.NewWithConfig(ctx, cfg.Copy())
	if err != nil {
		t.Fatal("disposable Postgres configuration failed")
	}
	name := fmt.Sprintf("nerau_journal_%d", time.Now().UnixNano())
	quoted := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		admin.Close()
		t.Fatal("disposable schema creation failed")
	}
	var pool *pgxpool.Pool
	t.Cleanup(func() {
		if pool != nil {
			pool.Close()
		}
		cleanup, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		if _, err := admin.Exec(cleanup, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Error("owned disposable schema cleanup failed")
		}
		admin.Close()
	})
	cfg.ConnConfig.RuntimeParams["search_path"] = quoted
	cfg.MaxConns = 8
	pool, err = pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal("disposable Postgres pool creation failed")
	}
	if _, err := pool.Exec(ctx, schema); err != nil {
		t.Fatal("disposable legacy schema initialization failed")
	}
	p := &Postgres{pool: pool}
	if migrateJournal {
		if err := p.MigrateOrderJournal(ctx); err != nil {
			t.Fatal("explicit disposable journal migration failed")
		}
		if err := p.MigrateOrderJournal(ctx); err != nil {
			t.Fatal("identical journal migration was not idempotent")
		}
	}
	return p, ctx
}

func journalIntegrationIntent(t *testing.T, side model.Side, name string, wallet, mint byte) (model.OrderIntent, OrderProjection) {
	t.Helper()
	a, p := journalFixture(t, side, false)
	i := a.Intent
	i.Identity.OrderID, i.Identity.OriginID = name, "event:"+name
	i.Identity.Wallet, i.Token = (solana.PublicKey{wallet}).String(), (solana.PublicKey{mint}).String()
	return i, p
}

func journalAdvanceToEvidence(t *testing.T, ctx context.Context, j *OrderJournal, rec JournalRecord, signature byte, failed bool) JournalRecord {
	t.Helper()
	id := rec.Attempt.Intent.Identity.OrderID
	rec, err := j.Prepare(ctx, id, rec.Revision, journalPreparation(t, rec.Attempt.Intent, signature))
	if err != nil {
		t.Fatal("preparation failed")
	}
	rec, decision, err := j.FenceBeforeSend(ctx, id, rec.Revision)
	if err != nil || decision != FenceRecorded {
		t.Fatal("first durable fence was not recorded")
	}
	rec, err = j.RecordEvidence(ctx, id, rec.Revision, journalEvidence(t, rec, failed), time.Now().UTC().Truncate(time.Microsecond))
	if err != nil {
		t.Fatal("matching evidence failed")
	}
	return rec
}

func TestJournalPostgresIntegration(t *testing.T) {
	p, ctx := journalIntegrationStore(t, true)
	t.Run("atomic filled and fee accounting", func(t *testing.T) {
		i, projection := journalIntegrationIntent(t, model.SideBuy, "accounting-buy", 30, 31)
		j, err := p.OpenOrderJournal(ctx, i.Identity)
		if err != nil {
			t.Fatal("wallet ownership failed")
		}
		defer j.Close(ctx)
		rec, err := j.CreateIntent(ctx, i, projection)
		if err != nil {
			t.Fatal("intent creation failed")
		}
		replay, err := j.CreateIntent(ctx, i, projection)
		if err != nil || replay.Revision != rec.Revision {
			t.Fatal("identical intent creation was not idempotent")
		}
		verified := journalAdvanceToEvidence(t, ctx, j, rec, 32, false)
		buy, err := j.ApplyOutcome(ctx, i.Identity.OrderID, verified.Revision)
		if err != nil || buy.TradeID <= 0 || buy.PositionID <= 0 || buy.Attempt.State != model.OrderStateAccounted {
			t.Fatal("buy outcome did not produce one durable trade and position")
		}
		again, err := j.ApplyOutcome(ctx, i.Identity.OrderID, buy.Revision)
		if err != nil || again.TradeID != buy.TradeID || again.PositionID != buy.PositionID || again.Revision != buy.Revision {
			t.Fatal("replayed accounting produced another effect")
		}
		other, op := journalIntegrationIntent(t, model.SideBuy, "duplicate-position", 30, 31)
		if _, err := j.CreateIntent(ctx, other, op); err == nil {
			t.Fatal("ACCOUNTED buy released its still-open position reservation")
		}
		sellIntent, sp := journalIntegrationIntent(t, model.SideSell, "accounting-sell", 30, 31)
		sellIntent.Bounds.InputRaw = 600
		sellIntent.Position = model.OrderPosition{ID: buy.PositionID, Generation: i.Identity.OrderID, QuantityRaw: 600, CostLamports: 1100}
		sell, err := j.CreateIntent(ctx, sellIntent, sp)
		if err != nil {
			t.Fatal("matching position exit intent failed")
		}
		sell = journalAdvanceToEvidence(t, ctx, j, sell, 33, false)
		if _, err := j.ApplyOutcome(ctx, sellIntent.Identity.OrderID, sell.Revision); err != nil {
			t.Fatal("matching sell accounting failed")
		}
		feeIntent, fp := journalIntegrationIntent(t, model.SideBuy, "accounting-failed", 30, 34)
		fee, err := j.CreateIntent(ctx, feeIntent, fp)
		if err != nil {
			t.Fatal("fee outcome intent creation failed")
		}
		fee = journalAdvanceToEvidence(t, ctx, j, fee, 35, true)
		fee, err = j.ApplyOutcome(ctx, feeIntent.Identity.OrderID, fee.Revision)
		if err != nil || fee.TradeID <= 0 || fee.PositionID != 0 {
			t.Fatal("failed transaction fabricated a position or lost its fee event")
		}
		if _, err := j.ApplyOutcome(ctx, feeIntent.Identity.OrderID, fee.Revision); err != nil {
			t.Fatal("fee accounting replay failed")
		}
		var trades, positions, fees int
		if err := p.pool.QueryRow(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE side='fee') FROM trades WHERE chat_id=7`).Scan(&trades, &fees); err != nil {
			t.Fatal("accounting event inspection failed")
		}
		if err := p.pool.QueryRow(ctx, `SELECT COUNT(*) FROM positions WHERE chat_id=7`).Scan(&positions); err != nil {
			t.Fatal("position inspection failed")
		}
		if trades != 3 || fees != 1 || positions != 0 {
			t.Fatal("idempotent outcomes changed trade/fee/position cardinality")
		}
		pnl, err := p.PnL(ctx, 7)
		if err != nil || pnl.Buys != 1 || pnl.Sells != 1 || math.Abs(pnl.NetSOL-(-0.0000007)) > 1e-18 {
			t.Fatal("fee was ignored, double-counted, or counted as a fill")
		}
		realized, err := p.RealizedPnL(ctx, 7, time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC))
		if err != nil || math.Abs(realized-(-0.0000007)) > 1e-18 {
			t.Fatal("realized risk accounting omitted or duplicated native fee")
		}
	})

	t.Run("fence and wallet hold survive reopened owner", func(t *testing.T) {
		i, projection := journalIntegrationIntent(t, model.SideBuy, "fenced-buy", 40, 41)
		j, err := p.OpenOrderJournal(ctx, i.Identity)
		if err != nil {
			t.Fatal("wallet ownership failed")
		}
		knownIntent, kp := journalIntegrationIntent(t, model.SideBuy, "known-exit-position", 40, 44)
		known, err := j.CreateIntent(ctx, knownIntent, kp)
		if err != nil {
			t.Fatal("known position intent failed")
		}
		known = journalAdvanceToEvidence(t, ctx, j, known, 45, false)
		known, err = j.ApplyOutcome(ctx, knownIntent.Identity.OrderID, known.Revision)
		if err != nil {
			t.Fatal("known position accounting failed")
		}
		rec, err := j.CreateIntent(ctx, i, projection)
		if err != nil {
			t.Fatal("intent creation failed")
		}
		other, op := journalIntegrationIntent(t, model.SideBuy, "blocked-other-mint", 40, 42)
		if _, err := j.CreateIntent(ctx, other, op); !errors.Is(err, ErrJournalHeld) {
			t.Fatal("unresolved buy allowed another mint or lost wallet hold classification")
		}
		rec, err = j.Prepare(ctx, i.Identity.OrderID, rec.Revision, journalPreparation(t, i, 43))
		if err != nil {
			t.Fatal("preparation failed")
		}
		if _, _, err := j.FenceBeforeSend(ctx, i.Identity.OrderID, rec.Revision-1); !errors.Is(err, ErrJournalStale) {
			t.Fatal("stale pre-send revision accepted")
		}
		rec, decision, err := j.FenceBeforeSend(ctx, i.Identity.OrderID, rec.Revision)
		if err != nil || decision != FenceRecorded {
			t.Fatal("first fence failed")
		}
		if _, err := j.AbortNotSent(ctx, i.Identity.OrderID, rec.Revision); err == nil {
			t.Fatal("fenced attempt was aborted as not sent")
		}
		if err := j.Close(ctx); err != nil {
			t.Fatal("wallet ownership close failed")
		}
		j, err = p.OpenOrderJournal(ctx, i.Identity)
		if err != nil {
			t.Fatal("wallet ownership reopen failed")
		}
		defer j.Close(ctx)
		restored, err := j.Load(ctx, i.Identity.OrderID)
		if err != nil || !restored.Attempt.SubmissionFenced {
			t.Fatal("reopen lost submission fence")
		}
		if _, decision, err := j.FenceBeforeSend(ctx, i.Identity.OrderID, restored.Revision); err != nil || decision != FenceAlreadyFenced {
			t.Fatal("reopen or repeated fence returned a new send decision")
		}
		if _, err := j.CreateIntent(ctx, other, op); !errors.Is(err, ErrJournalHeld) {
			t.Fatal("reopen cleared unresolved wallet hold")
		}
		exitIntent, ep := journalIntegrationIntent(t, model.SideSell, "known-safe-exit", 40, 44)
		exitIntent.Bounds.InputRaw = 600
		exitIntent.Position = model.OrderPosition{ID: known.PositionID, Generation: knownIntent.Identity.OrderID, QuantityRaw: 600, CostLamports: 1100}
		if _, err := j.CreateIntent(ctx, exitIntent, ep); err != nil {
			t.Fatal("unresolved new buy stopped an unrelated known position exit")
		}
	})

	t.Run("signature claim remains owned after pre-fence abort", func(t *testing.T) {
		i, projection := journalIntegrationIntent(t, model.SideBuy, "signature-first", 50, 51)
		j, err := p.OpenOrderJournal(ctx, i.Identity)
		if err != nil {
			t.Fatal("wallet ownership failed")
		}
		defer j.Close(ctx)
		rec, err := j.CreateIntent(ctx, i, projection)
		if err != nil {
			t.Fatal("intent creation failed")
		}
		rec, err = j.Prepare(ctx, i.Identity.OrderID, rec.Revision, journalPreparation(t, i, 52))
		if err != nil {
			t.Fatal("preparation failed")
		}
		aborted, err := j.AbortNotSent(ctx, i.Identity.OrderID, rec.Revision)
		if err != nil || aborted.Attempt.State != model.OrderStateAbortedNotSent {
			t.Fatal("pre-fence abort failed or did not persist its terminal state")
		}
		other, op := journalIntegrationIntent(t, model.SideBuy, "signature-second", 50, 53)
		next, err := j.CreateIntent(ctx, other, op)
		if err != nil {
			t.Fatal("pre-fence abort did not release active buy claim")
		}
		if _, err := j.Prepare(ctx, other.Identity.OrderID, next.Revision, journalPreparation(t, other, 52)); !errors.Is(err, ErrJournalConflict) {
			t.Fatal("another order reused an immutable signature claim")
		}
	})

	t.Run("position failure rolls back linked event and state", func(t *testing.T) {
		i, projection := journalIntegrationIntent(t, model.SideBuy, "rollback-buy", 60, 61)
		j, err := p.OpenOrderJournal(ctx, i.Identity)
		if err != nil {
			t.Fatal("wallet ownership failed")
		}
		defer j.Close(ctx)
		rec, err := j.CreateIntent(ctx, i, projection)
		if err != nil {
			t.Fatal("intent creation failed")
		}
		rec = journalAdvanceToEvidence(t, ctx, j, rec, 62, false)
		if _, err := p.pool.Exec(ctx, `CREATE FUNCTION fail_owned_position() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'synthetic position failure'; END $$; CREATE TRIGGER fail_owned_position BEFORE INSERT ON positions FOR EACH ROW EXECUTE FUNCTION fail_owned_position()`); err != nil {
			t.Fatal("synthetic rollback trigger creation failed")
		}
		t.Cleanup(func() {
			if _, err := p.pool.Exec(ctx, `DROP TRIGGER IF EXISTS fail_owned_position ON positions; DROP FUNCTION IF EXISTS fail_owned_position()`); err != nil {
				t.Error("synthetic rollback trigger cleanup failed")
			}
		})
		if _, err := j.ApplyOutcome(ctx, i.Identity.OrderID, rec.Revision); err == nil {
			t.Fatal("synthetic position failure was not surfaced")
		}
		var events int
		if err := p.pool.QueryRow(ctx, `SELECT COUNT(*) FROM trades WHERE journal_order_id=$1`, i.Identity.OrderID).Scan(&events); err != nil || events != 0 {
			t.Fatal("position failure committed a partial trade event")
		}
		loaded, err := j.Load(ctx, i.Identity.OrderID)
		if err != nil || loaded.Attempt.State != model.OrderStateVerifiedOutcome || loaded.TradeID != 0 || loaded.PositionID != 0 {
			t.Fatal("position failure committed ACCOUNTED or partial effect links")
		}
	})

	t.Run("conflicting evidence persists quarantine across owner reopen", func(t *testing.T) {
		i, projection := journalIntegrationIntent(t, model.SideBuy, "quarantined-buy", 70, 71)
		j, err := p.OpenOrderJournal(ctx, i.Identity)
		if err != nil {
			t.Fatal("wallet ownership failed")
		}
		rec, err := j.CreateIntent(ctx, i, projection)
		if err != nil {
			t.Fatal("intent creation failed")
		}
		rec = journalAdvanceToEvidence(t, ctx, j, rec, 72, false)
		contradictory := rec.Attempt.Evidence
		contradictory.Slot++
		if _, err := j.RecordEvidence(ctx, i.Identity.OrderID, rec.Revision-1, contradictory, rec.ObservedAt); !errors.Is(err, ErrJournalConflict) {
			t.Fatal("contradictory verified outcome was not rejected")
		}
		if err := j.Close(ctx); err != nil {
			t.Fatal("quarantined owner close failed")
		}
		j, err = p.OpenOrderJournal(ctx, i.Identity)
		if err != nil {
			t.Fatal("quarantined owner reopen failed")
		}
		defer j.Close(ctx)
		restored, err := j.Load(ctx, i.Identity.OrderID)
		if err != nil || !restored.ReviewRequired || restored.Attempt.Evidence != rec.Attempt.Evidence || !restored.Attempt.SubmissionFenced {
			t.Fatal("reopen lost conflict quarantine or replaced immutable evidence")
		}
		if _, err := j.ApplyOutcome(ctx, i.Identity.OrderID, restored.Revision); err == nil {
			t.Fatal("quarantined original outcome was automatically accounted")
		}
		other, op := journalIntegrationIntent(t, model.SideBuy, "quarantined-other-mint", 70, 73)
		if _, err := j.CreateIntent(ctx, other, op); !errors.Is(err, ErrJournalHeld) {
			t.Fatal("durable evidence conflict allowed another token buy")
		}
	})

	t.Run("matching evidence recovers reconciling order without clearing wallet hold", func(t *testing.T) {
		i, projection := journalIntegrationIntent(t, model.SideBuy, "recover-evidence-buy", 74, 75)
		j, err := p.OpenOrderJournal(ctx, i.Identity)
		if err != nil {
			t.Fatal("wallet ownership failed")
		}
		defer j.Close(ctx)
		rec, err := j.CreateIntent(ctx, i, projection)
		if err != nil {
			t.Fatal("intent creation failed")
		}
		rec, err = j.Prepare(ctx, i.Identity.OrderID, rec.Revision, journalPreparation(t, i, 76))
		if err != nil {
			t.Fatal("preparation failed")
		}
		rec, _, err = j.FenceBeforeSend(ctx, i.Identity.OrderID, rec.Revision)
		if err != nil {
			t.Fatal("submission fence failed")
		}
		rec, err = j.RecordEvidence(ctx, i.Identity.OrderID, rec.Revision, journalEvidence(t, rec, false), time.Now().UTC().Truncate(time.Microsecond))
		if err != nil {
			t.Fatal("initial matching evidence failed")
		}
		rec, err = j.RequireReconciliation(ctx, i.Identity.OrderID, rec.Revision)
		if err != nil || rec.Attempt.State != model.OrderStateReconciliationRequired {
			t.Fatal("reconciliation fence was not persisted")
		}
		other, op := journalIntegrationIntent(t, model.SideBuy, "recover-evidence-blocked-buy", 74, 77)
		if _, err := j.CreateIntent(ctx, other, op); !errors.Is(err, ErrJournalHeld) {
			t.Fatal("reconciliation state did not retain the wallet-wide buy hold")
		}
		rec, err = j.RecordEvidence(ctx, i.Identity.OrderID, rec.Revision, rec.Attempt.Evidence, rec.ObservedAt)
		if err != nil || rec.Attempt.State != model.OrderStateVerifiedOutcome {
			t.Fatal("matching evidence could not safely recover reconciliation state")
		}
		accounted, err := j.ApplyOutcome(ctx, i.Identity.OrderID, rec.Revision)
		if err != nil || accounted.Attempt.State != model.OrderStateAccounted {
			t.Fatal("recovered evidence could not be accounted exactly once")
		}
	})

	t.Run("concurrent cross-wallet signature reuse has one owner", func(t *testing.T) {
		i1, p1 := journalIntegrationIntent(t, model.SideBuy, "concurrent-first", 80, 90)
		i2, p2 := journalIntegrationIntent(t, model.SideBuy, "concurrent-second", 81, 91)
		j1, err := p.OpenOrderJournal(ctx, i1.Identity)
		if err != nil {
			t.Fatal("first independent wallet lease failed")
		}
		defer j1.Close(ctx)
		j2, err := p.OpenOrderJournal(ctx, i2.Identity)
		if err != nil {
			t.Fatal("independent wallet was incorrectly excluded")
		}
		defer j2.Close(ctx)
		r1, err := j1.CreateIntent(ctx, i1, p1)
		if err != nil {
			t.Fatal("first independent intent failed")
		}
		r2, err := j2.CreateIntent(ctx, i2, p2)
		if err != nil {
			t.Fatal("second independent intent failed")
		}
		prep1, prep2 := journalPreparation(t, i1, 92), journalPreparation(t, i2, 92)
		results := make(chan error, 2)
		go func() { _, err := j1.Prepare(ctx, i1.Identity.OrderID, r1.Revision, prep1); results <- err }()
		go func() { _, err := j2.Prepare(ctx, i2.Identity.OrderID, r2.Revision, prep2); results <- err }()
		var successes, conflicts int
		for range 2 {
			err := <-results
			if err == nil {
				successes++
			} else if errors.Is(err, ErrJournalConflict) {
				conflicts++
			} else {
				t.Fatal("concurrent signature claim returned an unexpected failure")
			}
		}
		if successes != 1 || conflicts != 1 {
			t.Fatal("concurrent cross-order signature reuse was not uniquely fenced")
		}
	})

	t.Run("lost advisory owner cannot fence", func(t *testing.T) {
		i, projection := journalIntegrationIntent(t, model.SideBuy, "lost-owner-buy", 95, 96)
		j, err := p.OpenOrderJournal(ctx, i.Identity)
		if err != nil {
			t.Fatal("wallet ownership failed")
		}
		defer j.Close(ctx)
		rec, err := j.CreateIntent(ctx, i, projection)
		if err != nil {
			t.Fatal("intent creation failed")
		}
		rec, err = j.Prepare(ctx, i.Identity.OrderID, rec.Revision, journalPreparation(t, i, 97))
		if err != nil {
			t.Fatal("preparation failed")
		}
		var unlocked bool
		if err := j.conn.QueryRow(ctx, `SELECT pg_advisory_unlock($1)`, j.lockKey).Scan(&unlocked); err != nil || !unlocked {
			t.Fatal("synthetic owned-session lock loss failed")
		}
		if _, decision, err := j.FenceBeforeSend(ctx, i.Identity.OrderID, rec.Revision); !errors.Is(err, ErrJournalOwner) || decision == FenceRecorded {
			t.Fatal("stale session without its lock recorded a new submission fence")
		}
	})

	t.Run("database identity constraints reject malformed public keys", func(t *testing.T) {
		for _, value := range []string{"short", "0OIl-invalid-base58", "11111111111111111111111111111111111111111111111111111111111111111"} {
			var valid bool
			if err := p.pool.QueryRow(ctx, `SELECT nerau_order_pubkey($1)`, value).Scan(&valid); err != nil || valid {
				t.Fatal("malformed public identity passed database decoder")
			}
		}
		i, _ := journalIntegrationIntent(t, model.SideBuy, "identity-sql-guard", 98, 99)
		if _, err := p.pool.Exec(ctx, `INSERT INTO nerau_order_wallets(scope_key,chain,genesis_hash,wallet,owner_generation) VALUES($1,'solana',$2,$3,1)`, "solana:short:"+i.Identity.Wallet, "short", i.Identity.Wallet); err == nil {
			t.Fatal("raw SQL inserted a wallet with malformed genesis identity")
		}
	})

	t.Run("legacy simulated history keeps existing PnL semantics", func(t *testing.T) {
		if _, err := p.pool.Exec(ctx, `INSERT INTO trades(chat_id,chain,token,side,signature,amount_sol,amount_token,price_sol,pnl_sol,simulated,verified) VALUES
			(77,'solana','legacy-fixture','buy','legacy-sim-buy',0.1,100,0.001,0,true,false),
			(77,'solana','legacy-fixture','sell','legacy-sim-sell',0.15,100,0.0015,0.05,true,false)`); err != nil {
			t.Fatal("legacy simulated fixture insertion failed")
		}
		pnl, err := p.PnL(ctx, 77)
		if err != nil || pnl.Buys != 1 || pnl.Sells != 1 || math.Abs(pnl.SpentSOL-0.1) > 1e-15 || math.Abs(pnl.BackSOL-0.15) > 1e-15 || math.Abs(pnl.NetSOL-0.05) > 1e-15 {
			t.Fatal("journal-aware queries changed legacy simulated PnL")
		}
		realized, err := p.RealizedPnL(ctx, 77, time.Time{})
		if err != nil || math.Abs(realized-0.05) > 1e-15 {
			t.Fatal("journal-aware risk query changed legacy simulated PnL")
		}
	})
}

func TestLegacyPnLQueriesWithoutJournalMigration(t *testing.T) {
	testPnLSchemaCompatibility(t, false)
}

func TestLegacyPnLQueriesWithJournalMigration(t *testing.T) {
	testPnLSchemaCompatibility(t, true)
}

func testPnLSchemaCompatibility(t *testing.T, migrate bool) {
	t.Helper()
	p, ctx := journalIntegrationStore(t, migrate)
	if pnl, err := p.PnL(ctx, 79); err != nil || pnl != (PnL{}) {
		t.Fatalf("empty ledger PnL failed: %+v %v", pnl, err)
	}
	if realized, err := p.RealizedPnL(ctx, 79, time.Time{}); err != nil || realized != 0 {
		t.Fatalf("empty ledger realized PnL failed: %v %v", realized, err)
	}
	if _, err := p.pool.Exec(ctx, `INSERT INTO trades(chat_id,chain,token,side,signature,amount_sol,amount_token,price_sol,pnl_sol,simulated,verified) VALUES
		(79,'solana','legacy-fixture','buy','legacy-buy',0.1,100,0.001,0,true,false),
		(79,'solana','legacy-fixture','sell','legacy-sell',0.15,100,0.0015,0.05,true,false),
		(80,'solana','other-chat','sell','other-chat-sell',9,1,9,8,true,false)`); err != nil {
		t.Fatal("legacy PnL fixture insertion failed")
	}
	pnl, err := p.PnL(ctx, 79)
	if err != nil || pnl.Buys != 1 || pnl.Sells != 1 || math.Abs(pnl.SpentSOL-0.1) > 1e-15 || math.Abs(pnl.BackSOL-0.15) > 1e-15 || math.Abs(pnl.NetSOL-0.05) > 1e-15 {
		t.Fatalf("legacy PnL compatibility/isolation failed: %+v %v", pnl, err)
	}
	realized, err := p.RealizedPnL(ctx, 79, time.Time{})
	if err != nil || math.Abs(realized-0.05) > 1e-15 {
		t.Fatalf("legacy realized PnL compatibility/isolation failed: %v %v", realized, err)
	}
	if realized, err := p.RealizedPnL(ctx, 79, time.Now().Add(time.Hour)); err != nil || realized != 0 {
		t.Fatalf("realized PnL ignored its time window: %v %v", realized, err)
	}
	// A missing legacy column is a genuine schema error, not an empty ledger.
	// Only this test's explicitly owned disposable schema is changed.
	if _, err := p.pool.Exec(ctx, `ALTER TABLE trades RENAME COLUMN amount_sol TO invalid_amount_sol;
		ALTER TABLE trades RENAME COLUMN pnl_sol TO invalid_pnl_sol`); err != nil {
		t.Fatal("query-error fixture failed")
	}
	if _, err := p.PnL(ctx, 79); err == nil {
		t.Fatal("PnL masked a real query failure")
	}
	if _, err := p.RealizedPnL(ctx, 79, time.Time{}); err == nil {
		t.Fatal("realized PnL masked a real query failure")
	}
}

func TestJournalFeeOnlyPnLCountsLossOnce(t *testing.T) {
	p, ctx := journalIntegrationStore(t, true)
	i, projection := journalIntegrationIntent(t, model.SideBuy, "fee-only-pnl", 80, 81)
	j, err := p.OpenOrderJournal(ctx, i.Identity)
	if err != nil {
		t.Fatal("fee-only wallet ownership failed")
	}
	defer j.Close(ctx)
	rec, err := j.CreateIntent(ctx, i, projection)
	if err != nil {
		t.Fatal("fee-only intent failed")
	}
	rec = journalAdvanceToEvidence(t, ctx, j, rec, 82, true)
	rec, err = j.ApplyOutcome(ctx, i.Identity.OrderID, rec.Revision)
	if err != nil {
		t.Fatal("fee-only accounting failed")
	}
	for range 2 {
		if _, err := j.ApplyOutcome(ctx, i.Identity.OrderID, rec.Revision); err != nil {
			t.Fatal("fee-only idempotent accounting replay failed")
		}
		pnl, err := p.PnL(ctx, i.Identity.OperatorID)
		if err != nil || pnl.Buys != 0 || pnl.Sells != 0 || pnl.SpentSOL != 1e-7 || pnl.BackSOL != 0 || pnl.NetSOL != -1e-7 {
			t.Fatalf("fee-only loss acquired a fill or was counted incorrectly: %+v %v", pnl, err)
		}
		realized, err := p.RealizedPnL(ctx, i.Identity.OperatorID, time.Time{})
		if err != nil || realized != -1e-7 {
			t.Fatalf("fee-only realized loss counted incorrectly: %v %v", realized, err)
		}
	}
	if _, err := p.pool.Exec(ctx, `INSERT INTO trades(chat_id,chain,token,side,signature,amount_sol,amount_token,price_sol,pnl_sol,simulated,verified) VALUES
		($1,'solana','legacy-mixed','buy','mixed-buy',0.1,100,0.001,0,true,false),
		($1,'solana','legacy-mixed','sell','mixed-sell',0.15,100,0.0015,0.05,true,false)`, i.Identity.OperatorID); err != nil {
		t.Fatal("mixed legacy/journal fixture failed")
	}
	pnl, err := p.PnL(ctx, i.Identity.OperatorID)
	if err != nil || pnl.Buys != 1 || pnl.Sells != 1 || math.Abs(pnl.SpentSOL-0.1000001) > 1e-15 || math.Abs(pnl.BackSOL-0.15) > 1e-15 || math.Abs(pnl.NetSOL-0.0499999) > 1e-15 {
		t.Fatalf("mixed legacy/journal PnL changed or duplicated totals: %+v %v", pnl, err)
	}
	realized, err := p.RealizedPnL(ctx, i.Identity.OperatorID, time.Time{})
	if err != nil || math.Abs(realized-0.0499999) > 1e-15 {
		t.Fatalf("mixed legacy/journal realized PnL changed or duplicated totals: %v %v", realized, err)
	}
	// The legacy fallback must not turn a broken journal schema into a zero
	// loss when a row is explicitly linked to the journal.
	if _, err := p.pool.Exec(ctx, `ALTER TABLE trades RENAME COLUMN journal_debit_lamports TO invalid_journal_debit_lamports;
		ALTER TABLE trades RENAME COLUMN journal_realized_lamports TO invalid_journal_realized_lamports`); err != nil {
		t.Fatal("incomplete journal schema fixture failed")
	}
	if _, err := p.PnL(ctx, i.Identity.OperatorID); err == nil {
		t.Fatal("missing journal debit was silently treated as zero")
	}
	if _, err := p.RealizedPnL(ctx, i.Identity.OperatorID, time.Time{}); err == nil {
		t.Fatal("missing journal loss was silently treated as zero")
	}
}

func TestPnLQueriesPropagateUnavailablePool(t *testing.T) {
	// A lazy pool and a rejecting dialer exercise query-error propagation
	// without opening a socket, reading a DSN, or needing PostgreSQL.
	cfg, err := pgxpool.ParseConfig("postgresql://fixture@127.0.0.1:1/nerau_test_offline?sslmode=disable")
	if err != nil {
		t.Fatal("offline query fixture configuration failed")
	}
	cfg.MinConns = 0
	cfg.ConnConfig.DialFunc = func(context.Context, string, string) (net.Conn, error) {
		return nil, errors.New("offline fixture forbids database access")
	}
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatal("offline query fixture pool creation failed")
	}
	pool.Close()
	p := &Postgres{pool: pool}
	if _, err := p.PnL(context.Background(), 79); err == nil {
		t.Fatal("PnL masked an unavailable pool as zero")
	}
	if _, err := p.RealizedPnL(context.Background(), 79, time.Time{}); err == nil {
		t.Fatal("realized PnL masked an unavailable pool as zero")
	}
}

// The nil embedded transaction has no connection; any unimplemented operation fails locally.
type journalDecodeTx struct {
	pgx.Tx
	t                            *testing.T
	row                          pgx.Row
	order, scope                 string
	reads, mutations, unexpected int
}

func (tx *journalDecodeTx) QueryRow(_ context.Context, sql string, args ...any) pgx.Row {
	tx.reads++
	if sql != journalSelect || len(args) != 2 || args[0] != tx.order || args[1] != tx.scope {
		tx.t.Fatal("unexpected load statement or identity")
	}
	return tx.row
}
func (tx *journalDecodeTx) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	tx.mutations++
	return pgconn.CommandTag{}, ErrJournalConflict
}
func (tx *journalDecodeTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	tx.unexpected++
	return nil, ErrJournalConflict
}

type journalDecodeScan struct {
	snapshot, projection []byte
	record               JournalRecord
	err                  error
}

func (row journalDecodeScan) Scan(dest ...any) error {
	if row.err != nil {
		return row.err
	}
	if len(dest) != 7 {
		return ErrJournalConflict
	}
	*(dest[0].(*[]byte)) = append([]byte(nil), row.snapshot...)
	*(dest[1].(*[]byte)) = append([]byte(nil), row.projection...)
	*(dest[2].(*int64)) = row.record.Revision
	*(dest[3].(*int64)) = row.record.TradeID
	*(dest[4].(*int64)) = row.record.PositionID
	var observed *time.Time
	if !row.record.ObservedAt.IsZero() {
		at := row.record.ObservedAt
		observed = &at
	}
	*(dest[5].(**time.Time)) = observed
	*(dest[6].(*bool)) = row.record.ReviewRequired
	return nil
}

func journalDecodeRecord(fixture journalDecodeCase) JournalRecord {
	record := JournalRecord{Attempt: fixture.ExpectedAttempt, Projection: fixture.ExpectedProjection, Revision: 7, ReviewRequired: true}
	if fixture.ExpectedAttempt.Evidence != (model.OrderEvidence{}) {
		record.ObservedAt = time.Date(2026, 11, 21, 1, 0, 0, 0, time.UTC)
	}
	if fixture.ExpectedAttempt.State == model.OrderStateAccounted {
		record.TradeID, record.PositionID = 10, 17
	}
	return record
}

func TestJournalLoadStrictDecode(t *testing.T) {
	fixtures := journalDecodeCases(t)
	for _, fixture := range fixtures {
		t.Run(fixture.Name, func(t *testing.T) {
			record := journalDecodeRecord(fixture)
			tx := &journalDecodeTx{t: t, row: journalDecodeScan{snapshot: fixture.Snapshot, projection: fixture.Projection, record: record}, order: fixture.ExpectedAttempt.Intent.Identity.OrderID, scope: "synthetic-scope"}
			got, err := loadJournal(context.Background(), tx, tx.order, tx.scope)
			if fixture.WantConflict {
				if !errors.Is(err, ErrJournalConflict) || !reflect.DeepEqual(got, JournalRecord{}) {
					t.Fatal("malformed payload yielded usable loaded record")
				}
			} else if err != nil || !reflect.DeepEqual(got, record) {
				t.Fatalf("valid load metadata changed: %v", err)
			}
			if tx.reads != 1 || tx.mutations != 0 || tx.unexpected != 0 {
				t.Fatal("decode performed an unexpected transaction operation")
			}
		})
	}
	t.Run("query_scan_error", func(t *testing.T) {
		tx := &journalDecodeTx{t: t, row: journalDecodeScan{err: pgx.ErrNoRows}, order: "synthetic", scope: "synthetic-scope"}
		got, err := loadJournal(context.Background(), tx, tx.order, tx.scope)
		if !errors.Is(err, ErrJournalNotFound) || !reflect.DeepEqual(got, JournalRecord{}) || tx.reads != 1 || tx.mutations != 0 || tx.unexpected != 0 {
			t.Fatal("scan error escaped unchanged load boundary")
		}
	})
	t.Run("valid_metadata", func(t *testing.T) {
		fixture := fixtures[0]
		record := journalDecodeRecord(fixture)
		tx := &journalDecodeTx{t: t, row: journalDecodeScan{snapshot: fixture.Snapshot, projection: fixture.Projection, record: record}, order: fixture.ExpectedAttempt.Intent.Identity.OrderID, scope: "synthetic-scope"}
		got, err := loadJournal(context.Background(), tx, tx.order, tx.scope)
		if err != nil || !reflect.DeepEqual(got, record) || tx.reads != 1 || tx.mutations != 0 || tx.unexpected != 0 {
			t.Fatal("clean record metadata was not preserved")
		}
	})
}
