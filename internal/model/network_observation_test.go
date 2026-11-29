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

const networkObservationGolden = `["2","rpc-fixture","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","So11111111111111111111111111111111111111112","500","499","900","1700000000000000","aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"]`

func networkObservationFixture() NetworkObservationV2 {
	return NetworkObservationV2{
		Version: "2", SourceID: "rpc-fixture",
		ExpectedGenesis:      "4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM",
		ObservedGenesis:      "4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM",
		Blockhash:            "So11111111111111111111111111111111111111112",
		LastValidBlockHeight: 500, ObservedBlockHeight: 499, ContextSlot: 900,
		RetrievedAtMicros: 1_700_000_000_000_000, RuntimeIdentityDigest: strings.Repeat("a", 64),
	}
}

func TestNetworkObservationV2GoldenRoundTrip(t *testing.T) {
	n := networkObservationFixture()
	data, err := n.CanonicalJSON()
	digest, digestErr := n.Digest()
	if err != nil || digestErr != nil || string(data) != networkObservationGolden || digest != "abb6f957409744f844863a3e9ad15ab598e5bd3c3e1d05fb154940fa9ac354f9" {
		t.Fatalf("golden payload=%s digest=%s encodeErr=%v digestErr=%v", data, digest, err, digestErr)
	}
	parsed, err := ParseNetworkObservationV2(data)
	if err != nil || parsed != n {
		t.Fatalf("parse: %+v %v", parsed, err)
	}
	encoded, err := json.Marshal(n)
	if err != nil || !bytes.Equal(encoded, data) {
		t.Fatalf("marshal: %s %v", encoded, err)
	}
	var restored NetworkObservationV2
	if err := json.Unmarshal(data, &restored); err != nil || restored != n {
		t.Fatalf("unmarshal: %+v %v", restored, err)
	}
	data[0] = 'x'
	if fresh, err := n.CanonicalJSON(); err != nil || string(fresh) != networkObservationGolden {
		t.Fatalf("canonical bytes alias caller buffer: %s %v", fresh, err)
	}
}

func TestNetworkObservationV2InclusiveHeightAndUintBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name                         string
		last, observed, slot, micros uint64
	}{
		{"all explicit zeros", 0, 0, 0, 0},
		{"before expiry", 500, 499, 900, 1},
		{"at expiry", 500, 500, 0, 1},
		{"maximal last height", math.MaxUint64, 0, 0, 0},
		{"maximal equality", math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64},
		{"slot is not block height", 0, 0, math.MaxUint64, math.MaxUint64},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := networkObservationFixture()
			n.LastValidBlockHeight, n.ObservedBlockHeight = tc.last, tc.observed
			n.ContextSlot, n.RetrievedAtMicros = tc.slot, tc.micros
			data, err := n.CanonicalJSON()
			if err != nil {
				t.Fatal(err)
			}
			parsed, err := ParseNetworkObservationV2(data)
			if err != nil || parsed != n {
				t.Fatalf("boundary roundtrip: %+v %v", parsed, err)
			}
		})
	}
	for _, heights := range [][2]uint64{{0, 1}, {500, 501}, {math.MaxUint64 - 1, math.MaxUint64}} {
		n := networkObservationFixture()
		n.LastValidBlockHeight, n.ObservedBlockHeight = heights[0], heights[1]
		if err := n.Validate(); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("expired heights %v accepted: %v", heights, err)
		}
		data := strings.Replace(networkObservationGolden, `"500","499"`, `"`+strconv.FormatUint(heights[0], 10)+`","`+strconv.FormatUint(heights[1], 10)+`"`, 1)
		assertNetworkObservationRejected(t, []byte(data))
	}
}

