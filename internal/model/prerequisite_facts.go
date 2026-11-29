package model

import "strconv"

const (
	PrerequisiteRequestChainRPC = "CHAIN_RPC"
	PrerequisiteRequestHTTP     = "HTTP"
)

const (
	PrerequisiteFactsAccount       = "ACCOUNT"
	PrerequisiteFactsProgram       = "PROGRAM"
	PrerequisiteFactsNetwork       = "NETWORK"
	PrerequisiteFactsQuote         = "QUOTE"
	PrerequisiteFactsNativePrice   = "NATIVE_PRICE"
	PrerequisiteFactsEntrySecurity = "ENTRY_SECURITY"
	PrerequisiteFactsCoverage      = "COVERAGE"
	PrerequisiteFactsTrace         = "TRACE"
	PrerequisiteFactsTokenDelta    = "TOKEN_DELTA"
	PrerequisiteFactsNativeFlow    = "NATIVE_FLOW"
)

// PrerequisiteFactsV2 records the scope and retrieval context for prerequisite
// facts. SourceID is descriptive: this record does not authenticate or
// self-authorize a provider, policy, response, or referenced payload.
type PrerequisiteFactsV2 struct {
	Version                 string
	SourceID                string
	RequestKind             string
	GenesisHash             string
	RequestedCommitment     *string
	RequestedMinContextSlot *uint64
	ReturnedContextSlot     *uint64
	RetrievedAtMicros       uint64
	FactsKind               string
	FactsDigest             string
}

func (f PrerequisiteFactsV2) Validate() error {
	if f.Version != "2" || !orderID(f.SourceID, semanticMaxString) ||
		len(f.GenesisHash) > 44 || !orderBase58(f.GenesisHash, false) ||
		!semanticHash(f.FactsDigest) {
		return semanticError("prerequisite facts identity invalid")
	}
	switch f.RequestKind {
	case PrerequisiteRequestChainRPC:
		if f.RequestedCommitment == nil || f.RequestedMinContextSlot == nil || f.ReturnedContextSlot == nil {
			return semanticError("chain prerequisite context missing")
		}
		switch *f.RequestedCommitment {
		case "processed", "confirmed", "finalized":
		default:
			return semanticError("chain prerequisite commitment invalid")
		}
		if *f.ReturnedContextSlot < *f.RequestedMinContextSlot {
			return semanticError("chain prerequisite returned slot below request floor")
		}
	case PrerequisiteRequestHTTP:
		if f.RequestedCommitment != nil || f.RequestedMinContextSlot != nil || f.ReturnedContextSlot != nil {
			return semanticError("HTTP prerequisite contains fabricated chain context")
		}
	default:
		return semanticError("prerequisite request kind invalid")
	}
	switch f.FactsKind {
	case PrerequisiteFactsAccount, PrerequisiteFactsProgram, PrerequisiteFactsNetwork,
		PrerequisiteFactsQuote, PrerequisiteFactsNativePrice, PrerequisiteFactsEntrySecurity,
		PrerequisiteFactsCoverage, PrerequisiteFactsTrace, PrerequisiteFactsTokenDelta,
		PrerequisiteFactsNativeFlow:
	default:
		return semanticError("prerequisite facts kind invalid")
	}
	return nil
}

func (f PrerequisiteFactsV2) canonicalValue() (semanticValue, error) {
	if err := f.Validate(); err != nil {
		return semanticValue{}, err
	}
	var commitment *semanticValue
	if f.RequestedCommitment != nil {
		value := semanticText(*f.RequestedCommitment)
		commitment = &value
	}
	var requestedSlot *semanticValue
	if f.RequestedMinContextSlot != nil {
		value := semanticText(strconv.FormatUint(*f.RequestedMinContextSlot, 10))
		requestedSlot = &value
	}
	var returnedSlot *semanticValue
	if f.ReturnedContextSlot != nil {
		value := semanticText(strconv.FormatUint(*f.ReturnedContextSlot, 10))
		returnedSlot = &value
	}
	return semanticArray(
		semanticText(f.Version), semanticText(f.SourceID), semanticText(f.RequestKind),
		semanticText(f.GenesisHash), semanticOption(commitment), semanticOption(requestedSlot),
		semanticOption(returnedSlot), semanticText(strconv.FormatUint(f.RetrievedAtMicros, 10)),
		semanticText(f.FactsKind), semanticText(f.FactsDigest),
	), nil
}

