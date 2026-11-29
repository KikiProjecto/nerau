package model

import "strconv"

// NetworkObservationV2 describes reported network context. Its canonical bytes
// and digest do not authenticate the source, resolve the runtime identity,
// establish freshness, or prove that the blockhash remains valid now.
type NetworkObservationV2 struct {
	Version               string
	SourceID              string
	ExpectedGenesis       string
	ObservedGenesis       string
	Blockhash             string
	LastValidBlockHeight  uint64
	ObservedBlockHeight   uint64
	ContextSlot           uint64
	RetrievedAtMicros     uint64
	RuntimeIdentityDigest string
}

// Validate checks representation and local consistency only. Explicit zero
// heights, slots and retrieval times are representable; reference resolution,
// active source acceptance and freshness require separate trusted consumers.
func (n NetworkObservationV2) Validate() error {
	if n.Version != "2" || !orderID(n.SourceID, semanticMaxString) ||
		!semanticNonzeroPublicKey(n.ExpectedGenesis) || n.ObservedGenesis != n.ExpectedGenesis ||
		!semanticNonzeroPublicKey(n.Blockhash) || !semanticHash(n.RuntimeIdentityDigest) {
		return semanticError("network observation identity invalid")
	}
	// The contract owner's inclusive rule permits the last valid block height.
	// Compare directly, without adding one to a potentially maximal uint64.
	if n.ObservedBlockHeight > n.LastValidBlockHeight {
		return semanticError("network observation blockhash expired at observed height")
	}
	return nil
}

func (n NetworkObservationV2) canonicalValue() (semanticValue, error) {
	if err := n.Validate(); err != nil {
		return semanticValue{}, err
	}
	return semanticArray(
		semanticText(n.Version), semanticText(n.SourceID),
		semanticText(n.ExpectedGenesis), semanticText(n.ObservedGenesis), semanticText(n.Blockhash),
		semanticText(strconv.FormatUint(n.LastValidBlockHeight, 10)),
		semanticText(strconv.FormatUint(n.ObservedBlockHeight, 10)),
		semanticText(strconv.FormatUint(n.ContextSlot, 10)),
		semanticText(strconv.FormatUint(n.RetrievedAtMicros, 10)),
		semanticText(n.RuntimeIdentityDigest),
	), nil
}

func (n NetworkObservationV2) CanonicalJSON() ([]byte, error) {
	value, err := n.canonicalValue()
	if err != nil {
		return nil, err
	}
	return encodeSemantic(value)
}

func (n NetworkObservationV2) Digest() (string, error) {
	value, err := n.canonicalValue()
	if err != nil {
		return "", err
	}
	return semanticDigest("nerau/network-observation/v2", value)
}

func (n NetworkObservationV2) MarshalJSON() ([]byte, error) { return n.CanonicalJSON() }

// UnmarshalJSON changes the receiver only on success. For exact raw-byte
// canonicality use ParseNetworkObservationV2: an enclosing JSON decoder can
// consume outer whitespace before calling a custom unmarshaler.
func (n *NetworkObservationV2) UnmarshalJSON(data []byte) error {
	if n == nil {
		return semanticError("nil network observation receiver")
	}
	parsed, err := ParseNetworkObservationV2(data)
	if err != nil {
		return err
	}
	*n = parsed
	return nil
}

func ParseNetworkObservationV2(data []byte) (NetworkObservationV2, error) {
	value, err := decodeSemantic(data)
	if err != nil {
		return NetworkObservationV2{}, err
	}
	if value.kind != semanticArrayKind || len(value.items) != 10 {
		return NetworkObservationV2{}, semanticError("network observation shape invalid")
	}
	for _, field := range value.items {
		if field.kind != semanticStringKind {
			return NetworkObservationV2{}, semanticError("network observation field type invalid")
		}
	}
	var numbers [4]uint64
	for index := range numbers {
		numbers[index], err = parseSemanticUint(value.items[index+5].text)
		if err != nil {
			return NetworkObservationV2{}, err
		}
	}
	n := NetworkObservationV2{
		Version: value.items[0].text, SourceID: value.items[1].text,
		ExpectedGenesis: value.items[2].text, ObservedGenesis: value.items[3].text,
		Blockhash: value.items[4].text, LastValidBlockHeight: numbers[0],
		ObservedBlockHeight: numbers[1], ContextSlot: numbers[2], RetrievedAtMicros: numbers[3],
		RuntimeIdentityDigest: value.items[9].text,
	}
	if err := n.Validate(); err != nil {
		return NetworkObservationV2{}, err
	}
	canonical, err := n.CanonicalJSON()
	if err != nil || string(canonical) != string(data) {
		return NetworkObservationV2{}, semanticError("network observation encoding is noncanonical")
	}
	return n, nil
}
