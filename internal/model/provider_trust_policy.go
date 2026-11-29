package model

import (
	"sort"
	"strconv"
	"strings"
)

// ProviderTrustPolicyV2 is a canonical descriptor, not an active trust store.
// Its digest grants no permission and authenticates no provider response.
type ProviderTrustPolicyV2 struct {
	Version            string
	Sources            []ProviderTrustPolicySourceV2
	AllowedMethods     []ProviderTrustPolicyMethodV2
	AllowedCommitments []string
	FinalityRule       string
	MaxResponseBytes   uint64
}

type ProviderTrustPolicySourceV2 struct {
	SourceID        string
	HTTPSOrigin     string
	ExpectedGenesis string
	TrustRootKind   string
	TrustRootDigest string
}

type ProviderTrustPolicyMethodV2 struct {
	SourceID   string
	MethodName string
}

func (p ProviderTrustPolicyV2) Validate() error {
	if p.Version != "2" || p.FinalityRule != "ACCEPTED_RPC_FINALIZED" ||
		p.MaxResponseBytes == 0 || p.MaxResponseBytes > 8*1024*1024 ||
		len(p.Sources) == 0 || len(p.Sources) > semanticMaxList ||
		len(p.AllowedMethods) > semanticMaxList || len(p.AllowedCommitments) > semanticMaxList {
		return semanticError("provider trust policy limits or rule invalid")
	}
	ids := make(map[string]ProviderTrustPolicySourceV2, len(p.Sources))
	for _, source := range p.Sources {
		if !orderID(source.SourceID, semanticMaxString) || !semanticTrustOrigin(source.HTTPSOrigin) ||
			len(source.ExpectedGenesis) > 44 || !orderBase58(source.ExpectedGenesis, false) ||
			!semanticHash(source.TrustRootDigest) {
			return semanticError("provider trust policy source invalid")
		}
		switch source.TrustRootKind {
		case "OPERATOR_ACCEPTED_RPC":
		case "OPERATOR_ACCEPTED_HTTP":
		default:
			return semanticError("provider trust policy root kind invalid")
		}
		if _, exists := ids[source.SourceID]; exists {
			return semanticError("provider trust policy source duplicated")
		}
		ids[source.SourceID] = source
	}
	methodKeys := make(map[string]struct{}, len(p.AllowedMethods))
	for _, method := range p.AllowedMethods {
		if _, exists := ids[method.SourceID]; !exists || !semanticMethodName(method.MethodName) {
			return semanticError("provider trust policy method invalid")
		}
		key := method.SourceID + "\x00" + method.MethodName
		if _, exists := methodKeys[key]; exists {
			return semanticError("provider trust policy method duplicated")
		}
		methodKeys[key] = struct{}{}
	}
	commitments := make(map[string]struct{}, len(p.AllowedCommitments))
	for _, commitment := range p.AllowedCommitments {
		switch commitment {
		case "processed", "confirmed", "finalized":
		default:
			return semanticError("provider trust policy commitment invalid")
		}
		if _, exists := commitments[commitment]; exists {
			return semanticError("provider trust policy commitment duplicated")
		}
		commitments[commitment] = struct{}{}
	}
	return nil
}

