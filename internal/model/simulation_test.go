package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

const simulationV2Golden = `["2","4vJ9JU1bJJE96FWSJKvHsmmFADCg4gpZQff4P3bkLKi","aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc","confirmed",false,false,"0","0","8qbHbw2BbbTHBW1sbeqakYXVKRQM8Ne7pLK7m6CVfeR","0","0",true,true,"0","dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd","eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee","ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff",true,"0"]`

func simulationV2Fixture() SimulationV2 {
	return SimulationV2{Version: "2", GenesisHash: "4vJ9JU1bJJE96FWSJKvHsmmFADCg4gpZQff4P3bkLKi", SemanticIntentDigest: strings.Repeat("a", 64), MessageDigest: strings.Repeat("b", 64), ResolutionDigest: strings.Repeat("c", 64), RequestCommitment: "confirmed", Blockhash: "8qbHbw2BbbTHBW1sbeqakYXVKRQM8Ne7pLK7m6CVfeR", ErrorIsNull: true, UnitsConsumedKnown: true, CoverageDigest: strings.Repeat("d", 64), TraceDigest: strings.Repeat("e", 64), StateDeltaDigest: strings.Repeat("f", 64), FeeEstimateKnown: true}
}
func TestSimulationV2GoldenAndBoundaries(t *testing.T) {
	s := simulationV2Fixture()
	data, err := s.CanonicalJSON()
	digest, digestErr := s.Digest()
	if err != nil || digestErr != nil || string(data) != simulationV2Golden || digest != "b667cbbaeeba752652b99436607d6b115ea1938e6b5c544eb0379dc098282ad3" {
		t.Fatalf("golden: %s %s %v %v", data, digest, err, digestErr)
	}
	for _, n := range []uint64{0, 1, 1<<53 + 1, math.MaxUint64} {
		t.Run(strconv.FormatUint(n, 10), func(t *testing.T) {
			s := simulationV2Fixture()
			s.RequestedMinContextSlot = n
			s.ReturnedContextSlot = n
			s.LastValidBlockHeight = n
			s.ObservedBlockHeight = n
			s.UnitsConsumed = n
			s.FeeEstimateLamports = n
			data, err := s.CanonicalJSON()
			if err != nil {
				t.Fatal(err)
			}
			parsed, err := ParseSimulationV2(data)
			if err != nil || parsed != s {
				t.Fatalf("parse: %+v %v", parsed, err)
			}
			encoded, err := json.Marshal(s)
			if err != nil || !bytes.Equal(encoded, data) {
				t.Fatalf("marshal: %s %v", encoded, err)
			}
			var restored SimulationV2
			if err := json.Unmarshal(data, &restored); err != nil || restored != s {
				t.Fatalf("unmarshal: %+v %v", restored, err)
			}
			data[0] = 'x'
			if fresh, err := parsed.CanonicalJSON(); err != nil || fresh[0] != '[' {
				t.Fatalf("input alias: %s %v", fresh, err)
			}
		})
	}
}
func TestSimulationV2InvalidValues(t *testing.T) {
	for name, edit := range map[string]func(*SimulationV2){
		"version": func(s *SimulationV2) { s.Version = "3" }, "commitment": func(s *SimulationV2) { s.RequestCommitment = "finalized" }, "sig verify": func(s *SimulationV2) { s.SigVerify = true }, "replacement": func(s *SimulationV2) { s.ReplaceRecentBlockhash = true }, "error": func(s *SimulationV2) { s.ErrorIsNull = false }, "units absent": func(s *SimulationV2) { s.UnitsConsumedKnown = false }, "fee absent": func(s *SimulationV2) { s.FeeEstimateKnown = false }, "units unknown nonzero": func(s *SimulationV2) { s.UnitsConsumedKnown = false; s.UnitsConsumed = 1 }, "fee unknown nonzero": func(s *SimulationV2) { s.FeeEstimateKnown = false; s.FeeEstimateLamports = 1 }, "slot floor": func(s *SimulationV2) { s.RequestedMinContextSlot = 1 }, "expired": func(s *SimulationV2) { s.ObservedBlockHeight = 1 }, "genesis": func(s *SimulationV2) { s.GenesisHash = "11111111111111111111111111111111" }, "blockhash": func(s *SimulationV2) { s.Blockhash = strings.Repeat("x", 45) },
	} {
		t.Run(name, func(t *testing.T) {
			s := simulationV2Fixture()
			edit(&s)
			if err := s.Validate(); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("invalid validated: %v", err)
			}
			if data, err := s.CanonicalJSON(); !errors.Is(err, ErrUnavailable) || len(data) != 0 {
				t.Fatalf("invalid encoded: %s %v", data, err)
			}
			if digest, err := s.Digest(); !errors.Is(err, ErrUnavailable) || digest != "" {
				t.Fatalf("invalid digest: %s %v", digest, err)
			}
		})
	}
	for _, name := range []string{"SemanticIntentDigest", "MessageDigest", "ResolutionDigest", "CoverageDigest", "TraceDigest", "StateDeltaDigest"} {
		for _, bad := range []string{"", strings.Repeat("A", 64), strings.Repeat("g", 64), strings.Repeat("a", 63), strings.Repeat("a", 65)} {
			s := simulationV2Fixture()
			reflect.ValueOf(&s).Elem().FieldByName(name).SetString(bad)
			if err := s.Validate(); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("bad digest field validated: %s %v", name, err)
			}
		}
	}
}
func TestSimulationV2DigestBindsVariableFields(t *testing.T) {
	base := simulationV2Fixture()
	base.RequestedMinContextSlot = 7
	base.ReturnedContextSlot = 8
	base.LastValidBlockHeight = 100
	base.ObservedBlockHeight = 99
	digest, err := base.Digest()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"GenesisHash", "SemanticIntentDigest", "MessageDigest", "ResolutionDigest", "Blockhash", "CoverageDigest", "TraceDigest", "StateDeltaDigest", "RequestedMinContextSlot", "ReturnedContextSlot", "LastValidBlockHeight", "ObservedBlockHeight", "UnitsConsumed", "FeeEstimateLamports"} {
		t.Run(name, func(t *testing.T) {
			s := base
			field := reflect.ValueOf(&s).Elem().FieldByName(name)
			if field.Kind() == reflect.Uint64 {
				field.SetUint(field.Uint() + 1)
			} else if name == "GenesisHash" || name == "Blockhash" {
				field.SetString("CktRuQ2mttgRGkXJtyksdKHjUdc2C4TgDzyB98oEzy8")
			} else {
				field.SetString(strings.Repeat("0", 64))
			}
			changed, err := s.Digest()
			if err != nil || changed == digest {
				t.Fatalf("field not bound: %s %v", changed, err)
			}
		})
	}
}
func TestSimulationV2StrictParserAndAtomicUnmarshal(t *testing.T) {
	bad := []string{"", `null`, `{}`, `[]`, " " + simulationV2Golden, simulationV2Golden + " ", simulationV2Golden + simulationV2Golden, strings.Replace(simulationV2Golden, `"2"`, `"\u0032"`, 1), `["` + strings.Repeat("x", semanticMaxRecord) + `"]`, string([]byte{'[', '"', 0xff, '"', ']'})}
	var fields []json.RawMessage
	if err := json.Unmarshal([]byte(simulationV2Golden), &fields); err != nil {
		t.Fatal(err)
	}
	add := func(v []json.RawMessage) {
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		bad = append(bad, string(data))
	}
	for index := range fields {
		for _, raw := range []string{`null`, `0`, `[]`, `{}`} {
			v := append([]json.RawMessage(nil), fields...)
			v[index] = json.RawMessage(raw)
			add(v)
		}
		v := append([]json.RawMessage(nil), fields[:index]...)
		v = append(v, fields[index+1:]...)
		add(v)
	}
	add(append(append([]json.RawMessage(nil), fields...), json.RawMessage(`"extra"`)))
	for _, index := range []int{8, 9, 11, 12, 15, 20} {
		for _, invalid := range []string{"", "-0", "-1", "+1", "00", "01", "1.0", "1e1", "18446744073709551616"} {
			v := append([]json.RawMessage(nil), fields...)
			v[index] = json.RawMessage(strconv.Quote(invalid))
			add(v)
		}
	}
	for _, raw := range bad {
		parsed, err := ParseSimulationV2([]byte(raw))
		if !errors.Is(err, ErrUnavailable) || parsed != (SimulationV2{}) {
			t.Fatalf("invalid parsed: %+v %v", parsed, err)
		}
		prior := simulationV2Fixture()
		if err := prior.UnmarshalJSON([]byte(raw)); !errors.Is(err, ErrUnavailable) || prior != simulationV2Fixture() {
			t.Fatalf("failed parse changed receiver: %+v %v", prior, err)
		}
	}
	var nilReceiver *SimulationV2
	if err := nilReceiver.UnmarshalJSON([]byte(simulationV2Golden)); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("nil receiver: %v", err)
	}
}
