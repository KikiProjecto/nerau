package model

import "strconv"

// ExecutionTimeAnnotationV2 is a descriptor of an evidence/time-facts
// association. Valid syntax or a digest does not authenticate a source,
// resolve either reference, attribute a time, or change monetary evidence.
type ExecutionTimeAnnotationV2 struct {
	Version           string
	EvidenceDigest    string
	SourceID          string
	BlockTimeKnown    bool
	BlockTimeMicros   uint64
	RetrievedAtMicros uint64
	FactsDigest       string
}

// Validate checks local descriptor values only. Known zero is distinct from
// unknown time; retrieval time never supplies a missing execution time.
func (a ExecutionTimeAnnotationV2) Validate() error {
	if a.Version != "2" || !semanticHash(a.EvidenceDigest) ||
		!orderID(a.SourceID, semanticMaxString) || !semanticHash(a.FactsDigest) {
		return semanticError("execution time annotation identity invalid")
	}
	if !a.BlockTimeKnown && a.BlockTimeMicros != 0 {
		return semanticError("execution time annotation unknown time must be zero")
	}
	return nil
}

func (a ExecutionTimeAnnotationV2) canonicalValue() (semanticValue, error) {
	if err := a.Validate(); err != nil {
		return semanticValue{}, err
	}
	return semanticArray(semanticText(a.Version), semanticText(a.EvidenceDigest),
		semanticText(a.SourceID), semanticBool(a.BlockTimeKnown),
		semanticText(strconv.FormatUint(a.BlockTimeMicros, 10)),
		semanticText(strconv.FormatUint(a.RetrievedAtMicros, 10)), semanticText(a.FactsDigest)), nil
}

func (a ExecutionTimeAnnotationV2) CanonicalJSON() ([]byte, error) {
	value, err := a.canonicalValue()
	if err != nil {
		return nil, err
	}
	return encodeSemantic(value)
}

func (a ExecutionTimeAnnotationV2) Digest() (string, error) {
	value, err := a.canonicalValue()
	if err != nil {
		return "", err
	}
	return semanticDigest("nerau/execution-time-annotation/v2", value)
}

func (a ExecutionTimeAnnotationV2) MarshalJSON() ([]byte, error) { return a.CanonicalJSON() }

// UnmarshalJSON replaces the receiver only on success. Use
// ParseExecutionTimeAnnotationV2 on original bytes for strict raw canonicality;
// an enclosing JSON decoder can consume outer whitespace before this method.
func (a *ExecutionTimeAnnotationV2) UnmarshalJSON(data []byte) error {
	if a == nil {
		return semanticError("nil execution time annotation receiver")
	}
	parsed, err := ParseExecutionTimeAnnotationV2(data)
	if err != nil {
		return err
	}
	*a = parsed
	return nil
}

func ParseExecutionTimeAnnotationV2(data []byte) (ExecutionTimeAnnotationV2, error) {
	value, err := decodeSemantic(data)
	if err != nil {
		return ExecutionTimeAnnotationV2{}, err
	}
	if value.kind != semanticArrayKind || len(value.items) != 7 {
		return ExecutionTimeAnnotationV2{}, semanticError("execution time annotation shape invalid")
	}
	for index, field := range value.items {
		if index == 3 {
			if field.kind != semanticBoolKind {
				return ExecutionTimeAnnotationV2{}, semanticError("execution time annotation known flag invalid")
			}
		} else if field.kind != semanticStringKind {
			return ExecutionTimeAnnotationV2{}, semanticError("execution time annotation string field invalid")
		}
	}
	micros, err := parseSemanticUint(value.items[4].text)
	if err != nil {
		return ExecutionTimeAnnotationV2{}, err
	}
	retrieved, err := parseSemanticUint(value.items[5].text)
	if err != nil {
		return ExecutionTimeAnnotationV2{}, err
	}
	a := ExecutionTimeAnnotationV2{Version: value.items[0].text, EvidenceDigest: value.items[1].text,
		SourceID: value.items[2].text, BlockTimeKnown: value.items[3].boolean,
		BlockTimeMicros: micros, RetrievedAtMicros: retrieved, FactsDigest: value.items[6].text}
	if err := a.Validate(); err != nil {
		return ExecutionTimeAnnotationV2{}, err
	}
	canonical, err := a.CanonicalJSON()
	if err != nil || string(canonical) != string(data) {
		return ExecutionTimeAnnotationV2{}, semanticError("execution time annotation encoding is noncanonical")
	}
	return a, nil
}
