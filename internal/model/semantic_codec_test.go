package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
)

// Public byte patterns are identity fixtures only; no signing keys are used.
func semanticCoreFixture() CoreIdentityV2 {
	return CoreIdentityV2{
		Version: "2", Chain: ChainSolana, Network: "localnet",
		GenesisHash: "4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM",
		Wallet:      "8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh",
		OperatorID:  7, OrderID: "order-fixture", OriginID: "event:fixture",
	}
}

const semanticCoreGolden = `["2","solana","localnet","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","7","order-fixture","event:fixture"]`

func TestCoreIdentityV2Golden(t *testing.T) {
	core := semanticCoreFixture()
	data, err := core.CanonicalJSON()
	if err != nil || string(data) != semanticCoreGolden || len(data) != 153 {
		t.Fatalf("canonical identity: %s %v", data, err)
	}
	// Literal digests independently calculated from literal bytes with Python
	// hashlib, not another invocation of the codec under test.
	if got, err := core.Digest(); err != nil || got != "1019cab2763912907753d4799c2697bf586e2f26b634ee724bfdcac39ffbb714" {
		t.Fatalf("identity digest: %s %v", got, err)
	}
	parsed, err := ParseCoreIdentityV2([]byte(semanticCoreGolden))
	if err != nil || parsed != core {
		t.Fatalf("canonical parse: %+v %v", parsed, err)
	}
	encoded, err := json.Marshal(core)
	if err != nil || !bytes.Equal(encoded, data) {
		t.Fatalf("JSON encoding: %s %v", encoded, err)
	}
	var restored CoreIdentityV2
	if err := json.Unmarshal(data, &restored); err != nil || restored != core {
		t.Fatalf("JSON decoding: %+v %v", restored, err)
	}
	// Returned bytes do not alias subsequent canonical encodings.
	data[1] = 'x'
	fresh, err := core.CanonicalJSON()
	if err != nil || string(fresh) != semanticCoreGolden {
		t.Fatalf("mutable canonical bytes: %s %v", fresh, err)
	}
}

func TestCoreIdentityV2IndependentOperatorGoldens(t *testing.T) {
	// Additional literals supplied by an independent fixture-design worker and
	// recomputed by the integration owner, without using this implementation.
	for _, tc := range []struct {
		network, order, origin string
		operator               int64
		payload, digest        string
		length                 int
	}{
		{"devnet", "A", "a", 9007199254740993,
			`["2","solana","devnet","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","9007199254740993","A","a"]`,
			"e9f3462be7cab2d01ca1ababda5f442724cf77fd190e9889068150287ae500f8", 142},
		{"testnet", "Z_0.:", "event-9", math.MaxInt64,
			`["2","solana","testnet","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","9223372036854775807","Z_0.:","event-9"]`,
			"a5ef6e3bdd4d0a61bcea02f6b5cee709661916a8713e46eaf9933b28f7a0faae", 156},
	} {
		core := semanticCoreFixture()
		core.Network, core.OperatorID, core.OrderID, core.OriginID = tc.network, tc.operator, tc.order, tc.origin
		if data, err := core.CanonicalJSON(); err != nil || string(data) != tc.payload || len(data) != tc.length {
			t.Fatalf("independent bytes: %s %v", data, err)
		}
		if digest, err := core.Digest(); err != nil || digest != tc.digest {
			t.Fatalf("independent digest: %s %v", digest, err)
		}
		if parsed, err := ParseCoreIdentityV2([]byte(tc.payload)); err != nil || parsed != core {
			t.Fatalf("independent parsed identity: %+v %v", parsed, err)
		}
	}
}

