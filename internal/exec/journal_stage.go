package exec

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gagliardetto/solana-go"

	"nerau/internal/config"
	"nerau/internal/model"
	"nerau/internal/store"
)

const (
	stageStepTimeout = 5 * time.Second
	stageRunTimeout  = 30 * time.Second
	stageApprovalTTL = 30 * time.Second
	stageWireLimit   = 4096
)

var (
	errStageUnavailable    = errors.New("offline stage dependency or semantic approval unavailable")
	errStageInvalid        = errors.New("offline stage identity or evidence invalid")
	errStageReplay         = errors.New("unfenced attempt requires separate recovery; never resume signing or sending")
	errStageBusy           = errors.New("offline stage already running")
	errStageReconciliation = errors.New("attempt requires reconciliation; never resend")
	errStageDependency     = errors.New("offline stage dependency failed")
)

type stageJournal interface {
	Load(context.Context, string) (store.JournalRecord, error)
	CreateIntent(context.Context, model.OrderIntent, store.OrderProjection) (store.JournalRecord, error)
	Prepare(context.Context, string, int64, model.OrderPreparation) (store.JournalRecord, error)
	FenceBeforeSend(context.Context, string, int64) (store.JournalRecord, store.FenceDecision, error)
	RequireReconciliation(context.Context, string, int64) (store.JournalRecord, error)
	RecordEvidence(context.Context, string, int64, model.OrderEvidence, time.Time) (store.JournalRecord, error)
	ApplyOutcome(context.Context, string, int64) (store.JournalRecord, error)
}

var _ stageJournal = (*store.OrderJournal)(nil)

// Approval is an immutable, process-private adapter claim, not chain proof.
// No production validator exists here. A future semantic adapter must establish
// the policy, authenticated scope, resolved instructions and exact simulation.
type stageApproval struct {
	intent                  model.OrderIntent
	unsignedMessage         string
	policyDigest            string
	simulationMessageDigest string
	simulationSucceeded     bool
	slot                    model.OrderAmount
	blockHeight             model.OrderAmount
	lastValidBlockHeight    model.OrderAmount
	checkedAt               time.Time
	expiresAt               time.Time
}

type stageValidator interface {
	validateAndSimulate(context.Context, model.OrderIntent) (stageApproval, error)
}

type unavailableStageValidator struct{}

func (unavailableStageValidator) validateAndSimulate(context.Context, model.OrderIntent) (stageApproval, error) {
	return stageApproval{}, errStageUnavailable
}

type stageSigner interface {
	signApproved(context.Context, stageApproval) (string, error)
}

// Only this transient sender argument contains a broadcastable payload.
// Journal, evidence and returned records never receive it.
type stageSubmission struct {
	identity    model.OrderIdentity
	preparation model.OrderPreparation
	payload     string
}

type stageAcknowledgement struct {
	bundleID      string
	signature     string
	messageDigest string
}

type stageSender interface {
	sendOnce(context.Context, stageSubmission) (stageAcknowledgement, error)
}

type stageObservation struct {
	intent         model.OrderIntent
	preparation    model.OrderPreparation
	bundleID       string
	minContextSlot model.OrderAmount
}

type stageOutcome struct {
	identity      model.OrderIdentity
	messageDigest string
	evidence      model.OrderEvidence
	components    receiptComponents
	observedAt    time.Time
}

type stageEvidenceReader interface {
	observe(context.Context, stageObservation) (stageOutcome, error)
}

type stageDependencies struct {
	journal   stageJournal
	validator stageValidator
	signer    stageSigner
	sender    stageSender
	evidence  stageEvidenceReader
	// owner must be cancelled on ownership loss, before another owner runs.
	// All dependencies must honor cancellation before side effects. Readback
	// and dispatch are not atomic; cancellation after dispatch stays unknown.
	owner context.Context
	now   func() time.Time
}

// journalStage is deliberately private and has no production callers or real
// signer/provider constructors. Its fakes prove sequencing, not trusted chain
// semantics, durable SQL behavior or exactly-once network delivery.
type journalStage struct {
	dependencies stageDependencies
	mu           sync.Mutex
	attempted    model.OrderIntent
	started      bool
}

