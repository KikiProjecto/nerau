package model

import (
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"reflect"
	"strings"
	"testing"

	"github.com/gagliardetto/solana-go"
)

// Public byte patterns below are offline identity fixtures, not signing keys
// or cryptographically verified transaction evidence.
func orderIntentFixture(side Side) OrderIntent {
	i := OrderIntent{
		Identity: OrderIdentity{Chain: ChainSolana, Network: "localnet",
			GenesisHash: (solana.Hash{1}).String(), Wallet: (solana.PublicKey{2}).String(),
			OperatorID: 7, OrderID: "order-fixture", OriginID: "event:fixture"},
		Token: (solana.PublicKey{3}).String(), Side: side,
		Bounds: OrderBounds{InputRaw: 1000, MinOutputRaw: 100, MaxSOLDebitLamports: 1200, MaxFeeLamports: 200},
	}
	if side == SideSell {
		i.Position = OrderPosition{ID: 17, Generation: "entry-order:17", QuantityRaw: 1000, CostLamports: 9000}
	}
	return i
}

func orderPreparedFixture(t *testing.T, i OrderIntent) OrderPreparation {
	t.Helper()
	digest, err := i.Digest()
	if err != nil {
		t.Fatal(err)
	}
	return OrderPreparation{IntentDigest: digest, Signature: (solana.Signature{4}).String(),
		MessageDigest: strings.Repeat("ab", 32), RecentBlockhash: (solana.Hash{5}).String(), LastValidBlockHeight: 100}
}

func orderEvidenceFixture(t *testing.T, i OrderIntent, p OrderPreparation, failed bool) OrderEvidence {
	t.Helper()
	digest, err := p.Digest()
	if err != nil {
		t.Fatal(err)
	}
	e := OrderEvidence{PreparationDigest: digest, Signature: p.Signature,
		Outcome: OrderOutcomeFilled, Commitment: "finalized", Slot: 42,
		InputRaw: i.Bounds.InputRaw, OutputRaw: 600, NativeDeltaObserved: true, SOLDebitLamports: 1100, FeeLamports: 100}
	if i.Side == SideSell {
		e.SOLDebitLamports, e.SOLCreditLamports = 100, 600
	}
	if failed {
		e.Outcome, e.FailureDigest = OrderOutcomeFailed, strings.Repeat("cd", 32)
		e.InputRaw, e.OutputRaw = 0, 0
		e.SOLDebitLamports, e.SOLCreditLamports = 100, 0
	}
	a := OrderAttempt{Intent: i, Prepared: p, Evidence: e}
	bindOrderReceiptFixture(t, &a)
	e = a.Evidence
	return e
}

func bindOrderReceiptFixture(t *testing.T, a *OrderAttempt) {
	t.Helper()
	i, p, e := a.Intent, a.Prepared, a.Evidence
	intentDigest, err := i.Digest()
	if err != nil {
		t.Fatal(err)
	}
	preparationDigest, err := p.Digest()
	if err != nil {
		t.Fatal(err)
	}
	r := OrderReceiptProfile{
		Version: OrderReceiptProfileV1, IntentDigest: intentDigest,
		PreparationDigest: preparationDigest, Signature: p.Signature,
		InputRaw: e.InputRaw, InputObserved: true, OutputRaw: e.OutputRaw, OutputObserved: true,
		BaseFeeLamports: e.FeeLamports, BaseFeeObserved: true, PriorityFeeObserved: true,
		TipObserved: true, RentLockedObserved: true, RentReleasedObserved: true,
		WalletBeforeObserved: true, WalletAfterObserved: true,
	}
	minimumDebit := e.FeeLamports
	if e.Outcome == OrderOutcomeFilled && i.Side == SideBuy && e.InputRaw <= ^OrderAmount(0)-minimumDebit {
		minimumDebit += e.InputRaw
	}
	if e.SOLDebitLamports >= minimumDebit {
		r.RentLockedLamports = e.SOLDebitLamports - minimumDebit
	}
	delta := new(big.Int).Sub(new(big.Int).SetUint64(uint64(e.SOLCreditLamports)), new(big.Int).SetUint64(uint64(e.SOLDebitLamports)))
	if delta.Sign() >= 0 {
		r.WalletAfterLamports = OrderAmount(delta.Uint64())
	} else {
		r.WalletBeforeLamports = OrderAmount(new(big.Int).Neg(delta).Uint64())
	}
	digest, err := r.Digest()
	if err != nil {
		t.Fatal(err)
	}
	a.Evidence.ReceiptProfile, a.Evidence.ReceiptDigest = r, digest
}

func orderAttemptFixture(t *testing.T, side Side, state OrderState) OrderAttempt {
	t.Helper()
	i := orderIntentFixture(side)
	a := OrderAttempt{Intent: i, State: state}
	if state != OrderStateIntent && state != OrderStateAbortedNotSent {
		a.Prepared = orderPreparedFixture(t, i)
	}
	switch state {
	case OrderStateSubmitting, OrderStateReconciliationRequired, OrderStateVerifiedOutcome, OrderStateAccounted:
		a.SubmissionFenced = true
	}
	if state == OrderStateVerifiedOutcome || state == OrderStateAccounted {
		a.Evidence = orderEvidenceFixture(t, i, a.Prepared, false)
	}
	return a
}

func requireOrderTransition(t *testing.T, from, to OrderAttempt) {
	t.Helper()
	if err := from.ValidateTransition(to); err != nil {
		t.Fatalf("%s -> %s: %v", from.State, to.State, err)
	}
}

func TestOrderValidBuyAndSellLifecycle(t *testing.T) {
	for _, side := range []Side{SideBuy, SideSell} {
		t.Run(string(side), func(t *testing.T) {
			states := []OrderState{OrderStateIntent, OrderStatePrepared, OrderStateSubmitting, OrderStateVerifiedOutcome, OrderStateAccounted}
			previous := orderAttemptFixture(t, side, states[0])
			for _, state := range states {
				next := orderAttemptFixture(t, side, state)
				if err := next.Validate(); err != nil {
					t.Fatalf("valid %s: %v", state, err)
				}
				requireOrderTransition(t, previous, next)
				requireOrderTransition(t, next, next)
				previous = next
			}
		})
	}
}

func TestOrderPreFenceAbortIsTerminal(t *testing.T) {
	for _, state := range []OrderState{OrderStateIntent, OrderStatePrepared} {
		before := orderAttemptFixture(t, SideBuy, state)
		after := before
		after.State = OrderStateAbortedNotSent
		requireOrderTransition(t, before, after)
		requireOrderTransition(t, after, after)
		if err := after.ValidateTransition(before); err == nil {
			t.Fatalf("aborted %s returned to a sendable lifecycle", state)
		}
	}
}

func TestOrderCrashAndUncertainRecoveryPreservesFence(t *testing.T) {
	before := orderAttemptFixture(t, SideBuy, OrderStateSubmitting)
	uncertain := before
	uncertain.State = OrderStateReconciliationRequired
	requireOrderTransition(t, before, uncertain)
	encoded, err := json.Marshal(uncertain)
	if err != nil {
		t.Fatal(err)
	}
	var restored OrderAttempt
	if err := json.Unmarshal(encoded, &restored); err != nil || restored != uncertain {
		t.Fatalf("restart lost immutable state: err=%v restored=%+v", err, restored)
	}
	if err := restored.Validate(); err != nil || !restored.SubmissionFenced {
		t.Fatalf("restart lost submission fence: %v", err)
	}
	verified := restored
	verified.State = OrderStateVerifiedOutcome
	if err := restored.ValidateTransition(verified); err == nil {
		t.Fatal("uncertain attempt progressed without matching outcome evidence")
	}
	verified.Evidence = orderEvidenceFixture(t, verified.Intent, verified.Prepared, false)
	requireOrderTransition(t, restored, verified)
	quarantined := verified
	quarantined.State = OrderStateReconciliationRequired
	requireOrderTransition(t, verified, quarantined)
	requireOrderTransition(t, quarantined, verified)
	accounted := verified
	accounted.State = OrderStateAccounted
	requireOrderTransition(t, verified, accounted)
}

func TestOrderRejectsIllegalAndRegressiveTransitions(t *testing.T) {
	for _, pair := range [][2]OrderState{
		{OrderStateIntent, OrderStateSubmitting}, {OrderStateIntent, OrderStateVerifiedOutcome},
		{OrderStatePrepared, OrderStateIntent}, {OrderStatePrepared, OrderStateAccounted},
		{OrderStateSubmitting, OrderStatePrepared}, {OrderStateSubmitting, OrderStateIntent},
		{OrderStateSubmitting, OrderStateAbortedNotSent}, {OrderStateSubmitting, OrderStateAccounted},
		{OrderStateReconciliationRequired, OrderStateSubmitting}, {OrderStateReconciliationRequired, OrderStatePrepared},
		{OrderStateReconciliationRequired, OrderStateAbortedNotSent}, {OrderStateReconciliationRequired, OrderStateAccounted},
		{OrderStateVerifiedOutcome, OrderStateSubmitting}, {OrderStateVerifiedOutcome, OrderStateAbortedNotSent},
		{OrderStateAccounted, OrderStateReconciliationRequired}, {OrderStateAccounted, OrderStateVerifiedOutcome},
		{OrderStateAbortedNotSent, OrderStateIntent},
	} {
		t.Run(string(pair[0])+"/"+string(pair[1]), func(t *testing.T) {
			from, to := orderAttemptFixture(t, SideBuy, pair[0]), orderAttemptFixture(t, SideBuy, pair[1])
			if err := from.ValidateTransition(to); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("unsafe transition accepted: %v", err)
			}
		})
	}
}

