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

func semanticTrustFixture() ProviderTrustRootV2 {
	return ProviderTrustRootV2{
		Version: "2", SourceID: "source-fixture", HTTPSOrigin: "https://rpc.example.test",
		ExpectedGenesis: "4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM",
		Role:            "CHAIN_RPC", AssuranceKind: "OPERATOR_ACCEPTED_RPC", AcceptanceRevision: 1,
	}
}

const semanticTrustGolden = `["2","source-fixture","https://rpc.example.test","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","CHAIN_RPC","OPERATOR_ACCEPTED_RPC","1"]`

func TestProviderTrustRootV2IndependentGoldens(t *testing.T) {
	for _, tc := range []struct {
		role, assurance string
		revision        uint64
		payload, digest string
		length          int
	}{
		{"CHAIN_RPC", "OPERATOR_ACCEPTED_RPC", 1, semanticTrustGolden,
			"64c7ce541c31825f810667657c419227602a7a71a16eeb3d7c2946fb50686263", 135},
		{"QUOTE_HTTP", "OPERATOR_ACCEPTED_HTTP", 9007199254740993,
			`["2","source-fixture","https://rpc.example.test","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","QUOTE_HTTP","OPERATOR_ACCEPTED_HTTP","9007199254740993"]`,
			"18636b887fa5f328e88756b8da6002f16275b1d7ac130f6525f233c2c3d5ca4b", 152},
		{"MARKET_HTTP", "OPERATOR_ACCEPTED_HTTP", math.MaxUint64,
			`["2","source-fixture","https://rpc.example.test","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","MARKET_HTTP","OPERATOR_ACCEPTED_HTTP","18446744073709551615"]`,
			"80be0000ba81362e49713cf36433366f9861f7a9f1e474d46087841170894dc6", 157},
		{"SECURITY_HTTP", "OPERATOR_ACCEPTED_HTTP", 7,
			`["2","source-fixture","https://rpc.example.test","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","SECURITY_HTTP","OPERATOR_ACCEPTED_HTTP","7"]`,
			"1c1c09eb9f624997516f43d5d2de665173965494cf62d89323c24157ab93fcdf", 140},
	} {
		t.Run(tc.role, func(t *testing.T) {
			root := semanticTrustFixture()
			root.Role, root.AssuranceKind, root.AcceptanceRevision = tc.role, tc.assurance, tc.revision
			data, err := root.CanonicalJSON()
			if err != nil || string(data) != tc.payload || len(data) != tc.length {
				t.Fatalf("independent canonical bytes: %s %v", data, err)
			}
			if digest, err := root.Digest(); err != nil || digest != tc.digest {
				t.Fatalf("independent digest: %s %v", digest, err)
			}
			parsed, err := ParseProviderTrustRootV2([]byte(tc.payload))
			if err != nil || parsed != root {
				t.Fatalf("independent parse: %+v %v", parsed, err)
			}
			encoded, err := json.Marshal(root)
			if err != nil || !bytes.Equal(encoded, data) {
				t.Fatalf("JSON bytes: %s %v", encoded, err)
			}
			var restored ProviderTrustRootV2
			if err := json.Unmarshal(data, &restored); err != nil || restored != root {
				t.Fatalf("JSON parse: %+v %v", restored, err)
			}
			data[1] = 'x'
			if fresh, err := root.CanonicalJSON(); err != nil || string(fresh) != tc.payload {
				t.Fatalf("returned bytes alias record: %s %v", fresh, err)
			}
		})
	}
}