func newJournalStage(d stageDependencies) *journalStage {
	if d.validator == nil {
		d.validator = unavailableStageValidator{}
	}
	if d.now == nil {
		d.now = time.Now
	}
	return &journalStage{dependencies: d}
}

func stageCall[T any](ctx, owner context.Context, call func(context.Context) (T, error)) (T, error) {
	var zero T
	if err := stageContextError(ctx, owner); err != nil {
		return zero, err
	}
	step, cancel := context.WithTimeout(ctx, stageStepTimeout)
	defer cancel()
	value, err := call(step)
	if stopped := stageContextError(step, owner); stopped != nil {
		return zero, stopped
	}
	return value, err
}

func stageContextError(ctx, owner context.Context) error {
	if owner.Err() != nil {
		return store.ErrJournalOwner
	}
	return ctx.Err()
}

// Dependency errors may contain payloads, URLs or credentials. Preserve only
// known classifications; never attach the original error or a signed payload.
func stageFailure(step string, err error) error {
	reason := errStageDependency
	for _, known := range []error{store.ErrJournalOwner, store.ErrJournalCommitUnknown, store.ErrJournalConflict, store.ErrJournalStale, store.ErrJournalHeld, context.Canceled, context.DeadlineExceeded, errStageUnavailable, errStageInvalid, errStageReplay} {
		if errors.Is(err, known) {
			reason = known
			break
		}
	}
	return fmt.Errorf("offline journal stage %s: %w", step, reason)
}

