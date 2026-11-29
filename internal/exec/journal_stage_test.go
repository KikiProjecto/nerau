package exec

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"

	"nerau/internal/model"
	"nerau/internal/store"
)

// The fixture signs only deterministic, isolated test messages. It never loads
// an application/funded key or constructs a production signer/provider.
type stageFixture struct {
	t           *testing.T
	now         time.Time
	intent      model.OrderIntent
	projection  store.OrderProjection
	approval    stageApproval
	payload     string
	record      store.JournalRecord
	exists      bool
	owner       bool
	ownerCtx    context.Context
	cancelOwner context.CancelFunc
	calls       map[string]int
	trace       []string
	writes      []any
	hook        func(string, context.Context) error
	change      func(string, *store.JournalRecord)
	decision    store.FenceDecision
	commitError string
	failed      bool
	mutateAck   func(*stageAcknowledgement)
	mutateProof func(*stageOutcome)
}

func newStageFixture(t *testing.T) *stageFixture {
	t.Helper()
	f := &stageFixture{t: t, now: time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC), owner: true, calls: make(map[string]int), decision: store.FenceRecorded}
	f.ownerCtx, f.cancelOwner = context.WithCancel(context.Background())
	t.Cleanup(f.cancelOwner)
	seed := [ed25519.SeedSize]byte{7}
	key := ed25519.NewKeyFromSeed(seed[:])
	wallet := solana.PublicKeyFromBytes(key.Public().(ed25519.PublicKey))
	f.intent = model.OrderIntent{
		Identity: model.OrderIdentity{Chain: model.ChainSolana, Network: "localnet", GenesisHash: (solana.PublicKey{1}).String(), Wallet: wallet.String(), OperatorID: 7, OrderID: "stage-1", OriginID: "event-1"},
		Token:    (solana.PublicKey{3}).String(), Side: model.SideBuy,
		Bounds: model.OrderBounds{InputRaw: 1000, MinOutputRaw: 600, MaxSOLDebitLamports: 1300, MaxFeeLamports: 200},
	}
	f.projection = store.OrderProjection{TokenDecimalsKnown: true, TokenDecimals: 6, USDQuote: &model.NativePrice{USDPerSOL: 150, ObservedAt: f.now.Add(-time.Second)}}
	message := solana.Message{Header: solana.MessageHeader{NumRequiredSignatures: 1, NumReadonlyUnsignedAccounts: 1}, AccountKeys: []solana.PublicKey{wallet, {4}}, RecentBlockhash: solana.Hash{5}, Instructions: []solana.CompiledInstruction{{ProgramIDIndex: 1, Accounts: []uint16{0}, Data: []byte{1}}}}
	raw, err := message.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	f.approval = stageApproval{intent: f.intent, unsignedMessage: string(raw), policyDigest: strings.Repeat("ab", 32), simulationMessageDigest: stageMessageDigest(string(raw)), simulationSucceeded: true, slot: 50, blockHeight: 60, lastValidBlockHeight: 100, checkedAt: f.now, expiresAt: f.now.Add(20 * time.Second)}
	var signature solana.Signature
	copy(signature[:], ed25519.Sign(key, raw))
	tx := solana.Transaction{Signatures: []solana.Signature{signature}, Message: message}
	f.payload, err = tx.ToBase64()
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *stageFixture) stage() *journalStage {
	return newJournalStage(stageDependencies{journal: f, validator: f, signer: f, sender: f, evidence: f, owner: f.ownerCtx, now: func() time.Time { return f.now }})
}

func (f *stageFixture) step(ctx context.Context, name string) error {
	f.t.Helper()
	f.calls[name]++
	f.trace = append(f.trace, name)
	deadline, ok := ctx.Deadline()
	if !ok || time.Until(deadline) > stageStepTimeout+time.Second {
		f.t.Fatalf("%s received an unbounded context", name)
	}
	if f.hook != nil {
		if err := f.hook(name, ctx); err != nil {
			return err
		}
	}
	if !f.owner {
		f.cancelOwner()
		return store.ErrJournalOwner
	}
	return ctx.Err()
}

func (f *stageFixture) response(name string) store.JournalRecord {
	r := cloneStageRecord(f.record)
	if f.change != nil {
		f.change(name, &r)
	}
	return r
}

func (f *stageFixture) Load(ctx context.Context, _ string) (store.JournalRecord, error) {
	if err := f.step(ctx, "load"); err != nil {
		return store.JournalRecord{}, err
	}
	if !f.exists {
		return store.JournalRecord{}, store.ErrJournalNotFound
	}
	return f.response("load"), nil
}

func (f *stageFixture) CreateIntent(ctx context.Context, i model.OrderIntent, p store.OrderProjection) (store.JournalRecord, error) {
	if err := f.step(ctx, "create"); err != nil {
		return store.JournalRecord{}, err
	}
	f.writes = append(f.writes, i, cloneStageProjection(p))
	f.record = store.JournalRecord{Attempt: model.OrderAttempt{Intent: i, State: model.OrderStateIntent}, Projection: cloneStageProjection(p), Revision: 1}
	f.exists = true
	if f.commitError == "create" {
		return store.JournalRecord{}, store.ErrJournalCommitUnknown
	}
	return f.response("create"), nil
}

func (f *stageFixture) Prepare(ctx context.Context, _ string, revision int64, p model.OrderPreparation) (store.JournalRecord, error) {
	if err := f.step(ctx, "prepare"); err != nil {
		return store.JournalRecord{}, err
	}
	if revision != f.record.Revision {
		return store.JournalRecord{}, store.ErrJournalStale
	}
	f.writes = append(f.writes, p)
	f.record.Attempt.State, f.record.Attempt.Prepared = model.OrderStatePrepared, p
	f.record.Revision++
	if f.commitError == "prepare" {
		return store.JournalRecord{}, store.ErrJournalCommitUnknown
	}
	return f.response("prepare"), nil
}

func (f *stageFixture) FenceBeforeSend(ctx context.Context, _ string, revision int64) (store.JournalRecord, store.FenceDecision, error) {
	if err := f.step(ctx, "fence"); err != nil {
		return store.JournalRecord{}, "", err
	}
	if revision != f.record.Revision {
		return store.JournalRecord{}, "", store.ErrJournalStale
	}
	f.record.Attempt.State, f.record.Attempt.SubmissionFenced = model.OrderStateSubmitting, true
	f.record.Revision++
	if f.commitError == "fence" {
		return store.JournalRecord{}, "", store.ErrJournalCommitUnknown
	}
	return f.response("fence"), f.decision, nil
}

func (f *stageFixture) RequireReconciliation(ctx context.Context, _ string, revision int64) (store.JournalRecord, error) {
	if err := f.step(ctx, "require"); err != nil {
		return store.JournalRecord{}, err
	}
	if revision != f.record.Revision {
		return store.JournalRecord{}, store.ErrJournalStale
	}
	f.record.Attempt.State = model.OrderStateReconciliationRequired
	f.record.Revision++
	if f.commitError == "require" {
		return store.JournalRecord{}, store.ErrJournalCommitUnknown
	}
	return f.response("require"), nil
}