func TestProviderTrustRootV2RejectsInvalidDescriptor(t *testing.T) {
	for name, edit := range map[string]func(*ProviderTrustRootV2){
		"version empty":        func(r *ProviderTrustRootV2) { r.Version = "" },
		"version unknown":      func(r *ProviderTrustRootV2) { r.Version = "3" },
		"version padded":       func(r *ProviderTrustRootV2) { r.Version = "02" },
		"source empty":         func(r *ProviderTrustRootV2) { r.SourceID = "" },
		"source oversized":     func(r *ProviderTrustRootV2) { r.SourceID = strings.Repeat("a", 4097) },
		"source space":         func(r *ProviderTrustRootV2) { r.SourceID = "source fixture" },
		"source trim":          func(r *ProviderTrustRootV2) { r.SourceID = " source" },
		"source slash":         func(r *ProviderTrustRootV2) { r.SourceID = "source/fixture" },
		"source unicode":       func(r *ProviderTrustRootV2) { r.SourceID = "sourcé" },
		"source control":       func(r *ProviderTrustRootV2) { r.SourceID = "source\x00fixture" },
		"source UTF8":          func(r *ProviderTrustRootV2) { r.SourceID = string([]byte{0xff}) },
		"origin empty":         func(r *ProviderTrustRootV2) { r.HTTPSOrigin = "" },
		"genesis empty":        func(r *ProviderTrustRootV2) { r.ExpectedGenesis = "" },
		"genesis zero":         func(r *ProviderTrustRootV2) { r.ExpectedGenesis = strings.Repeat("1", 32) },
		"genesis malformed":    func(r *ProviderTrustRootV2) { r.ExpectedGenesis = "not-a-genesis" },
		"genesis noncanonical": func(r *ProviderTrustRootV2) { r.ExpectedGenesis = "1" + r.ExpectedGenesis },
		"genesis oversized":    func(r *ProviderTrustRootV2) { r.ExpectedGenesis = strings.Repeat("a", 4097) },
		"role empty":           func(r *ProviderTrustRootV2) { r.Role = "" },
		"role unknown":         func(r *ProviderTrustRootV2) { r.Role = "ADMIN" },
		"role case":            func(r *ProviderTrustRootV2) { r.Role = "chain_rpc" },
		"assurance empty":      func(r *ProviderTrustRootV2) { r.AssuranceKind = "" },
		"assurance unknown":    func(r *ProviderTrustRootV2) { r.AssuranceKind = "APPROVED" },
		"RPC HTTP assurance":   func(r *ProviderTrustRootV2) { r.AssuranceKind = "OPERATOR_ACCEPTED_HTTP" },
		"HTTP RPC assurance":   func(r *ProviderTrustRootV2) { r.Role = "QUOTE_HTTP" },
		"revision zero":        func(r *ProviderTrustRootV2) { r.AcceptanceRevision = 0 },
	} {
		t.Run(name, func(t *testing.T) {
			root := semanticTrustFixture()
			edit(&root)
			assertSemanticTrustInvalid(t, root)
		})
	}
	assertSemanticTrustInvalid(t, ProviderTrustRootV2{})
	for _, role := range []string{"QUOTE_HTTP", "MARKET_HTTP", "SECURITY_HTTP"} {
		root := semanticTrustFixture()
		root.Role = role
		assertSemanticTrustInvalid(t, root)
	}
}

func assertSemanticTrustInvalid(t *testing.T, root ProviderTrustRootV2) {
	t.Helper()
	if err := root.Validate(); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("invalid descriptor validated: %v", err)
	}
	if data, err := root.CanonicalJSON(); !errors.Is(err, ErrUnavailable) || len(data) != 0 {
		t.Fatalf("invalid descriptor acquired bytes: %q %v", data, err)
	}
	if digest, err := root.Digest(); !errors.Is(err, ErrUnavailable) || digest != "" {
		t.Fatalf("invalid descriptor acquired digest: %s %v", digest, err)
	}
	if data, err := root.MarshalJSON(); !errors.Is(err, ErrUnavailable) || len(data) != 0 {
		t.Fatalf("invalid descriptor marshaled: %q %v", data, err)
	}
	// When invalid values still have canonical syntax, exercise semantic
	// rejection through the raw boundary too, rather than an earlier JSON error.
	value := semanticArray(semanticText(root.Version), semanticText(root.SourceID),
		semanticText(root.HTTPSOrigin), semanticText(root.ExpectedGenesis),
		semanticText(root.Role), semanticText(root.AssuranceKind),
		semanticText(strconv.FormatUint(root.AcceptanceRevision, 10)))
	if data, err := encodeSemantic(value); err == nil {
		if got, err := ParseProviderTrustRootV2(data); !errors.Is(err, ErrUnavailable) || got != (ProviderTrustRootV2{}) {
			t.Fatalf("canonical invalid descriptor accepted: %+v %v", got, err)
		}
		prior := semanticTrustFixture()
		if err := prior.UnmarshalJSON(data); !errors.Is(err, ErrUnavailable) || prior != semanticTrustFixture() {
			t.Fatalf("semantic rejection changed receiver: %+v %v", prior, err)
		}
	}
}

