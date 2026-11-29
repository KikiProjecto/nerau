package model

// SimulationStateDeltaV2 describes references to simulated token and native
// flow facts. Valid syntax and a digest do not resolve or authenticate those
// records, validate their flows, or establish that an execution landed.
type SimulationStateDeltaV2 struct {
	Version               string
	TokenDeltaFactsDigest string
	NativeFlowFactsDigest string
}

func (d SimulationStateDeltaV2) Validate() error {
	if d.Version != "2" || !semanticHash(d.TokenDeltaFactsDigest) || !semanticHash(d.NativeFlowFactsDigest) {
		return semanticError("simulation state delta descriptor invalid")
	}
	return nil
}

func (d SimulationStateDeltaV2) canonicalValue() (semanticValue, error) {
	if err := d.Validate(); err != nil {
		return semanticValue{}, err
	}
	return semanticArray(semanticText(d.Version), semanticText(d.TokenDeltaFactsDigest), semanticText(d.NativeFlowFactsDigest)), nil
}

func (d SimulationStateDeltaV2) CanonicalJSON() ([]byte, error) {
	value, err := d.canonicalValue()
	if err != nil {
		return nil, err
	}
	return encodeSemantic(value)
}

func (d SimulationStateDeltaV2) Digest() (string, error) {
	value, err := d.canonicalValue()
	if err != nil {
		return "", err
	}
	return semanticDigest("nerau/simulation-state-delta/v2", value)
}

func (d SimulationStateDeltaV2) MarshalJSON() ([]byte, error) { return d.CanonicalJSON() }

// UnmarshalJSON changes the receiver only on success. For original-byte
// canonicality use ParseSimulationStateDeltaV2; an enclosing JSON decoder may
// consume outer whitespace before calling a custom unmarshaler.
func (d *SimulationStateDeltaV2) UnmarshalJSON(data []byte) error {
	if d == nil {
		return semanticError("nil simulation state delta receiver")
	}
	parsed, err := ParseSimulationStateDeltaV2(data)
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

func ParseSimulationStateDeltaV2(data []byte) (SimulationStateDeltaV2, error) {
	value, err := decodeSemantic(data)
	if err != nil {
		return SimulationStateDeltaV2{}, err
	}
	if value.kind != semanticArrayKind || len(value.items) != 3 {
		return SimulationStateDeltaV2{}, semanticError("simulation state delta shape invalid")
	}
	for _, field := range value.items {
		if field.kind != semanticStringKind {
			return SimulationStateDeltaV2{}, semanticError("simulation state delta field type invalid")
		}
	}
	d := SimulationStateDeltaV2{Version: value.items[0].text,
		TokenDeltaFactsDigest: value.items[1].text, NativeFlowFactsDigest: value.items[2].text}
	if err := d.Validate(); err != nil {
		return SimulationStateDeltaV2{}, err
	}
	canonical, err := d.CanonicalJSON()
	if err != nil || string(canonical) != string(data) {
		return SimulationStateDeltaV2{}, semanticError("simulation state delta encoding is noncanonical")
	}
	return d, nil
}
