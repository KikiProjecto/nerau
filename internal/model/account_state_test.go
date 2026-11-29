package model

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

// Literal vectors were frozen independently in Python before implementation.
var accountStateGoldens = []struct{ name, payload, digest string }{
	{"measured_null", `["2",["4vJ9JU1bJJE96FWSJKvHsmmFADCg4gpZQff4P3bkLKi","0",[false]]]`, "39c29272d490bcd55642d750403043b6840334b6eae9a8f4cff046cf1783d3ba"},
	{"native_wallet", `["2",["4vJ9JU1bJJE96FWSJKvHsmmFADCg4gpZQff4P3bkLKi","0",[true,["11111111111111111111111111111111",false,"0","aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",["NATIVE_WALLET",[]]]]]]`, "906e563b761df70d470fbe35b17cc345a5fbaab1b50d3316d138bf8bcacc5019"},
	{"mint_uninitialized", `["2",["4vJ9JU1bJJE96FWSJKvHsmmFADCg4gpZQff4P3bkLKi","0",[true,["8qbHbw2BbbTHBW1sbeqakYXVKRQM8Ne7pLK7m6CVfeR",false,"0","bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",["MINT",["0","0",false,[false],[false]]]]]]]`, "4d27ee392bc1fd7e9333b5154808985bf52017f1d9683dc8f8c0e9965b0407c6"},
	{"mint_max", `["2",["4vJ9JU1bJJE96FWSJKvHsmmFADCg4gpZQff4P3bkLKi","18446744073709551615",[true,["8qbHbw2BbbTHBW1sbeqakYXVKRQM8Ne7pLK7m6CVfeR",false,"18446744073709551615","cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",["MINT",["255","18446744073709551615",true,[true,"11111111111111111111111111111111"],[true,"CktRuQ2mttgRGkXJtyksdKHjUdc2C4TgDzyB98oEzy8"]]]]]]]`, "edc8e10dd0d6c5b92ad276dc9b3e62121e2902d6e64407fa1fc0bc03160b41bc"},
	{"mint_present_system_authorities", `["2",["4vJ9JU1bJJE96FWSJKvHsmmFADCg4gpZQff4P3bkLKi","0",[true,["8qbHbw2BbbTHBW1sbeqakYXVKRQM8Ne7pLK7m6CVfeR",false,"0","bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",["MINT",["0","0",false,[true,"11111111111111111111111111111111"],[true,"11111111111111111111111111111111"]]]]]]]`, "3233d5ebf01bfb34af1e3bfc7671b3a232e173a20ebe523ce0657a24f2206d7c"},
	{"token_uninitialized", `["2",["4vJ9JU1bJJE96FWSJKvHsmmFADCg4gpZQff4P3bkLKi","0",[true,["8qbHbw2BbbTHBW1sbeqakYXVKRQM8Ne7pLK7m6CVfeR",false,"0","dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd",["TOKEN",["CktRuQ2mttgRGkXJtyksdKHjUdc2C4TgDzyB98oEzy8","4vJ9JU1bJJE96FWSJKvHsmmFADCg4gpZQff4P3bkLKi","0","UNINITIALIZED",[false],"0",[false],[false]]]]]]]`, "994206540092fc60e6d191d17b7df177ad209a31ad3f66bf13556bc2592e1f56"},
	{"token_initialized_zero_options", `["2",["4vJ9JU1bJJE96FWSJKvHsmmFADCg4gpZQff4P3bkLKi","9007199254740993",[true,["8qbHbw2BbbTHBW1sbeqakYXVKRQM8Ne7pLK7m6CVfeR",false,"9007199254740993","eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",["TOKEN",["CktRuQ2mttgRGkXJtyksdKHjUdc2C4TgDzyB98oEzy8","4vJ9JU1bJJE96FWSJKvHsmmFADCg4gpZQff4P3bkLKi","9007199254740993","INITIALIZED",[true,"11111111111111111111111111111111"],"0",[true,"CktRuQ2mttgRGkXJtyksdKHjUdc2C4TgDzyB98oEzy8"],[true,"0"]]]]]]]`, "b52a7c6934a2fd74e291e654302fe0ef9598ddb37d31b28a7b11b18661ed0765"},
	{"token_frozen_max", `["2",["4vJ9JU1bJJE96FWSJKvHsmmFADCg4gpZQff4P3bkLKi","18446744073709551615",[true,["8qbHbw2BbbTHBW1sbeqakYXVKRQM8Ne7pLK7m6CVfeR",false,"18446744073709551615","ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff",["TOKEN",["CktRuQ2mttgRGkXJtyksdKHjUdc2C4TgDzyB98oEzy8","4vJ9JU1bJJE96FWSJKvHsmmFADCg4gpZQff4P3bkLKi","18446744073709551615","FROZEN",[true,"CktRuQ2mttgRGkXJtyksdKHjUdc2C4TgDzyB98oEzy8"],"18446744073709551615",[true,"11111111111111111111111111111111"],[true,"18446744073709551615"]]]]]]]`, "6a9ce1e44df26552ed8eda6f7406bace79d7d363c49e3441df5e1ee8d64b13d4"},
}