func (f *stageFixture) RecordEvidence(ctx context.Context, _ string, revision int64, e model.OrderEvidence, at time.Time) (store.JournalRecord, error) {
	if err := f.step(ctx, "record"); err != nil {
		return store.JournalRecord{}, err
	}
	if revision != f.record.Revision {
		return store.JournalRecord{}, store.ErrJournalStale
	}
	f.writes = append(f.writes, e)
	f.record.Attempt.State, f.record.Attempt.Evidence, f.record.ObservedAt = model.OrderStateVerifiedOutcome, e, at
	f.record.Revision++
	if f.commitError == "record" {
		return store.JournalRecord{}, store.ErrJournalCommitUnknown
	}
	return f.response("record"), nil
}

func (f *stageFixture) ApplyOutcome(ctx context.Context, _ string, revision int64) (store.JournalRecord, error) {
	if err := f.step(ctx, "apply"); err != nil {
		return store.JournalRecord{}, err
	}
	if revision != f.record.Revision {
		return store.JournalRecord{}, store.ErrJournalStale
	}
	nextAttempt := f.record.Attempt
	nextAttempt.State = model.OrderStateAccounted
	if err := f.record.Attempt.ValidateTransition(nextAttempt); err != nil {
		return store.JournalRecord{}, err
	}
	f.record.Attempt.State, f.record.TradeID = model.OrderStateAccounted, 9
	if f.record.Attempt.Evidence.Outcome == model.OrderOutcomeFilled {
		if f.intent.Side == model.SideBuy {
			f.record.PositionID = 10
		} else {
			f.record.PositionID = f.intent.Position.ID
		}
	}
	f.record.Revision++
	if f.commitError == "apply" {
		return store.JournalRecord{}, store.ErrJournalCommitUnknown
	}
	return f.response("apply"), nil
}

func (f *stageFixture) validateAndSimulate(ctx context.Context, _ model.OrderIntent) (stageApproval, error) {
	if err := f.step(ctx, "validate"); err != nil {
		return stageApproval{}, err
	}
	return f.approval, nil
}

func (f *stageFixture) signApproved(ctx context.Context, _ stageApproval) (string, error) {
	if err := f.step(ctx, "sign"); err != nil {
		return "", err
	}
	return f.payload, nil
}

func (f *stageFixture) sendOnce(ctx context.Context, s stageSubmission) (stageAcknowledgement, error) {
	if err := f.step(ctx, "send"); err != nil {
		return stageAcknowledgement{}, err
	}
	if s.payload != f.payload || s.identity != f.intent.Identity || s.preparation != f.record.Attempt.Prepared || f.record.Attempt.State != model.OrderStateSubmitting {
		f.t.Fatal("send did not bind a committed preparation/fence")
	}
	a := stageAcknowledgement{bundleID: "fixture-bundle", signature: s.preparation.Signature, messageDigest: s.preparation.MessageDigest}
	if f.mutateAck != nil {
		f.mutateAck(&a)
	}
	return a, nil
}

func (f *stageFixture) observe(ctx context.Context, s stageObservation) (stageOutcome, error) {
	if err := f.step(ctx, "observe"); err != nil {
		return stageOutcome{}, err
	}
	if s.intent != f.intent || s.preparation != f.record.Attempt.Prepared || s.minContextSlot != f.approval.slot {
		f.t.Fatal("observation lost the expected public identity")
	}
	digest, err := s.preparation.Digest()
	if err != nil {
		f.t.Fatal(err)
	}
	e := model.OrderEvidence{PreparationDigest: digest, Signature: s.preparation.Signature, Outcome: model.OrderOutcomeFilled, Commitment: "finalized", Slot: 70, InputRaw: f.intent.Bounds.InputRaw, OutputRaw: f.intent.Bounds.MinOutputRaw, NativeDeltaObserved: true, SOLDebitLamports: 1100, FeeLamports: 100}
	if f.intent.Side == model.SideSell {
		e.SOLDebitLamports, e.SOLCreditLamports = 100, e.OutputRaw
	}
	if f.failed {
		e.Outcome, e.InputRaw, e.OutputRaw, e.SOLCreditLamports, e.SOLDebitLamports, e.FailureDigest = model.OrderOutcomeFailed, 0, 0, 0, 100, strings.Repeat("cd", 32)
	}
	o := stageOutcome{identity: f.intent.Identity, messageDigest: s.preparation.MessageDigest, evidence: e, observedAt: f.now}
	o.components = receiptComponents{
		intent: s.intent, preparation: s.preparation, complete: true,
		input: receiptAmount{e.InputRaw, true}, output: receiptAmount{e.OutputRaw, true},
		baseFee: receiptAmount{100, true}, priorityFee: receiptAmount{0, true}, tip: receiptAmount{0, true},
		rentLocked: receiptAmount{0, true}, rentReleased: receiptAmount{0, true},
		walletBefore: receiptAmount{10000, true}, walletAfter: receiptAmount{10000 - e.SOLDebitLamports + e.SOLCreditLamports, true},
	}
	if f.mutateProof != nil {
		f.mutateProof(&o)
	}
	return o, nil
}

func TestJournalStageAccountsOnceWithoutPersistingPayload(t *testing.T) {
	for _, side := range []model.Side{model.SideBuy, model.SideSell} {
		for _, failed := range []bool{false, true} {
			t.Run(string(side)+map[bool]string{false: " fill", true: " fee"}[failed], func(t *testing.T) {
				f := newStageFixture(t)
				f.failed, f.intent.Side = failed, side
				if side == model.SideSell {
					f.intent.Position = model.OrderPosition{ID: 12, Generation: "entry-12", QuantityRaw: f.intent.Bounds.InputRaw, CostLamports: 1200}
				}
				f.approval.intent = f.intent
				s := f.stage()
				r, err := s.run(context.Background(), f.intent, f.projection)
				if err != nil || r.Attempt.State != model.OrderStateAccounted || r.TradeID == 0 {
					t.Fatalf("not accounted: state=%s error=%v", r.Attempt.State, err)
				}
				if failed && (r.PositionID != 0 || r.Attempt.Evidence.InputRaw != 0 || r.Attempt.Evidence.SOLDebitLamports != 100) {
					t.Fatal("fee-only outcome became a fill")
				}
				if trace := strings.Join(f.trace, ","); trace != "load,create,validate,load,sign,prepare,fence,load,send,observe,record,apply" {
					t.Fatalf("unexpected dependency order: %s", trace)
				}
				for range 2 {
					if _, err := f.stage().run(context.Background(), f.intent, f.projection); err != nil {
						t.Fatal(err)
					}
				}
				if f.calls["send"] != 1 || f.calls["sign"] != 1 || f.calls["apply"] != 1 {
					t.Fatalf("replay duplicated effects: %v", f.calls)
				}
				encoded, err := json.Marshal(f.writes)
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(string(encoded), f.payload) || strings.Contains(string(encoded), base64.StdEncoding.EncodeToString([]byte(f.approval.unsignedMessage))) {
					t.Fatal("journal received broadcastable/unsigned payload")
				}
			})
		}
	}
}

