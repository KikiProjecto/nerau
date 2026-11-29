package exec

import (
	"context"
	"errors"
	"strings"
	"testing"

	"nerau/internal/model"
	"nerau/internal/store"
)

func componentReceipt(t *testing.T, side model.Side, failed bool) (model.OrderAttempt, model.OrderEvidence, receiptComponents) {
	t.Helper()
	f := newStageFixture(t)
	f.intent.Side = side
	if side == model.SideSell {
		f.intent.Position = model.OrderPosition{ID: 12, Generation: "entry-12", QuantityRaw: 1000, CostLamports: 1200}
	}
	f.approval.intent = f.intent
	preparation, err := f.approval.preparation(f.payload)
	if err != nil {
		t.Fatal(err)
	}
	digest, err := preparation.Digest()
	if err != nil {
		t.Fatal(err)
	}
	attempt := model.OrderAttempt{Intent: f.intent, State: model.OrderStateSubmitting, SubmissionFenced: true, Prepared: preparation}
	evidence := model.OrderEvidence{
		PreparationDigest: digest, Signature: preparation.Signature, Commitment: "finalized", Slot: 70,
		Outcome: model.OrderOutcomeFilled, InputRaw: 1000, OutputRaw: 600,
		NativeDeltaObserved: true, SOLDebitLamports: 1100, FeeLamports: 100,
	}
	components := receiptComponents{
		intent: f.intent, preparation: preparation, complete: true,
		input: receiptAmount{1000, true}, output: receiptAmount{600, true},
		baseFee: receiptAmount{60, true}, priorityFee: receiptAmount{30, true}, tip: receiptAmount{10, true},
		rentLocked: receiptAmount{0, true}, rentReleased: receiptAmount{0, true},
		walletBefore: receiptAmount{10000, true}, walletAfter: receiptAmount{8900, true},
	}
	if side == model.SideSell {
		evidence.SOLDebitLamports, evidence.SOLCreditLamports = 100, 600
		components.walletAfter.raw = 10500
	}
	if failed {
		evidence.Outcome, evidence.InputRaw, evidence.OutputRaw = model.OrderOutcomeFailed, 0, 0
		evidence.SOLDebitLamports, evidence.SOLCreditLamports = 100, 0
		evidence.FailureDigest = strings.Repeat("cd", 32)
		components.input.raw, components.output.raw = 0, 0
		components.priorityFee.raw, components.tip.raw, components.walletAfter.raw = 40, 0, 9900
	}
	profile, digest, err := components.durableProfile(attempt)
	if err != nil {
		t.Fatal(err)
	}
	evidence.ReceiptProfile, evidence.ReceiptDigest = profile, digest
	return attempt, evidence, components
}

func bindComponentReceipt(t *testing.T, attempt model.OrderAttempt, evidence *model.OrderEvidence, components receiptComponents) {
	t.Helper()
	profile, digest, err := components.durableProfile(attempt)
	if err != nil {
		t.Fatal(err)
	}
	evidence.ReceiptProfile, evidence.ReceiptDigest = profile, digest
}