const accountStateKey = "4vJ9JU1bJJE96FWSJKvHsmmFADCg4gpZQff4P3bkLKi"
const accountStateProgram = "8qbHbw2BbbTHBW1sbeqakYXVKRQM8Ne7pLK7m6CVfeR"
const accountStateOther = "CktRuQ2mttgRGkXJtyksdKHjUdc2C4TgDzyB98oEzy8"
const accountStateSystem = "11111111111111111111111111111111"

func accountStateKeyPtr(value string) *string     { return &value }
func accountStateReservePtr(value uint64) *uint64 { return &value }

func accountStateFixture(name string) AccountStateV2 {
	f := AccountStateV2{Version: "2", Fact: AccountStateFactV2{
		AccountKey: accountStateKey, Body: &AccountStateBodyV2{}}}
	if name == "measured_null" {
		return f
	}
	body := &PresentAccountStateV2{Owner: accountStateProgram}
	f.Fact.Body = &AccountStateBodyV2{Present: true, Account: body}
	switch name {
	case "native_wallet":
		body.Owner = accountStateSystem
		body.DataHash = strings.Repeat("a", 64)
		body.DecodedState.Kind = "NATIVE_WALLET"
	case "mint_uninitialized", "mint_max", "mint_present_system_authorities":
		body.DataHash = strings.Repeat("b", 64)
		body.DecodedState = DecodedAccountStateV2{Kind: "MINT", Mint: &MintAccountStateV2{}}
		mint := body.DecodedState.Mint
		if name == "mint_max" {
			f.Fact.ContextSlot = math.MaxUint64
			body.Lamports = math.MaxUint64
			body.DataHash = strings.Repeat("c", 64)
			mint.Decimals = 255
			mint.Supply = math.MaxUint64
			mint.IsInitialized = true
			mint.MintAuthority = accountStateKeyPtr(accountStateSystem)
			mint.FreezeAuthority = accountStateKeyPtr(accountStateOther)
		} else if name == "mint_present_system_authorities" {
			mint.MintAuthority = accountStateKeyPtr(accountStateSystem)
			mint.FreezeAuthority = accountStateKeyPtr(accountStateSystem)
		}
	case "token_uninitialized", "token_initialized_zero_options", "token_frozen_max":
		body.DataHash = strings.Repeat("d", 64)
		token := &TokenAccountStateV2{Mint: accountStateOther, Owner: accountStateKey, State: "UNINITIALIZED"}
		body.DecodedState = DecodedAccountStateV2{Kind: "TOKEN", Token: token}
		if name == "token_initialized_zero_options" {
			f.Fact.ContextSlot = 9007199254740993
			body.Lamports = 9007199254740993
			body.DataHash = strings.Repeat("e", 64)
			token.Amount = 9007199254740993
			token.State = "INITIALIZED"
			token.Delegate = accountStateKeyPtr(accountStateSystem)
			token.CloseAuthority = accountStateKeyPtr(accountStateOther)
			token.NativeReserve = accountStateReservePtr(0)
		} else if name == "token_frozen_max" {
			f.Fact.ContextSlot = math.MaxUint64
			body.Lamports = math.MaxUint64
			body.DataHash = strings.Repeat("f", 64)
			token.Amount = math.MaxUint64
			token.State = "FROZEN"
			token.Delegate = accountStateKeyPtr(accountStateOther)
			token.DelegatedAmountRaw = math.MaxUint64
			token.CloseAuthority = accountStateKeyPtr(accountStateSystem)
			token.NativeReserve = accountStateReservePtr(math.MaxUint64)
		}
	default:
		panic("unknown test fixture")
	}
	return f
}

