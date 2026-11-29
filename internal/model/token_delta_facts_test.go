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

	"github.com/gagliardetto/solana-go"
)

const tokenDeltaFactsGolden = `["2",[["4vJ9JU1bJJE96FWSJKvHsmmFADCg4gpZQff4P3bkLKi","11111111111111111111111111111111","8qbHbw2BbbTHBW1sbeqakYXVKRQM8Ne7pLK7m6CVfeR","CktRuQ2mttgRGkXJtyksdKHjUdc2C4TgDzyB98oEzy8","0","9007199254740993","18446744073709551615",false],["21nS9Wz9sUTQ6MkcYUtnN8aSfPA26xJJP7zqshfzCzqc","8qbHbw2BbbTHBW1sbeqakYXVKRQM8Ne7pLK7m6CVfeR","CktRuQ2mttgRGkXJtyksdKHjUdc2C4TgDzyB98oEzy8","4vJ9JU1bJJE96FWSJKvHsmmFADCg4gpZQff4P3bkLKi","255","0","0",true]]]`

func tokenDeltaFactsFixture() TokenDeltaFactsV2 {
	return TokenDeltaFactsV2{Version: "2", OrderedTokenAccountFacts: []TokenAccountDeltaFactV2{
		{AccountKey: "4vJ9JU1bJJE96FWSJKvHsmmFADCg4gpZQff4P3bkLKi", TokenProgram: "11111111111111111111111111111111", Mint: "8qbHbw2BbbTHBW1sbeqakYXVKRQM8Ne7pLK7m6CVfeR", Owner: "CktRuQ2mttgRGkXJtyksdKHjUdc2C4TgDzyB98oEzy8", PreAmountRaw: 1<<53 + 1, PostAmountRaw: math.MaxUint64},
		{AccountKey: "21nS9Wz9sUTQ6MkcYUtnN8aSfPA26xJJP7zqshfzCzqc", TokenProgram: "8qbHbw2BbbTHBW1sbeqakYXVKRQM8Ne7pLK7m6CVfeR", Mint: "CktRuQ2mttgRGkXJtyksdKHjUdc2C4TgDzyB98oEzy8", Owner: "4vJ9JU1bJJE96FWSJKvHsmmFADCg4gpZQff4P3bkLKi", Decimals: 255, Closed: true},
	}}
}

func TestTokenDeltaFactsV2GoldensRoundTripAndSetOrder(t *testing.T) {
	for _, tc := range []struct {
		name, payload, digest string
		facts                 TokenDeltaFactsV2
	}{
		{"empty", `["2",[]]`, "dbe42b7f3ce1a326b417410b63a047526d1dfc35ac21f26b83f008ba133e635e", TokenDeltaFactsV2{Version: "2", OrderedTokenAccountFacts: []TokenAccountDeltaFactV2{}}},
		{"ordered", tokenDeltaFactsGolden, "f7c401fb8b6735ff55f34ccedf1a3744ce53834beb1fb45197a5175fd09127f9", tokenDeltaFactsFixture()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := tc.facts.CanonicalJSON()
			digest, digestErr := tc.facts.Digest()
			if err != nil || digestErr != nil || string(data) != tc.payload || digest != tc.digest {
				t.Fatalf("golden: %s %s %v %v", data, digest, err, digestErr)
			}
			parsed, err := ParseTokenDeltaFactsV2(data)
			if err != nil || !reflect.DeepEqual(parsed, tc.facts) {
				t.Fatalf("parse: %+v %v", parsed, err)
			}
			encoded, err := json.Marshal(tc.facts)
			if err != nil || !bytes.Equal(encoded, data) {
				t.Fatalf("marshal: %s %v", encoded, err)
			}
			var restored TokenDeltaFactsV2
			if err := json.Unmarshal(data, &restored); err != nil || !reflect.DeepEqual(restored, tc.facts) {
				t.Fatalf("unmarshal: %+v %v", restored, err)
			}
			data[0] = 'x'
			if fresh, err := parsed.CanonicalJSON(); err != nil || string(fresh) != tc.payload {
				t.Fatalf("input alias: %s %v", fresh, err)
			}
		})
	}
	f := tokenDeltaFactsFixture()
	if f.OrderedTokenAccountFacts[0].AccountKey < f.OrderedTokenAccountFacts[1].AccountKey {
		t.Fatal("fixture must distinguish decoded-byte and lexical sort")
	}
	f.OrderedTokenAccountFacts[0], f.OrderedTokenAccountFacts[1] = f.OrderedTokenAccountFacts[1], f.OrderedTokenAccountFacts[0]
	before := append([]TokenAccountDeltaFactV2(nil), f.OrderedTokenAccountFacts...)
	if data, err := f.CanonicalJSON(); err != nil || string(data) != tokenDeltaFactsGolden {
		t.Fatalf("permutation: %s %v", data, err)
	}
	if !reflect.DeepEqual(before, f.OrderedTokenAccountFacts) {
		t.Fatal("encoder sorted caller input")
	}
	if digest, err := f.Digest(); err != nil || digest != "f7c401fb8b6735ff55f34ccedf1a3744ce53834beb1fb45197a5175fd09127f9" {
		t.Fatalf("set digest: %s %v", digest, err)
	}
}

