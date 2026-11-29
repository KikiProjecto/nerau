package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/gagliardetto/solana-go"
)

func semanticTimeFixture() ExecutionTimeFactsV2 {
	return ExecutionTimeFactsV2{
		Version: "2", GenesisHash: "4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM",
		Signature: "5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5",
		Slot:      42, BlockTimeKnown: true, BlockTimeMicros: 1700000000123456,
	}
}

const semanticTimeGolden = `["2","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","42",true,"1700000000123456"]`

func TestExecutionTimeFactsV2IndependentGoldens(t *testing.T) {
	for _, tc := range []struct {
		name            string
		slot            uint64
		known           bool
		micros          uint64
		payload, digest string
		length          int
	}{
		{"unknown_zero", 0, false, 0,
			`["2","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","0",false,"0"]`,
			"d2644564978887385d1f04f9855470eb7f4d31fb47e806509571a37cec2de584", 155},
		{"known_zero", 1, true, 0,
			`["2","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","1",true,"0"]`,
			"a3c9d3b3658a43b3e9340c4f5abef700bde3201e8be588dc0c219f1086fc5bc0", 154},
		{"measured_time", 42, true, 1700000000123456, semanticTimeGolden,
			"085c4de4fdaa5709cd50fdec3a5a930cb61d978c29c78b60cde15dac63369ce7", 170},
		{"large_exact_integers", 9007199254740993, true, math.MaxUint64,
			`["2","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","9007199254740993",true,"18446744073709551615"]`,
			"70406cd3ee7df8ff35f71d6ab240ece428b179678dbb7028095ce660d5553de8", 188},
		{"maximum_slot_unknown", math.MaxUint64, false, 0,
			`["2","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","18446744073709551615",false,"0"]`,
			"524f6319266fc99c37288eb6682c4283e55a61b87a6a19f955dc16dae664dfcc", 174},
		{"zero_slot_known_zero", 0, true, 0,
			`["2","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5","0",true,"0"]`,
			"031da5cddc6af585eef54b8cefaa20e5aff47df47f08963622b5e3831ce926eb", 154},
	} {
		t.Run(tc.name, func(t *testing.T) {
			facts := semanticTimeFixture()
			facts.Slot, facts.BlockTimeKnown, facts.BlockTimeMicros = tc.slot, tc.known, tc.micros
			if err := facts.Validate(); err != nil {
				t.Fatalf("valid independent facts: %v", err)
			}
			data, err := facts.CanonicalJSON()
			if err != nil || string(data) != tc.payload || len(data) != tc.length {
				t.Fatalf("independent bytes: %s %v", data, err)
			}
			if digest, err := facts.Digest(); err != nil || digest != tc.digest {
				t.Fatalf("independent digest: %s %v", digest, err)
			}
			parsed, err := ParseExecutionTimeFactsV2([]byte(tc.payload))
			if err != nil || parsed != facts {
				t.Fatalf("independent parse: %+v %v", parsed, err)
			}
			encoded, err := json.Marshal(facts)
			if err != nil || !bytes.Equal(encoded, data) {
				t.Fatalf("JSON bytes: %s %v", encoded, err)
			}
			var restored ExecutionTimeFactsV2
			if err := json.Unmarshal(data, &restored); err != nil || restored != facts {
				t.Fatalf("JSON parse: %+v %v", restored, err)
			}
			data[1] = 'x'
			if fresh, err := facts.CanonicalJSON(); err != nil || string(fresh) != tc.payload {
				t.Fatalf("canonical return aliased record: %s %v", fresh, err)
			}
			input := []byte(tc.payload)
			parsed, err = ParseExecutionTimeFactsV2(input)
			if err != nil {
				t.Fatal(err)
			}
			for n := range input {
				input[n] = 'x'
			}
			if fresh, err := parsed.CanonicalJSON(); err != nil || string(fresh) != tc.payload {
				t.Fatalf("input mutation changed parsed facts: %s %v", fresh, err)
			}
		})
	}
}