func TestOrderRejectsMissingAndMalformedIntent(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*OrderIntent)
	}{
		{"chain", func(i *OrderIntent) { i.Identity.Chain = "ethereum" }},
		{"network missing", func(i *OrderIntent) { i.Identity.Network = "" }},
		{"network unknown", func(i *OrderIntent) { i.Identity.Network = "unknown" }},
		{"genesis missing", func(i *OrderIntent) { i.Identity.GenesisHash = "" }},
		{"genesis zero", func(i *OrderIntent) { i.Identity.GenesisHash = (solana.Hash{}).String() }},
		{"genesis malformed", func(i *OrderIntent) { i.Identity.GenesisHash = "not a hash" }},
		{"wallet missing", func(i *OrderIntent) { i.Identity.Wallet = "" }},
		{"wallet zero", func(i *OrderIntent) { i.Identity.Wallet = (solana.PublicKey{}).String() }},
		{"operator missing", func(i *OrderIntent) { i.Identity.OperatorID = 0 }},
		{"operator negative", func(i *OrderIntent) { i.Identity.OperatorID = -7 }},
		{"order missing", func(i *OrderIntent) { i.Identity.OrderID = "" }},
		{"order padded", func(i *OrderIntent) { i.Identity.OrderID += " " }},
		{"origin missing", func(i *OrderIntent) { i.Identity.OriginID = "" }},
		{"origin controls", func(i *OrderIntent) { i.Identity.OriginID = "event\nnext" }},
		{"origin oversized", func(i *OrderIntent) { i.Identity.OriginID = strings.Repeat("a", 257) }},
		{"mint missing", func(i *OrderIntent) { i.Token = "" }},
		{"side missing", func(i *OrderIntent) { i.Side = "" }},
		{"side unknown", func(i *OrderIntent) { i.Side = "transfer" }},
		{"input zero", func(i *OrderIntent) { i.Bounds.InputRaw = 0 }},
		{"minimum zero", func(i *OrderIntent) { i.Bounds.MinOutputRaw = 0 }},
		{"debit ceiling zero", func(i *OrderIntent) { i.Bounds.MaxSOLDebitLamports = 0 }},
		{"fee ceiling zero", func(i *OrderIntent) { i.Bounds.MaxFeeLamports = 0 }},
		{"fee above debit ceiling", func(i *OrderIntent) { i.Bounds.MaxFeeLamports = 1201 }},
		{"input above budget", func(i *OrderIntent) { i.Bounds.InputRaw = 1201 }},
		{"buy budget overflow", func(i *OrderIntent) {
			i.Bounds.InputRaw = OrderAmount(math.MaxUint64)
			i.Bounds.MaxSOLDebitLamports = OrderAmount(math.MaxUint64)
		}},
		{"buy with position", func(i *OrderIntent) { i.Position.ID = 17 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i := orderIntentFixture(SideBuy)
			tc.edit(&i)
			if err := i.Validate(); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("malformed intent accepted: %v", err)
			}
			if _, err := i.Digest(); err == nil {
				t.Fatal("invalid intent acquired a canonical identity digest")
			}
		})
	}
	for _, edit := range []func(*OrderIntent){
		func(i *OrderIntent) { i.Position = OrderPosition{} },
		func(i *OrderIntent) { i.Position.ID = 0 },
		func(i *OrderIntent) { i.Position.Generation = "" },
		func(i *OrderIntent) { i.Position.QuantityRaw = 999 },
		func(i *OrderIntent) { i.Position.CostLamports = 0 },
	} {
		i := orderIntentFixture(SideSell)
		edit(&i)
		if err := i.Validate(); err == nil {
			t.Fatal("sell without exact frozen position identity/quantity/basis accepted")
		}
	}
}

func TestOrderRejectsInvalidSnapshotAndPreparation(t *testing.T) {
	for _, edit := range []func(*OrderAttempt){
		func(a *OrderAttempt) { a.State = "" },
		func(a *OrderAttempt) { a.State = "SENT" },
		func(a *OrderAttempt) { a.Prepared = OrderPreparation{} },
		func(a *OrderAttempt) { a.Prepared.IntentDigest = strings.Repeat("ef", 32) },
		func(a *OrderAttempt) { a.Prepared.Signature = "" },
		func(a *OrderAttempt) { a.Prepared.Signature = (solana.Signature{}).String() },
		func(a *OrderAttempt) { a.Prepared.Signature = a.Intent.Identity.Wallet },
		func(a *OrderAttempt) { a.Prepared.MessageDigest = "abc" },
		func(a *OrderAttempt) { a.Prepared.MessageDigest = strings.Repeat("AB", 32) },
		func(a *OrderAttempt) { a.Prepared.MessageDigest = strings.Repeat("00", 32) },
		func(a *OrderAttempt) { a.Prepared.RecentBlockhash = "" },
		func(a *OrderAttempt) { a.Prepared.LastValidBlockHeight = 0 },
		func(a *OrderAttempt) { a.SubmissionFenced = true },
	} {
		a := orderAttemptFixture(t, SideBuy, OrderStatePrepared)
		edit(&a)
		if err := a.Validate(); err == nil {
			t.Fatalf("invalid prepared snapshot accepted: %+v", a)
		}
	}
	for _, state := range []OrderState{OrderStateSubmitting, OrderStateReconciliationRequired, OrderStateVerifiedOutcome, OrderStateAccounted} {
		a := orderAttemptFixture(t, SideBuy, state)
		a.SubmissionFenced = false
		if err := a.Validate(); err == nil {
			t.Fatalf("%s accepted a lost submission fence", state)
		}
	}
	a := orderAttemptFixture(t, SideBuy, OrderStateIntent)
	a.Prepared = orderPreparedFixture(t, a.Intent)
	if err := a.Validate(); err == nil {
		t.Fatal("intent state accepted premature preparation")
	}
}

func TestOrderImmutableIdentityPreparationAndEvidence(t *testing.T) {
	for _, edit := range []func(*OrderAttempt){
		func(a *OrderAttempt) { a.Intent.Identity.OrderID = "another-order" },
		func(a *OrderAttempt) { a.Intent.Identity.OriginID = "another-origin" },
		func(a *OrderAttempt) { a.Intent.Identity.Wallet = (solana.PublicKey{6}).String() },
		func(a *OrderAttempt) { a.Intent.Identity.OperatorID++ },
		func(a *OrderAttempt) { a.Intent.Bounds.MinOutputRaw++ },
		func(a *OrderAttempt) { a.Intent.Position.Generation = "another-entry" },
	} {
		before := orderAttemptFixture(t, SideSell, OrderStateIntent)
		after := before
		edit(&after)
		if err := after.Validate(); err != nil {
			t.Fatal("mutation fixture must remain independently valid:", err)
		}
		if err := before.ValidateTransition(after); err == nil {
			t.Fatal("immutable intent identity changed")
		}
	}
	before := orderAttemptFixture(t, SideBuy, OrderStatePrepared)
	after := before
	after.Prepared.Signature = (solana.Signature{8}).String()
	if err := before.ValidateTransition(after); err == nil {
		t.Fatal("same-state replay replaced prepared transaction identity")
	}
	after.State, after.SubmissionFenced = OrderStateSubmitting, true
	if err := before.ValidateTransition(after); err == nil {
		t.Fatal("submission fence replaced prepared transaction identity")
	}
	before = orderAttemptFixture(t, SideBuy, OrderStateVerifiedOutcome)
	after = before
	after.Evidence.Slot++
	if err := after.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := before.ValidateTransition(after); err == nil {
		t.Fatal("repeated verification replaced immutable evidence")
	}
	after.State = OrderStateAccounted
	if err := before.ValidateTransition(after); err == nil {
		t.Fatal("accounting replaced immutable evidence")
	}
}

