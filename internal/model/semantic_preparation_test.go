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

const orderPreparationV2Golden = `["2","aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","5f5r5AjuFd8WwUagQSztAgufUCE6rdYhXmjU5rtnBPsxmfC5fFCUGiqQCcQZmAfFzuo6gyYYm616Roc1HEhREX5","cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc","4vJ9JU1bJJE96FWSJKvHsmmFADCg4gpZQff4P3bkLKi","0"]`

func orderPreparationV2Fixture() OrderPreparationV2 {
	return OrderPreparationV2{Version: "2", SemanticIntentDigest: strings.Repeat("a", 64),
		ApprovalDigest: strings.Repeat("b", 64),
		Signature:      "5f5r5AjuFd8WwUagQSztAgufUCE6rdYhXmjU5rtnBPsxmfC5fFCUGiqQCcQZmAfFzuo6gyYYm616Roc1HEhREX5",
		MessageDigest:  strings.Repeat("c", 64), RecentBlockhash: "4vJ9JU1bJJE96FWSJKvHsmmFADCg4gpZQff4P3bkLKi"}
}

func TestOrderPreparationV2GoldenRoundTripAndHeights(t *testing.T) {
	p := orderPreparationV2Fixture()
	data, err := p.CanonicalJSON()
	digest, digestErr := p.Digest()
	if err != nil || digestErr != nil || string(data) != orderPreparationV2Golden || digest != "98c14beb5d19a5038f3ed3479a242186681b1836ac75029418aac300458d76dc" {
		t.Fatalf("golden: %s %s %v %v", data, digest, err, digestErr)
	}
	for _, height := range []uint64{0, 1, 1<<53 + 1, math.MaxUint64} {
		t.Run(strconv.FormatUint(height, 10), func(t *testing.T) {
			p := orderPreparationV2Fixture()
			p.LastValidBlockHeight = height
			data, err := p.CanonicalJSON()
			if err != nil {
				t.Fatal(err)
			}
			parsed, err := ParseOrderPreparationV2(data)
			if err != nil || parsed != p {
				t.Fatalf("parse: %+v %v", parsed, err)
			}
			encoded, err := json.Marshal(p)
			if err != nil || !bytes.Equal(encoded, data) {
				t.Fatalf("marshal: %s %v", encoded, err)
			}
			var restored OrderPreparationV2
			if err := json.Unmarshal(data, &restored); err != nil || restored != p {
				t.Fatalf("unmarshal: %+v %v", restored, err)
			}
			data[0] = 'x'
			if fresh, err := parsed.CanonicalJSON(); err != nil || fresh[0] != '[' {
				t.Fatalf("input alias: %s %v", fresh, err)
			}
		})
	}
}