func TestExecutionTimeFactsV2Validation(t *testing.T) {
	for name, edit := range map[string]func(*ExecutionTimeFactsV2){
		"version missing":                    func(f *ExecutionTimeFactsV2) { f.Version = "" },
		"version unknown":                    func(f *ExecutionTimeFactsV2) { f.Version = "3" },
		"version padded":                     func(f *ExecutionTimeFactsV2) { f.Version = "02" },
		"genesis missing":                    func(f *ExecutionTimeFactsV2) { f.GenesisHash = "" },
		"genesis malformed":                  func(f *ExecutionTimeFactsV2) { f.GenesisHash = "not-a-genesis" },
		"genesis zero":                       func(f *ExecutionTimeFactsV2) { f.GenesisHash = strings.Repeat("1", 32) },
		"genesis extra byte":                 func(f *ExecutionTimeFactsV2) { f.GenesisHash = "1" + f.GenesisHash },
		"genesis uppercase-invalid alphabet": func(f *ExecutionTimeFactsV2) { f.GenesisHash = "0" + f.GenesisHash[1:] },
		"genesis padded":                     func(f *ExecutionTimeFactsV2) { f.GenesisHash += " " },
		"genesis oversized":                  func(f *ExecutionTimeFactsV2) { f.GenesisHash = strings.Repeat("a", 4097) },
		"genesis above base58 ceiling":       func(f *ExecutionTimeFactsV2) { f.GenesisHash = strings.Repeat("a", 45) },
		"signature missing":                  func(f *ExecutionTimeFactsV2) { f.Signature = "" },
		"signature malformed":                func(f *ExecutionTimeFactsV2) { f.Signature = "not-a-signature" },
		"signature zero":                     func(f *ExecutionTimeFactsV2) { f.Signature = strings.Repeat("1", 64) },
		"signature short key":                func(f *ExecutionTimeFactsV2) { f.Signature = f.GenesisHash },
		"signature extra byte":               func(f *ExecutionTimeFactsV2) { f.Signature = "1" + f.Signature },
		"signature padded":                   func(f *ExecutionTimeFactsV2) { f.Signature += "\n" },
		"signature oversized":                func(f *ExecutionTimeFactsV2) { f.Signature = strings.Repeat("a", 4097) },
		"signature above base58 ceiling":     func(f *ExecutionTimeFactsV2) { f.Signature = strings.Repeat("a", 89) },
		"signature invalid UTF8":             func(f *ExecutionTimeFactsV2) { f.Signature = string([]byte{0xff}) },
		"unknown nonzero time":               func(f *ExecutionTimeFactsV2) { f.BlockTimeKnown = false },
	} {
		t.Run(name, func(t *testing.T) {
			facts := semanticTimeFixture()
			edit(&facts)
			assertSemanticTimeInvalid(t, facts)
		})
	}
	assertSemanticTimeInvalid(t, ExecutionTimeFactsV2{})
}

func TestExecutionTimeFactsV2PublicIdentityBoundaries(t *testing.T) {
	var maximumHash solana.Hash
	var maximumSignature solana.Signature
	for n := range maximumHash {
		maximumHash[n] = 255
	}
	for n := range maximumSignature {
		maximumSignature[n] = 255
	}
	for _, tc := range []struct {
		genesis, signature             string
		genesisLength, signatureLength int
	}{
		{(solana.Hash{31: 1}).String(), (solana.Signature{63: 1}).String(), 32, 64},
		{maximumHash.String(), maximumSignature.String(), 44, 88},
	} {
		if len(tc.genesis) != tc.genesisLength || len(tc.signature) != tc.signatureLength {
			t.Fatal("public fixture boundary lengths changed")
		}
		facts := semanticTimeFixture()
		facts.GenesisHash, facts.Signature = tc.genesis, tc.signature
		data, err := facts.CanonicalJSON()
		if err != nil {
			t.Fatalf("canonical public identity boundary: %v", err)
		}
		if parsed, err := ParseExecutionTimeFactsV2(data); err != nil || parsed != facts {
			t.Fatalf("public boundary parse: %+v %v", parsed, err)
		}
	}
}

