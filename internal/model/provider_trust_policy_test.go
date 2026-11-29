package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
)

const providerTrustPolicyGolden = `["2",[["http-fixture","https://index.example.test","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","OPERATOR_ACCEPTED_HTTP","18636b887fa5f328e88756b8da6002f16275b1d7ac130f6525f233c2c3d5ca4b"],["rpc-fixture","https://rpc.example.test","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","OPERATOR_ACCEPTED_RPC","64c7ce541c31825f810667657c419227602a7a71a16eeb3d7c2946fb50686263"]],[["http-fixture","token-pools"],["rpc-fixture","getTransaction"]],["confirmed","finalized"],"ACCEPTED_RPC_FINALIZED","1048576"]`

func providerTrustPolicyFixture() ProviderTrustPolicyV2 {
	return ProviderTrustPolicyV2{
		Version: "2",
		Sources: []ProviderTrustPolicySourceV2{
			{SourceID: "rpc-fixture", HTTPSOrigin: "https://rpc.example.test", ExpectedGenesis: "4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM", TrustRootKind: "OPERATOR_ACCEPTED_RPC", TrustRootDigest: "64c7ce541c31825f810667657c419227602a7a71a16eeb3d7c2946fb50686263"},
			{SourceID: "http-fixture", HTTPSOrigin: "https://index.example.test", ExpectedGenesis: "4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM", TrustRootKind: "OPERATOR_ACCEPTED_HTTP", TrustRootDigest: "18636b887fa5f328e88756b8da6002f16275b1d7ac130f6525f233c2c3d5ca4b"},
		},
		AllowedMethods: []ProviderTrustPolicyMethodV2{
			{SourceID: "rpc-fixture", MethodName: "getTransaction"},
			{SourceID: "http-fixture", MethodName: "token-pools"},
		},
		AllowedCommitments: []string{"finalized", "confirmed"},
		FinalityRule:       "ACCEPTED_RPC_FINALIZED", MaxResponseBytes: 1048576,
	}
}

func TestProviderTrustPolicyV2GoldenRoundTrip(t *testing.T) {
	policy := providerTrustPolicyFixture()
	data, err := policy.CanonicalJSON()
	if err != nil || string(data) != providerTrustPolicyGolden {
		t.Fatalf("policy canonical bytes: %s %v", data, err)
	}
	digest, err := policy.Digest()
	if err != nil || digest != "11606606c5f86a3acde7b9152c09661ef6d5e1d3c72789f24438e6fa9715629a" {
		t.Fatalf("policy digest: %s %v", digest, err)
	}
	parsed, err := ParseProviderTrustPolicyV2(data)
	if err != nil || string(mustPolicyJSON(t, parsed)) != string(data) {
		t.Fatalf("policy parse: %+v %v", parsed, err)
	}
	encoded, err := json.Marshal(policy)
	if err != nil || !bytes.Equal(encoded, data) {
		t.Fatalf("policy marshal: %s %v", encoded, err)
	}
	var restored ProviderTrustPolicyV2
	if err := json.Unmarshal(data, &restored); err != nil || string(mustPolicyJSON(t, restored)) != string(data) {
		t.Fatalf("policy unmarshal: %+v %v", restored, err)
	}
	data[0] = 'x'
	if fresh, err := policy.CanonicalJSON(); err != nil || string(fresh) != providerTrustPolicyGolden {
		t.Fatalf("policy bytes alias caller buffer: %s %v", fresh, err)
	}
}

func TestProviderTrustPolicyV2CanonicalOrderingAndDenyAll(t *testing.T) {
	policy := providerTrustPolicyFixture()
	canonical, err := policy.CanonicalJSON()
	if err != nil {
		t.Fatal(err)
	}
	policy.Sources[0], policy.Sources[1] = policy.Sources[1], policy.Sources[0]
	policy.AllowedMethods[0], policy.AllowedMethods[1] = policy.AllowedMethods[1], policy.AllowedMethods[0]
	policy.AllowedCommitments[0], policy.AllowedCommitments[1] = policy.AllowedCommitments[1], policy.AllowedCommitments[0]
	reordered, err := policy.CanonicalJSON()
	if err != nil || !bytes.Equal(canonical, reordered) {
		t.Fatalf("unordered sets changed canonical bytes: %s %v", reordered, err)
	}
	policy.AllowedMethods = nil
	policy.AllowedCommitments = nil
	if _, err := policy.CanonicalJSON(); err != nil {
		t.Fatalf("empty allowlists must represent deny-all: %v", err)
	}
}