func TestOrderRejectsUnboundOrContradictoryEvidence(t *testing.T) {
	for _, edit := range []func(*OrderAttempt){
		func(a *OrderAttempt) { a.Evidence = OrderEvidence{} },
		func(a *OrderAttempt) { a.Evidence.PreparationDigest = strings.Repeat("ef", 32) },
		func(a *OrderAttempt) { a.Evidence.Signature = (solana.Signature{8}).String() },
		func(a *OrderAttempt) { a.Evidence.Commitment = "confirmed" },
		func(a *OrderAttempt) { a.Evidence.Slot = 0 },
		func(a *OrderAttempt) { a.Evidence.Outcome = "not-found" },
		func(a *OrderAttempt) { a.Evidence.InputRaw-- },
		func(a *OrderAttempt) { a.Evidence.OutputRaw = 99 },
		func(a *OrderAttempt) { a.Evidence.SOLDebitLamports = 1201 },
		func(a *OrderAttempt) { a.Evidence.SOLCreditLamports = 1 },
		func(a *OrderAttempt) { a.Evidence.SOLDebitLamports = 0 },
		func(a *OrderAttempt) { a.Evidence.FeeLamports = 0 },
		func(a *OrderAttempt) { a.Evidence.FeeLamports = 201 },
		func(a *OrderAttempt) { a.Evidence.FailureDigest = strings.Repeat("cd", 32) },
	} {
		a := orderAttemptFixture(t, SideBuy, OrderStateVerifiedOutcome)
		edit(&a)
		if err := a.Validate(); err == nil {
			t.Fatalf("unbound or contradictory evidence accepted: %+v", a.Evidence)
		}
	}
	// Matching evidence cannot be attached to a state before submission.
	a := orderAttemptFixture(t, SideBuy, OrderStateVerifiedOutcome)
	a.State, a.SubmissionFenced = OrderStatePrepared, false
	if err := a.Validate(); err == nil {
		t.Fatal("prepared state accepted outcome evidence")
	}
}

func TestOrderFailedTransactionHasOnlyNativeFeeOutcome(t *testing.T) {
	for _, side := range []Side{SideBuy, SideSell} {
		before := orderAttemptFixture(t, side, OrderStateSubmitting)
		after := before
		after.State = OrderStateVerifiedOutcome
		after.Evidence = orderEvidenceFixture(t, after.Intent, after.Prepared, true)
		requireOrderTransition(t, before, after)
		accounted := after
		accounted.State = OrderStateAccounted
		requireOrderTransition(t, after, accounted)
		for _, edit := range []func(*OrderEvidence){
			func(e *OrderEvidence) { e.InputRaw = 1 },
			func(e *OrderEvidence) { e.OutputRaw = 1 },
			func(e *OrderEvidence) { e.SOLCreditLamports = 1 },
			func(e *OrderEvidence) { e.FeeLamports = 0; e.SOLDebitLamports = 0 },
			func(e *OrderEvidence) { e.SOLDebitLamports++ },
			func(e *OrderEvidence) { e.FailureDigest = "" },
		} {
			bad := after
			edit(&bad.Evidence)
			if err := bad.Validate(); err == nil {
				t.Fatal("failed transaction fabricated a fill or lost its fee/error evidence")
			}
		}
	}
}

func TestOrderFilledBuyRequiresInputAndFeeDebit(t *testing.T) {
	for _, tc := range []struct {
		name              string
		input, debit, max OrderAmount
		valid             bool
	}{
		{"below fee", 1000, 99, 1200, false},
		{"below input", 1000, 999, 1200, false},
		{"input without fee", 1000, 1000, 1200, false},
		{"one below input plus fee", 1000, 1099, 1200, false},
		{"exact input plus fee", 1000, 1100, 1200, true},
		{"at debit ceiling", 1000, 1200, 1200, true},
		{"above debit ceiling", 1000, 1201, 1200, false},
		{"large exact debit", math.MaxUint64 - 200, math.MaxUint64 - 100, math.MaxUint64, true},
		{"large under debit", math.MaxUint64 - 200, math.MaxUint64 - 101, math.MaxUint64, false},
		{"large input tiny debit", math.MaxUint64 - 200, 99, math.MaxUint64, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := orderAttemptFixture(t, SideBuy, OrderStateSubmitting)
			before.Intent.Bounds.InputRaw, before.Intent.Bounds.MaxSOLDebitLamports = tc.input, tc.max
			before.Prepared = orderPreparedFixture(t, before.Intent)
			after := before
			after.State = OrderStateVerifiedOutcome
			after.Evidence = orderEvidenceFixture(t, after.Intent, after.Prepared, false)
			after.Evidence.SOLDebitLamports = tc.debit
			bindOrderReceiptFixture(t, &after)
			if err := before.ValidateTransition(after); (err == nil) != tc.valid {
				t.Fatalf("buy input=%d fee=100 debit=%d max=%d valid=%t: %v", tc.input, tc.debit, tc.max, tc.valid, err)
			}
			accounted := after
			accounted.State = OrderStateAccounted
			if err := accounted.Validate(); (err == nil) != tc.valid {
				t.Fatalf("accounted buy accepted inconsistent native amounts: %v", err)
			}
			if tc.valid {
				err := after.ValidateTransition(accounted)
				wantAccounting := after.Evidence.ReceiptProfile.RentLockedLamports == 0
				if (err == nil) != wantAccounting {
					t.Fatalf("new accounting must hold observed rent without changing gross bounds: %v", err)
				}
			}
		})
	}
}

func TestOrderFilledSellRequiresSeparateBoundedFeeAndProceeds(t *testing.T) {
	for _, tc := range []struct {
		name                       string
		debit, credit, output, fee OrderAmount
		valid                      bool
	}{
		{"fee plus proceeds", 100, 600, 600, 100, true},
		{"fee plus other bounded cost", 150, 600, 600, 100, true},
		{"at debit ceiling", 1200, 600, 600, 100, true},
		{"at output minimum and zero net change", 100, 100, 100, 100, true},
		{"large exact proceeds", 100, math.MaxUint64, math.MaxUint64, 100, true},
		{"debit below fee", 99, 600, 600, 100, false},
		{"debit above ceiling", 1201, 600, 600, 100, false},
		{"missing fee", 100, 600, 600, 0, false},
		{"fee above ceiling", 201, 600, 600, 201, false},
		{"missing fee debit", 0, 600, 600, 100, false},
		{"zero proceeds", 100, 0, 600, 100, false},
		{"zero proceeds and zero debit", 0, 0, 600, 100, false},
		{"zero output", 100, 0, 0, 100, false},
		{"proceeds below minimum", 100, 99, 99, 100, false},
		{"proceeds below claimed output", 100, 599, 600, 100, false},
		{"proceeds above claimed output", 100, 601, 600, 100, false},
		{"net proceeds cannot stand for gross output", 0, 500, 600, 100, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := orderAttemptFixture(t, SideSell, OrderStateSubmitting)
			after := before
			after.State = OrderStateVerifiedOutcome
			after.Evidence = orderEvidenceFixture(t, after.Intent, after.Prepared, false)
			e := &after.Evidence
			e.SOLDebitLamports, e.SOLCreditLamports, e.OutputRaw, e.FeeLamports = tc.debit, tc.credit, tc.output, tc.fee
			bindOrderReceiptFixture(t, &after)
			if err := before.ValidateTransition(after); (err == nil) != tc.valid {
				t.Fatalf("sell debit=%d credit=%d output=%d fee=%d valid=%t: %v", tc.debit, tc.credit, tc.output, tc.fee, tc.valid, err)
			}
			accounted := after
			accounted.State = OrderStateAccounted
			if err := accounted.Validate(); (err == nil) != tc.valid {
				t.Fatalf("accounted sell accepted inconsistent native amounts: %v", err)
			}
			if tc.valid {
				err := after.ValidateTransition(accounted)
				wantAccounting := after.Evidence.ReceiptProfile.RentLockedLamports == 0
				if (err == nil) != wantAccounting {
					t.Fatalf("new accounting must hold observed rent without changing gross bounds: %v", err)
				}
			}
		})
	}
}

func TestOrderSellRequiresObservedNativeAmounts(t *testing.T) {
	a := orderAttemptFixture(t, SideSell, OrderStateVerifiedOutcome)
	a.Evidence.SOLDebitLamports, a.Evidence.SOLCreditLamports = 100, 600
	data, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	var evidence map[string]json.RawMessage
	if err := json.Unmarshal(fields["evidence"], &evidence); err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{"missing", "false", "true"} {
		t.Run(marker, func(t *testing.T) {
			delete(evidence, "native_delta_observed")
			if marker != "missing" {
				evidence["native_delta_observed"] = json.RawMessage(marker)
			}
			fields["evidence"], err = json.Marshal(evidence)
			if err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(fields)
			if err != nil {
				t.Fatal(err)
			}
			var restored OrderAttempt
			if err := json.Unmarshal(encoded, &restored); err != nil {
				t.Fatal(err)
			}
			if err := restored.Validate(); (err == nil) != (marker == "true") {
				t.Fatalf("native delta observation=%s, validation=%v", marker, err)
			}
		})
	}
}

func TestOrderTransitionRejectsInvalidPriorOrNextSnapshot(t *testing.T) {
	valid := orderAttemptFixture(t, SideBuy, OrderStateSubmitting)
	for _, edit := range []func(*OrderAttempt){
		func(a *OrderAttempt) { a.SubmissionFenced = false },
		func(a *OrderAttempt) { a.State = "UNKNOWN" },
		func(a *OrderAttempt) { a.Intent.Identity.OrderID = "" },
	} {
		invalid := valid
		edit(&invalid)
		if err := invalid.ValidateTransition(valid); err == nil {
			t.Fatal("corrupted prior record was treated as a valid transition source")
		}
		if err := valid.ValidateTransition(invalid); err == nil {
			t.Fatal("valid prior record transitioned to a corrupted snapshot")
		}
	}
}

