package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
)

const (
	projectionAbsentGolden  = `["2","6",[false],[false]]`
	projectionPresentGolden = `["2","9",[true,["0.000000001","0","aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"]],[true,[false,true,true,"100","bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"]]]`
)

func projectionFixture() ProjectionV2 {
	return ProjectionV2{
		Version: "2", TokenDecimals: 9,
		USDObservation: &ProjectionUSDObservationV2{
			USDPerSOLDecimal: "0.000000001", ObservedAtMicros: 0,
			PrerequisiteFactsDigest: strings.Repeat("a", 64),
		},
		EntrySecurityObservation: &ProjectionEntrySecurityObservationV2{
			Honeypot: false, MintRevoked: true, FreezeRevoked: true,
			Top10PctDecimal: "100", PrerequisiteFactsDigest: strings.Repeat("b", 64),
		},
	}
}

func TestProjectionV2IndependentGoldensAndRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name       string
		projection ProjectionV2
		payload    string
		digest     string
	}{
		{"absent observations", ProjectionV2{Version: "2", TokenDecimals: 6}, projectionAbsentGolden, "efaf9f680aaacb02ad2c647861ea4d1c8c52da6de50a004a000df6decc3189f4"},
		{"present observations", projectionFixture(), projectionPresentGolden, "630f1f23cd62920056a4a1e05cdcaba37370084ee8d1483e385402449630cfb3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := tc.projection.CanonicalJSON()
			if err != nil || string(data) != tc.payload {
				t.Fatalf("canonical projection: %s %v", data, err)
			}
			if digest, err := tc.projection.Digest(); err != nil || digest != tc.digest {
				t.Fatalf("projection digest: %s %v", digest, err)
			}
			parsed, err := ParseProjectionV2(data)
			if err != nil || !projectionEqual(parsed, tc.projection) {
				t.Fatalf("projection parse: %+v %v", parsed, err)
			}
			encoded, err := json.Marshal(tc.projection)
			if err != nil || !bytes.Equal(encoded, data) {
				t.Fatalf("projection marshal: %s %v", encoded, err)
			}
			var restored ProjectionV2
			if err := json.Unmarshal(data, &restored); err != nil || !projectionEqual(restored, tc.projection) {
				t.Fatalf("projection unmarshal: %+v %v", restored, err)
			}
			data[0] = 'x'
			if fresh, err := tc.projection.CanonicalJSON(); err != nil || string(fresh) != tc.payload {
				t.Fatalf("canonical bytes alias caller buffer: %s %v", fresh, err)
			}
		})
	}
}

func TestProjectionV2ExactDecimalBoundaries(t *testing.T) {
	for _, pct := range []string{"0", "0.01", "100"} {
		projection := ProjectionV2{Version: "2", EntrySecurityObservation: &ProjectionEntrySecurityObservationV2{
			Top10PctDecimal: pct, PrerequisiteFactsDigest: strings.Repeat("c", 64),
		}}
		if err := projection.Validate(); err != nil {
			t.Fatalf("valid percentage %s rejected: %v", pct, err)
		}
	}
	for _, price := range []string{"0.000000001", strings.Repeat("9", 4096)} {
		projection := ProjectionV2{Version: "2", USDObservation: &ProjectionUSDObservationV2{
			USDPerSOLDecimal: price, PrerequisiteFactsDigest: strings.Repeat("d", 64),
		}}
		if err := projection.Validate(); err != nil {
			t.Fatalf("valid positive USD price rejected: %s: %v", price[:min(20, len(price))], err)
		}
	}
	for _, pct := range []string{"-1", "100.1", "101", "01", "0.0", "1.00", "1e2", ""} {
		projection := ProjectionV2{Version: "2", EntrySecurityObservation: &ProjectionEntrySecurityObservationV2{
			Top10PctDecimal: pct, PrerequisiteFactsDigest: strings.Repeat("e", 64),
		}}
		if err := projection.Validate(); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("invalid top10 percentage %q accepted: %v", pct, err)
		}
	}
	for _, price := range []string{"0", "-1", "+1", "01", "1.0", "1e2", "1/2", "NaN", "Inf", strings.Repeat("9", 4097)} {
		projection := ProjectionV2{Version: "2", USDObservation: &ProjectionUSDObservationV2{
			USDPerSOLDecimal: price, PrerequisiteFactsDigest: strings.Repeat("f", 64),
		}}
		if err := projection.Validate(); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("invalid USD price %q accepted: %v", price[:min(24, len(price))], err)
		}
	}
}

