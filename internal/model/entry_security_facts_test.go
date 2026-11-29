package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
)

const entrySecurityGolden = `["2","security-fixture","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","So11111111111111111111111111111111111111112",false,true,true,"12.5","1700000000000000"]`

func entrySecurityFixture() EntrySecurityFactsV2 {
	return EntrySecurityFactsV2{
		Version: "2", SourceID: "security-fixture",
		GenesisHash: "4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM",
		TokenMint:   NativePriceFactsNativeMint, Honeypot: false,
		MintRevoked: true, FreezeRevoked: true, Top10PctDecimal: "12.5",
		ObservedAtMicros: 1_700_000_000_000_000,
	}
}

func TestEntrySecurityFactsV2GoldenRoundTrip(t *testing.T) {
	facts := entrySecurityFixture()
	data, err := facts.CanonicalJSON()
	digest, digestErr := facts.Digest()
	if err != nil || digestErr != nil || string(data) != entrySecurityGolden || digest != "32a9247200faf0727ac010e987773aa7887ec4f6611b9db7e287c63c754a28c5" {
		t.Fatalf("canonical entry security facts: payload=%s digest=%s encodeErr=%v digestErr=%v", data, digest, err, digestErr)
	}
	parsed, err := ParseEntrySecurityFactsV2(data)
	if err != nil || parsed != facts {
		t.Fatalf("entry security facts parse: %+v %v", parsed, err)
	}
	encoded, err := json.Marshal(facts)
	if err != nil || !bytes.Equal(encoded, data) {
		t.Fatalf("entry security facts marshal: %s %v", encoded, err)
	}
	var restored EntrySecurityFactsV2
	if err := json.Unmarshal(data, &restored); err != nil || restored != facts {
		t.Fatalf("entry security facts unmarshal: %+v %v", restored, err)
	}
	data[0] = 'x'
	if canonical, err := facts.CanonicalJSON(); err != nil || string(canonical) != entrySecurityGolden {
		t.Fatalf("canonical bytes alias caller buffer: %s %v", canonical, err)
	}
}

func TestEntrySecurityFactsV2ValidationAndBoundaries(t *testing.T) {
	for name, edit := range map[string]func(*EntrySecurityFactsV2){
		"version":                  func(f *EntrySecurityFactsV2) { f.Version = "3" },
		"source id":                func(f *EntrySecurityFactsV2) { f.SourceID = "bad source" },
		"oversized source id":      func(f *EntrySecurityFactsV2) { f.SourceID = strings.Repeat("s", semanticMaxString+1) },
		"genesis":                  func(f *EntrySecurityFactsV2) { f.GenesisHash = "not-a-public-key" },
		"token mint":               func(f *EntrySecurityFactsV2) { f.TokenMint = "not-a-public-key" },
		"negative percentage":      func(f *EntrySecurityFactsV2) { f.Top10PctDecimal = "-1" },
		"percentage above 100":     func(f *EntrySecurityFactsV2) { f.Top10PctDecimal = "100.0001" },
		"exponent percentage":      func(f *EntrySecurityFactsV2) { f.Top10PctDecimal = "1e1" },
		"leading zero percentage":  func(f *EntrySecurityFactsV2) { f.Top10PctDecimal = "01" },
		"trailing fractional zero": func(f *EntrySecurityFactsV2) { f.Top10PctDecimal = "12.50" },
		"oversized percentage":     func(f *EntrySecurityFactsV2) { f.Top10PctDecimal = strings.Repeat("9", semanticMaxString+1) },
		"missing observation time": func(f *EntrySecurityFactsV2) { f.ObservedAtMicros = 0 },
	} {
		t.Run(name, func(t *testing.T) {
			facts := entrySecurityFixture()
			edit(&facts)
			if err := facts.Validate(); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("invalid entry security facts validated: %v", err)
			}
			if data, err := facts.CanonicalJSON(); !errors.Is(err, ErrUnavailable) || len(data) != 0 {
				t.Fatalf("invalid entry security facts encoded: %q %v", data, err)
			}
			if digest, err := facts.Digest(); !errors.Is(err, ErrUnavailable) || digest != "" {
				t.Fatalf("invalid entry security facts digested: %q %v", digest, err)
			}
		})
	}

	for _, pct := range []string{"0", "0.000001", "100"} {
		facts := entrySecurityFixture()
		facts.Top10PctDecimal = pct
		if err := facts.Validate(); err != nil {
			t.Fatalf("valid percentage boundary %q rejected: %v", pct, err)
		}
	}
	for _, observedAt := range []uint64{1, ^uint64(0)} {
		facts := entrySecurityFixture()
		facts.ObservedAtMicros = observedAt
		data, err := facts.CanonicalJSON()
		if err != nil {
			t.Fatalf("observation time boundary %d rejected: %v", observedAt, err)
		}
		parsed, err := ParseEntrySecurityFactsV2(data)
		if err != nil || parsed != facts {
			t.Fatalf("observation time boundary %d failed round-trip: %+v %v", observedAt, parsed, err)
		}
	}
}

func TestEntrySecurityFactsV2StrictParserAndAtomicUnmarshal(t *testing.T) {
	good, err := entrySecurityFixture().CanonicalJSON()
	if err != nil {
		t.Fatal(err)
	}
	bad := []string{
		`null`, `{}`, `[]`, string(good) + " ", " " + string(good),
		strings.Replace(string(good), `"2"`, `2`, 1),
		strings.Replace(string(good), `"2"`, `"\u0032"`, 1),
		strings.Replace(string(good), `false`, `"false"`, 1),
		strings.Replace(string(good), `"12.5"`, `12.5`, 1),
		strings.Replace(string(good), `"12.5"`, `"100.0001"`, 1),
		strings.Replace(string(good), `"1700000000000000"`, `"18446744073709551616"`, 1),
		strings.Replace(string(good), `"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","So11111111111111111111111111111111111111112"`, `"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM"`, 1),
		strings.Replace(string(good), `true,true,"12.5"`, `true,"true","12.5"`, 1),
	}
	for i, raw := range bad {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			parsed, err := ParseEntrySecurityFactsV2([]byte(raw))
			if !errors.Is(err, ErrUnavailable) || parsed.Version != "" {
				t.Fatalf("invalid entry security facts accepted: %s -> %+v %v", raw, parsed, err)
			}
			prior := entrySecurityFixture()
			if err := prior.UnmarshalJSON([]byte(raw)); !errors.Is(err, ErrUnavailable) || prior != entrySecurityFixture() {
				t.Fatalf("failed decode mutated receiver: %+v %v", prior, err)
			}
		})
	}
	var nilReceiver *EntrySecurityFactsV2
	if err := nilReceiver.UnmarshalJSON(good); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("nil receiver accepted: %v", err)
	}
}
