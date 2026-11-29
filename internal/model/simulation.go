package model

import "strconv"

// SimulationV2 describes a successful exact-message simulation observation.
// Local syntax does not resolve any reference or authenticate an independent
// source, its coverage, message, measured values or current validity. It grants
// no semantic approval or authority to sign, fence or send.
type SimulationV2 struct {
	Version                 string
	GenesisHash             string
	SemanticIntentDigest    string
	MessageDigest           string
	ResolutionDigest        string
	RequestCommitment       string
	SigVerify               bool
	ReplaceRecentBlockhash  bool
	RequestedMinContextSlot uint64
	ReturnedContextSlot     uint64
	Blockhash               string
	LastValidBlockHeight    uint64
	ObservedBlockHeight     uint64
	ErrorIsNull             bool
	UnitsConsumedKnown      bool
	UnitsConsumed           uint64
	CoverageDigest          string
	TraceDigest             string
	StateDeltaDigest        string
	FeeEstimateKnown        bool
	FeeEstimateLamports     uint64
}

func (s SimulationV2) Validate() error {
	if s.Version != "2" || s.RequestCommitment != "confirmed" || s.SigVerify || s.ReplaceRecentBlockhash ||
		!s.ErrorIsNull || !s.UnitsConsumedKnown || !s.FeeEstimateKnown {
		return semanticError("simulation flags or required observations invalid")
	}
	if len(s.GenesisHash) > 44 || !orderBase58(s.GenesisHash, false) || len(s.Blockhash) > 44 || !orderBase58(s.Blockhash, false) {
		return semanticError("simulation genesis or blockhash invalid")
	}
	for _, digest := range []string{s.SemanticIntentDigest, s.MessageDigest, s.ResolutionDigest, s.CoverageDigest, s.TraceDigest, s.StateDeltaDigest} {
		if !semanticHash(digest) {
			return semanticError("simulation reference digest invalid")
		}
	}
	if s.ReturnedContextSlot < s.RequestedMinContextSlot || s.ObservedBlockHeight > s.LastValidBlockHeight {
		return semanticError("simulation context floor or inclusive height validity failed")
	}
	return nil
}

func (s SimulationV2) canonicalValue() (semanticValue, error) {
	if err := s.Validate(); err != nil {
		return semanticValue{}, err
	}
	return semanticArray(
		semanticText(s.Version),
		semanticText(s.GenesisHash),
		semanticText(s.SemanticIntentDigest),
		semanticText(s.MessageDigest),
		semanticText(s.ResolutionDigest),
		semanticText(s.RequestCommitment),
		semanticBool(s.SigVerify),
		semanticBool(s.ReplaceRecentBlockhash),
		semanticText(strconv.FormatUint(s.RequestedMinContextSlot, 10)),
		semanticText(strconv.FormatUint(s.ReturnedContextSlot, 10)),
		semanticText(s.Blockhash),
		semanticText(strconv.FormatUint(s.LastValidBlockHeight, 10)),
		semanticText(strconv.FormatUint(s.ObservedBlockHeight, 10)),
		semanticBool(s.ErrorIsNull),
		semanticBool(s.UnitsConsumedKnown),
		semanticText(strconv.FormatUint(s.UnitsConsumed, 10)),
		semanticText(s.CoverageDigest),
		semanticText(s.TraceDigest),
		semanticText(s.StateDeltaDigest),
		semanticBool(s.FeeEstimateKnown),
		semanticText(strconv.FormatUint(s.FeeEstimateLamports, 10)),
	), nil
}
func (s SimulationV2) CanonicalJSON() ([]byte, error) {
	value, err := s.canonicalValue()
	if err != nil {
		return nil, err
	}
	return encodeSemantic(value)
}
func (s SimulationV2) Digest() (string, error) {
	value, err := s.canonicalValue()
	if err != nil {
		return "", err
	}
	return semanticDigest("nerau/exact-simulation/v2", value)
}
func (s SimulationV2) MarshalJSON() ([]byte, error) { return s.CanonicalJSON() }

