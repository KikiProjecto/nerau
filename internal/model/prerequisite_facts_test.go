package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"strings"
	"testing"
)

const (
	prerequisiteChainGolden = `["2","rpc-fixture","CHAIN_RPC","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM",[true,"finalized"],[true,"0"],[true,"0"],"0","ACCOUNT","aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"]`
	prerequisiteHTTPGolden  = `["2","index-fixture","HTTP","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM",[false],[false],[false],"18446744073709551615","NATIVE_PRICE","bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"]`
)

func prerequisiteChainFixture() PrerequisiteFactsV2 {
	commitment := "finalized"
	requested, returned := uint64(0), uint64(0)
	return PrerequisiteFactsV2{
		Version: "2", SourceID: "rpc-fixture", RequestKind: PrerequisiteRequestChainRPC,
		GenesisHash:         "4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM",
		RequestedCommitment: &commitment, RequestedMinContextSlot: &requested,
		ReturnedContextSlot: &returned, RetrievedAtMicros: 0,
		FactsKind: PrerequisiteFactsAccount, FactsDigest: strings.Repeat("a", 64),
	}
}

func prerequisiteHTTPFixture() PrerequisiteFactsV2 {
	return PrerequisiteFactsV2{
		Version: "2", SourceID: "index-fixture", RequestKind: PrerequisiteRequestHTTP,
		GenesisHash:       "4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM",
		RetrievedAtMicros: math.MaxUint64, FactsKind: PrerequisiteFactsNativePrice,
		FactsDigest: strings.Repeat("b", 64),
	}
}

func TestPrerequisiteFactsV2GoldenRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name    string
		facts   PrerequisiteFactsV2
		payload string
		digest  string
	}{
		{"chain zero slots explicitly present", prerequisiteChainFixture(), prerequisiteChainGolden, "da7f60822897aa20a3cb19cc578d0e99738a64aed6041493f4de1230ddad7e31"},
		{"HTTP context options absent", prerequisiteHTTPFixture(), prerequisiteHTTPGolden, "2667c93887b1c713eafdaccab6e558561bae22dbfb3e20f2b49b47feece439d4"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := tc.facts.CanonicalJSON()
			digest, digestErr := tc.facts.Digest()
			if err != nil || digestErr != nil || string(data) != tc.payload || digest != tc.digest {
				t.Fatalf("canonical prerequisite facts: payload=%s digest=%s encodeErr=%v digestErr=%v", data, digest, err, digestErr)
			}
			parsed, err := ParsePrerequisiteFactsV2(data)
			if err != nil || !prerequisiteFactsEqual(parsed, tc.facts) {
				t.Fatalf("prerequisite facts parse: %+v %v", parsed, err)
			}
			encoded, err := json.Marshal(tc.facts)
			if err != nil || !bytes.Equal(encoded, data) {
				t.Fatalf("prerequisite facts marshal: %s %v", encoded, err)
			}
			var restored PrerequisiteFactsV2
			if err := json.Unmarshal(data, &restored); err != nil || !prerequisiteFactsEqual(restored, tc.facts) {
				t.Fatalf("prerequisite facts unmarshal: %+v %v", restored, err)
			}
			data[0] = 'x'
			if fresh, err := tc.facts.CanonicalJSON(); err != nil || string(fresh) != tc.payload {
				t.Fatalf("canonical bytes alias caller buffer: %s %v", fresh, err)
			}
		})
	}
}

func TestPrerequisiteFactsV2ContextRulesAndBoundaries(t *testing.T) {
	chain := prerequisiteChainFixture()
	if err := chain.Validate(); err != nil {
		t.Fatalf("explicit zero chain context rejected: %v", err)
	}
	for name, edit := range map[string]func(*PrerequisiteFactsV2){
		"missing commitment":     func(f *PrerequisiteFactsV2) { f.RequestedCommitment = nil },
		"missing requested slot": func(f *PrerequisiteFactsV2) { f.RequestedMinContextSlot = nil },
		"missing returned slot":  func(f *PrerequisiteFactsV2) { f.ReturnedContextSlot = nil },
		"returned slot below floor": func(f *PrerequisiteFactsV2) {
			value := uint64(0)
			f.RequestedMinContextSlot = &value
			value2 := uint64(0)
			f.ReturnedContextSlot = &value2
			floor := uint64(1)
			f.RequestedMinContextSlot = &floor
		},
		"bad commitment": func(f *PrerequisiteFactsV2) { value := "safe"; f.RequestedCommitment = &value },
	} {
		t.Run(name, func(t *testing.T) {
			facts := prerequisiteChainFixture()
			edit(&facts)
			if err := facts.Validate(); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("invalid chain context validated: %v", err)
			}
		})
	}
	http := prerequisiteHTTPFixture()
	if err := http.Validate(); err != nil {
		t.Fatalf("HTTP fact without chain context rejected: %v", err)
	}
	for name, edit := range map[string]func(*PrerequisiteFactsV2){
		"HTTP commitment fabricated":     func(f *PrerequisiteFactsV2) { value := "finalized"; f.RequestedCommitment = &value },
		"HTTP requested slot fabricated": func(f *PrerequisiteFactsV2) { value := uint64(0); f.RequestedMinContextSlot = &value },
		"HTTP returned slot fabricated":  func(f *PrerequisiteFactsV2) { value := uint64(0); f.ReturnedContextSlot = &value },
	} {
		t.Run(name, func(t *testing.T) {
			facts := prerequisiteHTTPFixture()
			edit(&facts)
			if err := facts.Validate(); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("fabricated HTTP context validated: %v", err)
			}
		})
	}
	chain.RequestedMinContextSlot = u64ptr(math.MaxUint64)
	chain.ReturnedContextSlot = u64ptr(math.MaxUint64)
	chain.RetrievedAtMicros = math.MaxUint64
	data, err := chain.CanonicalJSON()
	if err != nil {
		t.Fatalf("uint64 maximum boundaries rejected: %v", err)
	}
	parsed, err := ParsePrerequisiteFactsV2(data)
	if err != nil || !prerequisiteFactsEqual(parsed, chain) {
		t.Fatalf("uint64 maximum boundaries failed round-trip: %+v %v", parsed, err)
	}
}