func assertSemanticTimeInvalid(t *testing.T, facts ExecutionTimeFactsV2) {
	t.Helper()
	if err := facts.Validate(); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("invalid facts validated: %v", err)
	}
	if data, err := facts.CanonicalJSON(); !errors.Is(err, ErrUnavailable) || len(data) != 0 {
		t.Fatalf("invalid facts acquired bytes: %q %v", data, err)
	}
	if digest, err := facts.Digest(); !errors.Is(err, ErrUnavailable) || digest != "" {
		t.Fatalf("invalid facts acquired digest: %s %v", digest, err)
	}
	if data, err := facts.MarshalJSON(); !errors.Is(err, ErrUnavailable) || len(data) != 0 {
		t.Fatalf("invalid facts marshaled: %q %v", data, err)
	}
	raw, err := json.Marshal([]any{facts.Version, facts.GenesisHash, facts.Signature,
		strconv.FormatUint(facts.Slot, 10), facts.BlockTimeKnown, strconv.FormatUint(facts.BlockTimeMicros, 10)})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := ParseExecutionTimeFactsV2(raw); !errors.Is(err, ErrUnavailable) || got != (ExecutionTimeFactsV2{}) {
		t.Fatalf("invalid typed fields accepted from raw array: %+v %v", got, err)
	}
}

func TestExecutionTimeFactsV2BindsFields(t *testing.T) {
	facts := semanticTimeFixture()
	before, err := facts.Digest()
	if err != nil {
		t.Fatal(err)
	}
	for _, edit := range []func(*ExecutionTimeFactsV2){
		func(f *ExecutionTimeFactsV2) { f.GenesisHash = "8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh" },
		func(f *ExecutionTimeFactsV2) { f.Signature = (solana.Signature{8}).String() },
		func(f *ExecutionTimeFactsV2) { f.Slot++ },
		func(f *ExecutionTimeFactsV2) { f.BlockTimeMicros++ },
	} {
		changed := facts
		edit(&changed)
		if after, err := changed.Digest(); err != nil || after == before {
			t.Fatalf("changed field not bound: %+v %s %v", changed, after, err)
		}
	}
	facts.Slot, facts.BlockTimeMicros, facts.BlockTimeKnown = 0, 0, false
	unknown, err := facts.Digest()
	if err != nil {
		t.Fatal(err)
	}
	facts.BlockTimeKnown = true
	known, err := facts.Digest()
	if err != nil || known == unknown {
		t.Fatalf("known zero collapsed into absence: %s %v", known, err)
	}
}