func TestNetworkObservationV2RejectsInvalidValues(t *testing.T) {
	for name, edit := range map[string]func(*NetworkObservationV2){
		"version":                func(n *NetworkObservationV2) { n.Version = "3" },
		"empty source":           func(n *NetworkObservationV2) { n.SourceID = "" },
		"source characters":      func(n *NetworkObservationV2) { n.SourceID = "bad source" },
		"source URL":             func(n *NetworkObservationV2) { n.SourceID = "https://example.invalid" },
		"long source":            func(n *NetworkObservationV2) { n.SourceID = strings.Repeat("s", semanticMaxString+1) },
		"wrong expected genesis": func(n *NetworkObservationV2) { n.ExpectedGenesis = "invalid" },
		"wrong observed genesis": func(n *NetworkObservationV2) { n.ObservedGenesis = "invalid" },
		"genesis mismatch":       func(n *NetworkObservationV2) { n.ObservedGenesis = n.Blockhash },
		"zero genesis": func(n *NetworkObservationV2) {
			n.ExpectedGenesis = strings.Repeat("1", 32)
			n.ObservedGenesis = n.ExpectedGenesis
		},
		"long genesis": func(n *NetworkObservationV2) {
			n.ExpectedGenesis = strings.Repeat("1", 45)
			n.ObservedGenesis = n.ExpectedGenesis
		},
		"empty blockhash":   func(n *NetworkObservationV2) { n.Blockhash = "" },
		"zero blockhash":    func(n *NetworkObservationV2) { n.Blockhash = strings.Repeat("1", 32) },
		"invalid blockhash": func(n *NetworkObservationV2) { n.Blockhash = "invalid" },
		"long blockhash":    func(n *NetworkObservationV2) { n.Blockhash = strings.Repeat("1", 45) },
		"short digest":      func(n *NetworkObservationV2) { n.RuntimeIdentityDigest = strings.Repeat("a", 63) },
		"long digest":       func(n *NetworkObservationV2) { n.RuntimeIdentityDigest = strings.Repeat("a", 65) },
		"uppercase digest":  func(n *NetworkObservationV2) { n.RuntimeIdentityDigest = strings.Repeat("A", 64) },
		"nonhex digest":     func(n *NetworkObservationV2) { n.RuntimeIdentityDigest = strings.Repeat("g", 64) },
		"expired":           func(n *NetworkObservationV2) { n.ObservedBlockHeight = n.LastValidBlockHeight + 1 },
	} {
		t.Run(name, func(t *testing.T) {
			n := networkObservationFixture()
			edit(&n)
			if err := n.Validate(); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("invalid value validated: %v", err)
			}
			if data, err := n.CanonicalJSON(); !errors.Is(err, ErrUnavailable) || len(data) != 0 {
				t.Fatalf("invalid value encoded: %q %v", data, err)
			}
			if digest, err := n.Digest(); !errors.Is(err, ErrUnavailable) || digest != "" {
				t.Fatalf("invalid value digested: %q %v", digest, err)
			}
		})
	}
	// These are descriptor syntax only, including the zero hash spelling. No
	// caller-created hash establishes that a runtime or source is accepted.
	n := networkObservationFixture()
	n.SourceID, n.RuntimeIdentityDigest = strings.Repeat("s", semanticMaxString), strings.Repeat("0", 64)
	if err := n.Validate(); err != nil {
		t.Fatalf("representable descriptor rejected: %v", err)
	}
}