func TestJournalStageFailuresStopEveryLaterEffect(t *testing.T) {
	for _, at := range []string{"load", "create", "validate", "sign", "prepare", "fence", "send", "observe", "record", "apply"} {
		t.Run(at, func(t *testing.T) {
			f := newStageFixture(t)
			f.hook = func(name string, _ context.Context) error {
				if name == at {
					return errors.New("sensitive fixture payload " + f.payload)
				}
				return nil
			}
			_, err := f.stage().run(context.Background(), f.intent, f.projection)
			if err == nil || strings.Contains(err.Error(), f.payload) {
				t.Fatal("dependency failure accepted or exposed payload")
			}
			if (at != "send" && at != "observe" && at != "record" && at != "apply") && f.calls["send"] != 0 {
				t.Fatal("sent after a failed prerequisite")
			}
			if at != "apply" && f.calls["apply"] != 0 {
				t.Fatal("accounted without evidence")
			}
		})
	}
}

func TestJournalStageNoSendAfterAmbiguousOrRepeatedFence(t *testing.T) {
	for _, decision := range []store.FenceDecision{store.FenceAlreadyFenced, "", "unknown"} {
		t.Run(string(decision), func(t *testing.T) {
			f := newStageFixture(t)
			f.decision = decision
			if _, err := f.stage().run(context.Background(), f.intent, f.projection); err == nil {
				t.Fatal("non-new fence accepted")
			}
			if f.calls["send"] != 0 {
				t.Fatal("fence replay authorized send")
			}
		})
	}
	for _, at := range []string{"create", "prepare", "fence", "record", "apply"} {
		t.Run(at+" unknown commit", func(t *testing.T) {
			f := newStageFixture(t)
			f.hook = func(name string, _ context.Context) error {
				if name == at {
					return store.ErrJournalCommitUnknown
				}
				return nil
			}
			s := f.stage()
			if _, err := s.run(context.Background(), f.intent, f.projection); err == nil {
				t.Fatal("unknown commit accepted")
			}
			before := f.calls["send"]
			f.hook = nil
			_, _ = s.run(context.Background(), f.intent, f.projection)
			if f.calls["send"] != before {
				t.Fatal("ambiguous attempt was resubmitted")
			}
		})
	}
}

func TestJournalStageLostSendResponseKeepsIdentityAndRequiresRecovery(t *testing.T) {
	f := newStageFixture(t)
	f.hook = func(name string, _ context.Context) error {
		if name == "send" {
			return errors.New("response lost")
		}
		return nil
	}
	if _, err := f.stage().run(context.Background(), f.intent, f.projection); !errors.Is(err, errStageReconciliation) {
		t.Fatalf("missing uncertainty: %v", err)
	}
	if f.record.Attempt.Prepared.Signature == "" || !f.record.Attempt.SubmissionFenced {
		t.Fatal("lost public recovery identity")
	}
	f.hook = nil
	if _, err := f.stage().run(context.Background(), f.intent, f.projection); !errors.Is(err, errStageReconciliation) {
		t.Fatalf("uncertainty was automatically cleared: %v", err)
	}
	if f.calls["send"] != 1 || f.calls["sign"] != 1 || f.calls["apply"] != 0 || f.calls["observe"] != 0 {
		t.Fatalf("recovery repeated dispatch: %v", f.calls)
	}
}

func TestJournalStageCancellationAndOwnerLoss(t *testing.T) {
	for _, at := range []string{"load", "create", "validate", "sign", "prepare", "fence", "send", "observe", "record", "apply"} {
		for _, loss := range []string{"cancel", "owner"} {
			t.Run(at+" "+loss, func(t *testing.T) {
				f := newStageFixture(t)
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				f.hook = func(name string, _ context.Context) error {
					if name == at {
						if loss == "cancel" {
							cancel()
						} else {
							f.owner = false
						}
					}
					return nil
				}
				_, err := f.stage().run(ctx, f.intent, f.projection)
				if err == nil {
					t.Fatal("owner loss/cancellation accepted")
				}
				if (at == "load" || at == "create" || at == "validate" || at == "sign" || at == "prepare" || at == "fence") && f.calls["send"] != 0 {
					t.Fatal("sent after owner loss/cancellation")
				}
			})
		}
	}
}

func TestJournalStageUnavailableValidatorAndMissingDependencies(t *testing.T) {
	f := newStageFixture(t)
	s := f.stage()
	s.dependencies.validator = unavailableStageValidator{}
	if _, err := s.run(context.Background(), f.intent, f.projection); !errors.Is(err, errStageUnavailable) || f.calls["sign"] != 0 {
		t.Fatal("unavailable semantic validation authorized signing")
	}
	if _, err := newJournalStage(stageDependencies{}).run(context.Background(), f.intent, f.projection); err == nil {
		t.Fatal("missing dependencies accepted")
	}
}

func TestJournalStageRejectsConcurrentEntry(t *testing.T) {
	f := newStageFixture(t)
	s := f.stage()
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	f.hook = func(name string, _ context.Context) error {
		if name == "validate" {
			once.Do(func() { close(entered) })
			<-release
		}
		return nil
	}
	done := make(chan error, 1)
	go func() { _, err := s.run(context.Background(), f.intent, f.projection); done <- err }()
	<-entered
	_, err := s.run(context.Background(), f.intent, f.projection)
	close(release)
	if !errors.Is(err, errStageBusy) {
		t.Fatalf("concurrent attempt accepted: %v", err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if f.calls["send"] != 1 {
		t.Fatal("concurrent entry duplicated send")
	}
}

func TestJournalStageRejectsInvalidApprovalBeforeSigning(t *testing.T) {
	cases := map[string]func(*stageFixture){
		"intent":              func(f *stageFixture) { f.approval.intent.Identity.Network = "devnet" },
		"policy":              func(f *stageFixture) { f.approval.policyDigest = "" },
		"zero policy":         func(f *stageFixture) { f.approval.policyDigest = strings.Repeat("0", 64) },
		"simulation failed":   func(f *stageFixture) { f.approval.simulationSucceeded = false },
		"simulation identity": func(f *stageFixture) { f.approval.simulationMessageDigest = strings.Repeat("cd", 32) },
		"slot":                func(f *stageFixture) { f.approval.slot = 0 },
		"height":              func(f *stageFixture) { f.approval.blockHeight = 0 },
		"expired height":      func(f *stageFixture) { f.approval.blockHeight = f.approval.lastValidBlockHeight },
		"future observation":  func(f *stageFixture) { f.approval.checkedAt = f.now.Add(time.Second) },
		"expired":             func(f *stageFixture) { f.approval.expiresAt = f.now },
		"overlong approval":   func(f *stageFixture) { f.approval.expiresAt = f.now.Add(stageApprovalTTL + time.Second) },
		"empty message":       func(f *stageFixture) { f.approval.unsignedMessage = "" },
		"malformed message": func(f *stageFixture) {
			f.approval.unsignedMessage = "x"
			f.approval.simulationMessageDigest = stageMessageDigest("x")
		},
		"stale buy quote":            func(f *stageFixture) { f.projection.USDQuote.ObservedAt = f.now.Add(-time.Hour) },
		"missing token decimals":     func(f *stageFixture) { f.projection.TokenDecimalsKnown = false },
		"unknown security populated": func(f *stageFixture) { f.projection.EntryHoneypot = true },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			f := newStageFixture(t)
			change(f)
			if _, err := f.stage().run(context.Background(), f.intent, f.projection); err == nil {
				t.Fatal("invalid approval accepted")
			}
			if f.calls["sign"] != 0 || f.calls["send"] != 0 {
				t.Fatal("invalid approval reached signer/sender")
			}
		})
	}
}

