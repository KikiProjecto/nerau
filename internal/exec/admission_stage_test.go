package exec

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"nerau/internal/model"
	"nerau/internal/store"
)

// Uses only the existing synthetic stage fixture. This is not a database,
// semantic-policy, production signing or network delivery test.
type admissionStageFixture struct {
	*stageFixture
	request       store.BuyAdmissionRequest
	authorization store.BuyAuthorization
	authDecision  store.AuthorizationDecision
	claimDecision store.PreparationDecision
	claimed       bool
	commitLost    string
	changeAuth    func(*store.BuyAuthorization)
}

func newAdmissionStageFixture(t *testing.T) *admissionStageFixture {
	t.Helper()
	f := &admissionStageFixture{stageFixture: newStageFixture(t), authDecision: store.NewAuthorization, claimDecision: store.PreparationClaimed}
	snapshot := model.AdmissionSettings{Settings: model.DefaultSettings(-42), Revision: 9, PauseEpoch: 4}
	candidate, err := model.CaptureAdmission(model.AdmissionCapture{Snapshot: snapshot, Intent: f.intent, EvidenceDigest: strings.Repeat("ab", 32), OwnerGeneration: 3})
	if err != nil {
		t.Fatal(err)
	}
	f.request = store.BuyAdmissionRequest{TenantID: -42, Candidate: candidate, Intent: f.intent, Projection: cloneStageProjection(f.projection)}
	f.authorization = store.BuyAuthorization{ID: strings.Repeat("cd", 32), TenantID: -42, OrderID: f.intent.Identity.OrderID, OwnerGeneration: 3}
	return f
}

func (f *admissionStageFixture) AdmitBuy(ctx context.Context, request store.BuyAdmissionRequest) (store.BuyAuthorization, store.AuthorizationDecision, error) {
	if err := f.step(ctx, "admit"); err != nil {
		return store.BuyAuthorization{}, "", err
	}
	if request.TenantID != f.request.TenantID || request.Intent != f.intent || !sameStageProjection(request.Projection, f.projection) || request.Candidate.Check(model.AdmissionCapture{Snapshot: f.request.Candidate.Snapshot(), Intent: f.intent, EvidenceDigest: f.request.Candidate.EvidenceDigest(), OwnerGeneration: 3}) != nil {
		return store.BuyAuthorization{}, "", store.ErrJournalConflict
	}
	f.exists = true
	f.record = store.JournalRecord{Attempt: model.OrderAttempt{Intent: f.intent, State: model.OrderStateIntent}, Projection: cloneStageProjection(request.Projection), Revision: 1}
	if f.commitLost == "admit" {
		return store.BuyAuthorization{}, "", store.ErrJournalCommitUnknown
	}
	a := f.authorization
	if f.changeAuth != nil {
		f.changeAuth(&a)
	}
	return a, f.authDecision, nil
}

func (f *admissionStageFixture) ClaimBuyPreparation(ctx context.Context, a store.BuyAuthorization) (store.PreparationDecision, error) {
	if err := f.step(ctx, "claim"); err != nil {
		return "", err
	}
	if a != f.authorization {
		return "", store.ErrJournalConflict
	}
	f.claimed = true
	if f.commitLost == "claim" {
		return "", store.ErrJournalCommitUnknown
	}
	return f.claimDecision, nil
}