func (s *journalStage) run(parent context.Context, intent model.OrderIntent, projection store.OrderProjection) (store.JournalRecord, error) {
	var record store.JournalRecord
	if s == nil || parent == nil {
		return record, errStageUnavailable
	}
	d := s.dependencies
	if d.journal == nil || d.validator == nil || d.signer == nil || d.sender == nil || d.evidence == nil || d.now == nil || d.owner == nil || d.owner.Done() == nil {
		return record, errStageUnavailable
	}
	if !s.mu.TryLock() {
		return record, errStageBusy
	}
	defer s.mu.Unlock()
	ctx, cancel := context.WithTimeout(parent, stageRunTimeout)
	defer cancel()
	stop := context.AfterFunc(d.owner, cancel)
	defer stop()
	projection = cloneStageProjection(projection)
	if intent.Validate() != nil || !stageProjectionValid(projection, intent.Side, d.now()) {
		return record, errStageInvalid
	}
	id := intent.Identity.OrderID
	seen := s.started
	if seen && s.attempted != intent {
		return record, errStageReplay
	}
	s.attempted, s.started = intent, true
	loaded, err := stageCall(ctx, d.owner, func(c context.Context) (store.JournalRecord, error) { return d.journal.Load(c, id) })
	if err == nil {
		record = cloneStageRecord(loaded)
		if !stageRecordValid(record, intent, projection, d.now()) {
			return record, errStageInvalid
		}
		switch record.Attempt.State {
		case model.OrderStateAccounted:
			return record, nil
		case model.OrderStateSubmitting, model.OrderStateReconciliationRequired:
			// Hold resolution belongs to separate recovery. A new observation
			// must not silently erase a prior contradiction or uncertain write.
			return record, errStageReconciliation
		case model.OrderStateVerifiedOutcome:
			return s.finish(ctx, record, "", 0)
		default:
			return record, errStageReplay
		}
	}
	if !errors.Is(err, store.ErrJournalNotFound) {
		return record, stageFailure("load", err)
	}
	if seen {
		return record, errStageReplay
	}
	record, err = stageCall(ctx, d.owner, func(c context.Context) (store.JournalRecord, error) {
		return d.journal.CreateIntent(c, intent, cloneStageProjection(projection))
	})
	record = cloneStageRecord(record)
	if err != nil {
		return record, stageFailure("create", err)
	}
	if !stageRecordValid(record, intent, projection, d.now()) || record.Attempt.State != model.OrderStateIntent || record.Revision != 1 {
		return record, errStageInvalid
	}
	approval, err := stageCall(ctx, d.owner, func(c context.Context) (stageApproval, error) { return d.validator.validateAndSimulate(c, intent) })
	if err != nil {
		return record, stageFailure("validate", err)
	}
	if !approval.valid(intent, d.now()) || !stageFreshProjection(projection, intent.Side, d.now()) {
		return record, errStageInvalid
	}
	if err = s.checkCurrent(ctx, record); err != nil {
		return record, stageFailure("before signing", err)
	}
	if !approval.valid(intent, d.now()) || !stageFreshProjection(projection, intent.Side, d.now()) {
		return record, errStageInvalid
	}
	payload, err := stageCall(ctx, d.owner, func(c context.Context) (string, error) { return d.signer.signApproved(c, approval) })
	if err != nil {
		return record, stageFailure("sign", err)
	}
	preparation, err := approval.preparation(payload)
	if err != nil || !approval.valid(intent, d.now()) {
		return record, errStageInvalid
	}
	next, err := stageCall(ctx, d.owner, func(c context.Context) (store.JournalRecord, error) {
		return d.journal.Prepare(c, id, record.Revision, preparation)
	})
	want := record.Attempt
	want.State, want.Prepared = model.OrderStatePrepared, preparation
	if err != nil {
		return record, stageFailure("prepare", err)
	}
	if !stageTransition(record, next, want, d.now()) {
		return record, errStageInvalid
	}
	record = cloneStageRecord(next)
	type fenceResult struct {
		record   store.JournalRecord
		decision store.FenceDecision
	}
	fence, err := stageCall(ctx, d.owner, func(c context.Context) (fenceResult, error) {
		r, decision, e := d.journal.FenceBeforeSend(c, id, record.Revision)
		return fenceResult{r, decision}, e
	})
	if err != nil {
		return record, errors.Join(errStageReconciliation, stageFailure("fence", err))
	}
	want = record.Attempt
	want.State, want.SubmissionFenced = model.OrderStateSubmitting, true
	if fence.decision != store.FenceRecorded || !stageTransition(record, fence.record, want, d.now()) {
		return record, errors.Join(errStageReconciliation, errStageInvalid)
	}
	record = cloneStageRecord(fence.record)
	if err = s.checkCurrent(ctx, record); err != nil {
		return s.uncertain(ctx, record, "before dispatch", err)
	}
	if !approval.valid(intent, d.now()) || !stageFreshProjection(projection, intent.Side, d.now()) {
		return s.uncertain(ctx, record, "expired approval", errStageInvalid)
	}
	ack, err := stageCall(ctx, d.owner, func(c context.Context) (stageAcknowledgement, error) {
		return d.sender.sendOnce(c, stageSubmission{identity: intent.Identity, preparation: preparation, payload: payload})
	})
	payload = ""
	if err != nil {
		return s.uncertain(ctx, record, "dispatch", err)
	}
	if ack.signature != preparation.Signature || ack.messageDigest != preparation.MessageDigest || len(ack.bundleID) == 0 || len(ack.bundleID) > 256 || strings.TrimSpace(ack.bundleID) != ack.bundleID {
		return s.uncertain(ctx, record, "dispatch identity", errStageInvalid)
	}
	return s.finish(ctx, record, ack.bundleID, approval.slot)
}

func (s *journalStage) checkCurrent(ctx context.Context, expected store.JournalRecord) error {
	d := s.dependencies
	r, err := stageCall(ctx, d.owner, func(c context.Context) (store.JournalRecord, error) {
		return d.journal.Load(c, expected.Attempt.Intent.Identity.OrderID)
	})
	if err != nil {
		return err
	}
	if !sameStageRecord(expected, r) || !stageRecordValid(r, expected.Attempt.Intent, expected.Projection, d.now()) {
		return errStageInvalid
	}
	return nil
}

