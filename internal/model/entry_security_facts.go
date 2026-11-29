package model

import (
	"math/big"
	"strconv"
)

// EntrySecurityFactsV2 stores the complete typed measurement set. Its digest
// identifies canonical bytes but does not authenticate the source or facts.
type EntrySecurityFactsV2 struct {
	Version          string
	SourceID         string
	GenesisHash      string
	TokenMint        string
	Honeypot         bool
	MintRevoked      bool
	FreezeRevoked    bool
	Top10PctDecimal  string
	ObservedAtMicros uint64
}

func (f EntrySecurityFactsV2) Validate() error {
	if f.Version != "2" || !orderID(f.SourceID, semanticMaxString) ||
		len(f.GenesisHash) > 44 || !orderBase58(f.GenesisHash, false) ||
		len(f.TokenMint) > 44 || !orderBase58(f.TokenMint, false) {
		return semanticError("entry security facts identity invalid")
	}
	if f.ObservedAtMicros == 0 {
		return semanticError("entry security facts observation time missing")
	}
	pct, err := parseSemanticDecimal(f.Top10PctDecimal)
	if err != nil || pct.Sign() < 0 || pct.Cmp(big.NewRat(100, 1)) > 0 {
		return semanticError("entry security facts top-ten percentage invalid")
	}
	return nil
}

func (f EntrySecurityFactsV2) canonicalValue() (semanticValue, error) {
	if err := f.Validate(); err != nil {
		return semanticValue{}, err
	}
	return semanticArray(
		semanticText(f.Version), semanticText(f.SourceID), semanticText(f.GenesisHash),
		semanticText(f.TokenMint), semanticBool(f.Honeypot), semanticBool(f.MintRevoked),
		semanticBool(f.FreezeRevoked), semanticText(f.Top10PctDecimal),
		semanticText(strconv.FormatUint(f.ObservedAtMicros, 10)),
	), nil
}

func (f EntrySecurityFactsV2) CanonicalJSON() ([]byte, error) {
	value, err := f.canonicalValue()
	if err != nil {
		return nil, err
	}
	return encodeSemantic(value)
}

func (f EntrySecurityFactsV2) Digest() (string, error) {
	value, err := f.canonicalValue()
	if err != nil {
		return "", err
	}
	return semanticDigest("nerau/entry-security-facts/v2", value)
}

func (f EntrySecurityFactsV2) MarshalJSON() ([]byte, error) { return f.CanonicalJSON() }

func (f *EntrySecurityFactsV2) UnmarshalJSON(data []byte) error {
	if f == nil {
		return semanticError("nil entry security facts receiver")
	}
	parsed, err := ParseEntrySecurityFactsV2(data)
	if err != nil {
		return err
	}
	*f = parsed
	return nil
}

func ParseEntrySecurityFactsV2(data []byte) (EntrySecurityFactsV2, error) {
	value, err := decodeSemantic(data)
	if err != nil {
		return EntrySecurityFactsV2{}, err
	}
	if value.kind != semanticArrayKind || len(value.items) != 9 {
		return EntrySecurityFactsV2{}, semanticError("entry security facts shape invalid")
	}
	for i, field := range value.items {
		if i >= 4 && i <= 6 {
			if field.kind != semanticBoolKind {
				return EntrySecurityFactsV2{}, semanticError("entry security facts boolean field invalid")
			}
			continue
		}
		if field.kind != semanticStringKind {
			return EntrySecurityFactsV2{}, semanticError("entry security facts string field invalid")
		}
	}
	observedAt, err := parseSemanticUint(value.items[8].text)
	if err != nil {
		return EntrySecurityFactsV2{}, err
	}
	facts := EntrySecurityFactsV2{
		Version: value.items[0].text, SourceID: value.items[1].text,
		GenesisHash: value.items[2].text, TokenMint: value.items[3].text,
		Honeypot: value.items[4].boolean, MintRevoked: value.items[5].boolean,
		FreezeRevoked: value.items[6].boolean, Top10PctDecimal: value.items[7].text,
		ObservedAtMicros: observedAt,
	}
	if err := facts.Validate(); err != nil {
		return EntrySecurityFactsV2{}, err
	}
	canonical, err := facts.CanonicalJSON()
	if err != nil || string(canonical) != string(data) {
		return EntrySecurityFactsV2{}, semanticError("entry security facts encoding is noncanonical")
	}
	return facts, nil
}