func TestTokenDeltaFactsV2ValuesLimitsAndDigestBinding(t *testing.T) {
	for name, edit := range map[string]func(*TokenDeltaFactsV2){
		"version": func(f *TokenDeltaFactsV2) { f.Version = "3" },
		"account": func(f *TokenDeltaFactsV2) { f.OrderedTokenAccountFacts[0].AccountKey = "" },
		"program": func(f *TokenDeltaFactsV2) { f.OrderedTokenAccountFacts[0].TokenProgram = "bad" },
		"mint":    func(f *TokenDeltaFactsV2) { f.OrderedTokenAccountFacts[0].Mint = "0" },
		"owner":   func(f *TokenDeltaFactsV2) { f.OrderedTokenAccountFacts[0].Owner = strings.Repeat("1", 45) },
		"duplicate": func(f *TokenDeltaFactsV2) {
			f.OrderedTokenAccountFacts[1].AccountKey = f.OrderedTokenAccountFacts[0].AccountKey
		},
		"list limit": func(f *TokenDeltaFactsV2) {
			f.OrderedTokenAccountFacts = make([]TokenAccountDeltaFactV2, semanticMaxList+1)
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := tokenDeltaFactsFixture()
			edit(&f)
			if err := f.Validate(); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("invalid validated: %v", err)
			}
			if data, err := f.CanonicalJSON(); !errors.Is(err, ErrUnavailable) || len(data) != 0 {
				t.Fatalf("invalid encoded: %s %v", data, err)
			}
			if digest, err := f.Digest(); !errors.Is(err, ErrUnavailable) || digest != "" {
				t.Fatalf("invalid digested: %s %v", digest, err)
			}
		})
	}
	base := tokenDeltaFactsFixture()
	digest, err := base.Digest()
	if err != nil {
		t.Fatal(err)
	}
	for name, edit := range map[string]func(*TokenAccountDeltaFactV2){
		"account":  func(f *TokenAccountDeltaFactV2) { f.AccountKey = "11111111111111111111111111111111" },
		"program":  func(f *TokenAccountDeltaFactV2) { f.TokenProgram = f.Mint },
		"mint":     func(f *TokenAccountDeltaFactV2) { f.Mint = f.Owner },
		"owner":    func(f *TokenAccountDeltaFactV2) { f.Owner = f.Mint },
		"decimals": func(f *TokenAccountDeltaFactV2) { f.Decimals = 1 },
		"pre":      func(f *TokenAccountDeltaFactV2) { f.PreAmountRaw++ },
		"post":     func(f *TokenAccountDeltaFactV2) { f.PostAmountRaw-- },
		"closed":   func(f *TokenAccountDeltaFactV2) { f.Closed = true },
	} {
		t.Run("bind "+name, func(t *testing.T) {
			f := tokenDeltaFactsFixture()
			edit(&f.OrderedTokenAccountFacts[0])
			changed, err := f.Digest()
			if err != nil || changed == digest {
				t.Fatalf("field not bound: %s %v", changed, err)
			}
		})
	}
	// Exactly 256 unique account keys are representable, including the zero
	// key. Syntax alone cannot prove ownership, closure or measured coverage.
	f := TokenDeltaFactsV2{Version: "2"}
	for n := 0; n < semanticMaxList; n++ {
		fact := base.OrderedTokenAccountFacts[0]
		key := solana.PublicKey{}
		key[31] = byte(n)
		fact.AccountKey = key.String()
		f.OrderedTokenAccountFacts = append(f.OrderedTokenAccountFacts, fact)
	}
	data, err := f.CanonicalJSON()
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseTokenDeltaFactsV2(data)
	if err != nil || !reflect.DeepEqual(parsed, f) {
		t.Fatalf("max list roundtrip: %v", err)
	}
	for _, n := range []uint64{0, 1, 1<<53 + 1, math.MaxUint64} {
		for _, decimals := range []uint8{0, 6, 9, 255} {
			f := tokenDeltaFactsFixture()
			f.OrderedTokenAccountFacts[0].PreAmountRaw = n
			f.OrderedTokenAccountFacts[0].PostAmountRaw = n
			f.OrderedTokenAccountFacts[0].Decimals = decimals
			data, err := f.CanonicalJSON()
			if err != nil {
				t.Fatal(err)
			}
			parsed, err := ParseTokenDeltaFactsV2(data)
			if err != nil || !reflect.DeepEqual(parsed, f) {
				t.Fatalf("numeric roundtrip: %v", err)
			}
		}
	}
	// Nil and empty inputs share the empty-set encoding, without coverage proof.
	if data, err := (TokenDeltaFactsV2{Version: "2"}).CanonicalJSON(); err != nil || string(data) != `["2",[]]` {
		t.Fatalf("empty descriptor: %s %v", data, err)
	}
}