func TestAccountStateV2Goldens(t *testing.T) {
	for _, g := range accountStateGoldens {
		t.Run(g.name, func(t *testing.T) {
			value := accountStateFixture(g.name)
			if err := value.Validate(); err != nil {
				t.Fatal(err)
			}
			payload, err := value.CanonicalJSON()
			if err != nil || string(payload) != g.payload {
				t.Fatalf("payload %s, error %v", payload, err)
			}
			digest, err := value.Digest()
			if err != nil || digest != g.digest {
				t.Fatalf("digest %s, error %v", digest, err)
			}
			independent := sha256.Sum256(append([]byte("nerau/account-state/v2\n"), payload...))
			if hex.EncodeToString(independent[:]) != g.digest {
				t.Fatal("domain digest mismatch")
			}
			parsed, err := ParseAccountStateV2([]byte(g.payload))
			if err != nil || !reflect.DeepEqual(parsed, value) {
				t.Fatalf("parsed %#v, error %v", parsed, err)
			}
			encoded, err := json.Marshal(value)
			if err != nil || string(encoded) != g.payload {
				t.Fatalf("marshal %s, error %v", encoded, err)
			}
			var decoded AccountStateV2
			if err := json.Unmarshal(encoded, &decoded); err != nil || !reflect.DeepEqual(decoded, value) {
				t.Fatalf("roundtrip error %v", err)
			}
			encoded[0] = 'x'
			unchanged, _ := decoded.CanonicalJSON()
			if string(unchanged) != g.payload {
				t.Fatal("input bytes aliased")
			}
		})
	}
}