func (s *journalStage) uncertain(ctx context.Context, record store.JournalRecord, step string, cause error) (store.JournalRecord, error) {
	d := s.dependencies
	if stageContextError(ctx, d.owner) == nil {
		next, err := stageCall(ctx, d.owner, func(c context.Context) (store.JournalRecord, error) {
			return d.journal.RequireReconciliation(c, record.Attempt.Intent.Identity.OrderID, record.Revision)
		})
		want := record.Attempt
		want.State = model.OrderStateReconciliationRequired
		if err == nil && stageTransition(record, next, want, d.now()) {
			record = cloneStageRecord(next)
		}
	}
	return record, errors.Join(errStageReconciliation, stageFailure(step, cause))
}

func (s *journalStage) finish(ctx context.Context, record store.JournalRecord, bundleID string, minContextSlot model.OrderAmount) (store.JournalRecord, error) {
	d := s.dependencies
	id := record.Attempt.Intent.Identity.OrderID
	if record.Attempt.State == model.OrderStateVerifiedOutcome &&
		(record.Attempt.Evidence.ReceiptProfile.Version != model.OrderReceiptProfileV1 || record.Attempt.Evidence.ReceiptProfile.RentReleasedLamports != 0) {
		return s.uncertain(ctx, record, "durable receipt unsupported", errStageInvalid)
	}
	if record.Attempt.State != model.OrderStateVerifiedOutcome {
		if record.Attempt.State != model.OrderStateSubmitting || record.Attempt.Evidence != (model.OrderEvidence{}) || minContextSlot == 0 {
			return record, errStageReconciliation
		}
		proof, err := stageCall(ctx, d.owner, func(c context.Context) (stageOutcome, error) {
			return d.evidence.observe(c, stageObservation{intent: record.Attempt.Intent, preparation: record.Attempt.Prepared, bundleID: bundleID, minContextSlot: minContextSlot})
		})
		if err != nil {
			return s.uncertain(ctx, record, "observe", err)
		}
		profile, profileDigest, profileErr := proof.components.durableProfile(record.Attempt)
		if profileErr != nil {
			return s.uncertain(ctx, record, "receipt profile", profileErr)
		}
		proof.evidence.ReceiptProfile, proof.evidence.ReceiptDigest = profile, profileDigest
		want := record.Attempt
		want.State, want.Evidence = model.OrderStateVerifiedOutcome, proof.evidence
		if proof.identity != record.Attempt.Intent.Identity || proof.messageDigest != record.Attempt.Prepared.MessageDigest || proof.evidence.Slot < minContextSlot || proof.observedAt.IsZero() || proof.observedAt.After(d.now()) || proof.components.validate(record.Attempt, proof.evidence) != nil {
			return s.uncertain(ctx, record, "outcome identity", errStageInvalid)
		}
		observedAt := proof.observedAt.UTC().Truncate(time.Microsecond)
		candidate := record
		candidate.Attempt, candidate.ObservedAt = want, observedAt
		if !stageRecordValid(candidate, record.Attempt.Intent, record.Projection, d.now()) {
			return s.uncertain(ctx, record, "outcome metadata", errStageInvalid)
		}
		next, err := stageCall(ctx, d.owner, func(c context.Context) (store.JournalRecord, error) {
			return d.journal.RecordEvidence(c, id, record.Revision, proof.evidence, observedAt)
		})
		if err != nil {
			return s.uncertain(ctx, record, "record evidence", err)
		}
		if !stageTransition(record, next, want, d.now()) || !next.ObservedAt.Equal(observedAt) {
			return s.uncertain(ctx, record, "record evidence identity", errStageInvalid)
		}
		record = cloneStageRecord(next)
		if record.Attempt.Evidence.ReceiptProfile.RentReleasedLamports != 0 {
			return s.uncertain(ctx, record, "rent-release accounting", errStageUnavailable)
		}
	}
	next, err := stageCall(ctx, d.owner, func(c context.Context) (store.JournalRecord, error) {
		return d.journal.ApplyOutcome(c, id, record.Revision)
	})
	if err != nil {
		return s.uncertain(ctx, record, "apply", err)
	}
	want := record.Attempt
	want.State = model.OrderStateAccounted
	if !stageTransition(record, next, want, d.now()) || !next.ObservedAt.Equal(record.ObservedAt) {
		return s.uncertain(ctx, record, "accounted identity", errStageInvalid)
	}
	return cloneStageRecord(next), nil
}