func TestTokenDeltaFactsV2StrictParserAndAtomicUnmarshal(t *testing.T) {
	bad := []string{"", `null`, `{}`, `[]`, `["2"]`, `["2",{},false]`, `["3",[]]`, " " + tokenDeltaFactsGolden, tokenDeltaFactsGolden + " ", tokenDeltaFactsGolden + tokenDeltaFactsGolden,
		strings.Replace(tokenDeltaFactsGolden, `"2"`, `"\u0032"`, 1), strings.Replace(tokenDeltaFactsGolden, `"2",`, `"2", `, 1), `["` + strings.Repeat("x", semanticMaxRecord) + `"]`, string([]byte{'[', '"', 0xff, '"', ']'})}
	var root []json.RawMessage
	if err := json.Unmarshal([]byte(tokenDeltaFactsGolden), &root); err != nil {
		t.Fatal(err)
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(root[1], &rows); err != nil {
		t.Fatal(err)
	}
	var fields []json.RawMessage
	if err := json.Unmarshal(rows[0], &fields); err != nil {
		t.Fatal(err)
	}
	encode := func(values []json.RawMessage) {
		r, err := json.Marshal(values)
		if err != nil {
			t.Fatal(err)
		}
		bad = append(bad, `["2",[`+string(r)+`]]`)
	}
	for index := range fields {
		for _, raw := range []string{`null`, `0`, `[]`, `{}`} {
			v := append([]json.RawMessage(nil), fields...)
			v[index] = json.RawMessage(raw)
			encode(v)
		}
		v := append([]json.RawMessage(nil), fields...)
		if index == 7 {
			v[index] = json.RawMessage(`"false"`)
		} else {
			v[index] = json.RawMessage(`true`)
		}
		encode(v)
		v = append([]json.RawMessage(nil), fields[:index]...)
		v = append(v, fields[index+1:]...)
		encode(v)
	}
	encode(append(append([]json.RawMessage(nil), fields...), json.RawMessage(`"extra"`)))
	for _, index := range []int{4, 5, 6} {
		for _, invalid := range []string{"", "-0", "-1", "+1", "00", "01", "1.0", "1e1", "18446744073709551616"} {
			v := append([]json.RawMessage(nil), fields...)
			v[index] = json.RawMessage(strconv.Quote(invalid))
			encode(v)
		}
	}
	v := append([]json.RawMessage(nil), fields...)
	v[4] = json.RawMessage(`"256"`)
	encode(v)
	bad = append(bad, `["2",[`+string(rows[1])+`,`+string(rows[0])+`]]`, `["2",[`+string(rows[0])+`,`+string(rows[0])+`]]`, `["2",[`+strings.TrimSuffix(strings.Repeat(string(rows[0])+",", semanticMaxList+1), ",")+`]]`, `["2",[],"extra"]`, `["2",null]`, `[true,[]]`)
	for _, raw := range bad {
		parsed, err := ParseTokenDeltaFactsV2([]byte(raw))
		if !errors.Is(err, ErrUnavailable) || !reflect.DeepEqual(parsed, TokenDeltaFactsV2{}) {
			t.Fatalf("bad accepted: %+v %v", parsed, err)
		}
		prior := tokenDeltaFactsFixture()
		if err := prior.UnmarshalJSON([]byte(raw)); !errors.Is(err, ErrUnavailable) || !reflect.DeepEqual(prior, tokenDeltaFactsFixture()) {
			t.Fatalf("failed parse changed receiver: %+v %v", prior, err)
		}
	}
	var nilReceiver *TokenDeltaFactsV2
	if err := nilReceiver.UnmarshalJSON([]byte(tokenDeltaFactsGolden)); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("nil receiver: %v", err)
	}
}