func TestProviderTrustRootV2CompleteIdentifierAlphabet(t *testing.T) {
	for n := 0; n <= 255; n++ {
		root := semanticTrustFixture()
		root.SourceID = string([]byte{byte(n)})
		allowed := n >= 'a' && n <= 'z' || n >= 'A' && n <= 'Z' ||
			n >= '0' && n <= '9' || strings.ContainsRune("_.:-", rune(n))
		if !allowed {
			assertSemanticTrustInvalid(t, root)
		} else {
			data, err := root.CanonicalJSON()
			if err != nil {
				t.Fatalf("allowed SourceID byte 0x%02x: %v", n, err)
			}
			if got, err := ParseProviderTrustRootV2(data); err != nil || got != root {
				t.Fatalf("SourceID byte 0x%02x changed: %+v %v", n, got, err)
			}
		}
	}
}

func TestProviderTrustRootV2IdentifierBoundariesAndBinding(t *testing.T) {
	for _, source := range []string{"a", ".", ":", "A_Z-0.x:9", strings.Repeat("a", 128), strings.Repeat("b", 256), strings.Repeat("Z", 4096)} {
		root := semanticTrustFixture()
		root.SourceID = source
		data, err := root.CanonicalJSON()
		if err != nil {
			t.Fatalf("valid SourceID length %d: %v", len(source), err)
		}
		if parsed, err := ParseProviderTrustRootV2(data); err != nil || parsed != root {
			t.Fatalf("SourceID boundary parse: %+v %v", parsed, err)
		}
	}
	before, err := semanticTrustFixture().Digest()
	if err != nil {
		t.Fatal(err)
	}
	for _, edit := range []func(*ProviderTrustRootV2){
		func(r *ProviderTrustRootV2) { r.SourceID = "Source-fixture" },
		func(r *ProviderTrustRootV2) { r.HTTPSOrigin = "https://other.example.test" },
		func(r *ProviderTrustRootV2) { r.ExpectedGenesis = "8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh" },
		func(r *ProviderTrustRootV2) { r.Role, r.AssuranceKind = "QUOTE_HTTP", "OPERATOR_ACCEPTED_HTTP" },
		func(r *ProviderTrustRootV2) { r.AcceptanceRevision++ },
	} {
		changed := semanticTrustFixture()
		edit(&changed)
		if after, err := changed.Digest(); err != nil || after == before {
			t.Fatalf("changed descriptor unbound: %+v %s %v", changed, after, err)
		}
	}
}