func stageMessageDigest(message string) string {
	digest := sha256.Sum256([]byte(message))
	return hex.EncodeToString(digest[:])
}

func (a stageApproval) valid(intent model.OrderIntent, now time.Time) bool {
	policy, err := hex.DecodeString(a.policyDigest)
	if err != nil || len(policy) != sha256.Size || a.policyDigest == strings.Repeat("0", sha256.Size*2) || hex.EncodeToString(policy) != a.policyDigest || a.intent != intent || !a.simulationSucceeded || a.slot == 0 || a.blockHeight == 0 || a.lastValidBlockHeight <= a.blockHeight || a.checkedAt.IsZero() || now.IsZero() || a.checkedAt.After(now) || !a.expiresAt.After(now) || a.expiresAt.Sub(a.checkedAt) > stageApprovalTTL || now.Sub(a.checkedAt) > stageApprovalTTL || a.simulationMessageDigest != stageMessageDigest(a.unsignedMessage) || len(a.unsignedMessage) == 0 || len(a.unsignedMessage) > stageWireLimit {
		return false
	}
	var message solana.Message
	if message.UnmarshalBase64(base64.StdEncoding.EncodeToString([]byte(a.unsignedMessage))) != nil || len(message.AccountKeys) == 0 || message.AccountKeys[0].String() != intent.Identity.Wallet || message.Header.NumRequiredSignatures != 1 || message.Header.NumReadonlySignedAccounts != 0 || int(message.Header.NumReadonlyUnsignedAccounts) >= len(message.AccountKeys) || message.RecentBlockhash == (solana.Hash{}) || len(message.Instructions) == 0 {
		return false
	}
	// This artifact has no authenticated lookup resolution. Never infer its
	// accounts from the static key list or accept structurally invalid indices.
	if len(message.AddressTableLookups) != 0 || len(message.AccountKeys) > 256 {
		return false
	}
	keys := make(map[solana.PublicKey]struct{}, len(message.AccountKeys))
	for _, key := range message.AccountKeys {
		if _, duplicate := keys[key]; duplicate {
			return false
		}
		keys[key] = struct{}{}
	}
	for _, instruction := range message.Instructions {
		if int(instruction.ProgramIDIndex) >= len(message.AccountKeys) {
			return false
		}
		for _, account := range instruction.Accounts {
			if int(account) >= len(message.AccountKeys) {
				return false
			}
		}
	}
	raw, err := message.MarshalBinary()
	return err == nil && string(raw) == a.unsignedMessage
}

func (a stageApproval) preparation(encoded string) (model.OrderPreparation, error) {
	var p model.OrderPreparation
	if len(encoded) > base64.StdEncoding.EncodedLen(stageWireLimit) {
		return p, errStageInvalid
	}
	raw, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || len(raw) == 0 || base64.StdEncoding.EncodeToString(raw) != encoded {
		return p, errStageInvalid
	}
	tx, err := solana.TransactionFromBase64(encoded)
	if err != nil || len(tx.Signatures) != 1 || tx.Signatures[0] == (solana.Signature{}) {
		return p, errStageInvalid
	}
	message, err := tx.Message.MarshalBinary()
	if err != nil || string(message) != a.unsignedMessage {
		return p, errStageInvalid
	}
	wallet, err := solana.PublicKeyFromBase58(a.intent.Identity.Wallet)
	if err != nil || !ed25519.Verify(ed25519.PublicKey(wallet[:]), message, tx.Signatures[0][:]) {
		return p, errStageInvalid
	}
	canonical, err := tx.MarshalBinary()
	if err != nil || string(canonical) != string(raw) {
		return p, errStageInvalid
	}
	digest, err := a.intent.Digest()
	if err != nil {
		return p, errStageInvalid
	}
	p = model.OrderPreparation{IntentDigest: digest, Signature: tx.Signatures[0].String(), MessageDigest: stageMessageDigest(a.unsignedMessage), RecentBlockhash: tx.Message.RecentBlockhash.String(), LastValidBlockHeight: a.lastValidBlockHeight}
	if _, err = p.Digest(); err != nil {
		return model.OrderPreparation{}, errStageInvalid
	}
	return p, nil
}