func TestNetworkObservationV2StrictParserAndAtomicUnmarshal(t *testing.T) {
	bad := []string{
		"", `null`, `{}`, `[]`, networkObservationGolden + " ", " " + networkObservationGolden,
		strings.Replace(networkObservationGolden, `"2"`, `"\u0032"`, 1),
		strings.Replace(networkObservationGolden, `"rpc-fixture"`, `"rpc-\u0066ixture"`, 1),
		strings.Replace(networkObservationGolden, `"rpc-fixture"`, `"bad source"`, 1),
		strings.Replace(networkObservationGolden, `"2",`, `"2", `, 1),
		strings.Replace(networkObservationGolden, `"499"`, `"501"`, 1),
		networkObservationGolden + networkObservationGolden,
		`["` + strings.Repeat("s", semanticMaxString+1) + `"]`,
		`["` + strings.Repeat("s", semanticMaxRecord) + `"]`,
		string([]byte{'[', '"', 0xff, '"', ']'}),
	}
	for _, raw := range bad {
		assertNetworkObservationRejected(t, []byte(raw))
	}
	var fields []json.RawMessage
	if err := json.Unmarshal([]byte(networkObservationGolden), &fields); err != nil {
		t.Fatal(err)
	}
	for index := range fields {
		for _, wrongType := range []string{`true`, `null`, `0`, `[]`, `{}`} {
			copyFields := append([]json.RawMessage(nil), fields...)
			copyFields[index] = json.RawMessage(wrongType)
			raw, err := json.Marshal(copyFields)
			if err != nil {
				t.Fatal(err)
			}
			assertNetworkObservationRejected(t, raw)
		}
		missing := append([]json.RawMessage(nil), fields[:index]...)
		missing = append(missing, fields[index+1:]...)
		raw, err := json.Marshal(missing)
		if err != nil {
			t.Fatal(err)
		}
		assertNetworkObservationRejected(t, raw)
	}
	extra := append(append([]json.RawMessage(nil), fields...), json.RawMessage(`"extra"`))
	raw, err := json.Marshal(extra)
	if err != nil {
		t.Fatal(err)
	}
	assertNetworkObservationRejected(t, raw)
	for index := 5; index <= 8; index++ {
		for _, invalid := range []string{"", "-1", "-0", "+1", "00", "01", "1.0", "1e1", " 1", "18446744073709551616", strings.Repeat("9", 21)} {
			copyFields := append([]json.RawMessage(nil), fields...)
			copyFields[index] = json.RawMessage(strconv.Quote(invalid))
			raw, err := json.Marshal(copyFields)
			if err != nil {
				t.Fatal(err)
			}
			assertNetworkObservationRejected(t, raw)
		}
	}
	var nilReceiver *NetworkObservationV2
	if err := nilReceiver.UnmarshalJSON([]byte(networkObservationGolden)); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("nil receiver accepted: %v", err)
	}
}

func assertNetworkObservationRejected(t *testing.T, data []byte) {
	t.Helper()
	parsed, err := ParseNetworkObservationV2(data)
	if !errors.Is(err, ErrUnavailable) || parsed != (NetworkObservationV2{}) {
		t.Fatalf("invalid input accepted: length=%d parsed=%+v err=%v", len(data), parsed, err)
	}
	prior := networkObservationFixture()
	if err := prior.UnmarshalJSON(data); !errors.Is(err, ErrUnavailable) || prior != networkObservationFixture() {
		t.Fatalf("failed unmarshal changed receiver: %+v %v", prior, err)
	}
}

func TestNetworkObservationV2DigestBindsFields(t *testing.T) {
	base := networkObservationFixture()
	digest, err := base.Digest()
	if err != nil {
		t.Fatal(err)
	}
	for name, edit := range map[string]func(*NetworkObservationV2){
		"source":                func(n *NetworkObservationV2) { n.SourceID = "other-rpc" },
		"matching genesis pair": func(n *NetworkObservationV2) { n.ExpectedGenesis = n.Blockhash; n.ObservedGenesis = n.ExpectedGenesis },
		"blockhash":             func(n *NetworkObservationV2) { n.Blockhash = n.ExpectedGenesis },
		"last height":           func(n *NetworkObservationV2) { n.LastValidBlockHeight++ },
		"observed height":       func(n *NetworkObservationV2) { n.ObservedBlockHeight++ },
		"slot":                  func(n *NetworkObservationV2) { n.ContextSlot++ },
		"retrieval time":        func(n *NetworkObservationV2) { n.RetrievedAtMicros++ },
		"runtime digest":        func(n *NetworkObservationV2) { n.RuntimeIdentityDigest = strings.Repeat("b", 64) },
	} {
		t.Run(name, func(t *testing.T) {
			n := base
			edit(&n)
			changed, err := n.Digest()
			if err != nil || changed == digest {
				t.Fatalf("field not bound: digest=%s err=%v", changed, err)
			}
		})
	}
}