func TestJournalStageRejectsSignedMessageSubstitution(t *testing.T) {
	for _, change := range []string{"message", "blockhash", "payer", "extra signature", "zero signature", "trailing bytes", "malformed base64", "oversized"} {
		t.Run(change, func(t *testing.T) {
			f := newStageFixture(t)
			tx, err := solana.TransactionFromBase64(f.payload)
			if err != nil {
				t.Fatal(err)
			}
			switch change {
			case "message":
				tx.Message.Instructions[0].Data = []byte{2}
			case "blockhash":
				tx.Message.RecentBlockhash = solana.Hash{8}
			case "payer":
				tx.Message.AccountKeys[0] = solana.PublicKey{8}
			case "extra signature":
				tx.Signatures = append(tx.Signatures, solana.Signature{9})
			case "zero signature":
				tx.Signatures[0] = solana.Signature{}
			}
			f.payload, err = tx.ToBase64()
			if err != nil {
				t.Fatal(err)
			}
			switch change {
			case "trailing bytes":
				raw, _ := base64.StdEncoding.DecodeString(f.payload)
				f.payload = base64.StdEncoding.EncodeToString(append(raw, 0))
			case "malformed base64":
				f.payload = "not a transaction"
			case "oversized":
				f.payload = strings.Repeat("A", stageWireLimit*2)
			}
			if _, err := f.stage().run(context.Background(), f.intent, f.projection); err == nil {
				t.Fatal("signed substitution accepted")
			}
			if f.calls["prepare"] != 0 || f.calls["send"] != 0 {
				t.Fatal("substitution persisted or sent")
			}
		})
	}
}

func TestJournalStageRejectsInvalidCryptographicSignature(t *testing.T) {
	for _, mode := range []string{"wrong key", "nonzero tampering"} {
		t.Run(mode, func(t *testing.T) {
			f := newStageFixture(t)
			tx, err := solana.TransactionFromBase64(f.payload)
			if err != nil {
				t.Fatal(err)
			}
			if mode == "wrong key" {
				seed := [ed25519.SeedSize]byte{99}
				key := ed25519.NewKeyFromSeed(seed[:])
				copy(tx.Signatures[0][:], ed25519.Sign(key, []byte(f.approval.unsignedMessage)))
			} else {
				tx.Signatures[0][0] ^= 1
			}
			f.payload, err = tx.ToBase64()
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.stage().run(context.Background(), f.intent, f.projection); err == nil {
				t.Fatal("invalid signature accepted")
			}
			if f.calls["prepare"] != 0 || f.calls["send"] != 0 {
				t.Fatal("invalid signature persisted or dispatched")
			}
		})
	}
}

func TestJournalStageRejectsMalformedMessageBeforeSigning(t *testing.T) {
	cases := map[string]func(*solana.Message){
		"program index":  func(m *solana.Message) { m.Instructions[0].ProgramIDIndex = 2 },
		"account index":  func(m *solana.Message) { m.Instructions[0].Accounts[0] = 2 },
		"duplicate keys": func(m *solana.Message) { m.AccountKeys[1] = m.AccountKeys[0] },
		"unresolved lookup": func(m *solana.Message) {
			m.SetAddressTableLookups([]solana.MessageAddressTableLookup{{AccountKey: solana.PublicKey{9}, WritableIndexes: []uint8{0}}})
		},
		"empty lookup descriptor": func(m *solana.Message) {
			m.SetAddressTableLookups([]solana.MessageAddressTableLookup{{AccountKey: solana.PublicKey{9}}})
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			f := newStageFixture(t)
			tx, err := solana.TransactionFromBase64(f.payload)
			if err != nil {
				t.Fatal(err)
			}
			change(&tx.Message)
			raw, err := tx.Message.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			f.approval.unsignedMessage = string(raw)
			f.approval.simulationMessageDigest = stageMessageDigest(string(raw))
			if _, err := f.stage().run(context.Background(), f.intent, f.projection); err == nil {
				t.Fatal("malformed message accepted")
			}
			if f.calls["sign"] != 0 {
				t.Fatal("malformed message reached signer")
			}
		})
	}
}

func TestJournalStageRejectsOutcomeSubstitutionAndIncompleteEvidence(t *testing.T) {
	cases := map[string]func(*stageOutcome){
		"network":           func(o *stageOutcome) { o.identity.Network = "devnet" },
		"wallet":            func(o *stageOutcome) { o.identity.Wallet = (solana.PublicKey{20}).String() },
		"origin":            func(o *stageOutcome) { o.identity.OriginID = "other-event" },
		"message":           func(o *stageOutcome) { o.messageDigest = strings.Repeat("cd", 32) },
		"signature":         func(o *stageOutcome) { o.evidence.Signature = (solana.Signature{20}).String() },
		"preparation":       func(o *stageOutcome) { o.evidence.PreparationDigest = strings.Repeat("cd", 32) },
		"not finalized":     func(o *stageOutcome) { o.evidence.Commitment = "confirmed" },
		"missing slot":      func(o *stageOutcome) { o.evidence.Slot = 0 },
		"before simulation": func(o *stageOutcome) { o.evidence.Slot = 49 },
		"unobserved debit":  func(o *stageOutcome) { o.evidence.NativeDeltaObserved = false },
		"missing fees":      func(o *stageOutcome) { o.evidence.FeeLamports = 0 },
		"excessive fees":    func(o *stageOutcome) { o.evidence.FeeLamports = 201 },
		"excessive debit":   func(o *stageOutcome) { o.evidence.SOLDebitLamports = 1301 },
		"underfilled":       func(o *stageOutcome) { o.evidence.OutputRaw = 599 },
		"wrong input":       func(o *stageOutcome) { o.evidence.InputRaw = 999 },
		"missing time":      func(o *stageOutcome) { o.observedAt = time.Time{} },
		"future time":       func(o *stageOutcome) { o.observedAt = o.observedAt.Add(time.Second) },
		"before quote":      func(o *stageOutcome) { o.observedAt = o.observedAt.Add(-time.Minute) },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			f := newStageFixture(t)
			f.mutateProof = change
			if _, err := f.stage().run(context.Background(), f.intent, f.projection); err == nil {
				t.Fatal("invalid outcome accepted")
			}
			if f.calls["record"] != 0 || f.calls["apply"] != 0 || f.record.Attempt.State != model.OrderStateReconciliationRequired {
				t.Fatal("invalid outcome was recorded/applied or lost its hold")
			}
		})
	}
}

