package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

const simulationStateDeltaGolden = `["2","aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"]`

func simulationStateDeltaFixture() SimulationStateDeltaV2 {
	return SimulationStateDeltaV2{Version: "2", TokenDeltaFactsDigest: strings.Repeat("a", 64), NativeFlowFactsDigest: strings.Repeat("b", 64)}
}

func TestSimulationStateDeltaV2GoldenRoundTrip(t *testing.T) {
	d := simulationStateDeltaFixture()
	data, err := d.CanonicalJSON()
	digest, digestErr := d.Digest()
	if err != nil || digestErr != nil || string(data) != simulationStateDeltaGolden || digest != "8db261515c567297089234cd419f192f9f6356b3c3c3b9fe2dc05b3882cdb8e1" {
		t.Fatalf("golden payload=%s digest=%s encodeErr=%v digestErr=%v", data, digest, err, digestErr)
	}
	parsed, err := ParseSimulationStateDeltaV2(data)
	if err != nil || parsed != d {
		t.Fatalf("parse: %+v %v", parsed, err)
	}
	encoded, err := json.Marshal(d)
	if err != nil || !bytes.Equal(encoded, data) {
		t.Fatalf("marshal: %s %v", encoded, err)
	}
	var restored SimulationStateDeltaV2
	if err := json.Unmarshal(data, &restored); err != nil || restored != d {
		t.Fatalf("unmarshal: %+v %v", restored, err)
	}
	data[0] = 'x'
	if fresh, err := d.CanonicalJSON(); err != nil || string(fresh) != simulationStateDeltaGolden {
		t.Fatalf("canonical bytes alias caller buffer: %s %v", fresh, err)
	}
}

func TestSimulationStateDeltaV2ValidationAndDigestBinding(t *testing.T) {
	for _, invalid := range []string{"", strings.Repeat("a", 63), strings.Repeat("a", 65), strings.Repeat("A", 64), strings.Repeat("g", 64), strings.Repeat("a", semanticMaxString+1)} {
		for _, token := range []bool{false, true} {
			d := simulationStateDeltaFixture()
			if token {
				d.TokenDeltaFactsDigest = invalid
			} else {
				d.NativeFlowFactsDigest = invalid
			}
			if err := d.Validate(); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("invalid digest validated: %v", err)
			}
			if data, err := d.CanonicalJSON(); !errors.Is(err, ErrUnavailable) || len(data) != 0 {
				t.Fatalf("invalid descriptor encoded: %q %v", data, err)
			}
			if digest, err := d.Digest(); !errors.Is(err, ErrUnavailable) || digest != "" {
				t.Fatalf("invalid descriptor digested: %q %v", digest, err)
			}
		}
	}
	base := simulationStateDeltaFixture()
	digest, err := base.Digest()
	if err != nil {
		t.Fatal(err)
	}
	for _, token := range []bool{false, true} {
		d := base
		if token {
			d.TokenDeltaFactsDigest = strings.Repeat("c", 64)
		} else {
			d.NativeFlowFactsDigest = strings.Repeat("c", 64)
		}
		changed, err := d.Digest()
		if err != nil || changed == digest {
			t.Fatalf("field not bound: %s %v", changed, err)
		}
	}
	// All-zero hash spelling is representable, without authenticating a record.
	base.TokenDeltaFactsDigest, base.NativeFlowFactsDigest = strings.Repeat("0", 64), strings.Repeat("0", 64)
	data, err := base.CanonicalJSON()
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseSimulationStateDeltaV2(data)
	if err != nil || parsed != base {
		t.Fatalf("zero hash syntax: %+v %v", parsed, err)
	}
}

func TestSimulationStateDeltaV2StrictParserAndAtomicUnmarshal(t *testing.T) {
	bad := []string{"", `null`, `{}`, `[]`, simulationStateDeltaGolden + " ", " " + simulationStateDeltaGolden,
		strings.Replace(simulationStateDeltaGolden, `"2"`, `"3"`, 1),
		strings.Replace(simulationStateDeltaGolden, `"2"`, `"\u0032"`, 1),
		strings.Replace(simulationStateDeltaGolden, `"2",`, `"2", `, 1),
		simulationStateDeltaGolden + simulationStateDeltaGolden,
		`["` + strings.Repeat("x", semanticMaxRecord) + `"]`, string([]byte{'[', '"', 0xff, '"', ']'}),
	}
	var fields []json.RawMessage
	if err := json.Unmarshal([]byte(simulationStateDeltaGolden), &fields); err != nil {
		t.Fatal(err)
	}
	for index := range fields {
		for _, invalid := range []string{`null`, `true`, `2`, `[]`, `{}`, `""`, `"unknown"`} {
			copyFields := append([]json.RawMessage(nil), fields...)
			copyFields[index] = json.RawMessage(invalid)
			raw, err := json.Marshal(copyFields)
			if err != nil {
				t.Fatal(err)
			}
			bad = append(bad, string(raw))
		}
		missing := append([]json.RawMessage(nil), fields[:index]...)
		missing = append(missing, fields[index+1:]...)
		raw, err := json.Marshal(missing)
		if err != nil {
			t.Fatal(err)
		}
		bad = append(bad, string(raw))
	}
	extra := append(append([]json.RawMessage(nil), fields...), json.RawMessage(`"extra"`))
	raw, err := json.Marshal(extra)
	if err != nil {
		t.Fatal(err)
	}
	bad = append(bad, string(raw))
	for _, raw := range bad {
		parsed, err := ParseSimulationStateDeltaV2([]byte(raw))
		if !errors.Is(err, ErrUnavailable) || parsed != (SimulationStateDeltaV2{}) {
			t.Fatalf("invalid descriptor accepted: %+v %v", parsed, err)
		}
		prior := simulationStateDeltaFixture()
		if err := prior.UnmarshalJSON([]byte(raw)); !errors.Is(err, ErrUnavailable) || prior != simulationStateDeltaFixture() {
			t.Fatalf("failed unmarshal changed receiver: %+v %v", prior, err)
		}
	}
	var nilReceiver *SimulationStateDeltaV2
	if err := nilReceiver.UnmarshalJSON([]byte(simulationStateDeltaGolden)); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("nil receiver accepted: %v", err)
	}
}