func TestOrderDigestsAreStableAndBindPreparation(t *testing.T) {
	i := orderIntentFixture(SideSell)
	original, err := i.Digest()
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(i)
	if err != nil {
		t.Fatal(err)
	}
	var restored OrderIntent
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if digest, err := restored.Digest(); err != nil || digest != original {
		t.Fatalf("restart changed intent identity: %q %v", digest, err)
	}
	prepared := orderPreparedFixture(t, i)
	originalPrepared, err := prepared.Digest()
	if err != nil {
		t.Fatal(err)
	}
	for _, edit := range []func(*OrderPreparation){
		func(p *OrderPreparation) { p.IntentDigest = strings.Repeat("ef", 32) },
		func(p *OrderPreparation) { p.Signature = (solana.Signature{8}).String() },
		func(p *OrderPreparation) { p.MessageDigest = strings.Repeat("cd", 32) },
		func(p *OrderPreparation) { p.RecentBlockhash = (solana.Hash{9}).String() },
		func(p *OrderPreparation) { p.LastValidBlockHeight++ },
	} {
		changed := prepared
		edit(&changed)
		if digest, err := changed.Digest(); err != nil || digest == originalPrepared {
			t.Fatalf("changed preparation retained identity: %q %v", digest, err)
		}
	}
}

func TestOrderReceiptProfileRoundTripAndLegacyHold(t *testing.T) {
	current := orderAttemptFixture(t, SideBuy, OrderStateVerifiedOutcome)
	originalDigest := current.Evidence.ReceiptDigest
	encoded, err := json.Marshal(current)
	if err != nil {
		t.Fatal(err)
	}
	var restored OrderAttempt
	if err := json.Unmarshal(encoded, &restored); err != nil {
		t.Fatal(err)
	}
	if err := restored.Validate(); err != nil || restored.Evidence.ReceiptDigest != originalDigest || restored.Evidence.ReceiptProfile != current.Evidence.ReceiptProfile {
		t.Fatalf("receipt profile did not survive snapshot round trip: %v", err)
	}
	for _, mutate := range []func(*OrderReceiptProfile){
		func(r *OrderReceiptProfile) { r.PriorityFeeLamports++ },
		func(r *OrderReceiptProfile) { r.InputObserved = false },
		func(r *OrderReceiptProfile) { r.PreparationDigest = strings.Repeat("ef", 32) },
	} {
		bad := restored
		mutate(&bad.Evidence.ReceiptProfile)
		if err := bad.Validate(); err == nil {
			t.Fatal("mutated receipt profile passed immutable snapshot validation")
		}
	}

	legacy := restored
	legacy.Evidence.ReceiptProfile, legacy.Evidence.ReceiptDigest = OrderReceiptProfile{}, ""
	encoded, err = json.Marshal(legacy)
	if err != nil {
		t.Fatal(err)
	}
	var oldSnapshot OrderAttempt
	if err := json.Unmarshal(encoded, &oldSnapshot); err != nil || oldSnapshot.Validate() != nil {
		t.Fatalf("legacy aggregate snapshot stopped being readable: %v", err)
	}
	accounted := oldSnapshot
	accounted.State = OrderStateAccounted
	if err := oldSnapshot.ValidateTransition(accounted); err == nil {
		t.Fatal("legacy aggregate-only outcome advanced to accounting")
	}
	submitting := orderAttemptFixture(t, SideBuy, OrderStateSubmitting)
	legacyOutcome := submitting
	legacyOutcome.State = OrderStateVerifiedOutcome
	legacyOutcome.Evidence = orderEvidenceFixture(t, submitting.Intent, submitting.Prepared, false)
	legacyOutcome.Evidence.ReceiptProfile, legacyOutcome.Evidence.ReceiptDigest = OrderReceiptProfile{}, ""
	if err := submitting.ValidateTransition(legacyOutcome); err == nil {
		t.Fatal("new aggregate-only outcome was recorded without a receipt profile")
	}
}

func TestLegacyOrderEvidenceJSONShapePreserved(t *testing.T) {
	const legacy = `{"preparation_digest":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","signature":"11111111111111111111111111111111","outcome":"FILLED","commitment":"finalized","slot":"42","input_raw":"100","output_raw":"200","native_delta_observed":true,"sol_debit_lamports":"101","sol_credit_lamports":"0","fee_lamports":"1","failure_digest":""}`
	var evidence OrderEvidence
	if err := json.Unmarshal([]byte(legacy), &evidence); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(evidence)
	if err != nil {
		t.Fatal(err)
	}
	var want, got map[string]json.RawMessage
	if err := json.Unmarshal([]byte(legacy), &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("legacy evidence JSON changed on read/write: got %s, want %s", encoded, legacy)
	}
}

func TestOrderReceiptProfileRetainsRentReleaseWithoutAccountingIt(t *testing.T) {
	a := orderAttemptFixture(t, SideBuy, OrderStateVerifiedOutcome)
	r := a.Evidence.ReceiptProfile
	a.Evidence.SOLDebitLamports = 1120
	r.RentLockedLamports, r.RentReleasedLamports = 20, 5
	r.WalletBeforeLamports, r.WalletAfterLamports = 10000, 8885
	digest, err := r.Digest()
	if err != nil {
		t.Fatal(err)
	}
	a.Evidence.ReceiptProfile, a.Evidence.ReceiptDigest = r, digest
	if err := a.Validate(); err != nil {
		t.Fatalf("separately retained rent release or gross debit rejected: %v", err)
	}
	accounted := a
	accounted.State = OrderStateAccounted
	if err := a.ValidateTransition(accounted); err == nil {
		t.Fatal("rent release entered accounting without supported PnL treatment")
	}
}

func TestOrderRawAmountsRejectLossyJSON(t *testing.T) {
	for _, value := range []OrderAmount{0, 1, 1<<53 + 1, OrderAmount(math.MaxUint64)} {
		encoded, err := json.Marshal(value)
		if err != nil || len(encoded) < 3 || encoded[0] != '"' {
			t.Fatalf("raw integer was not emitted as an exact decimal string: %s %v", encoded, err)
		}
		var decoded OrderAmount
		if err := json.Unmarshal(encoded, &decoded); err != nil || decoded != value {
			t.Fatalf("raw integer lost precision: %s -> %d: %v", encoded, decoded, err)
		}
	}
	for _, input := range []string{`1`, `9007199254740993`, `"18446744073709551616"`, `"-1"`, `"1.0"`, `"1e3"`, `"+1"`, `"01"`, `" 1"`, `null`, `true`, `""`} {
		original := OrderAmount(19)
		if err := json.Unmarshal([]byte(input), &original); err == nil || original != 19 {
			t.Fatalf("lossy/invalid raw amount changed value: %s -> %d err=%v", input, original, err)
		}
	}
	// Identity IDs also use quoted integer JSON; no float intermediary.
	a := orderAttemptFixture(t, SideSell, OrderStatePrepared)
	a.Intent.Identity.OperatorID, a.Intent.Position.ID = math.MaxInt64, math.MaxInt64
	a.Prepared = orderPreparedFixture(t, a.Intent)
	data, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	var decoded OrderAttempt
	if err := json.Unmarshal(data, &decoded); err != nil || decoded != a {
		t.Fatalf("large operator/position identity lost precision: %v", err)
	}
}