func TestProviderTrustRootV2OriginProfile(t *testing.T) {
	host253 := strings.Repeat("a", 63) + "." + strings.Repeat("b", 63) + "." + strings.Repeat("c", 63) + "." + strings.Repeat("d", 61)
	for _, origin := range []string{
		"https://a", "https://rpc", "https://a-b.c0", "https://xn--bcher-kva.example", "https://a.0xg", "https://0xg", "https://0x.example",
		"https://123.example", "https://123abc", "https://9a", "https://a9", "https://a.1e5", "https://a.0xg:8443", "https://0x.example:8443",
		"https://rpc.example:1", "https://rpc.example:80", "https://rpc.example:442", "https://rpc.example:444", "https://rpc.example:8443", "https://rpc.example:65535",
		"https://" + strings.Repeat("a", 63), "https://" + host253, "https://" + host253 + ":65535",
	} {
		t.Run("valid_"+origin, func(t *testing.T) {
			root := semanticTrustFixture()
			root.HTTPSOrigin = origin
			data, err := root.CanonicalJSON()
			if err != nil {
				t.Fatalf("valid origin refused: %v", err)
			}
			parsed, err := ParseProviderTrustRootV2(data)
			if err != nil || parsed.HTTPSOrigin != origin {
				t.Fatalf("origin silently changed: %+v %v", parsed, err)
			}
		})
	}
	for _, origin := range []string{
		"http://rpc.example", "HTTPS://rpc.example", "https:rpc.example", "//rpc.example", "https://", "https:///rpc.example",
		"https://RPC.example", "https://rpc.Example", "https://rpc.example.", "https://.example", "https://a..example", "https://-a.example", "https://a-.example", "https://a._example", "https://a_b.example",
		"https://rpc.example/", "https://rpc.example/path", "https://rpc.example?", "https://rpc.example?q=x", "https://rpc.example#", "https://rpc.example#part",
		"https://user@rpc.example", "https://user:pass@rpc.example", "https://rpc.example\\path", "https://rpc.example ", " https://rpc.example", "https://rpc.\nexample", "https://rpc.\texample",
		"https://rпc.example", "https://é.example", "https://rpc%2eexample", "https://rpc.example%00", "https://[::1]", "https://[::1]:8443", "https://[fe80::1%25eth0]", "https://::1",
		"https://127.0.0.1", "https://127.0.0.1:8443", "https://2130706433", "https://2130706433:8443", "https://0177.0.0.1", "https://0177.0.0.1:8443",
		"https://0x7f000001", "https://0x7f000001:8443", "https://0x7f.0.0.1", "https://0x7f.0.0.1:8443", "https://0x", "https://0x.0x", "https://0x:8443", "https://0x.0x:8443",
		"https://rpc.example.123", "https://rpc.example.123:8443", "https://rpc.example.0x", "https://rpc.example.0x:8443", "https://rpc.example.0xdeadbeef", "https://rpc.example.0xdeadbeef:8443", "https://a." + strings.Repeat("9", 63), "https://a.0x" + strings.Repeat("f", 61),
		"https://rpc.example.0:1", "https://rpc.example.000:65535", "https://a.0x0:80", "https://a.0xabcdef:65535",
		"https://rpc.example:", "https://rpc.example:0", "https://rpc.example:00", "https://rpc.example:01", "https://rpc.example:+1", "https://rpc.example:-1", "https://rpc.example:443", "https://rpc.example:0443", "https://rpc.example:65536", "https://rpc.example:18446744073709551616", "https://rpc.example:1.0", "https://rpc.example:1e2", "https://rpc.example:1:2", "https://rpc.example:１",
		"https://" + strings.Repeat("a", 64), "https://" + host253 + "e", "https://" + strings.Repeat("a", 4097),
	} {
		t.Run("invalid_"+origin, func(t *testing.T) {
			root := semanticTrustFixture()
			root.HTTPSOrigin = origin
			assertSemanticTrustInvalid(t, root)
		})
	}
}

func TestProviderTrustRootV2StrictRawParseAndAtomicReceiver(t *testing.T) {
	bad := []string{
		`null`, `{}`, `{"Version":"2","Version":"2"}`, `{"Version":"2","unknown":true}`, `[]`,
		semanticTrustGolden[:len(semanticTrustGolden)-1] + `,"extra"]`,
		strings.Replace(semanticTrustGolden, `,"1"]`, `]`, 1),
		" " + semanticTrustGolden, semanticTrustGolden + "\n", semanticTrustGolden + `[]`,
		strings.Replace(semanticTrustGolden, `,"source-fixture"`, `, "source-fixture"`, 1),
		strings.Replace(semanticTrustGolden, `"2"`, `2`, 1),
		strings.Replace(semanticTrustGolden, `"2"`, `"\u0032"`, 1),
		strings.Replace(semanticTrustGolden, `"source-fixture"`, `"source\u002dfixture"`, 1),
		strings.Replace(semanticTrustGolden, `"source-fixture"`, `["source-fixture"]`, 1),
		strings.Replace(semanticTrustGolden, `"source-fixture"`, `{"a":"b","a":"c"}`, 1),
		strings.Replace(semanticTrustGolden, `"source-fixture"`, `null`, 1),
		strings.Replace(semanticTrustGolden, `"source-fixture"`, `true`, 1),
		strings.Replace(semanticTrustGolden, `"source-fixture"`, `"\ud800"`, 1),
		strings.Replace(semanticTrustGolden, `"source-fixture"`, string([]byte{'"', 0xff, '"'}), 1),
		strings.Replace(semanticTrustGolden, `"https://rpc.example.test"`, `"https:\/\/rpc.example.test"`, 1),
	}
	for _, revision := range []string{`0`, `1`, `9007199254740993`, `true`, `null`, `"0"`, `"01"`, `"+1"`, `"-0"`, `"-1"`, `"1.0"`, `"1e2"`, `"18446744073709551616"`, `" 1"`} {
		bad = append(bad, strings.Replace(semanticTrustGolden, `,"1"]`, `,`+revision+`]`, 1))
	}
	bad = append(bad,
		strings.Replace(semanticTrustGolden, `"source-fixture"`, `"`+strings.Repeat("a", 4097)+`"`, 1),
		strings.Replace(semanticTrustGolden, `"CHAIN_RPC"`, `"ADMIN"`, 1),
		strings.Replace(semanticTrustGolden, `"OPERATOR_ACCEPTED_RPC"`, `"OPERATOR_ACCEPTED_HTTP"`, 1),
		strings.Repeat("[", 17)+`"2"`+strings.Repeat("]", 17),
		`[`+strings.Repeat(`"x",`, 256)+`"x"]`,
		strings.Repeat(" ", 262145),
	)
	for _, data := range bad {
		if got, err := ParseProviderTrustRootV2([]byte(data)); !errors.Is(err, ErrUnavailable) || got != (ProviderTrustRootV2{}) {
			t.Fatalf("invalid raw descriptor accepted: %q -> %+v %v", data, got, err)
		}
		prior := semanticTrustFixture()
		if err := prior.UnmarshalJSON([]byte(data)); !errors.Is(err, ErrUnavailable) || prior != semanticTrustFixture() {
			t.Fatalf("failed decoding changed receiver: %q %+v %v", data, prior, err)
		}
	}
	var absent *ProviderTrustRootV2
	if err := absent.UnmarshalJSON([]byte(semanticTrustGolden)); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("nil receiver: %v", err)
	}
}