func TestCoreIdentityV2BindsEveryFieldAndExactOperator(t *testing.T) {
	core := semanticCoreFixture()
	before, err := core.Digest()
	if err != nil {
		t.Fatal(err)
	}
	for _, edit := range []func(*CoreIdentityV2){
		func(i *CoreIdentityV2) { i.Network = "devnet" },
		func(i *CoreIdentityV2) { i.GenesisHash = i.Wallet },
		func(i *CoreIdentityV2) { i.Wallet = i.GenesisHash },
		func(i *CoreIdentityV2) { i.OperatorID++ },
		func(i *CoreIdentityV2) { i.OrderID = "other-order" },
		func(i *CoreIdentityV2) { i.OriginID = "other:origin" },
	} {
		changed := core
		edit(&changed)
		if after, err := changed.Digest(); err != nil || after == before {
			t.Fatalf("changed identity not bound: %+v %s %v", changed, after, err)
		}
	}
	for _, operator := range []int64{1, 9007199254740993, math.MaxInt64} {
		core.OperatorID = operator
		data, err := core.CanonicalJSON()
		if err != nil {
			t.Fatal(err)
		}
		if parsed, err := ParseCoreIdentityV2(data); err != nil || parsed.OperatorID != operator {
			t.Fatalf("operator lost integer precision: %s %+v %v", data, parsed, err)
		}
	}
}

func TestCoreIdentityV2Validation(t *testing.T) {
	for name, edit := range map[string]func(*CoreIdentityV2){
		"version absent":       func(i *CoreIdentityV2) { i.Version = "" },
		"version unknown":      func(i *CoreIdentityV2) { i.Version = "3" },
		"version padded":       func(i *CoreIdentityV2) { i.Version = "02" },
		"chain":                func(i *CoreIdentityV2) { i.Chain = "ethereum" },
		"network absent":       func(i *CoreIdentityV2) { i.Network = "" },
		"network unknown":      func(i *CoreIdentityV2) { i.Network = "mainnet" },
		"genesis malformed":    func(i *CoreIdentityV2) { i.GenesisHash = "not-a-hash" },
		"genesis zero":         func(i *CoreIdentityV2) { i.GenesisHash = strings.Repeat("1", 32) },
		"genesis noncanonical": func(i *CoreIdentityV2) { i.GenesisHash = "1" + i.GenesisHash },
		"genesis oversized":    func(i *CoreIdentityV2) { i.GenesisHash = strings.Repeat("a", 4097) },
		"wallet missing":       func(i *CoreIdentityV2) { i.Wallet = "" },
		"wallet zero":          func(i *CoreIdentityV2) { i.Wallet = strings.Repeat("1", 32) },
		"wallet padded":        func(i *CoreIdentityV2) { i.Wallet += " " },
		"wallet oversized":     func(i *CoreIdentityV2) { i.Wallet = strings.Repeat("a", 4097) },
		"operator zero":        func(i *CoreIdentityV2) { i.OperatorID = 0 },
		"operator negative":    func(i *CoreIdentityV2) { i.OperatorID = -1 },
		"order empty":          func(i *CoreIdentityV2) { i.OrderID = "" },
		"order long":           func(i *CoreIdentityV2) { i.OrderID = strings.Repeat("a", 129) },
		"origin long":          func(i *CoreIdentityV2) { i.OriginID = strings.Repeat("a", 257) },
		"origin control":       func(i *CoreIdentityV2) { i.OriginID = "line\nnext" },
		"origin unicode":       func(i *CoreIdentityV2) { i.OriginID = "é" },
		"invalid UTF8":         func(i *CoreIdentityV2) { i.OrderID = string([]byte{0xff}) },
	} {
		t.Run(name, func(t *testing.T) {
			core := semanticCoreFixture()
			edit(&core)
			if err := core.Validate(); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("invalid identity validated: %v", err)
			}
			if data, err := core.CanonicalJSON(); err == nil || len(data) != 0 {
				t.Fatalf("invalid identity encoded: %s %v", data, err)
			}
			if digest, err := core.Digest(); err == nil || digest != "" {
				t.Fatalf("invalid identity acquired digest: %s %v", digest, err)
			}
		})
	}
	for _, network := range []string{"localnet", "mainnet-beta", "devnet", "testnet"} {
		core := semanticCoreFixture()
		core.Network, core.OperatorID = network, math.MaxInt64
		core.OrderID, core.OriginID = strings.Repeat("a", 128), strings.Repeat("b", 256)
		data, err := core.CanonicalJSON()
		if err != nil || !bytes.Contains(data, []byte(`"9223372036854775807"`)) {
			t.Fatalf("valid identity boundary: %s %v", data, err)
		}
		if restored, err := ParseCoreIdentityV2(data); err != nil || restored != core {
			t.Fatalf("identity boundary parse: %+v %v", restored, err)
		}
	}
}