var f1aLiteralFixtures = []struct {
	name, payload, intentDigest, preparationDigest, receiptDigest string
	allowNewAccounting                                            bool
}{
	{"buy_zero", `{"intent":{"identity":{"chain":"solana","network":"localnet","genesis_hash":"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","wallet":"8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","operator_id":"7","order_id":"order-fixture","origin_id":"event:fixture"},"token":"CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","side":"buy","bounds":{"input_raw":"1000","min_output_raw":"100","max_sol_debit_lamports":"1200","max_fee_lamports":"200"},"position":{"id":"0","generation":"","quantity_raw":"0","cost_lamports":"0"}},"state":"VERIFIED_OUTCOME","submission_fenced":true,"prepared":{"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","message_digest":"abababababababababababababababababababababababababababababababab","recent_blockhash":"LX3EUdRUBUa3TbsYXLEUdj9J3prXkWXvLYSWyYyc2Jj","last_valid_block_height":"100"},"evidence":{"preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","outcome":"FILLED","commitment":"finalized","slot":"42","input_raw":"1000","output_raw":"600","native_delta_observed":true,"sol_debit_lamports":"1100","sol_credit_lamports":"0","fee_lamports":"100","failure_digest":"","receipt_profile":{"version":1,"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","input_raw":"1000","input_observed":true,"output_raw":"600","output_observed":true,"base_fee_lamports":"100","base_fee_observed":true,"priority_fee_lamports":"0","priority_fee_observed":true,"tip_lamports":"0","tip_observed":true,"rent_locked_lamports":"0","rent_locked_observed":true,"rent_released_lamports":"0","rent_released_observed":true,"wallet_before_lamports":"10000","wallet_before_observed":true,"wallet_after_lamports":"8900","wallet_after_observed":true},"receipt_digest":"f120c40c5854497383c86376c7286377d39a70b1a6801c107681c37e6b7687d9"}}`, "3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f", "053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c", "f120c40c5854497383c86376c7286377d39a70b1a6801c107681c37e6b7687d9", true},
	{"buy_locked", `{"intent":{"identity":{"chain":"solana","network":"localnet","genesis_hash":"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","wallet":"8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","operator_id":"7","order_id":"order-fixture","origin_id":"event:fixture"},"token":"CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","side":"buy","bounds":{"input_raw":"1000","min_output_raw":"100","max_sol_debit_lamports":"1200","max_fee_lamports":"200"},"position":{"id":"0","generation":"","quantity_raw":"0","cost_lamports":"0"}},"state":"VERIFIED_OUTCOME","submission_fenced":true,"prepared":{"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","message_digest":"abababababababababababababababababababababababababababababababab","recent_blockhash":"LX3EUdRUBUa3TbsYXLEUdj9J3prXkWXvLYSWyYyc2Jj","last_valid_block_height":"100"},"evidence":{"preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","outcome":"FILLED","commitment":"finalized","slot":"42","input_raw":"1000","output_raw":"600","native_delta_observed":true,"sol_debit_lamports":"1120","sol_credit_lamports":"0","fee_lamports":"100","failure_digest":"","receipt_profile":{"version":1,"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","input_raw":"1000","input_observed":true,"output_raw":"600","output_observed":true,"base_fee_lamports":"100","base_fee_observed":true,"priority_fee_lamports":"0","priority_fee_observed":true,"tip_lamports":"0","tip_observed":true,"rent_locked_lamports":"20","rent_locked_observed":true,"rent_released_lamports":"0","rent_released_observed":true,"wallet_before_lamports":"10000","wallet_before_observed":true,"wallet_after_lamports":"8880","wallet_after_observed":true},"receipt_digest":"e47159476805a9492b4c4dd2b239a2c3177ceeadf29b65a0cb555061fe0f1acb"}}`, "3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f", "053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c", "e47159476805a9492b4c4dd2b239a2c3177ceeadf29b65a0cb555061fe0f1acb", false},
	{"buy_released", `{"intent":{"identity":{"chain":"solana","network":"localnet","genesis_hash":"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","wallet":"8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","operator_id":"7","order_id":"order-fixture","origin_id":"event:fixture"},"token":"CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","side":"buy","bounds":{"input_raw":"1000","min_output_raw":"100","max_sol_debit_lamports":"1200","max_fee_lamports":"200"},"position":{"id":"0","generation":"","quantity_raw":"0","cost_lamports":"0"}},"state":"VERIFIED_OUTCOME","submission_fenced":true,"prepared":{"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","message_digest":"abababababababababababababababababababababababababababababababab","recent_blockhash":"LX3EUdRUBUa3TbsYXLEUdj9J3prXkWXvLYSWyYyc2Jj","last_valid_block_height":"100"},"evidence":{"preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","outcome":"FILLED","commitment":"finalized","slot":"42","input_raw":"1000","output_raw":"600","native_delta_observed":true,"sol_debit_lamports":"1100","sol_credit_lamports":"0","fee_lamports":"100","failure_digest":"","receipt_profile":{"version":1,"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","input_raw":"1000","input_observed":true,"output_raw":"600","output_observed":true,"base_fee_lamports":"100","base_fee_observed":true,"priority_fee_lamports":"0","priority_fee_observed":true,"tip_lamports":"0","tip_observed":true,"rent_locked_lamports":"0","rent_locked_observed":true,"rent_released_lamports":"5","rent_released_observed":true,"wallet_before_lamports":"10000","wallet_before_observed":true,"wallet_after_lamports":"8905","wallet_after_observed":true},"receipt_digest":"690cf61abb03ff330b776a4e8726741d0aa9785b598455784b041544cb02aa05"}}`, "3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f", "053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c", "690cf61abb03ff330b776a4e8726741d0aa9785b598455784b041544cb02aa05", false},
	{"buy_both", `{"intent":{"identity":{"chain":"solana","network":"localnet","genesis_hash":"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","wallet":"8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","operator_id":"7","order_id":"order-fixture","origin_id":"event:fixture"},"token":"CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","side":"buy","bounds":{"input_raw":"1000","min_output_raw":"100","max_sol_debit_lamports":"1200","max_fee_lamports":"200"},"position":{"id":"0","generation":"","quantity_raw":"0","cost_lamports":"0"}},"state":"VERIFIED_OUTCOME","submission_fenced":true,"prepared":{"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","message_digest":"abababababababababababababababababababababababababababababababab","recent_blockhash":"LX3EUdRUBUa3TbsYXLEUdj9J3prXkWXvLYSWyYyc2Jj","last_valid_block_height":"100"},"evidence":{"preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","outcome":"FILLED","commitment":"finalized","slot":"42","input_raw":"1000","output_raw":"600","native_delta_observed":true,"sol_debit_lamports":"1120","sol_credit_lamports":"0","fee_lamports":"100","failure_digest":"","receipt_profile":{"version":1,"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","input_raw":"1000","input_observed":true,"output_raw":"600","output_observed":true,"base_fee_lamports":"100","base_fee_observed":true,"priority_fee_lamports":"0","priority_fee_observed":true,"tip_lamports":"0","tip_observed":true,"rent_locked_lamports":"20","rent_locked_observed":true,"rent_released_lamports":"5","rent_released_observed":true,"wallet_before_lamports":"10000","wallet_before_observed":true,"wallet_after_lamports":"8885","wallet_after_observed":true},"receipt_digest":"59a6da130006737c3a33bf943de135fca0aa868dc4a2c1508b5fb861a0a2268c"}}`, "3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f", "053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c", "59a6da130006737c3a33bf943de135fca0aa868dc4a2c1508b5fb861a0a2268c", false},
	{"buy_equal", `{"intent":{"identity":{"chain":"solana","network":"localnet","genesis_hash":"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","wallet":"8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","operator_id":"7","order_id":"order-fixture","origin_id":"event:fixture"},"token":"CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","side":"buy","bounds":{"input_raw":"1000","min_output_raw":"100","max_sol_debit_lamports":"1200","max_fee_lamports":"200"},"position":{"id":"0","generation":"","quantity_raw":"0","cost_lamports":"0"}},"state":"VERIFIED_OUTCOME","submission_fenced":true,"prepared":{"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","message_digest":"abababababababababababababababababababababababababababababababab","recent_blockhash":"LX3EUdRUBUa3TbsYXLEUdj9J3prXkWXvLYSWyYyc2Jj","last_valid_block_height":"100"},"evidence":{"preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","outcome":"FILLED","commitment":"finalized","slot":"42","input_raw":"1000","output_raw":"600","native_delta_observed":true,"sol_debit_lamports":"1120","sol_credit_lamports":"0","fee_lamports":"100","failure_digest":"","receipt_profile":{"version":1,"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","input_raw":"1000","input_observed":true,"output_raw":"600","output_observed":true,"base_fee_lamports":"100","base_fee_observed":true,"priority_fee_lamports":"0","priority_fee_observed":true,"tip_lamports":"0","tip_observed":true,"rent_locked_lamports":"20","rent_locked_observed":true,"rent_released_lamports":"20","rent_released_observed":true,"wallet_before_lamports":"10000","wallet_before_observed":true,"wallet_after_lamports":"8900","wallet_after_observed":true},"receipt_digest":"2fe0bac97138f2b8fd62a2194ddffede4351ea4390412e32217a9ff6d8c593d4"}}`, "3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f", "053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c", "2fe0bac97138f2b8fd62a2194ddffede4351ea4390412e32217a9ff6d8c593d4", false},
	{"buy_fee_only_failure", `{"intent":{"identity":{"chain":"solana","network":"localnet","genesis_hash":"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","wallet":"8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","operator_id":"7","order_id":"order-fixture","origin_id":"event:fixture"},"token":"CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","side":"buy","bounds":{"input_raw":"1000","min_output_raw":"100","max_sol_debit_lamports":"1200","max_fee_lamports":"200"},"position":{"id":"0","generation":"","quantity_raw":"0","cost_lamports":"0"}},"state":"VERIFIED_OUTCOME","submission_fenced":true,"prepared":{"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","message_digest":"abababababababababababababababababababababababababababababababab","recent_blockhash":"LX3EUdRUBUa3TbsYXLEUdj9J3prXkWXvLYSWyYyc2Jj","last_valid_block_height":"100"},"evidence":{"preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","outcome":"FAILED_ON_CHAIN","commitment":"finalized","slot":"42","input_raw":"0","output_raw":"0","native_delta_observed":true,"sol_debit_lamports":"100","sol_credit_lamports":"0","fee_lamports":"100","failure_digest":"cdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcd","receipt_profile":{"version":1,"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","input_raw":"0","input_observed":true,"output_raw":"0","output_observed":true,"base_fee_lamports":"100","base_fee_observed":true,"priority_fee_lamports":"0","priority_fee_observed":true,"tip_lamports":"0","tip_observed":true,"rent_locked_lamports":"0","rent_locked_observed":true,"rent_released_lamports":"0","rent_released_observed":true,"wallet_before_lamports":"10000","wallet_before_observed":true,"wallet_after_lamports":"9900","wallet_after_observed":true},"receipt_digest":"745b7cdc3507c61919b714486a35ca3787aa86657aefe3484e612a8527bb0ba4"}}`, "3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f", "053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c", "745b7cdc3507c61919b714486a35ca3787aa86657aefe3484e612a8527bb0ba4", true},
	{"sell_zero", `{"intent":{"identity":{"chain":"solana","network":"localnet","genesis_hash":"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","wallet":"8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","operator_id":"7","order_id":"order-fixture","origin_id":"event:fixture"},"token":"CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","side":"sell","bounds":{"input_raw":"1000","min_output_raw":"100","max_sol_debit_lamports":"1200","max_fee_lamports":"200"},"position":{"id":"17","generation":"entry-order:17","quantity_raw":"1000","cost_lamports":"9000"}},"state":"VERIFIED_OUTCOME","submission_fenced":true,"prepared":{"intent_digest":"aca652bfad037bc8e7f1d8e118503a1da516a6475f03b60af0b077c13df50178","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","message_digest":"abababababababababababababababababababababababababababababababab","recent_blockhash":"LX3EUdRUBUa3TbsYXLEUdj9J3prXkWXvLYSWyYyc2Jj","last_valid_block_height":"100"},"evidence":{"preparation_digest":"b98290f96d3b5db8a9d22cda87dce1fba3db5bba45da7e61790f808d4a04b1ff","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","outcome":"FILLED","commitment":"finalized","slot":"42","input_raw":"1000","output_raw":"600","native_delta_observed":true,"sol_debit_lamports":"100","sol_credit_lamports":"600","fee_lamports":"100","failure_digest":"","receipt_profile":{"version":1,"intent_digest":"aca652bfad037bc8e7f1d8e118503a1da516a6475f03b60af0b077c13df50178","preparation_digest":"b98290f96d3b5db8a9d22cda87dce1fba3db5bba45da7e61790f808d4a04b1ff","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","input_raw":"1000","input_observed":true,"output_raw":"600","output_observed":true,"base_fee_lamports":"100","base_fee_observed":true,"priority_fee_lamports":"0","priority_fee_observed":true,"tip_lamports":"0","tip_observed":true,"rent_locked_lamports":"0","rent_locked_observed":true,"rent_released_lamports":"0","rent_released_observed":true,"wallet_before_lamports":"10000","wallet_before_observed":true,"wallet_after_lamports":"10500","wallet_after_observed":true},"receipt_digest":"48baa0f7bd7f8b5382bac1f9dd99d6faa5036578ce05a4ca146b23abe79c25df"}}`, "aca652bfad037bc8e7f1d8e118503a1da516a6475f03b60af0b077c13df50178", "b98290f96d3b5db8a9d22cda87dce1fba3db5bba45da7e61790f808d4a04b1ff", "48baa0f7bd7f8b5382bac1f9dd99d6faa5036578ce05a4ca146b23abe79c25df", true},
	{"sell_locked", `{"intent":{"identity":{"chain":"solana","network":"localnet","genesis_hash":"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","wallet":"8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","operator_id":"7","order_id":"order-fixture","origin_id":"event:fixture"},"token":"CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","side":"sell","bounds":{"input_raw":"1000","min_output_raw":"100","max_sol_debit_lamports":"1200","max_fee_lamports":"200"},"position":{"id":"17","generation":"entry-order:17","quantity_raw":"1000","cost_lamports":"9000"}},"state":"VERIFIED_OUTCOME","submission_fenced":true,"prepared":{"intent_digest":"aca652bfad037bc8e7f1d8e118503a1da516a6475f03b60af0b077c13df50178","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","message_digest":"abababababababababababababababababababababababababababababababab","recent_blockhash":"LX3EUdRUBUa3TbsYXLEUdj9J3prXkWXvLYSWyYyc2Jj","last_valid_block_height":"100"},"evidence":{"preparation_digest":"b98290f96d3b5db8a9d22cda87dce1fba3db5bba45da7e61790f808d4a04b1ff","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","outcome":"FILLED","commitment":"finalized","slot":"42","input_raw":"1000","output_raw":"600","native_delta_observed":true,"sol_debit_lamports":"120","sol_credit_lamports":"600","fee_lamports":"100","failure_digest":"","receipt_profile":{"version":1,"intent_digest":"aca652bfad037bc8e7f1d8e118503a1da516a6475f03b60af0b077c13df50178","preparation_digest":"b98290f96d3b5db8a9d22cda87dce1fba3db5bba45da7e61790f808d4a04b1ff","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","input_raw":"1000","input_observed":true,"output_raw":"600","output_observed":true,"base_fee_lamports":"100","base_fee_observed":true,"priority_fee_lamports":"0","priority_fee_observed":true,"tip_lamports":"0","tip_observed":true,"rent_locked_lamports":"20","rent_locked_observed":true,"rent_released_lamports":"0","rent_released_observed":true,"wallet_before_lamports":"10000","wallet_before_observed":true,"wallet_after_lamports":"10480","wallet_after_observed":true},"receipt_digest":"a1be8d58da0960bb7fcd4e44d4362cb4f4f5b782a89c2db4dffea627f1170f04"}}`, "aca652bfad037bc8e7f1d8e118503a1da516a6475f03b60af0b077c13df50178", "b98290f96d3b5db8a9d22cda87dce1fba3db5bba45da7e61790f808d4a04b1ff", "a1be8d58da0960bb7fcd4e44d4362cb4f4f5b782a89c2db4dffea627f1170f04", false},
	{"sell_released", `{"intent":{"identity":{"chain":"solana","network":"localnet","genesis_hash":"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","wallet":"8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","operator_id":"7","order_id":"order-fixture","origin_id":"event:fixture"},"token":"CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","side":"sell","bounds":{"input_raw":"1000","min_output_raw":"100","max_sol_debit_lamports":"1200","max_fee_lamports":"200"},"position":{"id":"17","generation":"entry-order:17","quantity_raw":"1000","cost_lamports":"9000"}},"state":"VERIFIED_OUTCOME","submission_fenced":true,"prepared":{"intent_digest":"aca652bfad037bc8e7f1d8e118503a1da516a6475f03b60af0b077c13df50178","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","message_digest":"abababababababababababababababababababababababababababababababab","recent_blockhash":"LX3EUdRUBUa3TbsYXLEUdj9J3prXkWXvLYSWyYyc2Jj","last_valid_block_height":"100"},"evidence":{"preparation_digest":"b98290f96d3b5db8a9d22cda87dce1fba3db5bba45da7e61790f808d4a04b1ff","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","outcome":"FILLED","commitment":"finalized","slot":"42","input_raw":"1000","output_raw":"600","native_delta_observed":true,"sol_debit_lamports":"100","sol_credit_lamports":"600","fee_lamports":"100","failure_digest":"","receipt_profile":{"version":1,"intent_digest":"aca652bfad037bc8e7f1d8e118503a1da516a6475f03b60af0b077c13df50178","preparation_digest":"b98290f96d3b5db8a9d22cda87dce1fba3db5bba45da7e61790f808d4a04b1ff","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","input_raw":"1000","input_observed":true,"output_raw":"600","output_observed":true,"base_fee_lamports":"100","base_fee_observed":true,"priority_fee_lamports":"0","priority_fee_observed":true,"tip_lamports":"0","tip_observed":true,"rent_locked_lamports":"0","rent_locked_observed":true,"rent_released_lamports":"5","rent_released_observed":true,"wallet_before_lamports":"10000","wallet_before_observed":true,"wallet_after_lamports":"10505","wallet_after_observed":true},"receipt_digest":"6286fad94ae732750766bd91c01a814b6a8de3ac88379f7a001a2fd49aed7c50"}}`, "aca652bfad037bc8e7f1d8e118503a1da516a6475f03b60af0b077c13df50178", "b98290f96d3b5db8a9d22cda87dce1fba3db5bba45da7e61790f808d4a04b1ff", "6286fad94ae732750766bd91c01a814b6a8de3ac88379f7a001a2fd49aed7c50", false},
	{"sell_both", `{"intent":{"identity":{"chain":"solana","network":"localnet","genesis_hash":"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","wallet":"8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","operator_id":"7","order_id":"order-fixture","origin_id":"event:fixture"},"token":"CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","side":"sell","bounds":{"input_raw":"1000","min_output_raw":"100","max_sol_debit_lamports":"1200","max_fee_lamports":"200"},"position":{"id":"17","generation":"entry-order:17","quantity_raw":"1000","cost_lamports":"9000"}},"state":"VERIFIED_OUTCOME","submission_fenced":true,"prepared":{"intent_digest":"aca652bfad037bc8e7f1d8e118503a1da516a6475f03b60af0b077c13df50178","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","message_digest":"abababababababababababababababababababababababababababababababab","recent_blockhash":"LX3EUdRUBUa3TbsYXLEUdj9J3prXkWXvLYSWyYyc2Jj","last_valid_block_height":"100"},"evidence":{"preparation_digest":"b98290f96d3b5db8a9d22cda87dce1fba3db5bba45da7e61790f808d4a04b1ff","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","outcome":"FILLED","commitment":"finalized","slot":"42","input_raw":"1000","output_raw":"600","native_delta_observed":true,"sol_debit_lamports":"120","sol_credit_lamports":"600","fee_lamports":"100","failure_digest":"","receipt_profile":{"version":1,"intent_digest":"aca652bfad037bc8e7f1d8e118503a1da516a6475f03b60af0b077c13df50178","preparation_digest":"b98290f96d3b5db8a9d22cda87dce1fba3db5bba45da7e61790f808d4a04b1ff","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","input_raw":"1000","input_observed":true,"output_raw":"600","output_observed":true,"base_fee_lamports":"100","base_fee_observed":true,"priority_fee_lamports":"0","priority_fee_observed":true,"tip_lamports":"0","tip_observed":true,"rent_locked_lamports":"20","rent_locked_observed":true,"rent_released_lamports":"5","rent_released_observed":true,"wallet_before_lamports":"10000","wallet_before_observed":true,"wallet_after_lamports":"10485","wallet_after_observed":true},"receipt_digest":"8e0745287e225b79840a5bd9092ef3abd4980354fce16ec30c18f395753ff028"}}`, "aca652bfad037bc8e7f1d8e118503a1da516a6475f03b60af0b077c13df50178", "b98290f96d3b5db8a9d22cda87dce1fba3db5bba45da7e61790f808d4a04b1ff", "8e0745287e225b79840a5bd9092ef3abd4980354fce16ec30c18f395753ff028", false},
	{"sell_equal", `{"intent":{"identity":{"chain":"solana","network":"localnet","genesis_hash":"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","wallet":"8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","operator_id":"7","order_id":"order-fixture","origin_id":"event:fixture"},"token":"CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","side":"sell","bounds":{"input_raw":"1000","min_output_raw":"100","max_sol_debit_lamports":"1200","max_fee_lamports":"200"},"position":{"id":"17","generation":"entry-order:17","quantity_raw":"1000","cost_lamports":"9000"}},"state":"VERIFIED_OUTCOME","submission_fenced":true,"prepared":{"intent_digest":"aca652bfad037bc8e7f1d8e118503a1da516a6475f03b60af0b077c13df50178","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","message_digest":"abababababababababababababababababababababababababababababababab","recent_blockhash":"LX3EUdRUBUa3TbsYXLEUdj9J3prXkWXvLYSWyYyc2Jj","last_valid_block_height":"100"},"evidence":{"preparation_digest":"b98290f96d3b5db8a9d22cda87dce1fba3db5bba45da7e61790f808d4a04b1ff","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","outcome":"FILLED","commitment":"finalized","slot":"42","input_raw":"1000","output_raw":"600","native_delta_observed":true,"sol_debit_lamports":"120","sol_credit_lamports":"600","fee_lamports":"100","failure_digest":"","receipt_profile":{"version":1,"intent_digest":"aca652bfad037bc8e7f1d8e118503a1da516a6475f03b60af0b077c13df50178","preparation_digest":"b98290f96d3b5db8a9d22cda87dce1fba3db5bba45da7e61790f808d4a04b1ff","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","input_raw":"1000","input_observed":true,"output_raw":"600","output_observed":true,"base_fee_lamports":"100","base_fee_observed":true,"priority_fee_lamports":"0","priority_fee_observed":true,"tip_lamports":"0","tip_observed":true,"rent_locked_lamports":"20","rent_locked_observed":true,"rent_released_lamports":"20","rent_released_observed":true,"wallet_before_lamports":"10000","wallet_before_observed":true,"wallet_after_lamports":"10500","wallet_after_observed":true},"receipt_digest":"22e1da6059a9aa7adb87ffd65d167e90204985b84a4c5546ee189aef3b08ea56"}}`, "aca652bfad037bc8e7f1d8e118503a1da516a6475f03b60af0b077c13df50178", "b98290f96d3b5db8a9d22cda87dce1fba3db5bba45da7e61790f808d4a04b1ff", "22e1da6059a9aa7adb87ffd65d167e90204985b84a4c5546ee189aef3b08ea56", false},
	{"sell_fee_only_failure", `{"intent":{"identity":{"chain":"solana","network":"localnet","genesis_hash":"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","wallet":"8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","operator_id":"7","order_id":"order-fixture","origin_id":"event:fixture"},"token":"CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","side":"sell","bounds":{"input_raw":"1000","min_output_raw":"100","max_sol_debit_lamports":"1200","max_fee_lamports":"200"},"position":{"id":"17","generation":"entry-order:17","quantity_raw":"1000","cost_lamports":"9000"}},"state":"VERIFIED_OUTCOME","submission_fenced":true,"prepared":{"intent_digest":"aca652bfad037bc8e7f1d8e118503a1da516a6475f03b60af0b077c13df50178","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","message_digest":"abababababababababababababababababababababababababababababababab","recent_blockhash":"LX3EUdRUBUa3TbsYXLEUdj9J3prXkWXvLYSWyYyc2Jj","last_valid_block_height":"100"},"evidence":{"preparation_digest":"b98290f96d3b5db8a9d22cda87dce1fba3db5bba45da7e61790f808d4a04b1ff","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","outcome":"FAILED_ON_CHAIN","commitment":"finalized","slot":"42","input_raw":"0","output_raw":"0","native_delta_observed":true,"sol_debit_lamports":"100","sol_credit_lamports":"0","fee_lamports":"100","failure_digest":"cdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcd","receipt_profile":{"version":1,"intent_digest":"aca652bfad037bc8e7f1d8e118503a1da516a6475f03b60af0b077c13df50178","preparation_digest":"b98290f96d3b5db8a9d22cda87dce1fba3db5bba45da7e61790f808d4a04b1ff","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","input_raw":"0","input_observed":true,"output_raw":"0","output_observed":true,"base_fee_lamports":"100","base_fee_observed":true,"priority_fee_lamports":"0","priority_fee_observed":true,"tip_lamports":"0","tip_observed":true,"rent_locked_lamports":"0","rent_locked_observed":true,"rent_released_lamports":"0","rent_released_observed":true,"wallet_before_lamports":"10000","wallet_before_observed":true,"wallet_after_lamports":"9900","wallet_after_observed":true},"receipt_digest":"fb2ee5f9bcb7d7c3addbe130be0aca797d122dc0bc4d6ff56dc4694e9d442abe"}}`, "aca652bfad037bc8e7f1d8e118503a1da516a6475f03b60af0b077c13df50178", "b98290f96d3b5db8a9d22cda87dce1fba3db5bba45da7e61790f808d4a04b1ff", "fb2ee5f9bcb7d7c3addbe130be0aca797d122dc0bc4d6ff56dc4694e9d442abe", true},
}