func TestProviderTrustRootV2ErrorsDoNotEchoInputs(t *testing.T) {
	marker := "UNTRUSTED_PAYLOAD_DO_NOT_ECHO/credential-like-text"
	for _, edit := range []func(*ProviderTrustRootV2){
		func(r *ProviderTrustRootV2) { r.SourceID = marker },
		func(r *ProviderTrustRootV2) { r.HTTPSOrigin = "https://" + marker },
		func(r *ProviderTrustRootV2) { r.ExpectedGenesis = marker },
		func(r *ProviderTrustRootV2) { r.Role = marker },
		func(r *ProviderTrustRootV2) { r.AssuranceKind = marker },
	} {
		root := semanticTrustFixture()
		edit(&root)
		errorsToCheck := []error{root.Validate()}
		_, err := root.CanonicalJSON()
		errorsToCheck = append(errorsToCheck, err)
		_, err = root.Digest()
		errorsToCheck = append(errorsToCheck, err)
		for _, err := range errorsToCheck {
			if !errors.Is(err, ErrUnavailable) || strings.Contains(err.Error(), marker) {
				t.Fatalf("input leak: %v", err)
			}
		}
	}
	for _, raw := range []string{`{"` + marker + `":true}`, strings.Replace(semanticTrustGolden, `"source-fixture"`, `"`+marker+`"`, 1)} {
		_, err := ParseProviderTrustRootV2([]byte(raw))
		if !errors.Is(err, ErrUnavailable) || strings.Contains(err.Error(), marker) {
			t.Fatalf("raw input leak: %v", err)
		}
	}
}

func TestProviderTrustRootV2PreservesReleasedGoldens(t *testing.T) {
	core := semanticCoreFixture()
	if data, err := core.CanonicalJSON(); err != nil || string(data) != semanticCoreGolden {
		t.Fatalf("Core bytes changed: %s %v", data, err)
	}
	if digest, err := core.Digest(); err != nil || digest != "1019cab2763912907753d4799c2697bf586e2f26b634ee724bfdcac39ffbb714" {
		t.Fatalf("Core digest changed: %s %v", digest, err)
	}
	i := orderIntentFixture(SideSell)
	if digest, err := i.Digest(); err != nil || digest != "aca652bfad037bc8e7f1d8e118503a1da516a6475f03b60af0b077c13df50178" {
		t.Fatalf("v1 intent changed: %s %v", digest, err)
	}
	p := orderPreparedFixture(t, i)
	if digest, err := p.Digest(); err != nil || digest != "b98290f96d3b5db8a9d22cda87dce1fba3db5bba45da7e61790f808d4a04b1ff" {
		t.Fatalf("v1 preparation changed: %s %v", digest, err)
	}
}
