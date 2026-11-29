package model

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"

	"github.com/gagliardetto/solana-go"
)

// OrderState describes one immutable submission attempt, not a retry queue.
type OrderState string

const (
	OrderStateIntent                 OrderState = "INTENT"
	OrderStatePrepared               OrderState = "PREPARED"
	OrderStateSubmitting             OrderState = "SUBMITTING"
	OrderStateVerifiedOutcome        OrderState = "VERIFIED_OUTCOME"
	OrderStateAccounted              OrderState = "ACCOUNTED"
	OrderStateAbortedNotSent         OrderState = "ABORTED_NOT_SENT"
	OrderStateReconciliationRequired OrderState = "RECONCILIATION_REQUIRED"
)

// OrderAmount is an exact raw integer. JSON always uses canonical decimal
// strings so an intermediary cannot round integers larger than 2^53.
type OrderAmount uint64

func (n OrderAmount) MarshalJSON() ([]byte, error) {
	return json.Marshal(strconv.FormatUint(uint64(n), 10))
}

func (n *OrderAmount) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return fmt.Errorf("%w: order amount must be a decimal string", ErrUnavailable)
	}
	value, err := strconv.ParseUint(text, 10, 64)
	if err != nil || strconv.FormatUint(value, 10) != text {
		return fmt.Errorf("%w: order amount is not a canonical uint64", ErrUnavailable)
	}
	*n = OrderAmount(value)
	return nil
}

// OrderIdentity is caller-supplied and stable across process restarts. Network
// labels and public base58 identities are checked syntactically only; a future
// chain adapter must authenticate the configured network/genesis/wallet pair.
type OrderIdentity struct {
	Chain       Chain  `json:"chain"`
	Network     string `json:"network"`
	GenesisHash string `json:"genesis_hash"`
	Wallet      string `json:"wallet"`
	OperatorID  int64  `json:"operator_id,string"`
	OrderID     string `json:"order_id"`
	OriginID    string `json:"origin_id"`
}

// OrderBounds uses input/output asset base units. SOL ceilings are lamports;
// the debit ceiling includes all native costs before offsetting sell proceeds.
type OrderBounds struct {
	InputRaw            OrderAmount `json:"input_raw"`
	MinOutputRaw        OrderAmount `json:"min_output_raw"`
	MaxSOLDebitLamports OrderAmount `json:"max_sol_debit_lamports"`
	MaxFeeLamports      OrderAmount `json:"max_fee_lamports"`
}

// OrderPosition freezes a full-position sell's identity, raw quantity and
// native cost basis. It must be entirely absent for a buy.
type OrderPosition struct {
	ID           int64       `json:"id,string"`
	Generation   string      `json:"generation"`
	QuantityRaw  OrderAmount `json:"quantity_raw"`
	CostLamports OrderAmount `json:"cost_lamports"`
}

type OrderIntent struct {
	Identity OrderIdentity `json:"identity"`
	Token    string        `json:"token"`
	Side     Side          `json:"side"`
	Bounds   OrderBounds   `json:"bounds"`
	Position OrderPosition `json:"position"`
}

func (i OrderIntent) Validate() error {
	id := i.Identity
	if id.Chain != ChainSolana || id.OperatorID <= 0 || !orderID(id.OrderID, 128) || !orderID(id.OriginID, 256) {
		return fmt.Errorf("%w: order scope or stable identity invalid", ErrUnavailable)
	}
	switch id.Network {
	case "mainnet-beta", "devnet", "testnet", "localnet":
	default:
		return fmt.Errorf("%w: order network invalid", ErrUnavailable)
	}
	if !orderBase58(id.GenesisHash, false) || !orderBase58(id.Wallet, false) || !orderBase58(i.Token, false) {
		return fmt.Errorf("%w: order genesis, public wallet or mint invalid", ErrUnavailable)
	}
	b := i.Bounds
	if b.InputRaw == 0 || b.MinOutputRaw == 0 || b.MaxFeeLamports == 0 || b.MaxFeeLamports > b.MaxSOLDebitLamports {
		return fmt.Errorf("%w: order raw bounds missing or inconsistent", ErrUnavailable)
	}
	switch i.Side {
	case SideBuy:
		// Subtraction checks headroom without overflowing input + fee.
		if i.Position != (OrderPosition{}) || b.InputRaw > b.MaxSOLDebitLamports-b.MaxFeeLamports {
			return fmt.Errorf("%w: buy position or native budget invalid", ErrUnavailable)
		}
	case SideSell:
		p := i.Position
		if p.ID <= 0 || !orderID(p.Generation, 128) || p.QuantityRaw != b.InputRaw || p.CostLamports == 0 {
			return fmt.Errorf("%w: sell requires an exact frozen position", ErrUnavailable)
		}
	default:
		return fmt.Errorf("%w: order side invalid", ErrUnavailable)
	}
	return nil
}