func TestAccountStateV2TypedRejections(t *testing.T) {
	cases := []struct {
		name, base string
		edit       func(*AccountStateV2)
	}{
		{"version", "mint_max", func(f *AccountStateV2) { f.Version = "1" }},
		{"account key", "mint_max", func(f *AccountStateV2) { f.Fact.AccountKey = "0" }},
		{"unobserved", "measured_null", func(f *AccountStateV2) { f.Fact.Body = nil }},
		{"ignored null body", "native_wallet", func(f *AccountStateV2) { f.Fact.Body.Present = false }},
		{"missing present body", "native_wallet", func(f *AccountStateV2) { f.Fact.Body.Account = nil }},
		{"owner", "native_wallet", func(f *AccountStateV2) { f.Fact.Body.Account.Owner = "" }},
		{"hash", "native_wallet", func(f *AccountStateV2) { f.Fact.Body.Account.DataHash = strings.Repeat("A", 64) }},
		{"native owner", "native_wallet", func(f *AccountStateV2) { f.Fact.Body.Account.Owner = accountStateProgram }},
		{"native executable", "native_wallet", func(f *AccountStateV2) { f.Fact.Body.Account.Executable = true }},
		{"unknown kind", "mint_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Kind = "mint" }},
		{"missing mint", "mint_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Mint = nil }},
		{"mixed mint", "mint_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Token = &TokenAccountStateV2{} }},
		{"missing token", "token_frozen_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Token = nil }},
		{"mixed token", "token_frozen_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Mint = &MintAccountStateV2{} }},
		{"mixed native mint", "native_wallet", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Mint = &MintAccountStateV2{} }},
		{"mixed native token", "native_wallet", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Token = &TokenAccountStateV2{} }},
		{"mint authority", "mint_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Mint.MintAuthority = accountStateKeyPtr("") }},
		{"freeze authority", "mint_max", func(f *AccountStateV2) {
			f.Fact.Body.Account.DecodedState.Mint.FreezeAuthority = accountStateKeyPtr("0")
		}},
		{"token mint", "token_frozen_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Token.Mint = "bad" }},
		{"token owner", "token_frozen_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Token.Owner = "bad" }},
		{"token state", "token_frozen_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Token.State = "initialized" }},
		{"delegate key", "token_frozen_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Token.Delegate = accountStateKeyPtr("") }},
		{"close key", "token_frozen_max", func(f *AccountStateV2) {
			f.Fact.Body.Account.DecodedState.Token.CloseAuthority = accountStateKeyPtr("0")
		}},
		{"absent delegated amount", "token_uninitialized", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Token.DelegatedAmountRaw = 1 }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := accountStateFixture(c.base)
			c.edit(&f)
			if err := f.Validate(); err == nil || !errors.Is(err, ErrUnavailable) {
				t.Fatalf("invalid accepted: %v", err)
			}
			if b, err := f.CanonicalJSON(); err == nil || b != nil {
				t.Fatal("invalid encoded")
			}
			if d, err := f.Digest(); err == nil || d != "" {
				t.Fatal("invalid digested")
			}
			if _, err := json.Marshal(f); err == nil {
				t.Fatal("invalid marshaled")
			}
		})
	}
}

// These are descriptive claims, not candidate/source acceptance. Do not invent
// positivity, token-program ownership or delegated-amount<=balance constraints.
func TestAccountStateV2DescriptiveBoundaries(t *testing.T) {
	for _, name := range []string{"mint_uninitialized", "token_uninitialized", "token_frozen_max"} {
		f := accountStateFixture(name)
		f.Fact.AccountKey = accountStateSystem
		f.Fact.Body.Account.Owner = accountStateSystem
		f.Fact.Body.Account.Executable = true
		f.Fact.Body.Account.DataHash = strings.Repeat("0", 64)
		if token := f.Fact.Body.Account.DecodedState.Token; token != nil {
			token.Mint = accountStateSystem
			token.Owner = accountStateSystem
			token.Amount = 0
		}
		b, err := f.CanonicalJSON()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ParseAccountStateV2(b); err != nil {
			t.Fatal(err)
		}
	}
}

func accountStateRawMutation(t *testing.T, base string, path []int, replacement any) []byte {
	t.Helper()
	var root any
	for _, g := range accountStateGoldens {
		if g.name == base {
			if err := json.Unmarshal([]byte(g.payload), &root); err != nil {
				t.Fatal(err)
			}
		}
	}
	if root == nil {
		t.Fatal("missing fixture")
	}
	node := root.([]any)
	for _, index := range path[:len(path)-1] {
		node = node[index].([]any)
	}
	node[path[len(path)-1]] = replacement
	b, err := json.Marshal(root)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestAccountStateV2StrictParsing(t *testing.T) {
	type rejection struct {
		name, base string
		path       []int
		value      any
	}
	cases := []rejection{
		{"version type", "mint_max", []int{0}, 2},
		{"version value", "mint_max", []int{0}, "3"},
		{"fact type", "mint_max", []int{1}, false},
		{"fact short", "mint_max", []int{1}, []any{accountStateKey, "0"}},
		{"fact extra", "mint_max", []int{1}, []any{accountStateKey, "0", []any{false}, "extra"}},
		{"key type", "mint_max", []int{1, 0}, true},
		{"key invalid", "mint_max", []int{1, 0}, "0"},
		{"body unknown", "mint_max", []int{1, 2}, nil},
		{"body map", "mint_max", []int{1, 2}, map[string]any{"Present": false}},
		{"body empty", "mint_max", []int{1, 2}, []any{}},
		{"body flag", "mint_max", []int{1, 2}, []any{"false"}},
		{"body false extra", "mint_max", []int{1, 2}, []any{false, []any{}}},
		{"body true absent", "mint_max", []int{1, 2}, []any{true}},
		{"body true scalar", "mint_max", []int{1, 2}, []any{true, "body"}},
		{"present extra", "mint_max", []int{1, 2, 1}, []any{accountStateProgram, false, "0", strings.Repeat("a", 64), []any{"NATIVE_WALLET", []any{}}, true}},
		{"owner bool", "mint_max", []int{1, 2, 1, 0}, false},
		{"exec string", "mint_max", []int{1, 2, 1, 1}, "false"},
		{"lamports number", "mint_max", []int{1, 2, 1, 2}, 1},
		{"hash bool", "mint_max", []int{1, 2, 1, 3}, false},
		{"hash uppercase", "mint_max", []int{1, 2, 1, 3}, strings.Repeat("A", 64)},
		{"union map", "mint_max", []int{1, 2, 1, 4}, map[string]any{"Kind": "MINT"}},
		{"union short", "mint_max", []int{1, 2, 1, 4}, []any{"MINT"}},
		{"union extra", "mint_max", []int{1, 2, 1, 4}, []any{"MINT", []any{}, true}},
		{"union kind type", "mint_max", []int{1, 2, 1, 4, 0}, true},
		{"union unknown", "mint_max", []int{1, 2, 1, 4, 0}, "UNKNOWN"},
		{"union mixed fields", "mint_max", []int{1, 2, 1, 4, 0}, "TOKEN"},
		{"native nonempty", "native_wallet", []int{1, 2, 1, 4, 1}, []any{"0"}},
		{"mint fields short", "mint_max", []int{1, 2, 1, 4, 1}, []any{}},
		{"mint fields scalar", "mint_max", []int{1, 2, 1, 4, 1}, "fields"},
		{"decimals overflow", "mint_max", []int{1, 2, 1, 4, 1, 0}, "256"},
		{"decimals number", "mint_max", []int{1, 2, 1, 4, 1, 0}, 255},
		{"supply overflow", "mint_max", []int{1, 2, 1, 4, 1, 1}, "18446744073709551616"},
		{"mint init string", "mint_max", []int{1, 2, 1, 4, 1, 2}, "true"},
		{"mint option null", "mint_max", []int{1, 2, 1, 4, 1, 3}, nil},
		{"freeze option bad key", "mint_max", []int{1, 2, 1, 4, 1, 4}, []any{true, ""}},
		{"token fields short", "token_frozen_max", []int{1, 2, 1, 4, 1}, []any{}},
		{"token state", "token_frozen_max", []int{1, 2, 1, 4, 1, 3}, "frozen"},
		{"token absent delegate amount", "token_uninitialized", []int{1, 2, 1, 4, 1, 5}, "1"},
		{"native owner", "native_wallet", []int{1, 2, 1, 0}, accountStateProgram},
		{"native exec", "native_wallet", []int{1, 2, 1, 1}, true},
	}
	// Exercise scalar syntax on every uint64 field, not just the wrapper slot.
	for _, p := range [][]int{{1, 1}, {1, 2, 1, 2}, {1, 2, 1, 4, 1, 1}, {1, 2, 1, 4, 1, 2}, {1, 2, 1, 4, 1, 5}} {
		base := "token_frozen_max"
		if reflect.DeepEqual(p, []int{1, 2, 1, 4, 1, 1}) {
			base = "mint_max"
		}
		for _, bad := range []any{"", "00", "-0", "-1", "+1", "1.0", "1e3", " 1", "18446744073709551616", true, 1} {
			cases = append(cases, rejection{"uint " + strings.TrimSpace(stringMustJSON(p)) + " " + stringMustJSON(bad), base, p, bad})
		}
	}
	for _, p := range [][]int{{1, 2, 1, 4, 1, 3}, {1, 2, 1, 4, 1, 4}} {
		for _, bad := range []any{[]any{}, []any{false, "ignored"}, []any{true}, []any{true, false}, []any{true, accountStateKey, "extra"}, []any{"true", accountStateKey}} {
			cases = append(cases, rejection{"mint option " + stringMustJSON(p) + stringMustJSON(bad), "mint_max", p, bad})
		}
	}
	for _, p := range [][]int{{1, 2, 1, 4, 1, 4}, {1, 2, 1, 4, 1, 6}, {1, 2, 1, 4, 1, 7}} {
		for _, bad := range []any{[]any{}, []any{false, "ignored"}, []any{true}, []any{true, false}, []any{true, "0", "extra"}, []any{"true", "0"}, []any{true, "18446744073709551616"}} {
			cases = append(cases, rejection{"token option " + stringMustJSON(p) + stringMustJSON(bad), "token_frozen_max", p, bad})
		}
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			payload := accountStateRawMutation(t, c.base, c.path, c.value)
			got, err := ParseAccountStateV2(payload)
			if err == nil || !errors.Is(err, ErrUnavailable) || !reflect.DeepEqual(got, AccountStateV2{}) {
				t.Fatalf("invalid parsed %#v, error %v", got, err)
			}
		})
	}
}
func stringMustJSON(value any) string { b, _ := json.Marshal(value); return string(b) }

func TestAccountStateV2RawCanonicalAndLimits(t *testing.T) {
	good := accountStateGoldens[0].payload
	cases := map[string][]byte{
		"empty": nil, "null": []byte("null"), "object": []byte(`{"Version":"2","Version":"2"}`),
		"root short": []byte(`["2"]`), "root extra": []byte(strings.TrimSuffix(good, "]") + `,false]`),
		"root string": []byte(`"2"`), "leading space": []byte(" " + good), "trailing space": []byte(good + "\n"),
		"inner space": []byte(strings.Replace(good, ",", ", ", 1)), "trailing bytes": []byte(good + good),
		"escape":          []byte(strings.Replace(good, `"2"`, `"\u0032"`, 1)),
		"invalid utf8":    append([]byte{0xff}, []byte(good)...),
		"oversize record": bytes.Repeat([]byte(" "), semanticMaxRecord+1),
		"oversize string": []byte(`["` + strings.Repeat("a", semanticMaxString+1) + `"]`),
		"oversize list":   []byte(`["2",[` + strings.Repeat(`"x",`, semanticMaxList) + `"x"]]`),
		"depth":           []byte(strings.Repeat("[", semanticMaxDepth+1) + strings.Repeat("]", semanticMaxDepth+1)),
	}
	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			if got, err := ParseAccountStateV2(payload); err == nil || !reflect.DeepEqual(got, AccountStateV2{}) {
				t.Fatalf("accepted %#v", got)
			}
		})
	}
}

func TestAccountStateV2AtomicUnmarshal(t *testing.T) {
	receiver := accountStateFixture("token_frozen_max")
	original := accountStateFixture("token_frozen_max")
	nested := receiver.Fact.Body.Account.DecodedState.Token
	payload := accountStateRawMutation(t, "mint_max", []int{1, 2, 1, 4, 1, 4}, []any{true, "bad"})
	for _, decode := range []func([]byte) error{receiver.UnmarshalJSON, func(b []byte) error { return json.Unmarshal(b, &receiver) }} {
		if err := decode(payload); err == nil {
			t.Fatal("invalid decode passed")
		}
		if !reflect.DeepEqual(receiver, original) || receiver.Fact.Body.Account.DecodedState.Token != nested {
			t.Fatal("failed decode mutated receiver")
		}
	}
	var pointer *AccountStateV2
	if err := pointer.UnmarshalJSON([]byte(accountStateGoldens[0].payload)); err == nil {
		t.Fatal("nil receiver accepted")
	}
	if err := json.Unmarshal([]byte(accountStateGoldens[0].payload), &receiver); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(receiver, accountStateFixture("measured_null")) {
		t.Fatal("successful decode retained union state")
	}
}

func TestAccountStateV2DigestBindsEveryField(t *testing.T) {
	cases := []struct {
		name, base string
		edit       func(*AccountStateV2)
	}{
		{"account", "mint_max", func(f *AccountStateV2) { f.Fact.AccountKey = accountStateOther }},
		{"slot", "mint_max", func(f *AccountStateV2) { f.Fact.ContextSlot-- }},
		{"owner", "mint_max", func(f *AccountStateV2) { f.Fact.Body.Account.Owner = accountStateKey }},
		{"executable", "mint_max", func(f *AccountStateV2) { f.Fact.Body.Account.Executable = true }},
		{"lamports", "mint_max", func(f *AccountStateV2) { f.Fact.Body.Account.Lamports-- }},
		{"hash", "mint_max", func(f *AccountStateV2) { f.Fact.Body.Account.DataHash = strings.Repeat("0", 64) }},
		{"decimals", "mint_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Mint.Decimals-- }},
		{"supply", "mint_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Mint.Supply-- }},
		{"init", "mint_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Mint.IsInitialized = false }},
		{"mint auth absence", "mint_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Mint.MintAuthority = nil }},
		{"mint auth value", "mint_max", func(f *AccountStateV2) {
			f.Fact.Body.Account.DecodedState.Mint.MintAuthority = accountStateKeyPtr(accountStateOther)
		}},
		{"freeze auth absence", "mint_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Mint.FreezeAuthority = nil }},
		{"freeze auth value", "mint_max", func(f *AccountStateV2) {
			f.Fact.Body.Account.DecodedState.Mint.FreezeAuthority = accountStateKeyPtr(accountStateSystem)
		}},
		{"token mint", "token_frozen_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Token.Mint = accountStateKey }},
		{"token owner", "token_frozen_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Token.Owner = accountStateOther }},
		{"amount", "token_frozen_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Token.Amount-- }},
		{"state", "token_frozen_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Token.State = "INITIALIZED" }},
		{"delegate value", "token_frozen_max", func(f *AccountStateV2) {
			f.Fact.Body.Account.DecodedState.Token.Delegate = accountStateKeyPtr(accountStateSystem)
		}},
		{"delegate amount", "token_frozen_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Token.DelegatedAmountRaw-- }},
		{"delegate absence", "token_initialized_zero_options", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Token.Delegate = nil }},
		{"close absence", "token_frozen_max", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Token.CloseAuthority = nil }},
		{"close value", "token_frozen_max", func(f *AccountStateV2) {
			f.Fact.Body.Account.DecodedState.Token.CloseAuthority = accountStateKeyPtr(accountStateOther)
		}},
		{"reserve absence", "token_initialized_zero_options", func(f *AccountStateV2) { f.Fact.Body.Account.DecodedState.Token.NativeReserve = nil }},
		{"reserve value", "token_initialized_zero_options", func(f *AccountStateV2) {
			f.Fact.Body.Account.DecodedState.Token.NativeReserve = accountStateReservePtr(1)
		}},
		{"body presence", "native_wallet", func(f *AccountStateV2) { f.Fact.Body = &AccountStateBodyV2{} }},
		{"kind", "mint_uninitialized", func(f *AccountStateV2) {
			f.Fact.Body.Account.DecodedState = DecodedAccountStateV2{Kind: "TOKEN", Token: &TokenAccountStateV2{Mint: accountStateOther, Owner: accountStateKey, State: "INITIALIZED"}}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := accountStateFixture(c.base)
			before, err := f.Digest()
			if err != nil {
				t.Fatal(err)
			}
			c.edit(&f)
			after, err := f.Digest()
			if err != nil || after == before {
				t.Fatalf("field unbound: %v", err)
			}
			payload, err := f.CanonicalJSON()
			if err != nil {
				t.Fatal(err)
			}
			parsed, err := ParseAccountStateV2(payload)
			if err != nil || !reflect.DeepEqual(parsed, f) {
				t.Fatalf("mutated roundtrip: %v", err)
			}
		})
	}
}