func TestCoreIdentityV2StrictRawDecode(t *testing.T) {
	bad := []string{
		`null`, `{}`, `{"version":"2","version":"2"}`, `{"unknown":true}`,
		`[]`, semanticCoreGolden[:len(semanticCoreGolden)-1] + `,"extra"]`,
		strings.Replace(semanticCoreGolden, `"7"`, `7`, 1),
		strings.Replace(semanticCoreGolden, `"7"`, `"07"`, 1),
		strings.Replace(semanticCoreGolden, `"7"`, `"+7"`, 1),
		strings.Replace(semanticCoreGolden, `"7"`, `"-0"`, 1),
		strings.Replace(semanticCoreGolden, `"7"`, `"9223372036854775808"`, 1),
		strings.Replace(semanticCoreGolden, `"7"`, `"18446744073709551616"`, 1),
		strings.Replace(semanticCoreGolden, `"2"`, `2`, 1),
		strings.Replace(semanticCoreGolden, `"2"`, `"\u0032"`, 1),
		strings.Replace(semanticCoreGolden, `"2"`, `["2"]`, 1),
		strings.Replace(semanticCoreGolden, `"2"`, `false`, 1),
		" " + semanticCoreGolden, semanticCoreGolden + "\n", semanticCoreGolden + `[]`,
		strings.Replace(semanticCoreGolden, `,"solana"`, `, "solana"`, 1),
	}
	for _, data := range bad {
		if got, err := ParseCoreIdentityV2([]byte(data)); !errors.Is(err, ErrUnavailable) || got != (CoreIdentityV2{}) {
			t.Fatalf("invalid raw identity accepted: %q -> %+v %v", data, got, err)
		}
		prior := semanticCoreFixture()
		// Direct method preserves the original raw bytes, unlike an outer JSON
		// decoder which may consume whitespace before calling UnmarshalJSON.
		if err := prior.UnmarshalJSON([]byte(data)); err == nil || prior != semanticCoreFixture() {
			t.Fatalf("failed decode changed receiver: %q %+v %v", data, prior, err)
		}
	}
	var absent *CoreIdentityV2
	if err := absent.UnmarshalJSON([]byte(semanticCoreGolden)); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("nil receiver: %v", err)
	}
}