func TestOrderPreparationV2ValuesAndDigestBinding(t *testing.T) {
	for name, edit := range map[string]func(*OrderPreparationV2){
		"version":        func(p *OrderPreparationV2) { p.Version = "3" },
		"signature":      func(p *OrderPreparationV2) { p.Signature = "bad" },
		"zero signature": func(p *OrderPreparationV2) { p.Signature = (solana.Signature{}).String() },
		"long signature": func(p *OrderPreparationV2) { p.Signature = strings.Repeat("1", 89) },
		"zero blockhash": func(p *OrderPreparationV2) { p.RecentBlockhash = (solana.Hash{}).String() },
		"long blockhash": func(p *OrderPreparationV2) { p.RecentBlockhash = strings.Repeat("1", 45) },
	} {
		t.Run(name, func(t *testing.T) {
			p := orderPreparationV2Fixture()
			edit(&p)
			if err := p.Validate(); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("invalid validated: %v", err)
			}
			if data, err := p.CanonicalJSON(); !errors.Is(err, ErrUnavailable) || len(data) != 0 {
				t.Fatalf("invalid encoded: %s %v", data, err)
			}
			if digest, err := p.Digest(); !errors.Is(err, ErrUnavailable) || digest != "" {
				t.Fatalf("invalid digest: %s %v", digest, err)
			}
		})
	}
	for _, name := range []string{"SemanticIntentDigest", "ApprovalDigest", "MessageDigest"} {
		for _, invalid := range []string{"", strings.Repeat("A", 64), strings.Repeat("g", 64), strings.Repeat("a", 63), strings.Repeat("a", 65)} {
			p := orderPreparationV2Fixture()
			reflect.ValueOf(&p).Elem().FieldByName(name).SetString(invalid)
			if err := p.Validate(); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("invalid reference accepted: %v", err)
			}
		}
	}
	base := orderPreparationV2Fixture()
	digest, err := base.Digest()
	if err != nil {
		t.Fatal(err)
	}
	for name, edit := range map[string]func(*OrderPreparationV2){
		"intent":    func(p *OrderPreparationV2) { p.SemanticIntentDigest = strings.Repeat("0", 64) },
		"approval":  func(p *OrderPreparationV2) { p.ApprovalDigest = strings.Repeat("0", 64) },
		"signature": func(p *OrderPreparationV2) { p.Signature = (solana.Signature{5}).String() },
		"message":   func(p *OrderPreparationV2) { p.MessageDigest = strings.Repeat("0", 64) },
		"blockhash": func(p *OrderPreparationV2) { p.RecentBlockhash = (solana.Hash{5}).String() },
		"height":    func(p *OrderPreparationV2) { p.LastValidBlockHeight = 1 },
	} {
		t.Run("bind "+name, func(t *testing.T) {
			p := base
			edit(&p)
			changed, err := p.Digest()
			if err != nil || changed == digest {
				t.Fatalf("field not bound: %s %v", changed, err)
			}
		})
	}
}

func TestOrderPreparationV2StrictParserAndAtomicUnmarshal(t *testing.T) {
	bad := []string{"", `null`, `{}`, `[]`, " " + orderPreparationV2Golden, orderPreparationV2Golden + " ", orderPreparationV2Golden + orderPreparationV2Golden,
		strings.Replace(orderPreparationV2Golden, `"2"`, `"\u0032"`, 1), strings.Replace(orderPreparationV2Golden, `"2",`, `"2", `, 1),
		`["` + strings.Repeat("x", semanticMaxRecord) + `"]`, string([]byte{'[', '"', 0xff, '"', ']'})}
	var fields []json.RawMessage
	if err := json.Unmarshal([]byte(orderPreparationV2Golden), &fields); err != nil {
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
		for _, raw := range []string{`null`, `0`, `[]`, `{}`, `true`} {
			v := append([]json.RawMessage(nil), fields...)
			v[index] = json.RawMessage(raw)
			add(v)
		}
		v := append([]json.RawMessage(nil), fields[:index]...)
		v = append(v, fields[index+1:]...)
		add(v)
	}
	add(append(append([]json.RawMessage(nil), fields...), json.RawMessage(`"extra"`)))
	for _, invalid := range []string{"", "-0", "-1", "+1", "00", "01", "1.0", "1e1", "18446744073709551616"} {
		v := append([]json.RawMessage(nil), fields...)
		v[6] = json.RawMessage(strconv.Quote(invalid))
		add(v)
	}
	for _, raw := range bad {
		parsed, err := ParseOrderPreparationV2([]byte(raw))
		if !errors.Is(err, ErrUnavailable) || parsed != (OrderPreparationV2{}) {
			t.Fatalf("invalid parsed: %+v %v", parsed, err)
		}
		prior := orderPreparationV2Fixture()
		if err := prior.UnmarshalJSON([]byte(raw)); !errors.Is(err, ErrUnavailable) || prior != orderPreparationV2Fixture() {
			t.Fatalf("failed parse changed receiver: %+v %v", prior, err)
		}
	}
	var nilReceiver *OrderPreparationV2
	if err := nilReceiver.UnmarshalJSON([]byte(orderPreparationV2Golden)); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("nil receiver: %v", err)
	}
}
