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

const executionTimeAnnotationUnknownGolden = `["2","aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","time-fixture",false,"0","0","bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"]`

func executionTimeAnnotationFixture() ExecutionTimeAnnotationV2 {
	return ExecutionTimeAnnotationV2{Version: "2", EvidenceDigest: strings.Repeat("a", 64),
		SourceID: "time-fixture", FactsDigest: strings.Repeat("b", 64)}
}

func TestExecutionTimeAnnotationV2GoldensAndRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name              string
		known             bool
		micros, retrieved uint64
		payload, digest   string
	}{
		{"unknown", false, 0, 0, executionTimeAnnotationUnknownGolden, "bcb8c9d97241ec37c34d721fd156063a0b9529247c18002354f5feaab68cfd27"},
		{"known zero", true, 0, 0, strings.Replace(executionTimeAnnotationUnknownGolden, "false", "true", 1), "9bc7fbce4b59cd4607f96d5f0769776d8cf90ae650d08bcca4057e12eb27862f"},
		{"known max", true, math.MaxUint64, math.MaxUint64, strings.Replace(strings.Replace(executionTimeAnnotationUnknownGolden, "false", "true", 1), `"0","0"`, `"18446744073709551615","18446744073709551615"`, 1), "a1c4f55f6985866dc93e71f4cb18564052030dc7171e21fabc9389d0c9717704"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := executionTimeAnnotationFixture()
			a.BlockTimeKnown, a.BlockTimeMicros, a.RetrievedAtMicros = tc.known, tc.micros, tc.retrieved
			data, err := a.CanonicalJSON()
			digest, digestErr := a.Digest()
			if err != nil || digestErr != nil || string(data) != tc.payload || digest != tc.digest {
				t.Fatalf("golden payload=%s digest=%s encodeErr=%v digestErr=%v", data, digest, err, digestErr)
			}
			parsed, err := ParseExecutionTimeAnnotationV2(data)
			if err != nil || parsed != a {
				t.Fatalf("parse: %+v %v", parsed, err)
			}
			encoded, err := json.Marshal(a)
			if err != nil || !bytes.Equal(encoded, data) {
				t.Fatalf("marshal: %s %v", encoded, err)
			}
			var restored ExecutionTimeAnnotationV2
			if err := json.Unmarshal(data, &restored); err != nil || restored != a {
				t.Fatalf("unmarshal: %+v %v", restored, err)
			}
			data[0] = 'x'
			if fresh, err := a.CanonicalJSON(); err != nil || string(fresh) != tc.payload {
				t.Fatalf("canonical bytes alias caller: %s %v", fresh, err)
			}
		})
	}
}

func TestExecutionTimeAnnotationV2ValuesAndBoundaries(t *testing.T) {
	for name, edit := range map[string]func(*ExecutionTimeAnnotationV2){
		"version":                   func(a *ExecutionTimeAnnotationV2) { a.Version = "3" },
		"missing source":            func(a *ExecutionTimeAnnotationV2) { a.SourceID = "" },
		"source characters":         func(a *ExecutionTimeAnnotationV2) { a.SourceID = "bad source" },
		"long source":               func(a *ExecutionTimeAnnotationV2) { a.SourceID = strings.Repeat("s", semanticMaxString+1) },
		"short evidence digest":     func(a *ExecutionTimeAnnotationV2) { a.EvidenceDigest = strings.Repeat("a", 63) },
		"long evidence digest":      func(a *ExecutionTimeAnnotationV2) { a.EvidenceDigest = strings.Repeat("a", 65) },
		"uppercase evidence digest": func(a *ExecutionTimeAnnotationV2) { a.EvidenceDigest = strings.Repeat("A", 64) },
		"nonhex evidence digest":    func(a *ExecutionTimeAnnotationV2) { a.EvidenceDigest = strings.Repeat("g", 64) },
		"short facts digest":        func(a *ExecutionTimeAnnotationV2) { a.FactsDigest = strings.Repeat("b", 63) },
		"long facts digest":         func(a *ExecutionTimeAnnotationV2) { a.FactsDigest = strings.Repeat("b", 65) },
		"uppercase facts digest":    func(a *ExecutionTimeAnnotationV2) { a.FactsDigest = strings.Repeat("B", 64) },
		"nonhex facts digest":       func(a *ExecutionTimeAnnotationV2) { a.FactsDigest = strings.Repeat("g", 64) },
		"unknown nonzero time":      func(a *ExecutionTimeAnnotationV2) { a.BlockTimeMicros = 1 },
	} {
		t.Run(name, func(t *testing.T) {
			a := executionTimeAnnotationFixture()
			edit(&a)
			if err := a.Validate(); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("invalid value validated: %v", err)
			}
			if data, err := a.CanonicalJSON(); !errors.Is(err, ErrUnavailable) || len(data) != 0 {
				t.Fatalf("invalid value encoded: %q %v", data, err)
			}
			if digest, err := a.Digest(); !errors.Is(err, ErrUnavailable) || digest != "" {
				t.Fatalf("invalid value digested: %q %v", digest, err)
			}
		})
	}
	for _, micros := range []uint64{0, 1, 1<<53 + 1, math.MaxUint64} {
		for _, known := range []bool{false, true} {
			a := executionTimeAnnotationFixture()
			a.BlockTimeKnown = known
			a.RetrievedAtMicros = micros
			if known {
				a.BlockTimeMicros = micros
			}
			data, err := a.CanonicalJSON()
			if err != nil {
				t.Fatal(err)
			}
			parsed, err := ParseExecutionTimeAnnotationV2(data)
			if err != nil || parsed != a {
				t.Fatalf("boundary roundtrip: %+v %v", parsed, err)
			}
		}
	}
	// Descriptor syntax does not authenticate an evidence/facts hash, or infer
	// an execution time or ordering from retrieval time.
	a := executionTimeAnnotationFixture()
	a.SourceID, a.EvidenceDigest, a.FactsDigest = strings.Repeat("s", semanticMaxString), strings.Repeat("0", 64), strings.Repeat("0", 64)
	a.BlockTimeKnown, a.BlockTimeMicros = true, math.MaxUint64
	if err := a.Validate(); err != nil {
		t.Fatalf("representable descriptor rejected: %v", err)
	}
}

