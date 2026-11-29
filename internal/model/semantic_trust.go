package model

import (
	"strconv"
	"strings"
)

// ProviderTrustRootV2 is a syntactic descriptor of a required external
// assurance. A valid record or its digest does not activate, authenticate or
// approve a source, prove network identity, or grant provider permissions.
type ProviderTrustRootV2 struct {
	Version            string
	SourceID           string
	HTTPSOrigin        string
	ExpectedGenesis    string
	Role               string
	AssuranceKind      string
	AcceptanceRevision uint64
}

// Validate checks only the frozen offline descriptor value profile.
func (r ProviderTrustRootV2) Validate() error {
	if r.Version != "2" || !orderID(r.SourceID, semanticMaxString) || r.AcceptanceRevision == 0 {
		return semanticError("trust-root version, source ID or revision invalid")
	}
	if len(r.ExpectedGenesis) > 44 || !orderBase58(r.ExpectedGenesis, false) {
		return semanticError("trust-root genesis invalid")
	}
	switch r.Role {
	case "CHAIN_RPC":
		if r.AssuranceKind != "OPERATOR_ACCEPTED_RPC" {
			return semanticError("trust-root assurance does not match role")
		}
	case "QUOTE_HTTP", "MARKET_HTTP", "SECURITY_HTTP":
		if r.AssuranceKind != "OPERATOR_ACCEPTED_HTTP" {
			return semanticError("trust-root assurance does not match role")
		}
	default:
		return semanticError("trust-root role invalid")
	}
	if !semanticTrustOrigin(r.HTTPSOrigin) {
		return semanticError("trust-root HTTPS origin invalid")
	}
	return nil
}

func (r ProviderTrustRootV2) canonicalValue() (semanticValue, error) {
	if err := r.Validate(); err != nil {
		return semanticValue{}, err
	}
	return semanticArray(semanticText(r.Version), semanticText(r.SourceID),
		semanticText(r.HTTPSOrigin), semanticText(r.ExpectedGenesis),
		semanticText(r.Role), semanticText(r.AssuranceKind),
		semanticText(strconv.FormatUint(r.AcceptanceRevision, 10))), nil
}

// CanonicalJSON emits the exact seven-field schema-v2 array, without normalizing
// its origin or source identifier. The returned bytes are independently owned.
func (r ProviderTrustRootV2) CanonicalJSON() ([]byte, error) {
	value, err := r.canonicalValue()
	if err != nil {
		return nil, err
	}
	return encodeSemantic(value)
}

// Digest binds the validated descriptor's contents; it grants no active trust.
func (r ProviderTrustRootV2) Digest() (string, error) {
	value, err := r.canonicalValue()
	if err != nil {
		return "", err
	}
	return semanticDigest("nerau/provider-trust-root/v2", value)
}

func (r ProviderTrustRootV2) MarshalJSON() ([]byte, error) { return r.CanonicalJSON() }

// UnmarshalJSON changes the receiver only after complete validation. For raw
// canonicality use ParseProviderTrustRootV2 on the original input: a standard
// enclosing JSON decoder may consume whitespace before calling this method.
func (r *ProviderTrustRootV2) UnmarshalJSON(data []byte) error {
	if r == nil {
		return semanticError("nil trust-root receiver")
	}
	parsed, err := ParseProviderTrustRootV2(data)
	if err != nil {
		return err
	}
	*r = parsed
	return nil
}

// ParseProviderTrustRootV2 requires the complete canonical array and exact field
// types. Objects, unknown/missing/extra fields and noncanonical raw bytes fail.
func ParseProviderTrustRootV2(data []byte) (ProviderTrustRootV2, error) {
	value, err := decodeSemantic(data)
	if err != nil {
		return ProviderTrustRootV2{}, err
	}
	if len(value.items) != 7 {
		return ProviderTrustRootV2{}, semanticError("trust-root array arity invalid")
	}
	for _, field := range value.items {
		if field.kind != semanticStringKind {
			return ProviderTrustRootV2{}, semanticError("trust-root field must be a string")
		}
	}
	revision, err := parseSemanticUint(value.items[6].text)
	if err != nil || revision == 0 {
		return ProviderTrustRootV2{}, semanticError("trust-root revision invalid")
	}
	r := ProviderTrustRootV2{Version: value.items[0].text, SourceID: value.items[1].text,
		HTTPSOrigin: value.items[2].text, ExpectedGenesis: value.items[3].text,
		Role: value.items[4].text, AssuranceKind: value.items[5].text,
		AcceptanceRevision: revision}
	if err := r.Validate(); err != nil {
		return ProviderTrustRootV2{}, err
	}
	return r, nil
}

// This is spelling validation only. No URL normalization, DNS, certificate,
// provider or HTTP checks occur, and an explicit port cannot bypass host rules.
func semanticTrustOrigin(origin string) bool {
	const prefix = "https://"
	if len(origin) > semanticMaxString || !strings.HasPrefix(origin, prefix) {
		return false
	}
	hostname, port, hasPort := strings.Cut(origin[len(prefix):], ":")
	if hasPort {
		n, err := parseSemanticUint(port)
		if err != nil || n == 0 || n == 443 || n > 65535 {
			return false
		}
	}
	if len(hostname) == 0 || len(hostname) > 253 {
		return false
	}
	labels := strings.Split(hostname, ".")
	hasLetter := false
	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for n := 0; n < len(label); n++ {
			b := label[n]
			if b >= 'a' && b <= 'z' {
				hasLetter = true
			} else if !(b >= '0' && b <= '9' || b == '-') {
				return false
			}
		}
	}
	if !hasLetter {
		return false
	}
	last := labels[len(labels)-1]
	if semanticDigits(last) {
		return false
	}
	if strings.HasPrefix(last, "0x") {
		// The empty suffix is deliberately number-like too: bare "0x" fails.
		allHex := true
		for n := 2; n < len(last); n++ {
			if semanticHex(last[n]) < 0 {
				allHex = false
				break
			}
		}
		if allHex {
			return false
		}
	}
	return true
}
