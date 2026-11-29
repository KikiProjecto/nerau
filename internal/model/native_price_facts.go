package model

import "strconv"

const NativePriceFactsNativeMint = "So11111111111111111111111111111111111111112"

// NativePriceFactsV2 is a scoped price record, not proof of source identity,
// observation freshness, or the truth of its referenced data.
type NativePriceFactsV2 struct {
	Version          string
	SourceID         string
	GenesisHash      string
	NativeMint       string
	QuoteCurrency    string
	USDPerSOLDecimal string
	ObservedAtMicros uint64
}

func (f NativePriceFactsV2) Validate() error {
	if f.Version != "2" || !orderID(f.SourceID, semanticMaxString) ||
		len(f.GenesisHash) > 44 || !orderBase58(f.GenesisHash, false) ||
		f.NativeMint != NativePriceFactsNativeMint || !orderBase58(f.NativeMint, false) ||
		f.QuoteCurrency != "USD" {
		return semanticError("native price facts identity invalid")
	}
	if f.ObservedAtMicros == 0 {
		return semanticError("native price facts observation time missing")
	}
	price, err := parseSemanticDecimal(f.USDPerSOLDecimal)
	if err != nil || price.Sign() <= 0 {
		return semanticError("native price facts price invalid")
	}
	return nil
}

func (f NativePriceFactsV2) canonicalValue() (semanticValue, error) {
	if err := f.Validate(); err != nil {
		return semanticValue{}, err
	}
	return semanticArray(
		semanticText(f.Version), semanticText(f.SourceID), semanticText(f.GenesisHash),
		semanticText(f.NativeMint), semanticText(f.QuoteCurrency),
		semanticText(f.USDPerSOLDecimal),
		semanticText(strconv.FormatUint(f.ObservedAtMicros, 10)),
	), nil
}

func (f NativePriceFactsV2) CanonicalJSON() ([]byte, error) {
	value, err := f.canonicalValue()
	if err != nil {
		return nil, err
	}
	return encodeSemantic(value)
}

func (f NativePriceFactsV2) Digest() (string, error) {
	value, err := f.canonicalValue()
	if err != nil {
		return "", err
	}
	return semanticDigest("nerau/native-price-facts/v2", value)
}

func (f NativePriceFactsV2) MarshalJSON() ([]byte, error) { return f.CanonicalJSON() }

func (f *NativePriceFactsV2) UnmarshalJSON(data []byte) error {
	if f == nil {
		return semanticError("nil native price facts receiver")
	}
	parsed, err := ParseNativePriceFactsV2(data)
	if err != nil {
		return err
	}
	*f = parsed
	return nil
}

func ParseNativePriceFactsV2(data []byte) (NativePriceFactsV2, error) {
	value, err := decodeSemantic(data)
	if err != nil {
		return NativePriceFactsV2{}, err
	}
	if value.kind != semanticArrayKind || len(value.items) != 7 {
		return NativePriceFactsV2{}, semanticError("native price facts shape invalid")
	}
	for _, field := range value.items {
		if field.kind != semanticStringKind {
			return NativePriceFactsV2{}, semanticError("native price facts field type invalid")
		}
	}
	observedAt, err := parseSemanticUint(value.items[6].text)
	if err != nil {
		return NativePriceFactsV2{}, err
	}
	facts := NativePriceFactsV2{
		Version: value.items[0].text, SourceID: value.items[1].text,
		GenesisHash: value.items[2].text, NativeMint: value.items[3].text,
		QuoteCurrency: value.items[4].text, USDPerSOLDecimal: value.items[5].text,
		ObservedAtMicros: observedAt,
	}
	if err := facts.Validate(); err != nil {
		return NativePriceFactsV2{}, err
	}
	canonical, err := facts.CanonicalJSON()
	if err != nil || string(canonical) != string(data) {
		return NativePriceFactsV2{}, semanticError("native price facts encoding is noncanonical")
	}
	return facts, nil
}