func TestPrerequisiteFactsV2RejectsMalformedAndUnknownValues(t *testing.T) {
	for name, edit := range map[string]func(*PrerequisiteFactsV2){
		"version":          func(f *PrerequisiteFactsV2) { f.Version = "3" },
		"source id":        func(f *PrerequisiteFactsV2) { f.SourceID = "bad source" },
		"request kind":     func(f *PrerequisiteFactsV2) { f.RequestKind = "UNKNOWN" },
		"genesis":          func(f *PrerequisiteFactsV2) { f.GenesisHash = "unknown" },
		"facts kind":       func(f *PrerequisiteFactsV2) { f.FactsKind = "UNKNOWN" },
		"uppercase digest": func(f *PrerequisiteFactsV2) { f.FactsDigest = strings.Repeat("A", 64) },
	} {
		t.Run(name, func(t *testing.T) {
			facts := prerequisiteChainFixture()
			edit(&facts)
			if err := facts.Validate(); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("invalid prerequisite facts validated: %v", err)
			}
			if data, err := facts.CanonicalJSON(); !errors.Is(err, ErrUnavailable) || len(data) != 0 {
				t.Fatalf("invalid prerequisite facts encoded: %q %v", data, err)
			}
			if digest, err := facts.Digest(); !errors.Is(err, ErrUnavailable) || digest != "" {
				t.Fatalf("invalid prerequisite facts digested: %q %v", digest, err)
			}
		})
	}
}

func TestPrerequisiteFactsV2StrictParserAndAtomicReceiver(t *testing.T) {
	good, err := prerequisiteChainFixture().CanonicalJSON()
	if err != nil {
		t.Fatal(err)
	}
	bad := []string{
		`null`, `{}`, `[]`, string(good) + " ", " " + string(good),
		strings.Replace(string(good), `"2"`, `2`, 1),
		strings.Replace(string(good), `"2"`, `"\u0032"`, 1),
		strings.Replace(string(good), `[true,"finalized"]`, `[true]`, 1),
		strings.Replace(string(good), `[true,"finalized"]`, `[false]`, 1),
		strings.Replace(string(good), `[true,"finalized"]`, `[true,"processed","extra"]`, 1),
		strings.Replace(string(good), `[true,"0"]`, `[true,0]`, 1),
		strings.Replace(string(good), `"ACCOUNT"`, `"UNKNOWN"`, 1),
		strings.Replace(string(good), `[true,"0"],[true,"0"]`, `[false],[true,"0"]`, 1),
		strings.Replace(string(good), `[true,"0"],[true,"0"]`, `[true,"0"],[false]`, 1),
		strings.Replace(string(good), `[true,"0"],[true,"0"]`, `[true,"1"],[true,"0"]`, 1),
		strings.Replace(string(good), `[true,"0"]`, `[true,"18446744073709551616"]`, 1),
	}
	for i, raw := range bad {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			parsed, err := ParsePrerequisiteFactsV2([]byte(raw))
			if !errors.Is(err, ErrUnavailable) || parsed.Version != "" {
				t.Fatalf("invalid prerequisite facts accepted: %s -> %+v %v", raw, parsed, err)
			}
			prior := prerequisiteChainFixture()
			if err := prior.UnmarshalJSON([]byte(raw)); !errors.Is(err, ErrUnavailable) || !prerequisiteFactsEqual(prior, prerequisiteChainFixture()) {
				t.Fatalf("failed decode mutated receiver: %+v %v", prior, err)
			}
		})
	}
	var nilReceiver *PrerequisiteFactsV2
	if err := nilReceiver.UnmarshalJSON(good); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("nil receiver accepted: %v", err)
	}
}

func prerequisiteFactsEqual(a, b PrerequisiteFactsV2) bool {
	if a.Version != b.Version || a.SourceID != b.SourceID || a.RequestKind != b.RequestKind ||
		a.GenesisHash != b.GenesisHash || a.RetrievedAtMicros != b.RetrievedAtMicros ||
		a.FactsKind != b.FactsKind || a.FactsDigest != b.FactsDigest {
		return false
	}
	return stringOptionEqual(a.RequestedCommitment, b.RequestedCommitment) &&
		u64OptionEqual(a.RequestedMinContextSlot, b.RequestedMinContextSlot) &&
		u64OptionEqual(a.ReturnedContextSlot, b.ReturnedContextSlot)
}

func stringOptionEqual(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func u64OptionEqual(a, b *uint64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func u64ptr(value uint64) *uint64 { return &value }