func TestJournalStageRejectsAcknowledgementSubstitution(t *testing.T) {
	for _, change := range []func(*stageAcknowledgement){
		func(a *stageAcknowledgement) { a.signature = (solana.Signature{20}).String() },
		func(a *stageAcknowledgement) { a.messageDigest = strings.Repeat("cd", 32) },
		func(a *stageAcknowledgement) { a.bundleID = "" },
		func(a *stageAcknowledgement) { a.bundleID = " padded " },
	} {
		f := newStageFixture(t)
		f.mutateAck = change
		if _, err := f.stage().run(context.Background(), f.intent, f.projection); err == nil {
			t.Fatal("substituted response accepted")
		}
		if f.calls["observe"] != 0 || f.calls["apply"] != 0 || f.record.Attempt.State != model.OrderStateReconciliationRequired {
			t.Fatal("substituted response became evidence")
		}
	}
}

func TestJournalStageValidatesEveryJournalResponse(t *testing.T) {
	for _, at := range []string{"create", "prepare", "fence", "record", "apply"} {
		for _, field := range []string{"intent", "revision", "projection", "hold", "trade id", "position id", "observed time"} {
			t.Run(at+" "+field, func(t *testing.T) {
				f := newStageFixture(t)
				f.change = func(name string, r *store.JournalRecord) {
					if name != at {
						return
					}
					switch field {
					case "intent":
						r.Attempt.Intent.Identity.OperatorID++
					case "revision":
						r.Revision = 0
					case "projection":
						r.Projection.TokenDecimals++
					case "hold":
						r.ReviewRequired = true
					case "trade id":
						if at == "apply" {
							r.TradeID = 0
						} else {
							r.TradeID = 19
						}
					case "position id":
						if at == "apply" {
							r.PositionID = 0
						} else {
							r.PositionID = 19
						}
					case "observed time":
						r.ObservedAt = f.now.Add(time.Second)
					}
				}
				if _, err := f.stage().run(context.Background(), f.intent, f.projection); err == nil {
					t.Fatal("malformed journal response accepted")
				}
				if (at == "create" || at == "prepare" || at == "fence") && f.calls["send"] != 0 {
					t.Fatal("journal substitution authorized send")
				}
			})
		}
	}
}

func TestJournalStageCommitAcknowledgementLossNeverResends(t *testing.T) {
	for _, at := range []string{"create", "prepare", "fence", "record", "apply"} {
		t.Run(at, func(t *testing.T) {
			f := newStageFixture(t)
			f.commitError = at
			if _, err := f.stage().run(context.Background(), f.intent, f.projection); err == nil {
				t.Fatal("ambiguous write accepted")
			}
			beforeSend, beforeSign := f.calls["send"], f.calls["sign"]
			f.commitError = ""
			r, err := f.stage().run(context.Background(), f.intent, f.projection)
			if at == "create" || at == "prepare" {
				if !errors.Is(err, errStageReplay) {
					t.Fatalf("unfenced orphan resumed: %v", err)
				}
			} else if at == "fence" {
				if !errors.Is(err, errStageReconciliation) {
					t.Fatalf("uncertain fence resumed: %v", err)
				}
			} else if at == "record" {
				if err != nil || r.Attempt.State != model.OrderStateAccounted || f.calls["apply"] != 1 {
					t.Fatalf("durable recovered receipt failed accounting replay: state=%s err=%v", r.Attempt.State, err)
				}
			} else if err != nil || r.Attempt.State != model.OrderStateAccounted {
				t.Fatalf("fenced recovery failed: %v", err)
			}
			if f.calls["send"] != beforeSend || f.calls["sign"] != beforeSign {
				t.Fatal("lost commit acknowledgement authorized resend/sign")
			}
			if f.calls["apply"] > 2 {
				t.Fatal("accounting replay was unbounded")
			}
		})
	}
}

func TestJournalStageReplayCannotClearCommittedUncertainty(t *testing.T) {
	f := newStageFixture(t)
	f.hook = func(name string, _ context.Context) error {
		if name == "apply" {
			return errors.New("apply unavailable")
		}
		return nil
	}
	if _, err := f.stage().run(context.Background(), f.intent, f.projection); err == nil {
		t.Fatal("apply failure accepted")
	}
	observedAt := f.record.ObservedAt
	if f.record.Attempt.State != model.OrderStateReconciliationRequired {
		t.Fatal("missing durable uncertainty")
	}
	f.hook = nil
	f.now = f.now.Add(time.Minute)
	r, err := f.stage().run(context.Background(), f.intent, f.projection)
	if !errors.Is(err, errStageReconciliation) || !r.ObservedAt.Equal(observedAt) || f.calls["send"] != 1 || f.calls["observe"] != 1 || f.calls["apply"] != 1 {
		t.Fatalf("held evidence was re-observed, re-timestamped, resent or reapplied: %v", err)
	}
}

func TestJournalStageReadbackBeforeSignAndSendMustMatch(t *testing.T) {
	for _, load := range []int{2, 3} {
		f := newStageFixture(t)
		f.change = func(name string, r *store.JournalRecord) {
			if name == "load" && f.calls["load"] == load {
				r.Revision++
			}
		}
		if _, err := f.stage().run(context.Background(), f.intent, f.projection); err == nil {
			t.Fatal("stale readback accepted")
		}
		if f.calls["send"] != 0 || (load == 2 && f.calls["sign"] != 0) {
			t.Fatal("changed authoritative record allowed side effect")
		}
	}
}

func TestJournalStageRechecksExpiryAfterSigningAndFencing(t *testing.T) {
	for _, at := range []string{"before sign", "sign", "fence"} {
		f := newStageFixture(t)
		f.hook = func(name string, _ context.Context) error {
			if name == at || (at == "before sign" && name == "load" && f.calls["load"] == 2) {
				f.now = f.now.Add(stageApprovalTTL)
			}
			return nil
		}
		if _, err := f.stage().run(context.Background(), f.intent, f.projection); err == nil || f.calls["send"] != 0 {
			t.Fatal("expired approval authorized send")
		}
		if at == "before sign" && f.calls["sign"] != 0 {
			t.Fatal("expired approval reached signer after slow readback")
		}
	}
}

func TestJournalStageProjectionCannotAliasCallerOrDependency(t *testing.T) {
	f := newStageFixture(t)
	original := *f.projection.USDQuote
	f.hook = func(name string, _ context.Context) error {
		if name == "validate" {
			f.projection.USDQuote.USDPerSOL = 900
		}
		return nil
	}
	r, err := f.stage().run(context.Background(), f.intent, f.projection)
	if err != nil || *r.Projection.USDQuote != original || *f.record.Projection.USDQuote != original {
		t.Fatalf("caller mutated frozen projection: %v", err)
	}
	r.Projection.USDQuote.USDPerSOL = 400
	if *f.record.Projection.USDQuote != original {
		t.Fatal("returned snapshot aliased durable fake")
	}
}