func TestSemanticCodecV2EscapingGolden(t *testing.T) {
	text := "quote\" slash/ backslash\\ <>& \u2028\u2029 \b\t\n\f\r\x00\x01\x1f é"
	want := "[\"quote\\\" slash/ backslash\\\\ <>& \u2028\u2029 \\b\\t\\n\\f\\r\\u0000\\u0001\\u001f é\",true,false,[\"2\",\"18446744073709551615\",\"9007199254740993\"]]"
	value := semanticArray(semanticText(text), semanticBool(true), semanticBool(false),
		semanticArray(semanticText("2"), semanticText("18446744073709551615"), semanticText("9007199254740993")))
	got, err := encodeSemantic(value)
	if err != nil || string(got) != want {
		t.Fatalf("escaping golden:\n%q\n%q\n%v", got, want, err)
	}
	if hash, err := semanticDigest("nerau/codec-fixture/v2", value); err != nil || hash != "67537a890ace95eb425b00e650ad169047f5db0a2e5e9d02e83ff4ec75cbcb5b" {
		t.Fatalf("escaping digest: %s %v", hash, err)
	}
	parsed, err := decodeSemantic(got)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := encodeSemantic(parsed); err != nil || !bytes.Equal(again, got) {
		t.Fatalf("escaping roundtrip: %q %v", again, err)
	}
	for _, domain := range []string{"", "nerau/core-identity/v1", "nerau/core-identity/v2\n", "nerau/core-identity/v2\nother", "NERAU/core/v2", "nerau//v2", "nerau/é/v2"} {
		if hash, err := semanticDigest(domain, value); err == nil || hash != "" {
			t.Fatalf("invalid domain: %q %s %v", domain, hash, err)
		}
	}
	for _, input := range []string{`["\/"]`, `["\u0026"]`, `["\u2028"]`, `["\u000a"]`, `["\u001F"]`, `["\ud800"]`, `["\udc00"]`, `["\ud83d\ude00"]`, "[\"\x00\"]", "[\"\xff\"]", "[\"\xc0\xaf\"]"} {
		if _, err := decodeSemantic([]byte(input)); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("noncanonical escape/UTF8 accepted: %q %v", input, err)
		}
	}
	// Every control byte is frozen by the same encoder and parser policy.
	for c := byte(0); c < 32; c++ {
		value := semanticArray(semanticText(string([]byte{c})))
		data, err := encodeSemantic(value)
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := decodeSemantic(data)
		if err != nil || parsed.items[0].text != string([]byte{c}) {
			t.Fatalf("control %d: %q %v", c, data, err)
		}
	}
	// No Unicode normalization or surrogate spelling is silently substituted.
	for _, text := range []string{"é", "e\u0301", "😀", "\ufffd", "\x7f"} {
		data, err := encodeSemantic(semanticArray(semanticText(text)))
		if err != nil || string(data) != `["`+text+`"]` {
			t.Fatalf("literal Unicode: %q %v", data, err)
		}
		parsed, err := decodeSemantic(data)
		if err != nil || parsed.items[0].text != text {
			t.Fatalf("Unicode changed: %q %v", data, err)
		}
	}
}

func TestSemanticCodecV2RejectsUnsupportedValues(t *testing.T) {
	for _, input := range []string{`"text"`, `true`, `1`, `null`, `[]false`, `[null]`, `[0]`, `[1.5]`, `[1e3]`, `[{}]`, `[{"a":true,"a":false}]`, `[[]`, `[,]`, `[true,]`, `[tru]`, `["unterminated]`, "[\n]"} {
		if _, err := decodeSemantic([]byte(input)); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("unsupported grammar accepted: %q %v", input, err)
		}
	}
	for _, value := range []semanticValue{{}, semanticText("scalar root"), semanticArray(semanticValue{}), semanticArray(semanticText(string([]byte{0xff})))} {
		if data, err := encodeSemantic(value); !errors.Is(err, ErrUnavailable) || len(data) != 0 {
			t.Fatalf("invalid tree encoded: %q %v", data, err)
		}
	}
}