func TestExecutionTimeFactsV2StrictRawAndAtomicReceiver(t *testing.T) {
	bad := []string{
		`null`, `{}`, `{"Version":"2","Version":"2"}`, `{"Version":"2","unknown":true}`, `[]`,
		semanticTimeGolden[:len(semanticTimeGolden)-1] + `,"extra"]`,
		strings.Replace(semanticTimeGolden, `,"1700000000123456"]`, `]`, 1),
		" " + semanticTimeGolden, "\n" + semanticTimeGolden, semanticTimeGolden + "\t", semanticTimeGolden + `[]`,
		strings.Replace(semanticTimeGolden, `,"42"`, `, "42"`, 1),
		strings.Replace(semanticTimeGolden, `"2"`, `2`, 1),
		strings.Replace(semanticTimeGolden, `"2"`, `"\u0032"`, 1),
		strings.Replace(semanticTimeGolden, `"2"`, `["2"]`, 1),
		strings.Replace(semanticTimeGolden, `"2"`, `{"a":"b","a":"c"}`, 1),
		strings.Replace(semanticTimeGolden, `true`, `"true"`, 1),
		strings.Replace(semanticTimeGolden, `true`, `1`, 1),
		strings.Replace(semanticTimeGolden, `true`, `null`, 1),
		strings.Replace(semanticTimeGolden, `true`, `[true]`, 1),
		strings.Replace(semanticTimeGolden, `true`, `false`, 1),
		strings.Replace(semanticTimeGolden, `"42",true`, `true,"42"`, 1),
		strings.Replace(semanticTimeGolden, `"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM"`, `"\ud800"`, 1),
		strings.Replace(semanticTimeGolden, `"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM"`, string([]byte{'"', 0xff, '"'}), 1),
		strings.Replace(semanticTimeGolden, `"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM"`, `"4u\nQe"`, 1),
		strings.Replace(semanticTimeGolden, `"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM"`, `"4u\u0051e"`, 1),
		strings.Replace(semanticTimeGolden, `"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM"`, `null`, 1),
		strings.Replace(semanticTimeGolden, `"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5"`, `null`, 1),
		strings.Replace(semanticTimeGolden, `"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5"`, `["signature"]`, 1),
		strings.Replace(semanticTimeGolden, `"4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM"`, `"`+strings.Repeat("a", 4097)+`"`, 1),
		strings.Replace(semanticTimeGolden, `"5e2f1JQUabdVEi4sMQrj8cSx5tHSzpWJwffgDKS4zhv2dZ9mk5dM9Bdf4drXbUkKZmCw9nDr5igk1vDfZwRdNd5"`, `"`+strings.Repeat("a", 4097)+`"`, 1),
		strings.Repeat("[", 17) + `"2"` + strings.Repeat("]", 17),
		`[` + strings.Repeat(`"x",`, 256) + `"x"]`, strings.Repeat(" ", 262145),
	}
	for _, invalid := range []string{`0`, `42`, `9007199254740993`, `null`, `false`, `[]`, `""`, `"-0"`, `"-1"`, `"+1"`, `"00"`, `"01"`, `"1.0"`, `"1e2"`, `"1E2"`, `"18446744073709551616"`, `" 1"`, `"1 "`, `"１"`} {
		bad = append(bad, strings.Replace(semanticTimeGolden, `"42"`, invalid, 1))
		bad = append(bad, strings.Replace(semanticTimeGolden, `"1700000000123456"`, invalid, 1))
	}
	for _, raw := range bad {
		if facts, err := ParseExecutionTimeFactsV2([]byte(raw)); !errors.Is(err, ErrUnavailable) || facts != (ExecutionTimeFactsV2{}) {
			t.Fatalf("invalid raw facts accepted: %q -> %+v %v", raw, facts, err)
		}
		prior := semanticTimeFixture()
		if err := prior.UnmarshalJSON([]byte(raw)); !errors.Is(err, ErrUnavailable) || prior != semanticTimeFixture() {
			t.Fatalf("failed decode changed prior receiver: %q %+v %v", raw, prior, err)
		}
		var zero ExecutionTimeFactsV2
		if err := zero.UnmarshalJSON([]byte(raw)); !errors.Is(err, ErrUnavailable) || zero != (ExecutionTimeFactsV2{}) {
			t.Fatalf("failed decode changed zero receiver: %q %+v %v", raw, zero, err)
		}
	}
	var absent *ExecutionTimeFactsV2
	if err := absent.UnmarshalJSON([]byte(semanticTimeGolden)); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("nil receiver: %v", err)
	}
}

func TestExecutionTimeFactsV2ErrorsDoNotEchoInputs(t *testing.T) {
	marker := "UNTRUSTED_PAYLOAD_DO_NOT_ECHO/credential-like-text"
	for _, edit := range []func(*ExecutionTimeFactsV2){
		func(f *ExecutionTimeFactsV2) { f.Version = marker },
		func(f *ExecutionTimeFactsV2) { f.GenesisHash = marker },
		func(f *ExecutionTimeFactsV2) { f.Signature = marker },
	} {
		facts := semanticTimeFixture()
		edit(&facts)
		errorsToCheck := []error{facts.Validate()}
		_, err := facts.CanonicalJSON()
		errorsToCheck = append(errorsToCheck, err)
		_, err = facts.Digest()
		errorsToCheck = append(errorsToCheck, err)
		for _, err := range errorsToCheck {
			if !errors.Is(err, ErrUnavailable) || strings.Contains(err.Error(), marker) {
				t.Fatalf("input leak: %v", err)
			}
		}
	}
	for _, raw := range []string{`{"` + marker + `":true}`, strings.Replace(semanticTimeGolden, `"2"`, `"`+marker+`"`, 1)} {
		_, err := ParseExecutionTimeFactsV2([]byte(raw))
		if !errors.Is(err, ErrUnavailable) || strings.Contains(err.Error(), marker) {
			t.Fatalf("raw input leak: %v", err)
		}
	}
}

