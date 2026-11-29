package exec

import "nerau/internal/model"

type receiptAmount struct {
	raw      model.OrderAmount
	observed bool
}

// These are adapter claims, not authenticated chain evidence. Every zero must
// be observed explicitly; a wallet's net SOL change cannot supply the parts.
type receiptComponents struct {
	intent       model.OrderIntent
	preparation  model.OrderPreparation
	complete     bool
	input        receiptAmount
	output       receiptAmount
	baseFee      receiptAmount
	priorityFee  receiptAmount
	tip          receiptAmount
	rentLocked   receiptAmount
	rentReleased receiptAmount
	walletBefore receiptAmount
	walletAfter  receiptAmount
}

func (c receiptComponents) durableProfile(attempt model.OrderAttempt) (model.OrderReceiptProfile, string, error) {
	intentDigest, err := attempt.Intent.Digest()
	if err != nil {
		return model.OrderReceiptProfile{}, "", errStageInvalid
	}
	preparationDigest, err := attempt.Prepared.Digest()
	if err != nil {
		return model.OrderReceiptProfile{}, "", errStageInvalid
	}
	r := model.OrderReceiptProfile{
		Version: model.OrderReceiptProfileV1, IntentDigest: intentDigest,
		PreparationDigest: preparationDigest, Signature: attempt.Prepared.Signature,
		InputRaw: c.input.raw, InputObserved: c.input.observed,
		OutputRaw: c.output.raw, OutputObserved: c.output.observed,
		BaseFeeLamports: c.baseFee.raw, BaseFeeObserved: c.baseFee.observed,
		PriorityFeeLamports: c.priorityFee.raw, PriorityFeeObserved: c.priorityFee.observed,
		TipLamports: c.tip.raw, TipObserved: c.tip.observed,
		RentLockedLamports: c.rentLocked.raw, RentLockedObserved: c.rentLocked.observed,
		RentReleasedLamports: c.rentReleased.raw, RentReleasedObserved: c.rentReleased.observed,
		WalletBeforeLamports: c.walletBefore.raw, WalletBeforeObserved: c.walletBefore.observed,
		WalletAfterLamports: c.walletAfter.raw, WalletAfterObserved: c.walletAfter.observed,
	}
	digest, err := r.Digest()
	if err != nil {
		return model.OrderReceiptProfile{}, "", errStageInvalid
	}
	return r, digest, nil
}

func (c receiptComponents) validate(attempt model.OrderAttempt, evidence model.OrderEvidence) error {
	if attempt.State != model.OrderStateSubmitting || attempt.Validate() != nil ||
		c.intent != attempt.Intent || c.preparation != attempt.Prepared || !c.complete {
		return errStageInvalid
	}
	for _, amount := range []receiptAmount{c.input, c.output, c.baseFee, c.priorityFee, c.tip, c.rentLocked, c.rentReleased, c.walletBefore, c.walletAfter} {
		if !amount.observed {
			return errStageInvalid
		}
	}
	next := attempt
	next.State, next.Evidence = model.OrderStateVerifiedOutcome, evidence
	profile, digest, err := c.durableProfile(attempt)
	if err != nil || evidence.ReceiptProfile != profile || evidence.ReceiptDigest != digest ||
		attempt.ValidateTransition(next) != nil || c.input.raw != evidence.InputRaw || c.output.raw != evidence.OutputRaw {
		return errStageInvalid
	}
	// The existing fee ceiling covers all non-refundable native charges,
	// including tips. Rent is separate and still consumes the gross debit cap.
	fees, ok := receiptSum(c.baseFee.raw, c.priorityFee.raw, c.tip.raw)
	if !ok || fees != evidence.FeeLamports {
		return errStageInvalid
	}
	debit, ok := receiptSum(fees, c.rentLocked.raw)
	if !ok {
		return errStageInvalid
	}
	var credit model.OrderAmount
	if evidence.Outcome == model.OrderOutcomeFailed {
		if c.tip.raw != 0 || c.rentLocked.raw != 0 {
			return errStageInvalid
		}
	} else if attempt.Intent.Side == model.SideBuy {
		debit, ok = receiptSum(debit, c.input.raw)
		if !ok {
			return errStageInvalid
		}
	} else {
		credit = c.output.raw
	}
	if debit != evidence.SOLDebitLamports || credit != evidence.SOLCreditLamports {
		return errStageInvalid
	}
	return nil
}

func receiptSum(amounts ...model.OrderAmount) (model.OrderAmount, bool) {
	var total model.OrderAmount
	for _, amount := range amounts {
		if amount > ^model.OrderAmount(0)-total {
			return 0, false
		}
		total += amount
	}
	return total, true
}