// Digest binds every frozen intent field using a versioned, domain-separated
// encoding. It is a content identity, not a signature or chain attestation.
func (i OrderIntent) Digest() (string, error) {
	if err := i.Validate(); err != nil {
		return "", err
	}
	return orderDigest("nerau/order-intent/v1\n", i)
}

// OrderPreparation contains public identities and bounds context only. It
// never holds a private key or a signed/broadcastable transaction payload.
type OrderPreparation struct {
	IntentDigest         string      `json:"intent_digest"`
	Signature            string      `json:"signature"`
	MessageDigest        string      `json:"message_digest"`
	RecentBlockhash      string      `json:"recent_blockhash"`
	LastValidBlockHeight OrderAmount `json:"last_valid_block_height"`
}

func (p OrderPreparation) Digest() (string, error) {
	if !orderHash(p.IntentDigest) || !orderHash(p.MessageDigest) || !orderBase58(p.Signature, true) ||
		!orderBase58(p.RecentBlockhash, false) || p.LastValidBlockHeight == 0 {
		return "", fmt.Errorf("%w: prepared transaction identity incomplete", ErrUnavailable)
	}
	return orderDigest("nerau/order-preparation/v1\n", p)
}

type OrderOutcome string

const (
	OrderOutcomeFilled OrderOutcome = "FILLED"
	OrderOutcomeFailed OrderOutcome = "FAILED_ON_CHAIN"
)

const OrderReceiptProfileV1 uint8 = 1

// OrderReceiptProfile stores separately observed raw transaction components.
// Its digest is content identity only; it does not authenticate chain evidence.
type OrderReceiptProfile struct {
	Version              uint8       `json:"version"`
	IntentDigest         string      `json:"intent_digest"`
	PreparationDigest    string      `json:"preparation_digest"`
	Signature            string      `json:"signature"`
	InputRaw             OrderAmount `json:"input_raw"`
	InputObserved        bool        `json:"input_observed"`
	OutputRaw            OrderAmount `json:"output_raw"`
	OutputObserved       bool        `json:"output_observed"`
	BaseFeeLamports      OrderAmount `json:"base_fee_lamports"`
	BaseFeeObserved      bool        `json:"base_fee_observed"`
	PriorityFeeLamports  OrderAmount `json:"priority_fee_lamports"`
	PriorityFeeObserved  bool        `json:"priority_fee_observed"`
	TipLamports          OrderAmount `json:"tip_lamports"`
	TipObserved          bool        `json:"tip_observed"`
	RentLockedLamports   OrderAmount `json:"rent_locked_lamports"`
	RentLockedObserved   bool        `json:"rent_locked_observed"`
	RentReleasedLamports OrderAmount `json:"rent_released_lamports"`
	RentReleasedObserved bool        `json:"rent_released_observed"`
	WalletBeforeLamports OrderAmount `json:"wallet_before_lamports"`
	WalletBeforeObserved bool        `json:"wallet_before_observed"`
	WalletAfterLamports  OrderAmount `json:"wallet_after_lamports"`
	WalletAfterObserved  bool        `json:"wallet_after_observed"`
}

func (r OrderReceiptProfile) Digest() (string, error) {
	if r.Version != OrderReceiptProfileV1 || !orderHash(r.IntentDigest) || !orderHash(r.PreparationDigest) || !orderBase58(r.Signature, true) ||
		!r.InputObserved || !r.OutputObserved || !r.BaseFeeObserved || !r.PriorityFeeObserved || !r.TipObserved ||
		!r.RentLockedObserved || !r.RentReleasedObserved || !r.WalletBeforeObserved || !r.WalletAfterObserved {
		return "", fmt.Errorf("%w: receipt profile is incomplete or unsupported", ErrUnavailable)
	}
	return orderDigest("nerau/order-receipt/v1\n", r)
}