func TestExecutionTimeAnnotationV2StrictParserAndAtomicUnmarshal(t *testing.T) {
	bad := []string{"", `null`, `{}`, `[]`, " " + executionTimeAnnotationUnknownGolden, executionTimeAnnotationUnknownGolden + " ",
		strings.Replace(executionTimeAnnotationUnknownGolden, `"2"`, `"\u0032"`, 1),
		strings.Replace(executionTimeAnnotationUnknownGolden, `"2"`, `"3"`, 1),
		strings.Replace(executionTimeAnnotationUnknownGolden, `"0","0"`, `"1","0"`, 1),
		strings.Replace(executionTimeAnnotationUnknownGolden, `"2",`, `"2", `, 1),
		executionTimeAnnotationUnknownGolden + executionTimeAnnotationUnknownGolden,
		`["` + strings.Repeat("x", semanticMaxRecord) + `"]`, string([]byte{'[', '"', 0xff, '"', ']'}),
	}
	var fields []json.RawMessage
	if err := json.Unmarshal([]byte(executionTimeAnnotationUnknownGolden), &fields); err != nil {
		t.Fatal(err)
	}
	for index := range fields {
		wrongTypes := []string{`null`, `0`, `[]`, `{}`, `true`}
		if index == 3 {
			wrongTypes = []string{`null`, `0`, `[]`, `{}`, `"false"`}
		}
		for _, invalid := range wrongTypes {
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
	for index := 4; index <= 5; index++ {
		for _, invalid := range []string{"", "-0", "-1", "+1", "00", "01", "1.0", "1e1", "18446744073709551616", strings.Repeat("9", 21)} {
			copyFields := append([]json.RawMessage(nil), fields...)
			copyFields[index] = json.RawMessage(strconv.Quote(invalid))
			raw, err := json.Marshal(copyFields)
			if err != nil {
				t.Fatal(err)
			}
			bad = append(bad, string(raw))
		}
	}
	for _, raw := range bad {
		parsed, err := ParseExecutionTimeAnnotationV2([]byte(raw))
		if !errors.Is(err, ErrUnavailable) || parsed != (ExecutionTimeAnnotationV2{}) {
			t.Fatalf("invalid annotation accepted: %+v %v", parsed, err)
		}
		prior := executionTimeAnnotationFixture()
		if err := prior.UnmarshalJSON([]byte(raw)); !errors.Is(err, ErrUnavailable) || prior != executionTimeAnnotationFixture() {
			t.Fatalf("failed decode changed receiver: %+v %v", prior, err)
		}
	}
	var nilReceiver *ExecutionTimeAnnotationV2
	if err := nilReceiver.UnmarshalJSON([]byte(executionTimeAnnotationUnknownGolden)); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("nil receiver accepted: %v", err)
	}
}

func TestExecutionTimeAnnotationV2DigestBindsFields(t *testing.T) {
	base := executionTimeAnnotationFixture()
	base.BlockTimeKnown = true
	digest, err := base.Digest()
	if err != nil {
		t.Fatal(err)
	}
	for name, edit := range map[string]func(*ExecutionTimeAnnotationV2){
		"evidence":              func(a *ExecutionTimeAnnotationV2) { a.EvidenceDigest = strings.Repeat("c", 64) },
		"source":                func(a *ExecutionTimeAnnotationV2) { a.SourceID = "other-source" },
		"known zero vs unknown": func(a *ExecutionTimeAnnotationV2) { a.BlockTimeKnown = false },
		"measured time":         func(a *ExecutionTimeAnnotationV2) { a.BlockTimeMicros = 1 },
		"retrieval time":        func(a *ExecutionTimeAnnotationV2) { a.RetrievedAtMicros = 1 },
		"facts":                 func(a *ExecutionTimeAnnotationV2) { a.FactsDigest = strings.Repeat("c", 64) },
	} {
		t.Run(name, func(t *testing.T) {
			a := base
			edit(&a)
			changed, err := a.Digest()
			if err != nil || changed == digest {
				t.Fatalf("field not bound: %s %v", changed, err)
			}
		})
	}
}
