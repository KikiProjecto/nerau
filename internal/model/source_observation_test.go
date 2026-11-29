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

const sourceObservationGolden = `["2",["APPROVAL","aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"],"rpc-fixture",[false],[false],false,"0","0","bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"]`

func sourceObservationFixture() SourceObservationV2 {
	return SourceObservationV2{Version: "2", SourceID: "rpc-fixture",
		EvidenceOrApprovalDigest: SourceObservationReferenceV2{Kind: "APPROVAL", Digest: strings.Repeat("a", 64)},
		NormalizedFactsDigest:    strings.Repeat("b", 64), RawResponseDigest: strings.Repeat("c", 64)}
}

func TestSourceObservationV2GoldensAndRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name, commitment, parent, digest string
		present                          bool
		n                                uint64
	}{
		{"absent", "", "APPROVAL", "7ddf29e55e2c19e512b8eada1142922484e63276f834f36debd02c42c67dc280", false, 0},
		{"known zero", "finalized", "EVIDENCE", "5233d6ad43e8e89e2ba65ff67d9504397f6bea580ad3e3ddfa0db47984cd4bdd", true, 0},
		{"max", "processed", "EVIDENCE", "63de503946883f020ae92abf146cc277a863e5e0dfd4dafddbc9f7f91a20bad9", true, math.MaxUint64},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := sourceObservationFixture()
			o.EvidenceOrApprovalDigest.Kind = tc.parent
			payload := sourceObservationGolden
			if tc.present {
				o.RequestedCommitment, o.RequestedMinContextSlot = &tc.commitment, &tc.n
				o.ReturnedSlotKnown, o.ReturnedSlot, o.RetrievedAtMicros = true, tc.n, tc.n
				payload = strings.Replace(payload, `"APPROVAL"`, `"EVIDENCE"`, 1)
				payload = strings.Replace(payload, `[false],[false],false,"0","0"`,
					`[true,"`+tc.commitment+`"],[true,"`+strconv.FormatUint(tc.n, 10)+`"],true,"`+strconv.FormatUint(tc.n, 10)+`","`+strconv.FormatUint(tc.n, 10)+`"`, 1)
			}
			data, err := o.CanonicalJSON()
			digest, digestErr := o.Digest()
			if err != nil || digestErr != nil || string(data) != payload || digest != tc.digest {
				t.Fatalf("golden mismatch: %s %s %v %v", data, digest, err, digestErr)
			}
			parsed, err := ParseSourceObservationV2(data)
			if err != nil || !reflect.DeepEqual(parsed, o) {
				t.Fatalf("parse: %+v %v", parsed, err)
			}
			encoded, err := json.Marshal(o)
			if err != nil || !bytes.Equal(encoded, data) {
				t.Fatalf("marshal: %s %v", encoded, err)
			}
			var restored SourceObservationV2
			if err := json.Unmarshal(data, &restored); err != nil || !reflect.DeepEqual(restored, o) {
				t.Fatalf("unmarshal: %+v %v", restored, err)
			}
			data[0] = 'x'
			if fresh, err := parsed.CanonicalJSON(); err != nil || string(fresh) != payload {
				t.Fatalf("parsed record aliases input: %s %v", fresh, err)
			}
		})
	}
}