func TestJournalStageCancellationAfterCommitDoesNotDetachRecovery(t *testing.T) {
	for _, at := range []string{"create", "prepare", "fence", "record", "apply"} {
		for _, ownerLoss := range []bool{false, true} {
			t.Run(at+map[bool]string{false: " canceled", true: " owner lost"}[ownerLoss], func(t *testing.T) {
				f := newStageFixture(t)
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				f.change = func(name string, _ *store.JournalRecord) {
					if name == at {
						if ownerLoss {
							f.cancelOwner()
						} else {
							cancel()
						}
					}
				}
				_, err := f.stage().run(ctx, f.intent, f.projection)
				want := error(context.Canceled)
				if ownerLoss {
					want = store.ErrJournalOwner
				}
				if !errors.Is(err, want) || f.calls["require"] != 0 {
					t.Fatalf("lost owner/caller wrote detached recovery: calls=%v error=%v", f.calls, err)
				}
				if (at == "create" || at == "prepare" || at == "fence") && f.calls["send"] != 0 {
					t.Fatal("canceled commit authorized send")
				}
				if at != "apply" && f.calls["apply"] != 0 {
					t.Fatal("canceled commit authorized accounting")
				}
			})
		}
	}
}

func TestJournalStageInstanceCannotAdmitAnotherAttempt(t *testing.T) {
	f := newStageFixture(t)
	s := f.stage()
	if _, err := s.run(context.Background(), f.intent, f.projection); err != nil {
		t.Fatal(err)
	}
	before := len(f.trace)
	other := f.intent
	other.Identity.OrderID = "stage-2"
	if _, err := s.run(context.Background(), other, f.projection); !errors.Is(err, errStageReplay) || len(f.trace) != before {
		t.Fatalf("single-attempt instance admitted another identity: %v", err)
	}
}

func TestJournalStageReconciliationWriteFailureNeverResends(t *testing.T) {
	for _, failure := range []string{"before commit", "unknown commit"} {
		t.Run(failure, func(t *testing.T) {
			f := newStageFixture(t)
			f.hook = func(name string, _ context.Context) error {
				if name == "send" || (name == "require" && failure == "before commit") {
					return errors.New("injected failure")
				}
				return nil
			}
			if failure == "unknown commit" {
				f.commitError = "require"
			}
			s := f.stage()
			if _, err := s.run(context.Background(), f.intent, f.projection); !errors.Is(err, errStageReconciliation) {
				t.Fatalf("failed reconciliation write lost uncertainty: %v", err)
			}
			if !f.record.Attempt.SubmissionFenced || f.calls["require"] != 1 || f.calls["apply"] != 0 {
				t.Fatalf("failed reconciliation write lost fence or accounted: %v", f.calls)
			}
			f.hook, f.commitError = nil, ""
			for _, replay := range []*journalStage{s, f.stage()} {
				if _, err := replay.run(context.Background(), f.intent, f.projection); !errors.Is(err, errStageReconciliation) {
					t.Fatalf("replay cleared unresolved fence: %v", err)
				}
			}
			if f.calls["send"] != 1 || f.calls["sign"] != 1 || f.calls["observe"] != 0 || f.calls["apply"] != 0 || f.calls["require"] != 1 {
				t.Fatalf("replay repeated an effect: %v", f.calls)
			}
		})
	}
}

func TestJournalStageOutcomeAtApprovedContextSlot(t *testing.T) {
	f := newStageFixture(t)
	f.mutateProof = func(o *stageOutcome) { o.evidence.Slot = f.approval.slot }
	if _, err := f.stage().run(context.Background(), f.intent, f.projection); err != nil {
		t.Fatalf("outcome at approved context rejected: %v", err)
	}
}

func TestJournalStageVerifiedReplayRequiresDurableReceiptComponents(t *testing.T) {
	for _, durable := range []bool{false, true} {
		t.Run(map[bool]string{false: "legacy aggregate hold", true: "durable profile replay"}[durable], func(t *testing.T) {
			f := newStageFixture(t)
			if _, err := f.stage().run(context.Background(), f.intent, f.projection); err != nil {
				t.Fatal(err)
			}
			f.record.Attempt.State = model.OrderStateVerifiedOutcome
			f.record.TradeID, f.record.PositionID = 0, 0
			if !durable {
				f.record.Attempt.Evidence.ReceiptProfile = model.OrderReceiptProfile{}
				f.record.Attempt.Evidence.ReceiptDigest = ""
			}
			f.calls, f.trace = make(map[string]int), nil
			s := f.stage()
			s.dependencies.validator = unavailableStageValidator{}
			record, err := s.run(context.Background(), f.intent, f.projection)
			if durable {
				if err != nil || record.Attempt.State != model.OrderStateAccounted || strings.Join(f.trace, ",") != "load,apply" || f.calls["apply"] != 1 {
					t.Fatalf("durable receipt replay did not account exactly once: trace=%v record=%+v error=%v", f.trace, record, err)
				}
			} else if !errors.Is(err, errStageReconciliation) || record.Attempt.State != model.OrderStateReconciliationRequired || strings.Join(f.trace, ",") != "load,require" || f.calls["apply"] != 0 {
				t.Fatalf("legacy aggregate recovery escaped reconciliation: trace=%v record=%+v error=%v", f.trace, record, err)
			}
		})
	}
}

// These counters observe a fake application transaction, not PostgreSQL rollback.
type f1aStageJournal struct {
	*stageFixture
	effects       [3]int
	refused       bool
	before, after store.JournalRecord
}

func (j *f1aStageJournal) ApplyOutcome(ctx context.Context, id string, revision int64) (store.JournalRecord, error) {
	before := cloneStageRecord(j.record)
	effects := j.effects
	record, err := j.stageFixture.ApplyOutcome(ctx, id, revision)
	if err != nil {
		j.refused, j.before, j.after = true, before, cloneStageRecord(j.record)
		if !sameStageRecord(j.before, j.after) || j.effects != effects {
			j.t.Fatal("refused ApplyOutcome changed its transaction state")
		}
		return record, err
	}
	for index := range j.effects {
		j.effects[index]++
	}
	return record, nil
}

type f1aColdPath struct{ calls int }

func (c *f1aColdPath) validateAndSimulate(context.Context, model.OrderIntent) (stageApproval, error) {
	c.calls++
	return stageApproval{}, errStageUnavailable
}
func (c *f1aColdPath) signApproved(context.Context, stageApproval) (string, error) {
	c.calls++
	return "", errStageUnavailable
}
func (c *f1aColdPath) sendOnce(context.Context, stageSubmission) (stageAcknowledgement, error) {
	c.calls++
	return stageAcknowledgement{}, errStageUnavailable
}
func (c *f1aColdPath) observe(context.Context, stageObservation) (stageOutcome, error) {
	c.calls++
	return stageOutcome{}, errStageUnavailable
}

