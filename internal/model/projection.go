package model

import (
	"math/big"
	"strconv"
)

// ProjectionV2 is a compact decision-time view of optional observations.
// Observation references and its digest do not authenticate source data.
type ProjectionV2 struct {
	Version                  string
	TokenDecimals            uint8
	USDObservation           *ProjectionUSDObservationV2
	EntrySecurityObservation *ProjectionEntrySecurityObservationV2
}

type ProjectionUSDObservationV2 struct {
	USDPerSOLDecimal        string
	ObservedAtMicros        uint64
	PrerequisiteFactsDigest string
}

type ProjectionEntrySecurityObservationV2 struct {
	Honeypot                bool
	MintRevoked             bool
	FreezeRevoked           bool
	Top10PctDecimal         string
	PrerequisiteFactsDigest string
}

func (p ProjectionV2) Validate() error {
	if p.Version != "2" {
		return semanticError("projection version invalid")
	}
	if p.USDObservation != nil {
		price, err := parseSemanticDecimal(p.USDObservation.USDPerSOLDecimal)
		if err != nil || price.Sign() <= 0 || !semanticHash(p.USDObservation.PrerequisiteFactsDigest) {
			return semanticError("projection USD observation invalid")
		}
	}
	if p.EntrySecurityObservation != nil {
		pct, err := parseSemanticDecimal(p.EntrySecurityObservation.Top10PctDecimal)
		if err != nil || pct.Sign() < 0 || pct.Cmp(big.NewRat(100, 1)) > 0 ||
			!semanticHash(p.EntrySecurityObservation.PrerequisiteFactsDigest) {
			return semanticError("projection security observation invalid")
		}
	}
	return nil
}

func (p ProjectionV2) canonicalValue() (semanticValue, error) {
	if err := p.Validate(); err != nil {
		return semanticValue{}, err
	}
	var usd *semanticValue
	if observation := p.USDObservation; observation != nil {
		value := semanticArray(semanticText(observation.USDPerSOLDecimal),
			semanticText(strconv.FormatUint(observation.ObservedAtMicros, 10)),
			semanticText(observation.PrerequisiteFactsDigest))
		usd = &value
	}
	var security *semanticValue
	if observation := p.EntrySecurityObservation; observation != nil {
		value := semanticArray(semanticBool(observation.Honeypot),
			semanticBool(observation.MintRevoked), semanticBool(observation.FreezeRevoked),
			semanticText(observation.Top10PctDecimal), semanticText(observation.PrerequisiteFactsDigest))
		security = &value
	}
	return semanticArray(semanticText(p.Version),
		semanticText(strconv.FormatUint(uint64(p.TokenDecimals), 10)),
		semanticOption(usd), semanticOption(security)), nil
}

func (p ProjectionV2) CanonicalJSON() ([]byte, error) {
	value, err := p.canonicalValue()
	if err != nil {
		return nil, err
	}
	return encodeSemantic(value)
}

func (p ProjectionV2) Digest() (string, error) {
	value, err := p.canonicalValue()
	if err != nil {
		return "", err
	}
	return semanticDigest("nerau/projection/v2", value)
}

func (p ProjectionV2) MarshalJSON() ([]byte, error) { return p.CanonicalJSON() }

func (p *ProjectionV2) UnmarshalJSON(data []byte) error {
	if p == nil {
		return semanticError("nil projection receiver")
	}
	parsed, err := ParseProjectionV2(data)
	if err != nil {
		return err
	}
	*p = parsed
	return nil
}

func ParseProjectionV2(data []byte) (ProjectionV2, error) {
	value, err := decodeSemantic(data)
	if err != nil {
		return ProjectionV2{}, err
	}
	if value.kind != semanticArrayKind || len(value.items) != 4 ||
		value.items[0].kind != semanticStringKind || value.items[1].kind != semanticStringKind {
		return ProjectionV2{}, semanticError("projection shape invalid")
	}
	decimals, err := parseSemanticUint(value.items[1].text)
	if err != nil || decimals > 255 {
		return ProjectionV2{}, semanticError("projection token decimals invalid")
	}
	projection := ProjectionV2{Version: value.items[0].text, TokenDecimals: uint8(decimals)}
	if usd, known, err := readSemanticOption(value.items[2]); err != nil {
		return ProjectionV2{}, semanticError("projection USD option invalid")
	} else if known {
		if usd.kind != semanticArrayKind || len(usd.items) != 3 ||
			usd.items[0].kind != semanticStringKind || usd.items[1].kind != semanticStringKind ||
			usd.items[2].kind != semanticStringKind {
			return ProjectionV2{}, semanticError("projection USD payload invalid")
		}
		observedAt, err := parseSemanticUint(usd.items[1].text)
		if err != nil {
			return ProjectionV2{}, err
		}
		projection.USDObservation = &ProjectionUSDObservationV2{
			USDPerSOLDecimal: usd.items[0].text, ObservedAtMicros: observedAt,
			PrerequisiteFactsDigest: usd.items[2].text,
		}
	}
	if security, known, err := readSemanticOption(value.items[3]); err != nil {
		return ProjectionV2{}, semanticError("projection security option invalid")
	} else if known {
		if security.kind != semanticArrayKind || len(security.items) != 5 ||
			security.items[0].kind != semanticBoolKind || security.items[1].kind != semanticBoolKind ||
			security.items[2].kind != semanticBoolKind || security.items[3].kind != semanticStringKind ||
			security.items[4].kind != semanticStringKind {
			return ProjectionV2{}, semanticError("projection security payload invalid")
		}
		projection.EntrySecurityObservation = &ProjectionEntrySecurityObservationV2{
			Honeypot: security.items[0].boolean, MintRevoked: security.items[1].boolean,
			FreezeRevoked: security.items[2].boolean, Top10PctDecimal: security.items[3].text,
			PrerequisiteFactsDigest: security.items[4].text,
		}
	}
	if err := projection.Validate(); err != nil {
		return ProjectionV2{}, err
	}
	canonical, err := projection.CanonicalJSON()
	if err != nil || string(canonical) != string(data) {
		return ProjectionV2{}, semanticError("projection encoding is noncanonical")
	}
	return projection, nil
}