func TestSourceObservationV2ValuesAndDigestBinding(t *testing.T) {
	for name, edit := range map[string]func(*SourceObservationV2){
		"version":              func(o *SourceObservationV2) { o.Version = "3" },
		"source absent":        func(o *SourceObservationV2) { o.SourceID = "" },
		"source invalid":       func(o *SourceObservationV2) { o.SourceID = "https://fixture.invalid" },
		"source too long":      func(o *SourceObservationV2) { o.SourceID = strings.Repeat("s", semanticMaxString+1) },
		"parent kind":          func(o *SourceObservationV2) { o.EvidenceOrApprovalDigest.Kind = "INTENT" },
		"parent digest":        func(o *SourceObservationV2) { o.EvidenceOrApprovalDigest.Digest = strings.Repeat("a", 63) },
		"parent uppercase":     func(o *SourceObservationV2) { o.EvidenceOrApprovalDigest.Digest = strings.Repeat("A", 64) },
		"normalized digest":    func(o *SourceObservationV2) { o.NormalizedFactsDigest = strings.Repeat("g", 64) },
		"response digest":      func(o *SourceObservationV2) { o.RawResponseDigest = strings.Repeat("c", 65) },
		"unknown nonzero slot": func(o *SourceObservationV2) { o.ReturnedSlot = 1 },
		"unknown commitment":   func(o *SourceObservationV2) { text := "FINALIZED"; o.RequestedCommitment = &text },
	} {
		t.Run(name, func(t *testing.T) {
			o := sourceObservationFixture()
			edit(&o)
			if err := o.Validate(); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("invalid validated: %v", err)
			}
			if data, err := o.CanonicalJSON(); !errors.Is(err, ErrUnavailable) || len(data) != 0 {
				t.Fatalf("invalid encoded: %s %v", data, err)
			}
			if digest, err := o.Digest(); !errors.Is(err, ErrUnavailable) || digest != "" {
				t.Fatalf("invalid digested: %s %v", digest, err)
			}
		})
	}
	base := sourceObservationFixture()
	digest, err := base.Digest()
	if err != nil {
		t.Fatal(err)
	}
	for name, edit := range map[string]func(*SourceObservationV2){
		"parent kind":         func(o *SourceObservationV2) { o.EvidenceOrApprovalDigest.Kind = "EVIDENCE" },
		"parent digest":       func(o *SourceObservationV2) { o.EvidenceOrApprovalDigest.Digest = strings.Repeat("d", 64) },
		"source":              func(o *SourceObservationV2) { o.SourceID = "other" },
		"commitment":          func(o *SourceObservationV2) { text := "confirmed"; o.RequestedCommitment = &text },
		"requested zero":      func(o *SourceObservationV2) { n := uint64(0); o.RequestedMinContextSlot = &n },
		"returned known zero": func(o *SourceObservationV2) { o.ReturnedSlotKnown = true },
		"returned value":      func(o *SourceObservationV2) { o.ReturnedSlotKnown = true; o.ReturnedSlot = 1 },
		"retrieved":           func(o *SourceObservationV2) { o.RetrievedAtMicros = 1 },
		"facts":               func(o *SourceObservationV2) { o.NormalizedFactsDigest = strings.Repeat("d", 64) },
		"response":            func(o *SourceObservationV2) { o.RawResponseDigest = strings.Repeat("d", 64) },
	} {
		t.Run("bind "+name, func(t *testing.T) {
			o := base
			edit(&o)
			changed, err := o.Digest()
			if err != nil || changed == digest {
				t.Fatalf("field not bound: %s %v", changed, err)
			}
		})
	}
	for _, commitment := range []string{"processed", "confirmed", "finalized"} {
		for _, n := range []uint64{0, 1, 1<<53 + 1, math.MaxUint64} {
			o := base
			o.RequestedCommitment, o.RequestedMinContextSlot = &commitment, &n
			o.RetrievedAtMicros = n
			// Audit syntax preserves even unsuccessful/below-floor responses and
			// independent request options; it must not fabricate chain context.
			data, err := o.CanonicalJSON()
			if err != nil {
				t.Fatal(err)
			}
			parsed, err := ParseSourceObservationV2(data)
			if err != nil || !reflect.DeepEqual(parsed, o) {
				t.Fatalf("boundary: %+v %v", parsed, err)
			}
		}
	}
	base.SourceID = strings.Repeat("s", semanticMaxString)
	if err := base.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestSourceObservationV2StrictParsingAndAtomicUnmarshal(t *testing.T) {
	bad := []string{"", `null`, `{}`, `[]`, " " + sourceObservationGolden, sourceObservationGolden + " ",
		sourceObservationGolden + sourceObservationGolden,
		strings.Replace(sourceObservationGolden, `"2"`, `"\u0032"`, 1),
		strings.Replace(sourceObservationGolden, `"2",`, `"2", `, 1),
		`["` + strings.Repeat("x", semanticMaxRecord) + `"]`, string([]byte{'[', '"', 0xff, '"', ']'}),
	}
	var fields []json.RawMessage
	if err := json.Unmarshal([]byte(sourceObservationGolden), &fields); err != nil {
		t.Fatal(err)
	}
	replace := func(index int, raw string) {
		copyFields := append([]json.RawMessage(nil), fields...)
		copyFields[index] = json.RawMessage(raw)
		data, err := json.Marshal(copyFields)
		if err != nil {
			t.Fatal(err)
		}
		bad = append(bad, string(data))
	}
	for index := range fields {
		for _, raw := range []string{`null`, `0`, `{}`, `[]`} {
			replace(index, raw)
		}
		if index == 5 {
			replace(index, `"false"`)
		} else {
			replace(index, `true`)
		}
		missing := append([]json.RawMessage(nil), fields[:index]...)
		missing = append(missing, fields[index+1:]...)
		data, err := json.Marshal(missing)
		if err != nil {
			t.Fatal(err)
		}
		bad = append(bad, string(data))
	}
	extra := append(append([]json.RawMessage(nil), fields...), json.RawMessage(`"extra"`))
	data, err := json.Marshal(extra)
	if err != nil {
		t.Fatal(err)
	}
	bad = append(bad, string(data))
	for _, raw := range []string{`"` + strings.Repeat("a", 64) + `"`, `["APPROVAL"]`, `["APPROVAL","` + strings.Repeat("a", 64) + `","extra"]`, `["INTENT","` + strings.Repeat("a", 64) + `"]`, `[false,"` + strings.Repeat("a", 64) + `"]`, `["EVIDENCE",true]`} {
		replace(1, raw)
	}
	for _, index := range []int{3, 4} {
		for _, raw := range []string{`[false,"0"]`, `[true]`, `[true,"0","extra"]`, `["false"]`, `[true,null]`, `[true,0]`} {
			replace(index, raw)
		}
	}
	for _, raw := range []string{`[true,""]`, `[true,"FINALIZED"]`, `[true,"0"]`} {
		replace(3, raw)
	}
	for _, invalid := range []string{"", "-0", "-1", "+1", "00", "01", "1.0", "1e1", "18446744073709551616"} {
		replace(4, `[true,`+strconv.Quote(invalid)+`]`)
		replace(6, strconv.Quote(invalid))
		replace(7, strconv.Quote(invalid))
	}
	replace(6, `"1"`)
	for _, raw := range bad {
		parsed, err := ParseSourceObservationV2([]byte(raw))
		if !errors.Is(err, ErrUnavailable) || !reflect.DeepEqual(parsed, SourceObservationV2{}) {
			t.Fatalf("bad accepted: %+v %v", parsed, err)
		}
		prior := sourceObservationFixture()
		if err := prior.UnmarshalJSON([]byte(raw)); !errors.Is(err, ErrUnavailable) || !reflect.DeepEqual(prior, sourceObservationFixture()) {
			t.Fatalf("failed unmarshal changed receiver: %+v %v", prior, err)
		}
	}
	var nilReceiver *SourceObservationV2
	if err := nilReceiver.UnmarshalJSON([]byte(sourceObservationGolden)); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("nil receiver: %v", err)
	}
}
