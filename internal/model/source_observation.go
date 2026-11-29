package model

import "strconv"

// SourceObservationReferenceV2 identifies the audit association's parent kind.
// Its digest is descriptive; it does not resolve or authenticate that parent.
type SourceObservationReferenceV2 struct {
	Kind   string
	Digest string
}

// SourceObservationV2 describes append-only audit metadata, outside its parent's
// prerequisite graph and digest. Local validation neither authenticates a source
// nor establishes that these request fields were actually transmitted.
type SourceObservationV2 struct {
	Version                  string
	EvidenceOrApprovalDigest SourceObservationReferenceV2
	SourceID                 string
	RequestedCommitment      *string
	RequestedMinContextSlot  *uint64
	ReturnedSlotKnown        bool
	ReturnedSlot             uint64
	RetrievedAtMicros        uint64
	NormalizedFactsDigest    string
	RawResponseDigest        string
}

func (o SourceObservationV2) Validate() error {
	if o.Version != "2" || !orderID(o.SourceID, semanticMaxString) ||
		!semanticHash(o.EvidenceOrApprovalDigest.Digest) ||
		!semanticHash(o.NormalizedFactsDigest) || !semanticHash(o.RawResponseDigest) {
		return semanticError("source observation identity invalid")
	}
	switch o.EvidenceOrApprovalDigest.Kind {
	case "APPROVAL", "EVIDENCE":
	default:
		return semanticError("source observation parent kind invalid")
	}
	if o.RequestedCommitment != nil {
		switch *o.RequestedCommitment {
		case "processed", "confirmed", "finalized":
		default:
			return semanticError("source observation commitment invalid")
		}
	}
	if !o.ReturnedSlotKnown && o.ReturnedSlot != 0 {
		return semanticError("source observation unknown returned slot must be zero")
	}
	return nil
}

func (o SourceObservationV2) canonicalValue() (semanticValue, error) {
	if err := o.Validate(); err != nil {
		return semanticValue{}, err
	}
	var commitment, floor *semanticValue
	if o.RequestedCommitment != nil {
		value := semanticText(*o.RequestedCommitment)
		commitment = &value
	}
	if o.RequestedMinContextSlot != nil {
		value := semanticText(strconv.FormatUint(*o.RequestedMinContextSlot, 10))
		floor = &value
	}
	return semanticArray(semanticText(o.Version),
		semanticArray(semanticText(o.EvidenceOrApprovalDigest.Kind), semanticText(o.EvidenceOrApprovalDigest.Digest)),
		semanticText(o.SourceID), semanticOption(commitment), semanticOption(floor),
		semanticBool(o.ReturnedSlotKnown), semanticText(strconv.FormatUint(o.ReturnedSlot, 10)),
		semanticText(strconv.FormatUint(o.RetrievedAtMicros, 10)),
		semanticText(o.NormalizedFactsDigest), semanticText(o.RawResponseDigest)), nil
}

func (o SourceObservationV2) CanonicalJSON() ([]byte, error) {
	value, err := o.canonicalValue()
	if err != nil {
		return nil, err
	}
	return encodeSemantic(value)
}

func (o SourceObservationV2) Digest() (string, error) {
	value, err := o.canonicalValue()
	if err != nil {
		return "", err
	}
	return semanticDigest("nerau/source-observation/v2", value)
}

func (o SourceObservationV2) MarshalJSON() ([]byte, error) { return o.CanonicalJSON() }

// UnmarshalJSON changes the receiver only on success. ParseSourceObservationV2
// checks original bytes; an enclosing JSON decoder may consume outer whitespace.
func (o *SourceObservationV2) UnmarshalJSON(data []byte) error {
	if o == nil {
		return semanticError("nil source observation receiver")
	}
	parsed, err := ParseSourceObservationV2(data)
	if err != nil {
		return err
	}
	*o = parsed
	return nil
}

func ParseSourceObservationV2(data []byte) (SourceObservationV2, error) {
	value, err := decodeSemantic(data)
	if err != nil {
		return SourceObservationV2{}, err
	}
	if value.kind != semanticArrayKind || len(value.items) != 10 {
		return SourceObservationV2{}, semanticError("source observation shape invalid")
	}
	for _, index := range []int{0, 2, 6, 7, 8, 9} {
		if value.items[index].kind != semanticStringKind {
			return SourceObservationV2{}, semanticError("source observation string field invalid")
		}
	}
	parent := value.items[1]
	if parent.kind != semanticArrayKind || len(parent.items) != 2 ||
		parent.items[0].kind != semanticStringKind || parent.items[1].kind != semanticStringKind ||
		value.items[5].kind != semanticBoolKind {
		return SourceObservationV2{}, semanticError("source observation parent or known flag invalid")
	}
	commitmentValue, commitmentKnown, err := readSemanticOption(value.items[3])
	if err != nil {
		return SourceObservationV2{}, err
	}
	var commitment *string
	if commitmentKnown {
		if commitmentValue.kind != semanticStringKind {
			return SourceObservationV2{}, semanticError("source observation commitment type invalid")
		}
		text := commitmentValue.text
		commitment = &text
	}
	floorValue, floorKnown, err := readSemanticOption(value.items[4])
	if err != nil {
		return SourceObservationV2{}, err
	}
	var floor *uint64
	if floorKnown {
		if floorValue.kind != semanticStringKind {
			return SourceObservationV2{}, semanticError("source observation floor type invalid")
		}
		n, err := parseSemanticUint(floorValue.text)
		if err != nil {
			return SourceObservationV2{}, err
		}
		floor = &n
	}
	returned, err := parseSemanticUint(value.items[6].text)
	if err != nil {
		return SourceObservationV2{}, err
	}
	retrieved, err := parseSemanticUint(value.items[7].text)
	if err != nil {
		return SourceObservationV2{}, err
	}
	o := SourceObservationV2{Version: value.items[0].text,
		EvidenceOrApprovalDigest: SourceObservationReferenceV2{Kind: parent.items[0].text, Digest: parent.items[1].text},
		SourceID:                 value.items[2].text, RequestedCommitment: commitment, RequestedMinContextSlot: floor,
		ReturnedSlotKnown: value.items[5].boolean, ReturnedSlot: returned, RetrievedAtMicros: retrieved,
		NormalizedFactsDigest: value.items[8].text, RawResponseDigest: value.items[9].text}
	canonical, err := o.CanonicalJSON()
	if err != nil {
		return SourceObservationV2{}, err
	}
	if string(canonical) != string(data) {
		return SourceObservationV2{}, semanticError("source observation encoding is noncanonical")
	}
	return o, nil
}
