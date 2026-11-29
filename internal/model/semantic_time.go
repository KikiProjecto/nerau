package model

import "strconv"

// ExecutionTimeFactsV2 describes a reported time value. Valid syntax or a digest
// proves no source authenticity, transaction existence, finality or measured
// block time. Signature validation here checks representation only.
type ExecutionTimeFactsV2 struct {
	Version         string
	GenesisHash     string
	Signature       string
	Slot            uint64
	BlockTimeKnown  bool
	BlockTimeMicros uint64
}

// Validate checks the frozen offline value profile. Zero slots and known zero
// timestamps are representable; an unknown timestamp must carry zero.
func (facts ExecutionTimeFactsV2) Validate() error {
	if facts.Version != "2" {
		return semanticError("invalid execution time facts version")
	}
	if len(facts.GenesisHash) > 44 || !orderBase58(facts.GenesisHash, false) {
		return semanticError("invalid execution time facts genesis hash")
	}
	if len(facts.Signature) > 88 || !orderBase58(facts.Signature, true) {
		return semanticError("invalid execution time facts signature")
	}
	if !facts.BlockTimeKnown && facts.BlockTimeMicros != 0 {
		return semanticError("invalid execution time facts block time")
	}
	return nil
}

func (facts ExecutionTimeFactsV2) canonicalValue() (semanticValue, error) {
	if err := facts.Validate(); err != nil {
		return semanticValue{}, err
	}
	return semanticArray(
		semanticText(facts.Version),
		semanticText(facts.GenesisHash),
		semanticText(facts.Signature),
		semanticText(strconv.FormatUint(facts.Slot, 10)),
		semanticBool(facts.BlockTimeKnown),
		semanticText(strconv.FormatUint(facts.BlockTimeMicros, 10)),
	), nil
}

// CanonicalJSON returns independently owned, exact six-field canonical bytes.
func (facts ExecutionTimeFactsV2) CanonicalJSON() ([]byte, error) {
	value, err := facts.canonicalValue()
	if err != nil {
		return nil, err
	}
	return encodeSemantic(value)
}

// Digest identifies the validated contents, without authenticating a clock,
// network, signature, source or evidence record.
func (facts ExecutionTimeFactsV2) Digest() (string, error) {
	value, err := facts.canonicalValue()
	if err != nil {
		return "", err
	}
	return semanticDigest("nerau/execution-time-facts/v2", value)
}

func (facts ExecutionTimeFactsV2) MarshalJSON() ([]byte, error) {
	return facts.CanonicalJSON()
}

// UnmarshalJSON replaces the receiver only after complete validation. For raw
// canonicality pass original bytes to ParseExecutionTimeFactsV2: an enclosing
// standard JSON decoder may consume outer whitespace before this method.
func (facts *ExecutionTimeFactsV2) UnmarshalJSON(data []byte) error {
	if facts == nil {
		return semanticError("invalid execution time facts receiver")
	}
	parsed, err := ParseExecutionTimeFactsV2(data)
	if err != nil {
		return err
	}
	*facts = parsed
	return nil
}

// ParseExecutionTimeFactsV2 requires the exact canonical array, field types and
// order. Unknown/extra/missing fields, noncanonical bytes and resource excess
// fail with a zero record and an unavailable error that never echoes payloads.
func ParseExecutionTimeFactsV2(data []byte) (ExecutionTimeFactsV2, error) {
	value, err := decodeSemantic(data)
	if err != nil {
		return ExecutionTimeFactsV2{}, err
	}
	if value.kind != semanticArrayKind || len(value.items) != 6 {
		return ExecutionTimeFactsV2{}, semanticError("invalid execution time facts shape")
	}
	for index, item := range value.items {
		if index == 4 {
			if item.kind != semanticBoolKind {
				return ExecutionTimeFactsV2{}, semanticError("invalid execution time facts type")
			}
		} else if item.kind != semanticStringKind {
			return ExecutionTimeFactsV2{}, semanticError("invalid execution time facts type")
		}
	}
	slot, err := parseSemanticUint(value.items[3].text)
	if err != nil {
		return ExecutionTimeFactsV2{}, err
	}
	micros, err := parseSemanticUint(value.items[5].text)
	if err != nil {
		return ExecutionTimeFactsV2{}, err
	}
	facts := ExecutionTimeFactsV2{
		Version:         value.items[0].text,
		GenesisHash:     value.items[1].text,
		Signature:       value.items[2].text,
		Slot:            slot,
		BlockTimeKnown:  value.items[4].boolean,
		BlockTimeMicros: micros,
	}
	if err := facts.Validate(); err != nil {
		return ExecutionTimeFactsV2{}, err
	}
	return facts, nil
}
