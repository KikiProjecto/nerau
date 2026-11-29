package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
)

const nativePriceGolden = `["2","rpc-price-fixture","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","So11111111111111111111111111111111111111112","USD","150.25","1700000000000000"]`

func nativePriceFixture() NativePriceFactsV2 {
	return NativePriceFactsV2{
		Version: "2", SourceID: "rpc-price-fixture",
		GenesisHash: "4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM",
		NativeMint:  NativePriceFactsNativeMint, QuoteCurrency: "USD",
		USDPerSOLDecimal: "150.25", ObservedAtMicros: 1_700_000_000_000_000,
	}
}

func TestNativePriceFactsV2GoldenRoundTrip(t *testing.T) {
	facts := nativePriceFixture()
	data, err := facts.CanonicalJSON()
	digest, digestErr := facts.Digest()
	if err != nil || digestErr != nil || string(data) != nativePriceGolden || digest != "c0de13976c8eaf7e48ad89ec4028540661eab2d26285b21e3adb79fe2e33052e" {
		t.Fatalf("canonical native price facts: payload=%s digest=%s encodeErr=%v digestErr=%v", data, digest, err, digestErr)
	}
	parsed, err := ParseNativePriceFactsV2(data)
	if err != nil || parsed != facts {
		t.Fatalf("native price facts parse: %+v %v", parsed, err)
	}
	encoded, err := json.Marshal(facts)
	if err != nil || !bytes.Equal(encoded, data) {
		t.Fatalf("native price facts marshal: %s %v", encoded, err)
	}
	var restored NativePriceFactsV2
	if err := json.Unmarshal(data, &restored); err != nil || restored != facts {
		t.Fatalf("native price facts unmarshal: %+v %v", restored, err)
	}
	data[0] = 'x'
	if canonical, err := facts.CanonicalJSON(); err != nil || string(canonical) != nativePriceGolden {
		t.Fatalf("canonical bytes alias caller buffer: %s %v", canonical, err)
	}
}

func TestNativePriceFactsV2ValidationAndBoundaries(t *testing.T) {
	for name, edit := range map[string]func(*NativePriceFactsV2){
		"version":                  func(f *NativePriceFactsV2) { f.Version = "3" },
		"source id":                func(f *NativePriceFactsV2) { f.SourceID = "bad source" },
		"oversized source id":      func(f *NativePriceFactsV2) { f.SourceID = strings.Repeat("s", semanticMaxString+1) },
		"genesis":                  func(f *NativePriceFactsV2) { f.GenesisHash = "not-a-public-key" },
		"mint":                     func(f *NativePriceFactsV2) { f.NativeMint = "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA" },
		"quote currency":           func(f *NativePriceFactsV2) { f.QuoteCurrency = "SOL" },
		"unknown currency":         func(f *NativePriceFactsV2) { f.QuoteCurrency = "UNKNOWN" },
		"zero price":               func(f *NativePriceFactsV2) { f.USDPerSOLDecimal = "0" },
		"negative price":           func(f *NativePriceFactsV2) { f.USDPerSOLDecimal = "-1" },
		"exponent price":           func(f *NativePriceFactsV2) { f.USDPerSOLDecimal = "1e2" },
		"leading zero price":       func(f *NativePriceFactsV2) { f.USDPerSOLDecimal = "01" },
		"trailing fractional zero": func(f *NativePriceFactsV2) { f.USDPerSOLDecimal = "1.20" },
		"oversized price":          func(f *NativePriceFactsV2) { f.USDPerSOLDecimal = strings.Repeat("9", semanticMaxString+1) },
		"missing observation time": func(f *NativePriceFactsV2) { f.ObservedAtMicros = 0 },
	} {
		t.Run(name, func(t *testing.T) {
			facts := nativePriceFixture()
			edit(&facts)
			if err := facts.Validate(); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("invalid native price facts validated: %v", err)
			}
			if data, err := facts.CanonicalJSON(); !errors.Is(err, ErrUnavailable) || len(data) != 0 {
				t.Fatalf("invalid native price facts encoded: %q %v", data, err)
			}
			if digest, err := facts.Digest(); !errors.Is(err, ErrUnavailable) || digest != "" {
				t.Fatalf("invalid native price facts digested: %q %v", digest, err)
			}
		})
	}

	for _, price := range []string{"0.000000001", "1", strings.Repeat("9", semanticMaxString)} {
		facts := nativePriceFixture()
		facts.USDPerSOLDecimal = price
		if err := facts.Validate(); err != nil {
			t.Fatalf("valid decimal boundary %q rejected: %v", price, err)
		}
	}
	for _, observedAt := range []uint64{1, ^uint64(0)} {
		facts := nativePriceFixture()
		facts.ObservedAtMicros = observedAt
		data, err := facts.CanonicalJSON()
		if err != nil {
			t.Fatalf("observation time boundary %d rejected: %v", observedAt, err)
		}
		parsed, err := ParseNativePriceFactsV2(data)
		if err != nil || parsed != facts {
			t.Fatalf("observation time boundary %d failed round-trip: %+v %v", observedAt, parsed, err)
		}
	}
}

func TestNativePriceFactsV2StrictParserAndAtomicUnmarshal(t *testing.T) {
	good, err := nativePriceFixture().CanonicalJSON()
	if err != nil {
		t.Fatal(err)
	}
	bad := []string{
		`null`, `{}`, `[]`, string(good) + " ", " " + string(good),
		strings.Replace(string(good), `"2"`, `2`, 1),
		strings.Replace(string(good), `"2"`, `"\u0032"`, 1),
		strings.Replace(string(good), `"USD"`, `"UNKNOWN"`, 1),
		strings.Replace(string(good), `"150.25"`, `150.25`, 1),
		strings.Replace(string(good), `"150.25"`, `"0"`, 1),
		strings.Replace(string(good), `"150.25"`, `"1e2"`, 1),
		strings.Replace(string(good), `"1700000000000000"`, `"18446744073709551616"`, 1),
		strings.Replace(string(good), `"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","So11111111111111111111111111111111111111112"`, `"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM"`, 1),
		strings.Replace(string(good), `"USD","150.25"`, `"USD","150.25","extra"`, 1),
	}
	for i, raw := range bad {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			parsed, err := ParseNativePriceFactsV2([]byte(raw))
			if !errors.Is(err, ErrUnavailable) || parsed.Version != "" {
				t.Fatalf("invalid native price facts accepted: %s -> %+v %v", raw, parsed, err)
			}
			prior := nativePriceFixture()
			if err := prior.UnmarshalJSON([]byte(raw)); !errors.Is(err, ErrUnavailable) || prior != nativePriceFixture() {
				t.Fatalf("failed decode mutated receiver: %+v %v", prior, err)
			}
		})
	}
	var nilReceiver *NativePriceFactsV2
	if err := nilReceiver.UnmarshalJSON(good); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("nil receiver accepted: %v", err)
	}
}