// UnmarshalJSON is atomic; use ParseSimulationV2 on original bytes for strict
// raw canonicality, since an enclosing JSON decoder can eat outer whitespace.
func (s *SimulationV2) UnmarshalJSON(data []byte) error {
	if s == nil {
		return semanticError("nil simulation receiver")
	}
	value, err := ParseSimulationV2(data)
	if err != nil {
		return err
	}
	*s = value
	return nil
}
func ParseSimulationV2(data []byte) (SimulationV2, error) {
	value, err := decodeSemantic(data)
	if err != nil {
		return SimulationV2{}, err
	}
	if value.kind != semanticArrayKind || len(value.items) != 21 {
		return SimulationV2{}, semanticError("simulation shape invalid")
	}
	if value.items[0].kind != semanticStringKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	if value.items[1].kind != semanticStringKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	if value.items[2].kind != semanticStringKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	if value.items[3].kind != semanticStringKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	if value.items[4].kind != semanticStringKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	if value.items[5].kind != semanticStringKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	if value.items[6].kind != semanticBoolKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	if value.items[7].kind != semanticBoolKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	if value.items[8].kind != semanticStringKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	n8, err := parseSemanticUint(value.items[8].text)
	if err != nil {
		return SimulationV2{}, err
	}
	if value.items[9].kind != semanticStringKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	n9, err := parseSemanticUint(value.items[9].text)
	if err != nil {
		return SimulationV2{}, err
	}
	if value.items[10].kind != semanticStringKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	if value.items[11].kind != semanticStringKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	n11, err := parseSemanticUint(value.items[11].text)
	if err != nil {
		return SimulationV2{}, err
	}
	if value.items[12].kind != semanticStringKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	n12, err := parseSemanticUint(value.items[12].text)
	if err != nil {
		return SimulationV2{}, err
	}
	if value.items[13].kind != semanticBoolKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	if value.items[14].kind != semanticBoolKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	if value.items[15].kind != semanticStringKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	n15, err := parseSemanticUint(value.items[15].text)
	if err != nil {
		return SimulationV2{}, err
	}
	if value.items[16].kind != semanticStringKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	if value.items[17].kind != semanticStringKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	if value.items[18].kind != semanticStringKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	if value.items[19].kind != semanticBoolKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	if value.items[20].kind != semanticStringKind {
		return SimulationV2{}, semanticError("simulation field type invalid")
	}
	n20, err := parseSemanticUint(value.items[20].text)
	if err != nil {
		return SimulationV2{}, err
	}
	s := SimulationV2{
		Version:                 value.items[0].text,
		GenesisHash:             value.items[1].text,
		SemanticIntentDigest:    value.items[2].text,
		MessageDigest:           value.items[3].text,
		ResolutionDigest:        value.items[4].text,
		RequestCommitment:       value.items[5].text,
		SigVerify:               value.items[6].boolean,
		ReplaceRecentBlockhash:  value.items[7].boolean,
		RequestedMinContextSlot: n8,
		ReturnedContextSlot:     n9,
		Blockhash:               value.items[10].text,
		LastValidBlockHeight:    n11,
		ObservedBlockHeight:     n12,
		ErrorIsNull:             value.items[13].boolean,
		UnitsConsumedKnown:      value.items[14].boolean,
		UnitsConsumed:           n15,
		CoverageDigest:          value.items[16].text,
		TraceDigest:             value.items[17].text,
		StateDeltaDigest:        value.items[18].text,
		FeeEstimateKnown:        value.items[19].boolean,
		FeeEstimateLamports:     n20,
	}
	canonical, err := s.CanonicalJSON()
	if err != nil {
		return SimulationV2{}, err
	}
	if string(canonical) != string(data) {
		return SimulationV2{}, semanticError("simulation encoding is noncanonical")
	}
	return s, nil
}