func TestProjectionV2RejectsInvalidIdentityAndDigests(t *testing.T) {
	for name, edit := range map[string]func(*ProjectionV2){
		"wrong version":       func(p *ProjectionV2) { p.Version = "3" },
		"bad USD digest":      func(p *ProjectionV2) { p.USDObservation.PrerequisiteFactsDigest = strings.Repeat("A", 64) },
		"bad security digest": func(p *ProjectionV2) { p.EntrySecurityObservation.PrerequisiteFactsDigest = "unknown" },
	} {
		t.Run(name, func(t *testing.T) {
			projection := projectionFixture()
			edit(&projection)
			if err := projection.Validate(); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("invalid projection validated: %v", err)
			}
			if data, err := projection.CanonicalJSON(); !errors.Is(err, ErrUnavailable) || len(data) != 0 {
				t.Fatalf("invalid projection encoded: %q %v", data, err)
			}
			if digest, err := projection.Digest(); !errors.Is(err, ErrUnavailable) || digest != "" {
				t.Fatalf("invalid projection digested: %q %v", digest, err)
			}
		})
	}
	for _, decimals := range []uint8{0, 6, 9, 255} {
		projection := ProjectionV2{Version: "2", TokenDecimals: decimals}
		if err := projection.Validate(); err != nil {
			t.Fatalf("valid token decimals %d rejected: %v", decimals, err)
		}
	}
}

func TestProjectionV2StrictParserAndAtomicReceiver(t *testing.T) {
	good, err := projectionFixture().CanonicalJSON()
	if err != nil {
		t.Fatal(err)
	}
	bad := []string{
		`null`, `{}`, `[]`, string(good) + " ", " " + string(good),
		strings.Replace(string(good), `"2"`, `2`, 1),
		strings.Replace(string(good), `"2"`, `"\u0032"`, 1),
		strings.Replace(string(good), `"9"`, `9`, 1),
		strings.Replace(string(good), `"9"`, `"256"`, 1),
		strings.Replace(string(good), `[true,["0.000000001","0",`, `[false,"0",`, 1),
		strings.Replace(string(good), `[true,["0.000000001","0",`, `[true,[0,"0",`, 1),
		strings.Replace(string(good), `[true,[false,true,true,"100",`, `[false,[false,true,true,"100",`, 1),
		strings.Replace(string(good), `"100"`, `100`, 1),
		strings.Replace(string(good), `"`+strings.Repeat("a", 64)+`"`, `null`, 1),
	}
	for i, raw := range bad {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			parsed, err := ParseProjectionV2([]byte(raw))
			if !errors.Is(err, ErrUnavailable) || parsed.Version != "" {
				t.Fatalf("invalid projection accepted: %s -> %+v %v", raw, parsed, err)
			}
			prior := projectionFixture()
			if err := prior.UnmarshalJSON([]byte(raw)); !errors.Is(err, ErrUnavailable) || !projectionEqual(prior, projectionFixture()) {
				t.Fatalf("failed decode mutated receiver: %+v %v", prior, err)
			}
		})
	}
	var absent *ProjectionV2
	if err := absent.UnmarshalJSON(good); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("nil receiver accepted: %v", err)
	}
}

func projectionEqual(a, b ProjectionV2) bool {
	if a.Version != b.Version || a.TokenDecimals != b.TokenDecimals {
		return false
	}
	if (a.USDObservation == nil) != (b.USDObservation == nil) || (a.EntrySecurityObservation == nil) != (b.EntrySecurityObservation == nil) {
		return false
	}
	if a.USDObservation != nil && *a.USDObservation != *b.USDObservation {
		return false
	}
	return a.EntrySecurityObservation == nil || *a.EntrySecurityObservation == *b.EntrySecurityObservation
}