func TestProviderTrustPolicyV2RejectsInvalidValues(t *testing.T) {
	for name, edit := range map[string]func(*ProviderTrustPolicyV2){
		"version":                  func(p *ProviderTrustPolicyV2) { p.Version = "3" },
		"finality":                 func(p *ProviderTrustPolicyV2) { p.FinalityRule = "CONFIRMED" },
		"zero response limit":      func(p *ProviderTrustPolicyV2) { p.MaxResponseBytes = 0 },
		"response limit too large": func(p *ProviderTrustPolicyV2) { p.MaxResponseBytes = 8*1024*1024 + 1 },
		"duplicate source":         func(p *ProviderTrustPolicyV2) { p.Sources[1].SourceID = p.Sources[0].SourceID },
		"bad origin":               func(p *ProviderTrustPolicyV2) { p.Sources[0].HTTPSOrigin = "http://rpc.example.test" },
		"bad genesis":              func(p *ProviderTrustPolicyV2) { p.Sources[0].ExpectedGenesis = "bad" },
		"bad root kind":            func(p *ProviderTrustPolicyV2) { p.Sources[0].TrustRootKind = "IMPERSONATED" },
		"bad root digest":          func(p *ProviderTrustPolicyV2) { p.Sources[0].TrustRootDigest = strings.Repeat("A", 64) },
		"unknown method source":    func(p *ProviderTrustPolicyV2) { p.AllowedMethods[0].SourceID = "missing" },
		"method whitespace":        func(p *ProviderTrustPolicyV2) { p.AllowedMethods[0].MethodName = " getTransaction" },
		"method unicode":           func(p *ProviderTrustPolicyV2) { p.AllowedMethods[0].MethodName = "méthod" },
		"duplicate method":         func(p *ProviderTrustPolicyV2) { p.AllowedMethods[1] = p.AllowedMethods[0] },
		"unknown commitment":       func(p *ProviderTrustPolicyV2) { p.AllowedCommitments[0] = "safe" },
		"duplicate commitment":     func(p *ProviderTrustPolicyV2) { p.AllowedCommitments[0] = p.AllowedCommitments[1] },
	} {
		t.Run(name, func(t *testing.T) {
			policy := providerTrustPolicyFixture()
			edit(&policy)
			if err := policy.Validate(); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("invalid policy validated: %v", err)
			}
			if data, err := policy.CanonicalJSON(); !errors.Is(err, ErrUnavailable) || len(data) != 0 {
				t.Fatalf("invalid policy encoded: %q %v", data, err)
			}
			if digest, err := policy.Digest(); !errors.Is(err, ErrUnavailable) || digest != "" {
				t.Fatalf("invalid policy digested: %q %v", digest, err)
			}
		})
	}
	tooMany := providerTrustPolicyFixture()
	tooMany.MaxResponseBytes = math.MaxUint64
	if err := tooMany.Validate(); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("oversized response budget validated: %v", err)
	}
}

func TestProviderTrustPolicyV2StrictParserAndAtomicReceiver(t *testing.T) {
	good, err := providerTrustPolicyFixture().CanonicalJSON()
	if err != nil {
		t.Fatal(err)
	}
	bad := []string{
		`null`, `{}`, `[]`, string(good) + " ", " " + string(good),
		strings.Replace(string(good), `"2"`, `2`, 1),
		strings.Replace(string(good), `"2"`, `"\u0032"`, 1),
		strings.Replace(string(good), `,"1048576"]`, `,1048576]`, 1),
		strings.Replace(string(good), `,"1048576"]`, `,"18446744073709551616"]`, 1),
		strings.Replace(string(good), `"ACCEPTED_RPC_FINALIZED"`, `"UNTRUSTED_PAYLOAD"`, 1),
	}
	for _, raw := range bad {
		got, err := ParseProviderTrustPolicyV2([]byte(raw))
		if !errors.Is(err, ErrUnavailable) || got.Version != "" {
			t.Fatalf("invalid policy accepted: %+v %v", got, err)
		}
		prior := providerTrustPolicyFixture()
		if err := prior.UnmarshalJSON([]byte(raw)); !errors.Is(err, ErrUnavailable) || prior.Version != "2" {
			t.Fatalf("failed decode changed receiver: %+v %v", prior, err)
		}
	}
	var absent *ProviderTrustPolicyV2
	if err := absent.UnmarshalJSON(good); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("nil receiver accepted: %v", err)
	}
}

func TestProviderTrustPolicyV2ErrorsDoNotEchoUntrustedData(t *testing.T) {
	marker := "UNTRUSTED_PAYLOAD_DO_NOT_ECHO"
	policy := providerTrustPolicyFixture()
	policy.Sources[0].SourceID = marker
	for _, err := range []error{policy.Validate(), func() error { _, e := policy.CanonicalJSON(); return e }(), func() error { _, e := policy.Digest(); return e }()} {
		if !errors.Is(err, ErrUnavailable) || strings.Contains(err.Error(), marker) {
			t.Fatalf("untrusted input leaked: %v", err)
		}
	}
}

func mustPolicyJSON(t *testing.T, policy ProviderTrustPolicyV2) []byte {
	t.Helper()
	data, err := policy.CanonicalJSON()
	if err != nil {
		t.Fatal(err)
	}
	return data
}