func TestSemanticCodecV2Numbers(t *testing.T) {
	for text, want := range map[string]uint64{"0": 0, "1": 1, "9007199254740993": 9007199254740993, "18446744073709551615": math.MaxUint64} {
		if got, err := parseSemanticUint(text); err != nil || got != want {
			t.Fatalf("uint %q: %d %v", text, got, err)
		}
	}
	for _, text := range []string{"", "00", "01", "+1", "-0", "-1", " 1", "1 ", "1.0", "1e3", "18446744073709551616", "١", "１"} {
		if _, err := parseSemanticUint(text); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("invalid uint %q: %v", text, err)
		}
	}
	for _, text := range []string{"0", "1", "-1", "18446744073709551615", "-18446744073709551616", strings.Repeat("9", 4096)} {
		if n, err := parseSemanticSigned(text); err != nil || n.String() != text {
			t.Fatalf("signed %q: %v %v", text, n, err)
		}
	}
	for _, text := range []string{"", "-0", "-00", "01", "-01", "+1", "--1", "1.0", "1e3", " 1", strings.Repeat("9", 4097)} {
		if _, err := parseSemanticSigned(text); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("invalid signed %q: %v", text, err)
		}
	}
	for text, rational := range map[string]string{"0": "0", "1": "1", "0.01": "1/100", "0.000000001": "1/1000000000", "12345678901234567890.123": "12345678901234567890123/1000"} {
		if n, err := parseSemanticDecimal(text); err != nil || n.RatString() != rational {
			t.Fatalf("decimal %q: %v %v", text, n, err)
		}
	}
	for _, text := range []string{"", "-0", "-1", "+1", "00", "01.1", ".1", "1.", "0.0", "1.00", "1.10", "1e0", "1E2", "1/2", "NaN", "Inf", " 1", "1 ", "١", strings.Repeat("9", 4097)} {
		if _, err := parseSemanticDecimal(text); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("invalid decimal %q: %v", text, err)
		}
	}
	for _, text := range []string{strings.Repeat("9", 4096), "0." + strings.Repeat("0", 4093) + "1"} {
		if _, err := parseSemanticDecimal(text); err != nil {
			t.Fatalf("decimal scalar boundary: %v", err)
		}
	}
	// Signed accumulation retains more than 64 bits; no machine-int overflow.
	a, _ := parseSemanticSigned("18446744073709551615")
	b, _ := parseSemanticSigned("1")
	if got := a.Add(a, b).String(); got != "18446744073709551616" {
		t.Fatalf("inexact sum: %s", got)
	}
}

func TestSemanticCodecV2Options(t *testing.T) {
	zero := semanticText("0")
	absent, present := semanticOption(nil), semanticOption(&zero)
	nested := semanticOption(&present)
	for _, tc := range []struct {
		value semanticValue
		want  string
		known bool
	}{
		{absent, `[false]`, false}, {present, `[true,"0"]`, true}, {nested, `[true,[true,"0"]]`, true},
	} {
		data, err := encodeSemantic(tc.value)
		if err != nil || string(data) != tc.want {
			t.Fatalf("option encoding: %s %v", data, err)
		}
		parsed, err := decodeSemantic(data)
		if err != nil {
			t.Fatal(err)
		}
		_, known, err := readSemanticOption(parsed)
		if err != nil || known != tc.known {
			t.Fatalf("option known: %t %v", known, err)
		}
	}
	for _, raw := range []string{`[]`, `[true]`, `[false,"0"]`, `[true,"0","1"]`, `["true","0"]`, `[[false]]`} {
		value, err := decodeSemantic([]byte(raw))
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := readSemanticOption(value); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("malformed option accepted: %s %v", raw, err)
		}
	}
	for _, raw := range []string{`[true,[false]]`, `[true,[true,"0"]]`, `[true,[false,"0"]]`} {
		value, err := decodeSemantic([]byte(raw))
		if err != nil {
			t.Fatal(err)
		}
		inner, known, err := readSemanticOption(value)
		if err != nil || !known {
			t.Fatalf("outer option: %v", err)
		}
		leaf, innerKnown, err := readSemanticOption(inner)
		if strings.Contains(raw, `false,"0"`) {
			if err == nil {
				t.Fatal("nested malformed absence accepted")
			}
		} else if err != nil || (innerKnown && (leaf.kind != semanticStringKind || leaf.text != "0")) {
			t.Fatalf("nested option: %+v %t %v", leaf, innerKnown, err)
		}
	}
}