func (r OrderReceiptProfile) validate(i OrderIntent, p OrderPreparation, e OrderEvidence) error {
	intentDigest, err := i.Digest()
	if err != nil {
		return err
	}
	preparationDigest, err := p.Digest()
	if err != nil {
		return err
	}
	if r.IntentDigest != intentDigest || r.PreparationDigest != preparationDigest || r.Signature != p.Signature ||
		r.InputRaw != e.InputRaw || r.OutputRaw != e.OutputRaw {
		return fmt.Errorf("%w: receipt profile identity or swap amounts differ", ErrUnavailable)
	}
	fees, ok := orderReceiptSum(r.BaseFeeLamports, r.PriorityFeeLamports, r.TipLamports)
	if !ok || fees != e.FeeLamports {
		return fmt.Errorf("%w: receipt fee components do not match aggregate fee", ErrUnavailable)
	}
	debit, ok := orderReceiptSum(fees, r.RentLockedLamports)
	if !ok {
		return fmt.Errorf("%w: receipt debit components overflow", ErrUnavailable)
	}
	var credit OrderAmount
	if e.Outcome == OrderOutcomeFailed {
		if r.InputRaw != 0 || r.OutputRaw != 0 || r.TipLamports != 0 || r.RentLockedLamports != 0 || r.RentReleasedLamports != 0 {
			return fmt.Errorf("%w: failed receipt contains non-fee side effects", ErrUnavailable)
		}
	} else if i.Side == SideBuy {
		debit, ok = orderReceiptSum(debit, r.InputRaw)
		if !ok {
			return fmt.Errorf("%w: receipt buy debit components overflow", ErrUnavailable)
		}
	} else {
		credit = r.OutputRaw
	}
	if debit != e.SOLDebitLamports || credit != e.SOLCreditLamports {
		return fmt.Errorf("%w: receipt gross amounts do not match aggregate evidence", ErrUnavailable)
	}
	actualDelta := new(big.Int).Sub(new(big.Int).SetUint64(uint64(r.WalletAfterLamports)), new(big.Int).SetUint64(uint64(r.WalletBeforeLamports)))
	expectedDelta := new(big.Int).Add(new(big.Int).SetUint64(uint64(credit)), new(big.Int).SetUint64(uint64(r.RentReleasedLamports)))
	expectedDelta.Sub(expectedDelta, new(big.Int).SetUint64(uint64(debit)))
	if actualDelta.Cmp(expectedDelta) != 0 {
		return fmt.Errorf("%w: receipt wallet delta does not match gross components", ErrUnavailable)
	}
	return nil
}

func orderReceiptSum(amounts ...OrderAmount) (OrderAmount, bool) {
	var total OrderAmount
	for _, amount := range amounts {
		if amount > ^OrderAmount(0)-total {
			return 0, false
		}
		total += amount
	}
	return total, true
}

// OrderEvidence is an immutable outcome claim bound to the preparation digest
// and its exact signature. InputRaw/OutputRaw are actual swap amounts. Native
// debit includes fees and other costs, plus the input for a buy. Native credit
// is the sell's gross swap proceeds and must equal its OutputRaw in lamports.
// Debit and credit must not be netted against each other. Failed transactions
// have no token fill. NativeDeltaObserved requires measured native components,
// even when a component is zero; zero sell proceeds cannot establish a fill.
// A future verifier must establish these facts and finality from chain data.
type OrderEvidence struct {
	PreparationDigest   string              `json:"preparation_digest"`
	Signature           string              `json:"signature"`
	Outcome             OrderOutcome        `json:"outcome"`
	Commitment          string              `json:"commitment"`
	Slot                OrderAmount         `json:"slot"`
	InputRaw            OrderAmount         `json:"input_raw"`
	OutputRaw           OrderAmount         `json:"output_raw"`
	NativeDeltaObserved bool                `json:"native_delta_observed"`
	SOLDebitLamports    OrderAmount         `json:"sol_debit_lamports"`
	SOLCreditLamports   OrderAmount         `json:"sol_credit_lamports"`
	FeeLamports         OrderAmount         `json:"fee_lamports"`
	FailureDigest       string              `json:"failure_digest"`
	ReceiptProfile      OrderReceiptProfile `json:"receipt_profile,omitempty"`
	ReceiptDigest       string              `json:"receipt_digest,omitempty"`
}

