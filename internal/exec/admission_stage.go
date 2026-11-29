package exec

import (
	"context"
	"encoding/hex"

	"nerau/internal/model"
	"nerau/internal/store"
)

type admissionStageStore interface {
	stageJournal
	AdmitBuy(context.Context, store.BuyAdmissionRequest) (store.BuyAuthorization, store.AuthorizationDecision, error)
	ClaimBuyPreparation(context.Context, store.BuyAuthorization) (store.PreparationDecision, error)
}

var _ admissionStageStore = (*store.OrderJournal)(nil)

// This private adapter is not a production dispatcher. It connects the durable
// admission/claim decisions to the existing inert stage without granting a
// semantic approval, changing startup, or configuring a signer or sender.
type admissionStageAdapter struct {
	admissionStageStore
	request store.BuyAdmissionRequest
	owner   context.Context
}

func newBuyAdmissionStage(d stageDependencies, request store.BuyAdmissionRequest) (*journalStage, error) {
	journal, ok := d.journal.(admissionStageStore)
	if !ok || journal == nil || d.owner == nil || d.owner.Done() == nil || request.TenantID == 0 || request.TenantID != request.Candidate.Snapshot().Settings.ChatID || request.Intent.Side != model.SideBuy {
		return nil, errStageUnavailable
	}
	if err := request.Candidate.Check(model.AdmissionCapture{
		Snapshot: request.Candidate.Snapshot(), Intent: request.Intent,
		EvidenceDigest: request.Candidate.EvidenceDigest(), OwnerGeneration: request.Candidate.OwnerGeneration(),
	}); err != nil {
		return nil, errStageInvalid
	}
	request.Projection = cloneStageProjection(request.Projection)
	d.journal = &admissionStageAdapter{admissionStageStore: journal, request: request, owner: d.owner}
	return newJournalStage(d), nil
}

func (a *admissionStageAdapter) Load(ctx context.Context, id string) (store.JournalRecord, error) {
	if a == nil || a.admissionStageStore == nil || a.owner == nil || ctx == nil || id != a.request.Intent.Identity.OrderID {
		return store.JournalRecord{}, errStageInvalid
	}
	if err := stageContextError(ctx, a.owner); err != nil {
		return store.JournalRecord{}, err
	}
	record, err := a.admissionStageStore.Load(ctx, id)
	if err != nil {
		return store.JournalRecord{}, err
	}
	if err := stageContextError(ctx, a.owner); err != nil {
		return store.JournalRecord{}, err
	}
	if record.Attempt.Intent != a.request.Intent || !sameStageProjection(record.Projection, a.request.Projection) {
		return store.JournalRecord{}, errStageInvalid
	}
	return cloneStageRecord(record), nil
}

// The legacy stageJournal method is deliberately replaced by durable buy
// admission. Existing authorization or claim readback never becomes fresh work.
func (a *admissionStageAdapter) CreateIntent(ctx context.Context, intent model.OrderIntent, projection store.OrderProjection) (store.JournalRecord, error) {
	if a == nil || a.admissionStageStore == nil || a.owner == nil || ctx == nil || intent != a.request.Intent || !sameStageProjection(projection, a.request.Projection) {
		return store.JournalRecord{}, errStageInvalid
	}
	if err := stageContextError(ctx, a.owner); err != nil {
		return store.JournalRecord{}, err
	}
	request := a.request
	request.Projection = cloneStageProjection(request.Projection)
	authorization, decision, err := a.AdmitBuy(ctx, request)
	if err != nil {
		return store.JournalRecord{}, err
	}
	if decision != store.NewAuthorization {
		return store.JournalRecord{}, errStageReplay
	}
	decoded, decodeErr := hex.DecodeString(authorization.ID)
	if decodeErr != nil || len(decoded) != 32 || hex.EncodeToString(decoded) != authorization.ID || authorization.ID == stringZeroDigest || authorization.TenantID != request.TenantID || authorization.OrderID != intent.Identity.OrderID || authorization.OwnerGeneration != request.Candidate.OwnerGeneration() || authorization.PreparationClaimed {
		return store.JournalRecord{}, errStageInvalid
	}
	if err := stageContextError(ctx, a.owner); err != nil {
		return store.JournalRecord{}, err
	}
	claim, err := a.ClaimBuyPreparation(ctx, authorization)
	if err != nil {
		return store.JournalRecord{}, err
	}
	if claim != store.PreparationClaimed {
		return store.JournalRecord{}, errStageReplay
	}
	if err := stageContextError(ctx, a.owner); err != nil {
		return store.JournalRecord{}, err
	}
	record, err := a.Load(ctx, intent.Identity.OrderID)
	if err != nil {
		return store.JournalRecord{}, err
	}
	if record.Attempt.Intent != intent || record.Attempt.State != model.OrderStateIntent || record.Attempt.SubmissionFenced || record.ReviewRequired || record.Revision != 1 || !sameStageProjection(record.Projection, a.request.Projection) {
		return store.JournalRecord{}, errStageInvalid
	}
	return cloneStageRecord(record), nil
}

const stringZeroDigest = "0000000000000000000000000000000000000000000000000000000000000000"