func cloneStageProjection(p store.OrderProjection) store.OrderProjection {
	if p.USDQuote != nil {
		quote := *p.USDQuote
		quote.ObservedAt = quote.ObservedAt.UTC().Truncate(time.Microsecond)
		p.USDQuote = &quote
	}
	return p
}

func cloneStageRecord(r store.JournalRecord) store.JournalRecord {
	r.Projection = cloneStageProjection(r.Projection)
	return r
}

func sameStageProjection(a, b store.OrderProjection) bool {
	if (a.USDQuote == nil) != (b.USDQuote == nil) {
		return false
	}
	if a.USDQuote != nil && (a.USDQuote.USDPerSOL != b.USDQuote.USDPerSOL || !a.USDQuote.ObservedAt.Equal(b.USDQuote.ObservedAt)) {
		return false
	}
	a.USDQuote, b.USDQuote = nil, nil
	return a == b
}

func sameStageRecord(a, b store.JournalRecord) bool {
	return a.Attempt == b.Attempt && a.Revision == b.Revision && a.TradeID == b.TradeID && a.PositionID == b.PositionID && a.ReviewRequired == b.ReviewRequired && a.ObservedAt.Equal(b.ObservedAt) && sameStageProjection(a.Projection, b.Projection)
}

func stageProjectionValid(p store.OrderProjection, side model.Side, now time.Time) bool {
	if !p.TokenDecimalsKnown || !model.Finite(p.EntryTop10Pct) || p.EntryTop10Pct < 0 || p.EntryTop10Pct > 100 || (!p.EntrySecurityKnown && (p.EntryHoneypot || p.EntryMintRevoked || p.EntryFreezeRevoked || p.EntryTop10Pct != 0)) {
		return false
	}
	return (p.USDQuote == nil && side == model.SideSell) || (p.USDQuote != nil && model.Finite(p.USDQuote.USDPerSOL) && p.USDQuote.USDPerSOL > 0 && !p.USDQuote.ObservedAt.IsZero() && !p.USDQuote.ObservedAt.After(now))
}

func stageFreshProjection(p store.OrderProjection, side model.Side, now time.Time) bool {
	return (p.USDQuote == nil && side == model.SideSell) || p.USDQuote.Validate(now, config.NativePriceMaxAge) == nil
}

func stageRecordValid(r store.JournalRecord, intent model.OrderIntent, p store.OrderProjection, now time.Time) bool {
	if r.ReviewRequired || r.Revision < 1 || r.Attempt.Validate() != nil || r.Attempt.Intent != intent || !sameStageProjection(r.Projection, p) || !stageProjectionValid(r.Projection, intent.Side, now) || r.TradeID < 0 || r.PositionID < 0 {
		return false
	}
	hasEvidence := r.Attempt.Evidence != (model.OrderEvidence{})
	if hasEvidence != !r.ObservedAt.IsZero() || r.ObservedAt.After(now) || (hasEvidence && p.USDQuote != nil && p.USDQuote.ObservedAt.After(r.ObservedAt)) {
		return false
	}
	if r.Attempt.State != model.OrderStateAccounted {
		return r.TradeID == 0 && r.PositionID == 0
	}
	if r.TradeID == 0 {
		return false
	}
	if r.Attempt.Evidence.Outcome == model.OrderOutcomeFailed {
		return r.PositionID == 0
	}
	return (intent.Side == model.SideBuy && r.PositionID > 0) || (intent.Side == model.SideSell && r.PositionID == intent.Position.ID)
}

func stageTransition(old, next store.JournalRecord, want model.OrderAttempt, now time.Time) bool {
	return old.Attempt.ValidateTransition(next.Attempt) == nil && next.Attempt == want && next.Revision > old.Revision && next.Revision-old.Revision == 1 && stageRecordValid(next, old.Attempt.Intent, old.Projection, now)
}