func (f PrerequisiteFactsV2) CanonicalJSON() ([]byte, error) {
	value, err := f.canonicalValue()
	if err != nil {
		return nil, err
	}
	return encodeSemantic(value)
}

func (f PrerequisiteFactsV2) Digest() (string, error) {
	value, err := f.canonicalValue()
	if err != nil {
		return "", err
	}
	return semanticDigest("nerau/prerequisite-facts/v2", value)
}

func (f PrerequisiteFactsV2) MarshalJSON() ([]byte, error) { return f.CanonicalJSON() }

func (f *PrerequisiteFactsV2) UnmarshalJSON(data []byte) error {
	if f == nil {
		return semanticError("nil prerequisite facts receiver")
	}
	parsed, err := ParsePrerequisiteFactsV2(data)
	if err != nil {
		return err
	}
	*f = parsed
	return nil
}

func ParsePrerequisiteFactsV2(data []byte) (PrerequisiteFactsV2, error) {
	value, err := decodeSemantic(data)
	if err != nil {
		return PrerequisiteFactsV2{}, err
	}
	if value.kind != semanticArrayKind || len(value.items) != 10 {
		return PrerequisiteFactsV2{}, semanticError("prerequisite facts shape invalid")
	}
	for i, field := range value.items {
		if i == 4 || i == 5 || i == 6 {
			continue
		}
		if field.kind != semanticStringKind {
			return PrerequisiteFactsV2{}, semanticError("prerequisite facts field type invalid")
		}
	}
	commitmentValue, commitmentKnown, err := readSemanticOption(value.items[4])
	if err != nil {
		return PrerequisiteFactsV2{}, semanticError("prerequisite commitment option invalid")
	}
	var commitment *string
	if commitmentKnown {
		if commitmentValue.kind != semanticStringKind {
			return PrerequisiteFactsV2{}, semanticError("prerequisite commitment type invalid")
		}
		text := commitmentValue.text
		commitment = &text
	}
	requestedValue, requestedKnown, err := readSemanticOption(value.items[5])
	if err != nil {
		return PrerequisiteFactsV2{}, semanticError("prerequisite requested-slot option invalid")
	}
	var requestedSlot *uint64
	if requestedKnown {
		if requestedValue.kind != semanticStringKind {
			return PrerequisiteFactsV2{}, semanticError("prerequisite requested-slot type invalid")
		}
		n, err := parseSemanticUint(requestedValue.text)
		if err != nil {
			return PrerequisiteFactsV2{}, err
		}
		requestedSlot = &n
	}
	returnedValue, returnedKnown, err := readSemanticOption(value.items[6])
	if err != nil {
		return PrerequisiteFactsV2{}, semanticError("prerequisite returned-slot option invalid")
	}
	var returnedSlot *uint64
	if returnedKnown {
		if returnedValue.kind != semanticStringKind {
			return PrerequisiteFactsV2{}, semanticError("prerequisite returned-slot type invalid")
		}
		n, err := parseSemanticUint(returnedValue.text)
		if err != nil {
			return PrerequisiteFactsV2{}, err
		}
		returnedSlot = &n
	}
	retrievedAt, err := parseSemanticUint(value.items[7].text)
	if err != nil {
		return PrerequisiteFactsV2{}, err
	}
	facts := PrerequisiteFactsV2{
		Version: value.items[0].text, SourceID: value.items[1].text,
		RequestKind: value.items[2].text, GenesisHash: value.items[3].text,
		RequestedCommitment: commitment, RequestedMinContextSlot: requestedSlot,
		ReturnedContextSlot: returnedSlot, RetrievedAtMicros: retrievedAt,
		FactsKind: value.items[8].text, FactsDigest: value.items[9].text,
	}
	if err := facts.Validate(); err != nil {
		return PrerequisiteFactsV2{}, err
	}
	canonical, err := facts.CanonicalJSON()
	if err != nil || string(canonical) != string(data) {
		return PrerequisiteFactsV2{}, semanticError("prerequisite facts encoding is noncanonical")
	}
	return facts, nil
}