const f1aLegacyAccountedLiteral = `{"intent":{"identity":{"chain":"solana","network":"localnet","genesis_hash":"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","wallet":"8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","operator_id":"7","order_id":"order-fixture","origin_id":"event:fixture"},"token":"CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","side":"buy","bounds":{"input_raw":"1000","min_output_raw":"100","max_sol_debit_lamports":"1200","max_fee_lamports":"200"},"position":{"id":"0","generation":"","quantity_raw":"0","cost_lamports":"0"}},"state":"ACCOUNTED","submission_fenced":true,"prepared":{"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","message_digest":"abababababababababababababababababababababababababababababababab","recent_blockhash":"LX3EUdRUBUa3TbsYXLEUdj9J3prXkWXvLYSWyYyc2Jj","last_valid_block_height":"100"},"evidence":{"preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","outcome":"FILLED","commitment":"finalized","slot":"42","input_raw":"1000","output_raw":"600","native_delta_observed":true,"sol_debit_lamports":"1120","sol_credit_lamports":"0","fee_lamports":"100","failure_digest":""}}`

func f1aLiteralAttempt(t *testing.T, index int) OrderAttempt {
	t.Helper()
	var a OrderAttempt
	if err := json.Unmarshal([]byte(f1aLiteralFixtures[index].payload), &a); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestF1AOverlayLiteralRentContainment(t *testing.T) {
	for index, tc := range f1aLiteralFixtures {
		t.Run(tc.name, func(t *testing.T) {
			a := f1aLiteralAttempt(t, index)
			original := a
			if err := a.Validate(); err != nil {
				t.Fatalf("rent fixture must be valid before containment: %v", err)
			}
			id, err := a.Intent.Digest()
			if err != nil || id != tc.intentDigest {
				t.Fatalf("literal intent digest mismatch: %s %v", id, err)
			}
			pd, err := a.Prepared.Digest()
			if err != nil || pd != tc.preparationDigest {
				t.Fatalf("literal preparation digest mismatch: %s %v", pd, err)
			}
			rd, err := a.Evidence.ReceiptProfile.Digest()
			if err != nil || rd != tc.receiptDigest || a.Evidence.ReceiptDigest != rd {
				t.Fatalf("literal receipt digest mismatch: %s %v", rd, err)
			}
			raw, err := json.Marshal(a)
			if err != nil || string(raw) != tc.payload {
				t.Fatalf("canonical fixture bytes changed: %v", err)
			}
			accounted := a
			accounted.State = OrderStateAccounted
			if err := accounted.Validate(); err != nil {
				t.Fatalf("historical accounted snapshot unreadable: %v", err)
			}
			for retry := 0; retry < 3; retry++ {
				err := a.ValidateTransition(accounted)
				if (err == nil) != tc.allowNewAccounting || (err != nil && !errors.Is(err, ErrUnavailable)) {
					t.Fatalf("new accounting allowed=%t expected=%t: %v", err == nil, tc.allowNewAccounting, err)
				}
				if a != original {
					t.Fatal("validation mutated prior snapshot")
				}
			}
			if err := accounted.ValidateTransition(accounted); err != nil {
				t.Fatalf("legacy accounted identical replay refused: %v", err)
			}
			encoded, err := json.Marshal(accounted)
			if err != nil {
				t.Fatal(err)
			}
			var restored OrderAttempt
			if err := json.Unmarshal(encoded, &restored); err != nil || restored != accounted {
				t.Fatalf("historical snapshot changed on restart: %v", err)
			}
			requireOrderTransition(t, restored, restored)
			submitting := a
			submitting.State = OrderStateSubmitting
			submitting.Evidence = OrderEvidence{}
			requireOrderTransition(t, submitting, a)
			reconcile := a
			reconcile.State = OrderStateReconciliationRequired
			requireOrderTransition(t, a, reconcile)
			requireOrderTransition(t, reconcile, a)
		})
	}
}

func TestF1AOverlayGrossBoundsAndRedigestedFailures(t *testing.T) {
	clean := f1aLiteralAttempt(t, 0)
	locked := f1aLiteralAttempt(t, 1)
	for _, tc := range []struct {
		name string
		base OrderAttempt
		edit func(*testing.T, *OrderAttempt)
	}{
		{"gross_ceiling_includes_rent", locked, func(t *testing.T, a *OrderAttempt) {
			a.Intent.Bounds.MaxSOLDebitLamports = 1119
			a.Intent.Bounds.MaxFeeLamports = 100
			a.Prepared = orderPreparedFixture(t, a.Intent)
			r := &a.Evidence.ReceiptProfile
			r.IntentDigest = a.Prepared.IntentDigest
			pd, err := a.Prepared.Digest()
			if err != nil {
				t.Fatal(err)
			}
			r.PreparationDigest = pd
			a.Evidence.PreparationDigest = pd
		}},
		{"wallet_delta_with_fresh_digest", clean, func(_ *testing.T, a *OrderAttempt) { a.Evidence.ReceiptProfile.WalletAfterLamports++ }},
		{"overflow_with_fresh_digest", clean, func(_ *testing.T, a *OrderAttempt) {
			a.Evidence.ReceiptProfile.RentLockedLamports = OrderAmount(math.MaxUint64)
		}},
		{"fee_sum_with_fresh_digest", clean, func(_ *testing.T, a *OrderAttempt) { a.Evidence.ReceiptProfile.PriorityFeeLamports = 1 }},
		{"failed_transaction_retains_no_rent", f1aLiteralAttempt(t, 5), func(_ *testing.T, a *OrderAttempt) { a.Evidence.ReceiptProfile.RentLockedLamports = 20 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := tc.base
			tc.edit(t, &bad)
			rd, err := bad.Evidence.ReceiptProfile.Digest()
			if err != nil {
				t.Fatalf("negative must have a current descriptive digest: %v", err)
			}
			bad.Evidence.ReceiptDigest = rd
			if err := bad.Validate(); err == nil {
				t.Fatal("invalid components passed with recomputed digest")
			}
			accounted := bad
			accounted.State = OrderStateAccounted
			if err := bad.ValidateTransition(accounted); err == nil {
				t.Fatal("invalid snapshot newly accounted")
			}
		})
	}
	for _, tc := range []struct {
		name string
		edit func(*OrderReceiptProfile)
	}{
		{"unobserved_zero_rent", func(r *OrderReceiptProfile) { r.RentLockedObserved = false }},
		{"unsupported_version", func(r *OrderReceiptProfile) { r.Version = 2 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := clean
			tc.edit(&bad.Evidence.ReceiptProfile)
			if err := bad.Validate(); err == nil {
				t.Fatal("unknown profile admitted")
			}
		})
	}
	if _, ok := orderReceiptSum(OrderAmount(math.MaxUint64), 1); ok {
		t.Fatal("gross component sum wrapped")
	}
}

// This harness measures only a synthetic caller of ValidateTransition. It is
// not the store, a SQL transaction, or proof of durable revision atomicity.
func TestF1AOverlaySyntheticCallerEffects(t *testing.T) {
	for index, tc := range f1aLiteralFixtures {
		t.Run(tc.name, func(t *testing.T) {
			current := f1aLiteralAttempt(t, index)
			revision, reservation, effects := 7, 1, 0
			apply := func(next OrderAttempt) error {
				if err := current.ValidateTransition(next); err != nil {
					return err
				}
				if current == next {
					return nil
				}
				current = next
				revision++
				reservation--
				effects++
				return nil
			}
			next := current
			next.State = OrderStateAccounted
			for retry := 0; retry < 3; retry++ {
				err := apply(next)
				if (err == nil) != tc.allowNewAccounting {
					t.Fatalf("allow=%t: %v", tc.allowNewAccounting, err)
				}
			}
			wantEffects := 0
			if tc.allowNewAccounting {
				wantEffects = 1
			}
			if effects != wantEffects || revision != 7+wantEffects || reservation != 1-wantEffects {
				t.Fatal("synthetic side effects differ")
			}
			raw, err := json.Marshal(current)
			if err != nil {
				t.Fatal(err)
			}
			var restored OrderAttempt
			if err := json.Unmarshal(raw, &restored); err != nil {
				t.Fatal(err)
			}
			current = restored
			_ = apply(next)
			if effects != wantEffects || revision != 7+wantEffects || reservation != 1-wantEffects {
				t.Fatal("synthetic restart repeated effect")
			}
		})
	}
}

func TestF1AOverlayHistoricalBasisRemainsOpen(t *testing.T) {
	entry := f1aLiteralAttempt(t, 1)
	accounted := entry
	accounted.State = OrderStateAccounted
	if err := accounted.Validate(); err != nil {
		t.Fatal(err)
	}
	sale := f1aLiteralAttempt(t, 6)
	sale.Intent.Position.CostLamports = 1120
	sale.Prepared = orderPreparedFixture(t, sale.Intent)
	sale.Evidence = orderEvidenceFixture(t, sale.Intent, sale.Prepared, false)
	closed := sale
	closed.State = OrderStateAccounted
	// F1-A deliberately cannot authenticate a zero-rent sale's entry lineage.
	requireOrderTransition(t, sale, closed)
	if pnl := int64(sale.Evidence.SOLCreditLamports) - int64(sale.Evidence.SOLDebitLamports) - int64(sale.Intent.Position.CostLamports); pnl != -620 {
		t.Fatalf("historical contaminated basis witness changed: %d", pnl)
	}
	if economic := int64(sale.Evidence.SOLCreditLamports) - int64(sale.Evidence.SOLDebitLamports) - 1100; economic != -600 {
		t.Fatalf("independent economic witness changed: %d", economic)
	}
}

func TestF1AOverlayAggregateLegacyAccountedReplay(t *testing.T) {
	var historical OrderAttempt
	if err := json.Unmarshal([]byte(f1aLegacyAccountedLiteral), &historical); err != nil {
		t.Fatal(err)
	}
	if historical.State != OrderStateAccounted || historical.Evidence.ReceiptProfile != (OrderReceiptProfile{}) || historical.Evidence.ReceiptDigest != "" {
		t.Fatal("fixture is not aggregate-only historical ACCOUNTED")
	}
	if err := historical.Validate(); err != nil {
		t.Fatalf("aggregate-only historical ACCOUNTED unreadable: %v", err)
	}
	original := historical
	effects, revision, reservation := 0, 9, 0
	for replay := 0; replay < 3; replay++ {
		raw, err := json.Marshal(historical)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil {
			t.Fatal(err)
		}
		var evidence map[string]json.RawMessage
		if err := json.Unmarshal(fields["evidence"], &evidence); err != nil {
			t.Fatal(err)
		}
		if _, exists := evidence["receipt_profile"]; exists {
			t.Fatal("legacy replay invented receipt profile")
		}
		if _, exists := evidence["receipt_digest"]; exists {
			t.Fatal("legacy replay invented receipt digest")
		}
		var restored OrderAttempt
		if err := json.Unmarshal(raw, &restored); err != nil {
			t.Fatal(err)
		}
		if err := historical.ValidateTransition(restored); err != nil {
			t.Fatal(err)
		}
		if historical != restored {
			effects++
			revision++
			reservation--
		}
		historical = restored
	}
	if historical != original || effects != 0 || revision != 9 || reservation != 0 {
		t.Fatal("synthetic legacy replay changed state/effects")
	}
}