func TestReceiptComponentsExactCosts(t *testing.T) {
	for _, side := range []model.Side{model.SideBuy, model.SideSell} {
		for _, failed := range []bool{false, true} {
			name := string(side)
			if failed {
				name += " fee-only failure"
			}
			t.Run(name, func(t *testing.T) {
				attempt, evidence, components := componentReceipt(t, side, failed)
				if err := components.validate(attempt, evidence); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
	t.Run("rent consumes gross budget", func(t *testing.T) {
		attempt, evidence, components := componentReceipt(t, model.SideBuy, false)
		components.rentLocked.raw, components.walletAfter.raw = 100, 8800
		evidence.SOLDebitLamports = 1200
		bindComponentReceipt(t, attempt, &evidence, components)
		if err := components.validate(attempt, evidence); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("dust sell retains net loss", func(t *testing.T) {
		attempt, evidence, components := componentReceipt(t, model.SideSell, false)
		attempt.Intent.Bounds.MaxFeeLamports = 700
		components.intent = attempt.Intent
		// Rebind the public preparation to the changed immutable budget.
		attempt.Prepared.IntentDigest, _ = attempt.Intent.Digest()
		components.preparation = attempt.Prepared
		evidence.PreparationDigest, _ = attempt.Prepared.Digest()
		evidence.FeeLamports, evidence.SOLDebitLamports = 700, 700
		components.baseFee.raw, components.priorityFee.raw, components.tip.raw = 600, 100, 0
		components.walletAfter.raw = 9900
		bindComponentReceipt(t, attempt, &evidence, components)
		if err := components.validate(attempt, evidence); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("uint64 endpoint without overflowing intermediate", func(t *testing.T) {
		attempt, evidence, components := componentReceipt(t, model.SideSell, false)
		components.walletBefore.raw, components.walletAfter.raw = ^model.OrderAmount(0)-500, ^model.OrderAmount(0)
		bindComponentReceipt(t, attempt, &evidence, components)
		if err := components.validate(attempt, evidence); err != nil {
			t.Fatal(err)
		}
	})
}

func TestReceiptComponentsRejectMissingOrContradictoryFacts(t *testing.T) {
	cases := map[string]func(*receiptComponents){
		"incomplete coverage":   func(c *receiptComponents) { c.complete = false },
		"intent bound":          func(c *receiptComponents) { c.intent.Bounds.MinOutputRaw-- },
		"position generation":   func(c *receiptComponents) { c.intent.Position.Generation = "replacement" },
		"preparation bound":     func(c *receiptComponents) { c.preparation.LastValidBlockHeight++ },
		"input raw":             func(c *receiptComponents) { c.input.raw-- },
		"output raw":            func(c *receiptComponents) { c.output.raw++ },
		"fee components":        func(c *receiptComponents) { c.priorityFee.raw++ },
		"unaccounted rent lock": func(c *receiptComponents) { c.rentLocked.raw++ },
		"wallet delta":          func(c *receiptComponents) { c.walletAfter.raw++ },
		"wallet direction":      func(c *receiptComponents) { c.walletAfter.raw = 9900 },
		"overflow fees": func(c *receiptComponents) {
			c.baseFee.raw, c.priorityFee.raw, c.tip.raw = ^model.OrderAmount(0), 101, 0
		},
		"overflow debit": func(c *receiptComponents) { c.rentLocked.raw = ^model.OrderAmount(0) },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			attempt, evidence, components := componentReceipt(t, model.SideSell, false)
			mutate(&components)
			if err := components.validate(attempt, evidence); err == nil {
				t.Fatal("accepted missing or contradictory raw receipt components")
			}
		})
	}
	for _, field := range []string{"input", "output", "base fee", "priority fee", "tip", "rent locked", "rent released", "wallet before", "wallet after"} {
		t.Run("missing "+field, func(t *testing.T) {
			attempt, evidence, components := componentReceipt(t, model.SideBuy, false)
			amounts := map[string]*receiptAmount{"input": &components.input, "output": &components.output, "base fee": &components.baseFee, "priority fee": &components.priorityFee, "tip": &components.tip, "rent locked": &components.rentLocked, "rent released": &components.rentReleased, "wallet before": &components.walletBefore, "wallet after": &components.walletAfter}
			amounts[field].observed = false
			if err := components.validate(attempt, evidence); err == nil {
				t.Fatal("unobserved amount became an observed zero")
			}
		})
	}
}

func TestReceiptComponentsRejectNettingBeforeCaps(t *testing.T) {
	attempt, evidence, components := componentReceipt(t, model.SideSell, false)
	// Identical net movement cannot hide an extra charge behind larger proceeds.
	components.baseFee.raw += 1500
	components.output.raw += 1500
	evidence.FeeLamports += 1500
	evidence.SOLDebitLamports += 1500
	evidence.OutputRaw += 1500
	evidence.SOLCreditLamports += 1500
	bindComponentReceipt(t, attempt, &evidence, components)
	if err := components.validate(attempt, evidence); err == nil {
		t.Fatal("net wallet delta bypassed the gross fee/debit caps")
	}
}

func TestReceiptComponentsPersistRentReleaseAndHoldAccounting(t *testing.T) {
	f := newStageFixture(t)
	f.mutateProof = func(o *stageOutcome) {
		o.components.rentReleased.raw = 5
		o.components.walletAfter.raw += 5
	}
	record, err := f.stage().run(context.Background(), f.intent, f.projection)
	if !errors.Is(err, errStageReconciliation) || record.Attempt.State != model.OrderStateReconciliationRequired ||
		record.Attempt.Evidence.ReceiptProfile.RentReleasedLamports != 5 || f.calls["record"] != 1 || f.calls["apply"] != 0 {
		t.Fatalf("rent release was not retained behind the accounting hold: state=%s receipt=%+v calls=%v err=%v", record.Attempt.State, record.Attempt.Evidence.ReceiptProfile, f.calls, err)
	}
	if err := record.Attempt.Validate(); err != nil {
		t.Fatalf("held durable receipt failed readback validation: %v", err)
	}
}

func TestReceiptComponentsRejectFailedSideEffects(t *testing.T) {
	for _, field := range []string{"tip", "rent", "input", "output"} {
		t.Run(field, func(t *testing.T) {
			attempt, evidence, components := componentReceipt(t, model.SideSell, true)
			switch field {
			case "tip":
				components.baseFee.raw--
				components.tip.raw++
			case "rent":
				components.rentLocked.raw++
			case "input":
				components.input.raw++
			case "output":
				components.output.raw++
			}
			if err := components.validate(attempt, evidence); err == nil {
				t.Fatal("failed transaction accepted side effects beyond network fees")
			}
		})
	}
}

func TestJournalStageRequiresReceiptComponents(t *testing.T) {
	for name, mutate := range map[string]func(*stageOutcome){
		"missing":        func(o *stageOutcome) { o.components = receiptComponents{} },
		"unobserved":     func(o *stageOutcome) { o.components.tip.observed = false },
		"net only":       func(o *stageOutcome) { o.components.complete = false },
		"wrong cost":     func(o *stageOutcome) { o.components.tip.raw++ },
		"wrong position": func(o *stageOutcome) { o.components.intent.Position.Generation = "other" },
	} {
		t.Run(name, func(t *testing.T) {
			f := newStageFixture(t)
			f.mutateProof = mutate
			record, err := f.stage().run(context.Background(), f.intent, f.projection)
			if !errors.Is(err, errStageReconciliation) || record.Attempt.State != model.OrderStateReconciliationRequired || f.calls["record"] != 0 || f.calls["apply"] != 0 || f.calls["send"] != 1 {
				t.Fatalf("receipt did not hold before accounting: state=%s err=%v calls=%v", record.Attempt.State, err, f.calls)
			}
			_, _ = f.stage().run(context.Background(), f.intent, f.projection)
			if f.calls["send"] != 1 || f.calls["apply"] != 0 {
				t.Fatal("reconciliation retried dispatch or accounting")
			}
		})
	}
}

func TestJournalStageRecoveredReceiptRequiresDurableComponents(t *testing.T) {
	for _, durable := range []bool{false, true} {
		t.Run(map[bool]string{false: "legacy aggregate hold", true: "durable profile"}[durable], func(t *testing.T) {
			f := newStageFixture(t)
			var verified store.JournalRecord
			f.change = func(name string, record *store.JournalRecord) {
				if name == "record" {
					verified = cloneStageRecord(*record)
				}
			}
			if _, err := f.stage().run(context.Background(), f.intent, f.projection); err != nil {
				t.Fatal(err)
			}
			f.record, f.change, f.calls, f.trace = verified, nil, make(map[string]int), nil
			if !durable {
				f.record.Attempt.Evidence.ReceiptProfile = model.OrderReceiptProfile{}
				f.record.Attempt.Evidence.ReceiptDigest = ""
			}
			record, err := f.stage().run(context.Background(), f.intent, f.projection)
			if durable {
				if err != nil || record.Attempt.State != model.OrderStateAccounted || f.calls["apply"] != 1 || f.calls["require"] != 0 {
					t.Fatalf("durable receipt replay failed: state=%s err=%v calls=%v", record.Attempt.State, err, f.calls)
				}
			} else if !errors.Is(err, errStageReconciliation) || record.Attempt.State != model.OrderStateReconciliationRequired || f.calls["apply"] != 0 || f.calls["require"] != 1 {
				t.Fatalf("legacy aggregate evidence escaped recovery hold: state=%s err=%v calls=%v", record.Attempt.State, err, f.calls)
			}
			for _, effect := range []string{"validate", "sign", "send", "observe", "record"} {
				if f.calls[effect] != 0 {
					t.Fatalf("recovered receipt repeated %s", effect)
				}
			}
		})
	}
}