func (f *admissionStageFixture) stageWithAdmission(t *testing.T) *journalStage {
	t.Helper()
	d := f.stageFixture.stage().dependencies
	d.journal = f
	s, err := newBuyAdmissionStage(d, f.request)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAdmissionStageFreshOrderAndReplay(t *testing.T) {
	f := newAdmissionStageFixture(t)
	s := f.stageWithAdmission(t)
	r, err := s.run(context.Background(), f.intent, f.projection)
	if err != nil || r.Attempt.State != model.OrderStateAccounted {
		t.Fatalf("fresh admission did not account: %v", err)
	}
	want := "load,admit,claim,load,validate,load,sign,prepare,fence,load,send,observe,record,apply"
	if strings.Join(f.trace, ",") != want || !f.claimed || f.calls["create"] != 0 {
		t.Fatalf("admission/claim/fence sequence: %v", f.trace)
	}
	for range 2 {
		if _, err := f.stageWithAdmission(t).run(context.Background(), f.intent, f.projection); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"admit", "claim", "sign", "send", "apply"} {
		if f.calls[name] != 1 {
			t.Fatalf("replay repeated %s: %v", name, f.calls)
		}
	}
}

func TestAdmissionStageReadbackIsNeverFresh(t *testing.T) {
	for _, decision := range []store.AuthorizationDecision{store.ExistingAuthorization, "", "unknown"} {
		t.Run(string(decision), func(t *testing.T) {
			f := newAdmissionStageFixture(t)
			f.authDecision = decision
			if _, err := f.stageWithAdmission(t).run(context.Background(), f.intent, f.projection); err == nil {
				t.Fatal("non-fresh authorization accepted")
			}
			if f.calls["claim"] != 0 || f.calls["validate"] != 0 || f.calls["sign"] != 0 || f.calls["send"] != 0 {
				t.Fatalf("readback gained an effect: %v", f.calls)
			}
		})
	}
	for _, claim := range []store.PreparationDecision{store.PreparationExisting, "", "unknown"} {
		t.Run(string(claim), func(t *testing.T) {
			f := newAdmissionStageFixture(t)
			f.claimDecision = claim
			if _, err := f.stageWithAdmission(t).run(context.Background(), f.intent, f.projection); err == nil || f.calls["sign"] != 0 || f.calls["validate"] != 0 || f.calls["send"] != 0 {
				t.Fatalf("non-fresh claim authorized preparation: %v %v", err, f.calls)
			}
		})
	}
}

func TestAdmissionStageCommitLossNeverRestartsPreparation(t *testing.T) {
	for _, step := range []string{"admit", "claim"} {
		t.Run(step, func(t *testing.T) {
			f := newAdmissionStageFixture(t)
			f.commitLost = step
			s := f.stageWithAdmission(t)
			if _, err := s.run(context.Background(), f.intent, f.projection); !errors.Is(err, store.ErrJournalCommitUnknown) {
				t.Fatalf("lost response classification: %v", err)
			}
			for _, retry := range []*journalStage{s, f.stageWithAdmission(t)} {
				if _, err := retry.run(context.Background(), f.intent, f.projection); !errors.Is(err, errStageReplay) {
					t.Fatalf("unfenced lost response resumed: %v", err)
				}
			}
			if f.calls["admit"] != 1 || f.calls["claim"] > 1 || f.calls["sign"] != 0 || f.calls["send"] != 0 {
				t.Fatalf("lost response duplicated effect: %v", f.calls)
			}
		})
	}
}

func TestAdmissionStageRefusesMismatchedAuthorization(t *testing.T) {
	for name, change := range map[string]func(*store.BuyAuthorization){
		"tenant":       func(a *store.BuyAuthorization) { a.TenantID++ },
		"order":        func(a *store.BuyAuthorization) { a.OrderID += "other" },
		"owner":        func(a *store.BuyAuthorization) { a.OwnerGeneration++ },
		"claimed":      func(a *store.BuyAuthorization) { a.PreparationClaimed = true },
		"empty ID":     func(a *store.BuyAuthorization) { a.ID = "" },
		"zero ID":      func(a *store.BuyAuthorization) { a.ID = strings.Repeat("0", 64) },
		"uppercase ID": func(a *store.BuyAuthorization) { a.ID = strings.Repeat("AB", 32) },
	} {
		t.Run(name, func(t *testing.T) {
			f := newAdmissionStageFixture(t)
			f.changeAuth = change
			if _, err := f.stageWithAdmission(t).run(context.Background(), f.intent, f.projection); err == nil || f.calls["claim"] != 0 || f.calls["sign"] != 0 || f.calls["send"] != 0 {
				t.Fatalf("authorization binding mismatch accepted: %v %v", err, f.calls)
			}
		})
	}
}

func TestAdmissionStageFailuresAndCancellationStopSigning(t *testing.T) {
	for _, step := range []string{"admit", "claim"} {
		for _, mode := range []string{"error", "cancel", "owner loss"} {
			t.Run(step+"/"+mode, func(t *testing.T) {
				f := newAdmissionStageFixture(t)
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				f.hook = func(name string, _ context.Context) error {
					if name == step {
						switch mode {
						case "error":
							return errors.New("sensitive-dependency-detail")
						case "cancel":
							cancel()
						case "owner loss":
							f.cancelOwner()
						}
					}
					return nil
				}
				_, err := f.stageWithAdmission(t).run(ctx, f.intent, f.projection)
				if err == nil || strings.Contains(err.Error(), "sensitive-dependency-detail") || f.calls["sign"] != 0 || f.calls["send"] != 0 || f.calls["create"] != 0 {
					t.Fatalf("failed prerequisite leaked/resumed: %v %v", err, f.calls)
				}
				if step == "admit" && f.calls["claim"] != 0 {
					t.Fatal("claim attempted after failed/canceled admission boundary")
				}
			})
		}
	}
}

func TestAdmissionStageRejectsChangedPostClaimRecord(t *testing.T) {
	for name, change := range map[string]func(*store.JournalRecord){
		"intent":     func(r *store.JournalRecord) { r.Attempt.Intent.Bounds.MinOutputRaw++ },
		"projection": func(r *store.JournalRecord) { r.Projection.TokenDecimals++ },
		"revision":   func(r *store.JournalRecord) { r.Revision++ },
		"held":       func(r *store.JournalRecord) { r.ReviewRequired = true },
	} {
		t.Run(name, func(t *testing.T) {
			f := newAdmissionStageFixture(t)
			f.change = func(step string, r *store.JournalRecord) {
				if step == "load" && f.claimed {
					change(r)
				}
			}
			if _, err := f.stageWithAdmission(t).run(context.Background(), f.intent, f.projection); err == nil || f.calls["validate"] != 0 || f.calls["sign"] != 0 || f.calls["send"] != 0 {
				t.Fatalf("changed post-claim record accepted: %v %v", err, f.calls)
			}
		})
	}
}

func TestAdmissionStageOwnerLossBetweenAdmissionAndClaim(t *testing.T) {
	f := newAdmissionStageFixture(t)
	s := f.stageWithAdmission(t)
	f.hook = func(name string, _ context.Context) error {
		if name == "admit" {
			f.cancelOwner()
		}
		return nil
	}
	// Call the adapter directly to keep owner cancellation independent of the
	// outer stage's asynchronous context.AfterFunc delivery.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	r, err := s.dependencies.journal.CreateIntent(ctx, f.intent, f.projection)
	if !errors.Is(err, store.ErrJournalOwner) || r != (store.JournalRecord{}) || f.calls["claim"] != 0 || f.calls["sign"] != 0 {
		t.Fatalf("lost owner reached claim: %v %v", err, f.calls)
	}
}

func TestAdmissionStageConstructorAndFrozenProjection(t *testing.T) {
	f := newAdmissionStageFixture(t)
	d := f.stageFixture.stage().dependencies
	if _, err := newBuyAdmissionStage(d, f.request); err == nil {
		t.Fatal("legacy journal admitted without admission API")
	}
	d.journal = f
	for _, tenant := range []int64{0, 42, -43} {
		request := f.request
		request.TenantID = tenant
		if _, err := newBuyAdmissionStage(d, request); err == nil {
			t.Fatal("unbound tenant accepted")
		}
	}
	s := f.stageWithAdmission(t)
	f.request.Projection.USDQuote.USDPerSOL = 1
	if _, err := s.run(context.Background(), f.intent, f.projection); err != nil {
		t.Fatalf("caller quote pointer changed retained request: %v", err)
	}
	f = newAdmissionStageFixture(t)
	s = f.stageWithAdmission(t)
	other := f.intent
	other.Bounds.MinOutputRaw++
	if _, err := s.run(context.Background(), other, f.projection); err == nil || f.calls["admit"] != 0 || f.calls["sign"] != 0 {
		t.Fatal("stage substituted a different complete intent")
	}
}

func TestAdmissionStageBindsExistingOutcomeToRequest(t *testing.T) {
	for _, state := range []model.OrderState{model.OrderStateVerifiedOutcome, model.OrderStateAccounted} {
		for _, different := range []string{"order", "intent", "projection", "matching"} {
			t.Run(string(state)+"/"+different, func(t *testing.T) {
				f := newAdmissionStageFixture(t)
				var verified store.JournalRecord
				f.change = func(step string, r *store.JournalRecord) {
					if step == "record" {
						verified = cloneStageRecord(*r)
					}
				}
				if _, err := f.stageWithAdmission(t).run(context.Background(), f.intent, f.projection); err != nil {
					t.Fatal(err)
				}
				if state == model.OrderStateVerifiedOutcome {
					f.record = verified
				}
				f.change = nil
				if !stageRecordValid(f.record, f.intent, f.projection, f.now) || f.record.Attempt.State != state {
					t.Fatal("invalid seed outcome")
				}
				request := f.request
				request.Projection = cloneStageProjection(request.Projection)
				switch different {
				case "order":
					request.Intent.Identity.OrderID += "-other"
				case "intent":
					request.Intent.Bounds.MinOutputRaw++
				case "projection":
					request.Projection.USDQuote.USDPerSOL++
				}
				var err error
				request.Candidate, err = model.CaptureAdmission(model.AdmissionCapture{
					Snapshot: f.request.Candidate.Snapshot(), Intent: request.Intent,
					EvidenceDigest: f.request.Candidate.EvidenceDigest(), OwnerGeneration: 3,
				})
				if err != nil {
					t.Fatal(err)
				}
				d := f.stageFixture.stage().dependencies
				d.journal = f
				s, err := newBuyAdmissionStage(d, request)
				if err != nil {
					t.Fatal(err)
				}
				before := cloneStageRecord(f.record)
				f.calls = make(map[string]int)
				result, err := s.run(context.Background(), f.intent, f.projection)
				if different == "matching" {
					if state == model.OrderStateVerifiedOutcome {
						if err != nil || result.Attempt.State != model.OrderStateAccounted {
							t.Fatalf("matching durable outcome did not account: %v", err)
						}
					} else if err != nil || result.Attempt.State != model.OrderStateAccounted {
						t.Fatalf("matching replay failed: %v", err)
					}
					wantApply, wantRequire := 0, 0
					if state == model.OrderStateVerifiedOutcome {
						wantApply = 1
					}
					if f.calls["apply"] != wantApply || f.calls["require"] != wantRequire || f.calls["admit"] != 0 || f.calls["claim"] != 0 || f.calls["sign"] != 0 || f.calls["send"] != 0 {
						t.Fatalf("matching replay repeated preparation/effect: %v", f.calls)
					}
					return
				}
				if !errors.Is(err, errStageInvalid) || result != (store.JournalRecord{}) {
					t.Fatalf("existing outcome escaped request binding: %v", err)
				}
				if f.record.Attempt != before.Attempt || f.record.Revision != before.Revision || f.record.TradeID != before.TradeID || f.record.PositionID != before.PositionID {
					t.Fatal("substitution changed the durable record")
				}
				for _, effect := range []string{"admit", "claim", "validate", "sign", "send", "record", "apply"} {
					if f.calls[effect] != 0 {
						t.Fatalf("substitution reached %s: %v", effect, f.calls)
					}
				}
			})
		}
	}
}