func TestSemanticCodecV2ResourceLimits(t *testing.T) {
	for _, text := range []string{strings.Repeat("a", 4096), strings.Repeat("é", 2048)} {
		data, err := encodeSemantic(semanticArray(semanticText(text)))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := decodeSemantic(data); err != nil {
			t.Fatal(err)
		}
	}
	for _, text := range []string{strings.Repeat("a", 4097), strings.Repeat("é", 2049)} {
		if _, err := encodeSemantic(semanticArray(semanticText(text))); err == nil {
			t.Fatal("oversized string encoded")
		}
		if _, err := decodeSemantic([]byte(`["` + text + `"]`)); err == nil {
			t.Fatal("oversized string decoded")
		}
	}
	// Decoded length, not escaped wire length, bounds a scalar string.
	controls := semanticArray(semanticText(strings.Repeat("\x00", 4096)))
	if data, err := encodeSemantic(controls); err != nil {
		t.Fatal(err)
	} else if _, err := decodeSemantic(data); err != nil {
		t.Fatal(err)
	}
	if _, err := decodeSemantic([]byte(`["` + strings.Repeat(`\u0000`, 4097) + `"]`)); err == nil {
		t.Fatal("escaped decoded string exceeded byte ceiling")
	}
	for count := 256; count <= 257; count++ {
		items := make([]semanticValue, count)
		for n := range items {
			items[n] = semanticBool(false)
		}
		_, err := encodeSemantic(semanticArray(items...))
		_, parseErr := decodeSemantic([]byte(`[` + strings.Repeat(`false,`, count-1) + `false]`))
		if (err == nil) != (count == 256) || (parseErr == nil) != (count == 256) {
			t.Fatalf("list count %d: %v %v", count, err, parseErr)
		}
	}
	for depth := 16; depth <= 17; depth++ {
		value := semanticText("leaf")
		for n := 0; n < depth; n++ {
			value = semanticArray(value)
		}
		_, err := encodeSemantic(value)
		_, parseErr := decodeSemantic([]byte(strings.Repeat("[", depth) + `"leaf"` + strings.Repeat("]", depth)))
		if (err == nil) != (depth == 16) || (parseErr == nil) != (depth == 16) {
			t.Fatalf("depth %d: %v %v", depth, err, parseErr)
		}
	}
	// 63 full strings plus the final 3903-byte string are exactly 262144
	// wire bytes: 2 brackets + 63 commas + 128 quotes + 63*4096 + 3903.
	for extra := 0; extra <= 1; extra++ {
		items := make([]semanticValue, 64)
		for n := 0; n < 63; n++ {
			items[n] = semanticText(strings.Repeat("x", 4096))
		}
		items[63] = semanticText(strings.Repeat("y", 3903+extra))
		data, err := encodeSemantic(semanticArray(items...))
		if extra == 0 {
			if err != nil || len(data) != 262144 {
				t.Fatalf("record limit %d: %v", len(data), err)
			}
			if _, err := decodeSemantic(data); err != nil {
				t.Fatal(err)
			}
			if _, err := decodeSemantic(append(data, ' ')); err == nil {
				t.Fatal("oversized record decoded")
			}
			oversized := append(append([]byte(nil), data[:len(data)-2]...), 'y', '"', ']')
			if _, err := decodeSemantic(oversized); err == nil {
				t.Fatal("otherwise canonical oversized record decoded")
			}
		} else if err == nil || len(data) != 0 {
			t.Fatal("oversized record encoded")
		}
	}
	cycle := semanticArray(semanticValue{})
	cycle.items[0] = cycle
	if _, err := encodeSemantic(cycle); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("cyclic tree: %v", err)
	}
}

func TestSemanticCodecV2PreservesV1References(t *testing.T) {
	// Literal v1 references were independently calculated with Python hashlib
	// from the existing ordered object schema. No v2 encoder participates.
	i := orderIntentFixture(SideSell)
	if digest, err := i.Digest(); err != nil || digest != "aca652bfad037bc8e7f1d8e118503a1da516a6475f03b60af0b077c13df50178" {
		t.Fatalf("v1 intent changed: %s %v", digest, err)
	}
	p := orderPreparedFixture(t, i)
	if digest, err := p.Digest(); err != nil || digest != "b98290f96d3b5db8a9d22cda87dce1fba3db5bba45da7e61790f808d4a04b1ff" {
		t.Fatalf("v1 preparation changed: %s %v", digest, err)
	}
}