func semanticMethodName(method string) bool {
	if len(method) == 0 || len(method) > 128 || strings.TrimSpace(method) != method {
		return false
	}
	for i := 0; i < len(method); i++ {
		c := method[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}

func (p ProviderTrustPolicyV2) canonicalValue() (semanticValue, error) {
	if err := p.Validate(); err != nil {
		return semanticValue{}, err
	}
	sources := append([]ProviderTrustPolicySourceV2(nil), p.Sources...)
	sort.Slice(sources, func(i, j int) bool { return sources[i].SourceID < sources[j].SourceID })
	sourceValues := make([]semanticValue, len(sources))
	for i, source := range sources {
		sourceValues[i] = semanticArray(semanticText(source.SourceID), semanticText(source.HTTPSOrigin),
			semanticText(source.ExpectedGenesis), semanticText(source.TrustRootKind), semanticText(source.TrustRootDigest))
	}
	methods := append([]ProviderTrustPolicyMethodV2(nil), p.AllowedMethods...)
	sort.Slice(methods, func(i, j int) bool {
		if methods[i].SourceID == methods[j].SourceID {
			return methods[i].MethodName < methods[j].MethodName
		}
		return methods[i].SourceID < methods[j].SourceID
	})
	methodValues := make([]semanticValue, len(methods))
	for i, method := range methods {
		methodValues[i] = semanticArray(semanticText(method.SourceID), semanticText(method.MethodName))
	}
	commitments := append([]string(nil), p.AllowedCommitments...)
	sort.Strings(commitments)
	commitmentValues := make([]semanticValue, len(commitments))
	for i, commitment := range commitments {
		commitmentValues[i] = semanticText(commitment)
	}
	return semanticArray(semanticText(p.Version), semanticArray(sourceValues...),
		semanticArray(methodValues...), semanticArray(commitmentValues...),
		semanticText(p.FinalityRule), semanticText(strconv.FormatUint(p.MaxResponseBytes, 10))), nil
}

func (p ProviderTrustPolicyV2) CanonicalJSON() ([]byte, error) {
	value, err := p.canonicalValue()
	if err != nil {
		return nil, err
	}
	return encodeSemantic(value)
}

func (p ProviderTrustPolicyV2) Digest() (string, error) {
	value, err := p.canonicalValue()
	if err != nil {
		return "", err
	}
	return semanticDigest("nerau/provider-trust-policy/v2", value)
}

func (p ProviderTrustPolicyV2) MarshalJSON() ([]byte, error) { return p.CanonicalJSON() }

func (p *ProviderTrustPolicyV2) UnmarshalJSON(data []byte) error {
	if p == nil {
		return semanticError("nil provider trust policy receiver")
	}
	parsed, err := ParseProviderTrustPolicyV2(data)
	if err != nil {
		return err
	}
	*p = parsed
	return nil
}

func ParseProviderTrustPolicyV2(data []byte) (ProviderTrustPolicyV2, error) {
	value, err := decodeSemantic(data)
	if err != nil {
		return ProviderTrustPolicyV2{}, err
	}
	if value.kind != semanticArrayKind || len(value.items) != 6 ||
		value.items[0].kind != semanticStringKind || value.items[1].kind != semanticArrayKind ||
		value.items[2].kind != semanticArrayKind || value.items[3].kind != semanticArrayKind ||
		value.items[4].kind != semanticStringKind || value.items[5].kind != semanticStringKind {
		return ProviderTrustPolicyV2{}, semanticError("provider trust policy shape invalid")
	}
	policy := ProviderTrustPolicyV2{Version: value.items[0].text, FinalityRule: value.items[4].text}
	for _, item := range value.items[1].items {
		if item.kind != semanticArrayKind || len(item.items) != 5 {
			return ProviderTrustPolicyV2{}, semanticError("provider trust policy source shape invalid")
		}
		for _, field := range item.items {
			if field.kind != semanticStringKind {
				return ProviderTrustPolicyV2{}, semanticError("provider trust policy source type invalid")
			}
		}
		policy.Sources = append(policy.Sources, ProviderTrustPolicySourceV2{
			SourceID: item.items[0].text, HTTPSOrigin: item.items[1].text, ExpectedGenesis: item.items[2].text,
			TrustRootKind: item.items[3].text, TrustRootDigest: item.items[4].text,
		})
	}
	for _, item := range value.items[2].items {
		if item.kind != semanticArrayKind || len(item.items) != 2 ||
			item.items[0].kind != semanticStringKind || item.items[1].kind != semanticStringKind {
			return ProviderTrustPolicyV2{}, semanticError("provider trust policy method shape invalid")
		}
		policy.AllowedMethods = append(policy.AllowedMethods, ProviderTrustPolicyMethodV2{
			SourceID: item.items[0].text, MethodName: item.items[1].text,
		})
	}
	for _, item := range value.items[3].items {
		if item.kind != semanticStringKind {
			return ProviderTrustPolicyV2{}, semanticError("provider trust policy commitment type invalid")
		}
		policy.AllowedCommitments = append(policy.AllowedCommitments, item.text)
	}
	policy.MaxResponseBytes, err = parseSemanticUint(value.items[5].text)
	if err != nil {
		return ProviderTrustPolicyV2{}, err
	}
	if err := policy.Validate(); err != nil {
		return ProviderTrustPolicyV2{}, err
	}
	canonical, err := policy.CanonicalJSON()
	if err != nil || string(canonical) != string(data) {
		return ProviderTrustPolicyV2{}, semanticError("provider trust policy encoding is noncanonical")
	}
	return policy, nil
}
