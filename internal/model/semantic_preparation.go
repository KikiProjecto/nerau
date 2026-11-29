package model

import "strconv"

// OrderPreparationV2 is a public descriptor, not verified signature evidence.
// Its consumer must resolve committed approval/intent records and verify the
// exact message, payer and Ed25519 signature. No wire payload is retained here.
type OrderPreparationV2 struct {
	Version              string
	SemanticIntentDigest string
	ApprovalDigest       string
	Signature            string
	MessageDigest        string
	RecentBlockhash      string
	LastValidBlockHeight uint64
}

func (p OrderPreparationV2) Validate() error {
	if p.Version != "2" || !semanticHash(p.SemanticIntentDigest) ||
		!semanticHash(p.ApprovalDigest) || !semanticHash(p.MessageDigest) ||
		len(p.Signature) > 88 || !orderBase58(p.Signature, true) ||
		len(p.RecentBlockhash) > 44 || !orderBase58(p.RecentBlockhash, false) {
		return semanticError("order preparation identity invalid")
	}
	return nil
}

func (p OrderPreparationV2) canonicalValue() (semanticValue, error) {
	if err := p.Validate(); err != nil {
		return semanticValue{}, err
	}
	return semanticArray(semanticText(p.Version), semanticText(p.SemanticIntentDigest),
		semanticText(p.ApprovalDigest), semanticText(p.Signature), semanticText(p.MessageDigest),
		semanticText(p.RecentBlockhash), semanticText(strconv.FormatUint(p.LastValidBlockHeight, 10))), nil
}

func (p OrderPreparationV2) CanonicalJSON() ([]byte, error) {
	value, err := p.canonicalValue()
	if err != nil {
		return nil, err
	}
	return encodeSemantic(value)
}

func (p OrderPreparationV2) Digest() (string, error) {
	value, err := p.canonicalValue()
	if err != nil {
		return "", err
	}
	return semanticDigest("nerau/order-preparation/v2", value)
}

func (p OrderPreparationV2) MarshalJSON() ([]byte, error) { return p.CanonicalJSON() }

// UnmarshalJSON changes the receiver only on success. Use
// ParseOrderPreparationV2 on original bytes for strict raw canonicality.
func (p *OrderPreparationV2) UnmarshalJSON(data []byte) error {
	if p == nil {
		return semanticError("nil order preparation receiver")
	}
	parsed, err := ParseOrderPreparationV2(data)
	if err != nil {
		return err
	}
	*p = parsed
	return nil
}

func ParseOrderPreparationV2(data []byte) (OrderPreparationV2, error) {
	value, err := decodeSemantic(data)
	if err != nil {
		return OrderPreparationV2{}, err
	}
	if value.kind != semanticArrayKind || len(value.items) != 7 {
		return OrderPreparationV2{}, semanticError("order preparation shape invalid")
	}
	for _, field := range value.items {
		if field.kind != semanticStringKind {
			return OrderPreparationV2{}, semanticError("order preparation field type invalid")
		}
	}
	height, err := parseSemanticUint(value.items[6].text)
	if err != nil {
		return OrderPreparationV2{}, err
	}
	p := OrderPreparationV2{Version: value.items[0].text, SemanticIntentDigest: value.items[1].text,
		ApprovalDigest: value.items[2].text, Signature: value.items[3].text,
		MessageDigest: value.items[4].text, RecentBlockhash: value.items[5].text, LastValidBlockHeight: height}
	canonical, err := p.CanonicalJSON()
	if err != nil {
		return OrderPreparationV2{}, err
	}
	if string(canonical) != string(data) {
		return OrderPreparationV2{}, semanticError("order preparation encoding is noncanonical")
	}
	return p, nil
}