func (e OrderEvidence) MarshalJSON() ([]byte, error) {
	type evidenceJSON OrderEvidence
	data, err := json.Marshal(evidenceJSON(e))
	if err != nil || e.ReceiptProfile != (OrderReceiptProfile{}) {
		return data, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	delete(fields, "receipt_profile")
	return json.Marshal(fields)
}

func (e OrderEvidence) validate(i OrderIntent, p OrderPreparation) error {
	digest, err := p.Digest()
	if err != nil {
		return err
	}
	if e.PreparationDigest != digest || e.Signature != p.Signature || e.Commitment != "finalized" || e.Slot == 0 {
		return fmt.Errorf("%w: outcome evidence identity or finality claim invalid", ErrUnavailable)
	}
	if !e.NativeDeltaObserved || e.SOLDebitLamports > i.Bounds.MaxSOLDebitLamports || e.FeeLamports == 0 ||
		e.FeeLamports > i.Bounds.MaxFeeLamports || e.SOLDebitLamports < e.FeeLamports {
		return fmt.Errorf("%w: outcome native accounting exceeds bounds or contradicts itself", ErrUnavailable)
	}
	switch e.Outcome {
	case OrderOutcomeFilled:
		if e.FailureDigest != "" || e.InputRaw != i.Bounds.InputRaw || e.OutputRaw < i.Bounds.MinOutputRaw {
			return fmt.Errorf("%w: outcome does not establish the bounded fill", ErrUnavailable)
		}
		// The fee lower bound above makes subtraction safe, including at uint64
		// limits, without computing a potentially overflowing input + fee sum.
		if i.Side == SideBuy && (e.SOLCreditLamports != 0 || e.SOLDebitLamports-e.FeeLamports < i.Bounds.InputRaw) {
			return fmt.Errorf("%w: buy debit does not cover input and native fee", ErrUnavailable)
		}
		if i.Side == SideSell && (e.SOLCreditLamports == 0 || e.SOLCreditLamports != e.OutputRaw) {
			return fmt.Errorf("%w: sell native proceeds do not match its bounded output", ErrUnavailable)
		}
	case OrderOutcomeFailed:
		if !orderHash(e.FailureDigest) || e.InputRaw != 0 || e.OutputRaw != 0 || e.SOLCreditLamports != 0 ||
			e.FeeLamports == 0 || e.SOLDebitLamports != e.FeeLamports {
			return fmt.Errorf("%w: failed outcome must contain only its native fee and error identity", ErrUnavailable)
		}
	default:
		return fmt.Errorf("%w: outcome kind unknown", ErrUnavailable)
	}
	if e.ReceiptProfile == (OrderReceiptProfile{}) {
		if e.ReceiptDigest != "" {
			return fmt.Errorf("%w: receipt digest has no profile", ErrUnavailable)
		}
		return nil // Legacy aggregate snapshots remain readable, but cannot advance.
	}
	profileDigest, err := e.ReceiptProfile.Digest()
	if err != nil || e.ReceiptDigest != profileDigest || e.ReceiptProfile.validate(i, p, e) != nil {
		return fmt.Errorf("%w: durable receipt profile is invalid", ErrUnavailable)
	}
	return nil
}

// OrderAttempt is a comparable value snapshot: no mutable maps, slices or
// pointers can alias another snapshot's identity/evidence. The model cannot
// prove signatures, chain finality, database durability or cross-order
// uniqueness. A repository must enforce those facts and validate transitions
// against its locked, authoritative prior record.
type OrderAttempt struct {
	Intent           OrderIntent      `json:"intent"`
	State            OrderState       `json:"state"`
	SubmissionFenced bool             `json:"submission_fenced"`
	Prepared         OrderPreparation `json:"prepared"`
	Evidence         OrderEvidence    `json:"evidence"`
}

func (a OrderAttempt) Validate() error {
	if err := a.Intent.Validate(); err != nil {
		return err
	}
	var fenced, needsPreparation, needsEvidence, allowsEvidence bool
	switch a.State {
	case OrderStateIntent, OrderStateAbortedNotSent:
	case OrderStatePrepared:
		needsPreparation = true
	case OrderStateSubmitting:
		fenced, needsPreparation = true, true
	case OrderStateReconciliationRequired:
		fenced, needsPreparation, allowsEvidence = true, true, true
	case OrderStateVerifiedOutcome, OrderStateAccounted:
		fenced, needsPreparation, needsEvidence, allowsEvidence = true, true, true, true
	default:
		return fmt.Errorf("%w: order state unknown", ErrUnavailable)
	}
	hasPreparation, hasEvidence := a.Prepared != (OrderPreparation{}), a.Evidence != (OrderEvidence{})
	if a.SubmissionFenced != fenced || (needsPreparation && !hasPreparation) ||
		(a.State == OrderStateIntent && hasPreparation) || (needsEvidence && !hasEvidence) || (hasEvidence && !allowsEvidence) {
		return fmt.Errorf("%w: order state contradicts preparation, fence or evidence", ErrUnavailable)
	}
	if hasPreparation {
		if _, err := a.Prepared.Digest(); err != nil {
			return err
		}
		digest, err := a.Intent.Digest()
		if err != nil {
			return err
		}
		if a.Prepared.IntentDigest != digest {
			return fmt.Errorf("%w: preparation does not bind the immutable intent", ErrUnavailable)
		}
	}
	if hasEvidence {
		return a.Evidence.validate(a.Intent, a.Prepared)
	}
	return nil
}

// ValidateTransition permits only forward progress or an identical replay.
// A nil error is NOT permission to send: even SUBMITTING -> SUBMITTING is only
// an idempotent observation. A future durable compare-and-set must distinguish
// the unique first PREPARED -> SUBMITTING fence from every replay/restart.
func (a OrderAttempt) ValidateTransition(next OrderAttempt) error {
	if err := a.Validate(); err != nil {
		return err
	}
	if err := next.Validate(); err != nil {
		return err
	}
	if a.Intent != next.Intent || (a.SubmissionFenced && !next.SubmissionFenced) ||
		(a.Prepared != (OrderPreparation{}) && a.Prepared != next.Prepared) ||
		(a.Evidence != (OrderEvidence{}) && a.Evidence != next.Evidence) {
		return fmt.Errorf("%w: order transition changes immutable identity, fence or evidence", ErrUnavailable)
	}
	if next.State == OrderStateVerifiedOutcome && a.State != OrderStateVerifiedOutcome && next.Evidence.ReceiptProfile.Version != OrderReceiptProfileV1 {
		return fmt.Errorf("%w: new outcomes require a durable receipt profile", ErrUnavailable)
	}
	if next.State == OrderStateAccounted && a.State != OrderStateAccounted &&
		(next.Evidence.ReceiptProfile.Version != OrderReceiptProfileV1 || next.Evidence.ReceiptProfile.RentLockedLamports != 0 || next.Evidence.ReceiptProfile.RentReleasedLamports != 0) {
		return fmt.Errorf("%w: accounting requires a supported durable receipt profile", ErrUnavailable)
	}
	if a == next {
		return nil
	}
	allowed := false
	switch a.State {
	case OrderStateIntent:
		allowed = next.State == OrderStatePrepared || next.State == OrderStateAbortedNotSent
	case OrderStatePrepared:
		allowed = next.State == OrderStateSubmitting || next.State == OrderStateAbortedNotSent
	case OrderStateSubmitting:
		allowed = next.State == OrderStateVerifiedOutcome || next.State == OrderStateReconciliationRequired
	case OrderStateVerifiedOutcome:
		allowed = next.State == OrderStateAccounted || next.State == OrderStateReconciliationRequired
	case OrderStateReconciliationRequired:
		allowed = next.State == OrderStateVerifiedOutcome
	}
	if !allowed {
		return fmt.Errorf("%w: order transition is not permitted", ErrUnavailable)
	}
	return nil
}

func orderID(text string, max int) bool {
	if len(text) == 0 || len(text) > max {
		return false
	}
	for _, ch := range text {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_' || ch == '.' || ch == ':') {
			return false
		}
	}
	return true
}

func orderBase58(text string, signature bool) bool {
	if signature {
		value, err := solana.SignatureFromBase58(text)
		return err == nil && value != (solana.Signature{}) && value.String() == text
	}
	value, err := solana.PublicKeyFromBase58(text)
	return err == nil && value != (solana.PublicKey{}) && value.String() == text
}

func orderHash(text string) bool {
	if len(text) != sha256.Size*2 {
		return false
	}
	value, err := hex.DecodeString(text)
	if err != nil || hex.EncodeToString(value) != text {
		return false
	}
	for _, b := range value {
		if b != 0 {
			return true
		}
	}
	return false
}

func orderDigest(domain string, value any) (string, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("%w: order identity encoding failed", ErrUnavailable)
	}
	digest := sha256.Sum256(append([]byte(domain), encoded...))
	return hex.EncodeToString(digest[:]), nil
}