func TestExecutionTimeFactsV2FixedFieldTypes(t *testing.T) {
	var fields []json.RawMessage
	if err := json.Unmarshal([]byte(semanticTimeGolden), &fields); err != nil {
		t.Fatal(err)
	}
	for index := range fields {
		invalid := []string{`null`, `{}`, `{"x":true,"x":false}`, `[]`, `[false]`, `[true,"0"]`, `0`, `2`, `1.5`}
		if index == 4 {
			invalid = append(invalid, `"true"`, `"false"`, `"0"`, `"1"`)
		} else {
			invalid = append(invalid, `true`, `false`)
		}
		for n, replacement := range invalid {
			t.Run(strconv.Itoa(index)+"/"+strconv.Itoa(n), func(t *testing.T) {
				parts := make([]string, len(fields))
				for i := range fields {
					parts[i] = string(fields[i])
				}
				parts[index] = replacement
				raw := []byte("[" + strings.Join(parts, ",") + "]")
				if got, err := ParseExecutionTimeFactsV2(raw); got != (ExecutionTimeFactsV2{}) || !errors.Is(err, ErrUnavailable) {
					t.Fatalf("wrong fixed-field type accepted: %+v %v", got, err)
				}
			})
		}
	}
}

func TestExecutionTimeFactsV2IntegerInclusiveEdges(t *testing.T) {
	for _, value := range []uint64{0, 1, 1<<53 - 1, 1 << 53, 1<<53 + 1, math.MaxUint64 - 1, math.MaxUint64} {
		t.Run(strconv.FormatUint(value, 10), func(t *testing.T) {
			facts := semanticTimeFixture()
			facts.Slot, facts.BlockTimeMicros = value, value
			data, err := facts.CanonicalJSON()
			if err != nil {
				t.Fatal(err)
			}
			if got, err := ParseExecutionTimeFactsV2(data); err != nil || got != facts {
				t.Fatalf("integer precision lost: %+v %v", got, err)
			}
			parts := strings.Split(string(data), ",")
			quoted := `"` + strconv.FormatUint(value, 10) + `"`
			if parts[3] != quoted || parts[5] != quoted+"]" {
				t.Fatalf("integer did not retain exact string spelling: %s", data)
			}
		})
	}
}

func TestExecutionTimeFactsV2TruncationAndRedactedAtomicErrors(t *testing.T) {
	for length := 0; length < len(semanticTimeGolden); length++ {
		prior := semanticTimeFixture()
		if err := prior.UnmarshalJSON([]byte(semanticTimeGolden[:length])); !errors.Is(err, ErrUnavailable) || prior != semanticTimeFixture() {
			t.Fatalf("truncated input changed receiver at %d: %v", length, err)
		}
	}
	var fields []json.RawMessage
	if err := json.Unmarshal([]byte(semanticTimeGolden), &fields); err != nil {
		t.Fatal(err)
	}
	const marker = "ATTACKER_CONTROLLED_DO_NOT_ECHO"
	for index := range fields {
		parts := make([]string, len(fields))
		for i := range fields {
			parts[i] = string(fields[i])
		}
		parts[index] = `"` + marker + `"`
		raw := []byte("[" + strings.Join(parts, ",") + "]")
		prior := semanticTimeFixture()
		err := prior.UnmarshalJSON(raw)
		if !errors.Is(err, ErrUnavailable) || strings.Contains(err.Error(), marker) || prior != semanticTimeFixture() {
			t.Fatalf("field %d leaked input or changed receiver: %v", index, err)
		}
	}
}