func f1aJournalFixture(t *testing.T, attempt model.OrderAttempt) *f1aStageJournal {
	t.Helper()
	if err := attempt.Validate(); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)
	owner, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	projection := store.OrderProjection{TokenDecimalsKnown: true, TokenDecimals: 6, USDQuote: &model.NativePrice{USDPerSOL: 150, ObservedAt: now.Add(-time.Second)}}
	fixture := &stageFixture{t: t, now: now, intent: attempt.Intent, projection: projection, exists: true, owner: true, ownerCtx: owner, cancelOwner: cancel, calls: make(map[string]int)}
	fixture.record = store.JournalRecord{Attempt: attempt, Projection: projection, Revision: 7, ObservedAt: now}
	if attempt.State == model.OrderStateAccounted {
		fixture.record.TradeID, fixture.record.PositionID = 9, 10
	}
	return &f1aStageJournal{stageFixture: fixture}
}

func (j *f1aStageJournal) coldStage(cold *f1aColdPath) *journalStage {
	return newJournalStage(stageDependencies{journal: j, validator: cold, signer: cold, sender: cold, evidence: cold, owner: j.ownerCtx, now: func() time.Time { return j.now }})
}

func TestJournalStageF1ARentContainmentReplay(t *testing.T) {
	fixtures := []struct {
		name, payload string
		accounts      bool
	}{
		{"buy_zero", `{"intent":{"identity":{"chain":"solana","network":"localnet","genesis_hash":"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","wallet":"8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","operator_id":"7","order_id":"order-fixture","origin_id":"event:fixture"},"token":"CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","side":"buy","bounds":{"input_raw":"1000","min_output_raw":"100","max_sol_debit_lamports":"1200","max_fee_lamports":"200"},"position":{"id":"0","generation":"","quantity_raw":"0","cost_lamports":"0"}},"state":"VERIFIED_OUTCOME","submission_fenced":true,"prepared":{"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","message_digest":"abababababababababababababababababababababababababababababababab","recent_blockhash":"LX3EUdRUBUa3TbsYXLEUdj9J3prXkWXvLYSWyYyc2Jj","last_valid_block_height":"100"},"evidence":{"preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","outcome":"FILLED","commitment":"finalized","slot":"42","input_raw":"1000","output_raw":"600","native_delta_observed":true,"sol_debit_lamports":"1100","sol_credit_lamports":"0","fee_lamports":"100","failure_digest":"","receipt_profile":{"version":1,"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","input_raw":"1000","input_observed":true,"output_raw":"600","output_observed":true,"base_fee_lamports":"100","base_fee_observed":true,"priority_fee_lamports":"0","priority_fee_observed":true,"tip_lamports":"0","tip_observed":true,"rent_locked_lamports":"0","rent_locked_observed":true,"rent_released_lamports":"0","rent_released_observed":true,"wallet_before_lamports":"10000","wallet_before_observed":true,"wallet_after_lamports":"8900","wallet_after_observed":true},"receipt_digest":"f120c40c5854497383c86376c7286377d39a70b1a6801c107681c37e6b7687d9"}}`, true},
		{"buy_locked", `{"intent":{"identity":{"chain":"solana","network":"localnet","genesis_hash":"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","wallet":"8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","operator_id":"7","order_id":"order-fixture","origin_id":"event:fixture"},"token":"CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","side":"buy","bounds":{"input_raw":"1000","min_output_raw":"100","max_sol_debit_lamports":"1200","max_fee_lamports":"200"},"position":{"id":"0","generation":"","quantity_raw":"0","cost_lamports":"0"}},"state":"VERIFIED_OUTCOME","submission_fenced":true,"prepared":{"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","message_digest":"abababababababababababababababababababababababababababababababab","recent_blockhash":"LX3EUdRUBUa3TbsYXLEUdj9J3prXkWXvLYSWyYyc2Jj","last_valid_block_height":"100"},"evidence":{"preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","outcome":"FILLED","commitment":"finalized","slot":"42","input_raw":"1000","output_raw":"600","native_delta_observed":true,"sol_debit_lamports":"1120","sol_credit_lamports":"0","fee_lamports":"100","failure_digest":"","receipt_profile":{"version":1,"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","input_raw":"1000","input_observed":true,"output_raw":"600","output_observed":true,"base_fee_lamports":"100","base_fee_observed":true,"priority_fee_lamports":"0","priority_fee_observed":true,"tip_lamports":"0","tip_observed":true,"rent_locked_lamports":"20","rent_locked_observed":true,"rent_released_lamports":"0","rent_released_observed":true,"wallet_before_lamports":"10000","wallet_before_observed":true,"wallet_after_lamports":"8880","wallet_after_observed":true},"receipt_digest":"e47159476805a9492b4c4dd2b239a2c3177ceeadf29b65a0cb555061fe0f1acb"}}`, false},
		{"buy_released", `{"intent":{"identity":{"chain":"solana","network":"localnet","genesis_hash":"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","wallet":"8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","operator_id":"7","order_id":"order-fixture","origin_id":"event:fixture"},"token":"CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","side":"buy","bounds":{"input_raw":"1000","min_output_raw":"100","max_sol_debit_lamports":"1200","max_fee_lamports":"200"},"position":{"id":"0","generation":"","quantity_raw":"0","cost_lamports":"0"}},"state":"VERIFIED_OUTCOME","submission_fenced":true,"prepared":{"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","message_digest":"abababababababababababababababababababababababababababababababab","recent_blockhash":"LX3EUdRUBUa3TbsYXLEUdj9J3prXkWXvLYSWyYyc2Jj","last_valid_block_height":"100"},"evidence":{"preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","outcome":"FILLED","commitment":"finalized","slot":"42","input_raw":"1000","output_raw":"600","native_delta_observed":true,"sol_debit_lamports":"1100","sol_credit_lamports":"0","fee_lamports":"100","failure_digest":"","receipt_profile":{"version":1,"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","input_raw":"1000","input_observed":true,"output_raw":"600","output_observed":true,"base_fee_lamports":"100","base_fee_observed":true,"priority_fee_lamports":"0","priority_fee_observed":true,"tip_lamports":"0","tip_observed":true,"rent_locked_lamports":"0","rent_locked_observed":true,"rent_released_lamports":"5","rent_released_observed":true,"wallet_before_lamports":"10000","wallet_before_observed":true,"wallet_after_lamports":"8905","wallet_after_observed":true},"receipt_digest":"690cf61abb03ff330b776a4e8726741d0aa9785b598455784b041544cb02aa05"}}`, false},
		{"buy_both", `{"intent":{"identity":{"chain":"solana","network":"localnet","genesis_hash":"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","wallet":"8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","operator_id":"7","order_id":"order-fixture","origin_id":"event:fixture"},"token":"CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","side":"buy","bounds":{"input_raw":"1000","min_output_raw":"100","max_sol_debit_lamports":"1200","max_fee_lamports":"200"},"position":{"id":"0","generation":"","quantity_raw":"0","cost_lamports":"0"}},"state":"VERIFIED_OUTCOME","submission_fenced":true,"prepared":{"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","message_digest":"abababababababababababababababababababababababababababababababab","recent_blockhash":"LX3EUdRUBUa3TbsYXLEUdj9J3prXkWXvLYSWyYyc2Jj","last_valid_block_height":"100"},"evidence":{"preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","outcome":"FILLED","commitment":"finalized","slot":"42","input_raw":"1000","output_raw":"600","native_delta_observed":true,"sol_debit_lamports":"1120","sol_credit_lamports":"0","fee_lamports":"100","failure_digest":"","receipt_profile":{"version":1,"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","input_raw":"1000","input_observed":true,"output_raw":"600","output_observed":true,"base_fee_lamports":"100","base_fee_observed":true,"priority_fee_lamports":"0","priority_fee_observed":true,"tip_lamports":"0","tip_observed":true,"rent_locked_lamports":"20","rent_locked_observed":true,"rent_released_lamports":"5","rent_released_observed":true,"wallet_before_lamports":"10000","wallet_before_observed":true,"wallet_after_lamports":"8885","wallet_after_observed":true},"receipt_digest":"59a6da130006737c3a33bf943de135fca0aa868dc4a2c1508b5fb861a0a2268c"}}`, false},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			var attempt model.OrderAttempt
			if err := json.Unmarshal([]byte(fixture.payload), &attempt); err != nil {
				t.Fatal(err)
			}
			t.Run("ApplyBoundary", func(t *testing.T) {
				journal := f1aJournalFixture(t, attempt)
				before := cloneStageRecord(journal.record)
				ctx, cancel := context.WithTimeout(context.Background(), stageStepTimeout)
				defer cancel()
				_, err := journal.ApplyOutcome(ctx, attempt.Intent.Identity.OrderID, before.Revision)
				if fixture.accounts {
					if err != nil || journal.effects != [3]int{1, 1, 1} || journal.record.Attempt.State != model.OrderStateAccounted || journal.record.Revision != 8 {
						t.Fatalf("zero-rent control did not account once: %v", err)
					}
				} else if err == nil || !journal.refused || !sameStageRecord(before, journal.record) || journal.effects != [3]int{} || len(journal.writes) != 0 {
					t.Fatal("rent-bearing accounting did not refuse before effects")
				}
			})
			t.Run("CallerAndFreshInstanceReplay", func(t *testing.T) {
				journal := f1aJournalFixture(t, attempt)
				cold := &f1aColdPath{}
				record, err := journal.coldStage(cold).run(context.Background(), journal.intent, journal.projection)
				wantState, wantTrace, wantEffects := model.OrderStateReconciliationRequired, "load,require", [3]int{}
				if fixture.accounts {
					wantState, wantTrace, wantEffects = model.OrderStateAccounted, "load,apply", [3]int{1, 1, 1}
					if err != nil {
						t.Fatal(err)
					}
				} else {
					if !errors.Is(err, errStageReconciliation) {
						t.Fatalf("missing reconciliation refusal: %v", err)
					}
					if fixture.name == "buy_locked" {
						wantTrace = "load,apply,require"
						if !journal.refused || !sameStageRecord(journal.before, journal.after) || journal.before.Revision != 7 || journal.before.Attempt.State != model.OrderStateVerifiedOutcome {
							t.Fatal("ApplyOutcome refusal boundary was not preserved")
						}
					}
				}
				if record.Attempt.State != wantState || record.Revision != 8 || !sameStageRecord(record, journal.record) || journal.effects != wantEffects || strings.Join(journal.trace, ",") != wantTrace || cold.calls != 0 {
					t.Fatalf("unexpected caller state/effects/trace: %s / %v / %v", record.Attempt.State, journal.effects, journal.trace)
				}
				// Reconciliation is a separate allowed mutation after ApplyOutcome refuses.
				// JSON fixture restoration proves fresh-instance sequencing, not durability.
				for replay := 0; replay < 2; replay++ {
					payload, encodeErr := json.Marshal(record)
					if encodeErr != nil {
						t.Fatal(encodeErr)
					}
					var restored store.JournalRecord
					if decodeErr := json.Unmarshal(payload, &restored); decodeErr != nil {
						t.Fatal(decodeErr)
					}
					fresh := f1aJournalFixture(t, restored.Attempt)
					fresh.record, fresh.effects = restored, journal.effects
					cold := &f1aColdPath{}
					got, replayErr := fresh.coldStage(cold).run(context.Background(), fresh.intent, fresh.projection)
					if fixture.accounts && replayErr != nil || !fixture.accounts && !errors.Is(replayErr, errStageReconciliation) {
						t.Fatalf("replay result: %v", replayErr)
					}
					if !sameStageRecord(record, got) || !sameStageRecord(record, fresh.record) || fresh.effects != wantEffects || strings.Join(fresh.trace, ",") != "load" || cold.calls != 0 {
						t.Fatal("fresh instance repeated an accounting/reconciliation effect")
					}
				}
			})
		})
	}
	for name, payload := range map[string]string{"legacy_aggregate": `{"intent":{"identity":{"chain":"solana","network":"localnet","genesis_hash":"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","wallet":"8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","operator_id":"7","order_id":"order-fixture","origin_id":"event:fixture"},"token":"CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","side":"buy","bounds":{"input_raw":"1000","min_output_raw":"100","max_sol_debit_lamports":"1200","max_fee_lamports":"200"},"position":{"id":"0","generation":"","quantity_raw":"0","cost_lamports":"0"}},"state":"ACCOUNTED","submission_fenced":true,"prepared":{"intent_digest":"3bea43b0752c6127e9fae7cf55640a121c7c29e0394fddd7752c9df10d90b19f","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","message_digest":"abababababababababababababababababababababababababababababababab","recent_blockhash":"LX3EUdRUBUa3TbsYXLEUdj9J3prXkWXvLYSWyYyc2Jj","last_valid_block_height":"100"},"evidence":{"preparation_digest":"053d81ef76a3b5904b3c24f7548b316c910b5d7ff4309c0151961cb04fc91a4c","signature":"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","outcome":"FILLED","commitment":"finalized","slot":"42","input_raw":"1000","output_raw":"600","native_delta_observed":true,"sol_debit_lamports":"1120","sol_credit_lamports":"0","fee_lamports":"100","failure_digest":""}}`, "historical_locked": fixtures[1].payload} {
		t.Run(name, func(t *testing.T) {
			var attempt model.OrderAttempt
			if err := json.Unmarshal([]byte(payload), &attempt); err != nil {
				t.Fatal(err)
			}
			attempt.State = model.OrderStateAccounted
			journal := f1aJournalFixture(t, attempt)
			before := cloneStageRecord(journal.record)
			cold := &f1aColdPath{}
			for replay := 0; replay < 2; replay++ {
				record, err := journal.coldStage(cold).run(context.Background(), journal.intent, journal.projection)
				if err != nil || !sameStageRecord(before, record) || journal.effects != [3]int{} || journal.calls["apply"] != 0 || journal.calls["require"] != 0 || cold.calls != 0 {
					t.Fatalf("historical accounting replay produced an effect: %v", err)
				}
			}
		})
	}
}
