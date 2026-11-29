package model

import (
	"bytes"
	"sort"
	"strconv"

	"github.com/gagliardetto/solana-go"
)

// TokenAccountDeltaFactV2 records claimed measurements, not accepted account
// coverage, token-program identity or authenticated closure evidence.
type TokenAccountDeltaFactV2 struct {
	AccountKey    string
	TokenProgram  string
	Mint          string
	Owner         string
	Decimals      uint8
	PreAmountRaw  uint64
	PostAmountRaw uint64
	Closed        bool
}

// TokenDeltaFactsV2 is a canonical descriptor. An empty list or zero amount
// never establishes measured coverage. Semantic consumers must resolve that
// coverage and the decoded account/program facts independently.
type TokenDeltaFactsV2 struct {
	Version                  string
	OrderedTokenAccountFacts []TokenAccountDeltaFactV2
}

func (f TokenDeltaFactsV2) Validate() error {
	if f.Version != "2" || len(f.OrderedTokenAccountFacts) > semanticMaxList {
		return semanticError("token delta version or list limit invalid")
	}
	seen := make(map[solana.PublicKey]struct{}, len(f.OrderedTokenAccountFacts))
	for _, fact := range f.OrderedTokenAccountFacts {
		for _, text := range []string{fact.AccountKey, fact.TokenProgram, fact.Mint, fact.Owner} {
			if _, valid := tokenDeltaPublicKey(text); !valid {
				return semanticError("token delta public key invalid")
			}
		}
		key, _ := tokenDeltaPublicKey(fact.AccountKey)
		if _, exists := seen[key]; exists {
			return semanticError("token delta account duplicated")
		}
		seen[key] = struct{}{}
	}
	return nil
}

// Public key fields admit the System program's zero key. Payer/mint acceptance
// is a separate typed semantic rule; the v1 wallet validator rejects this key.
func tokenDeltaPublicKey(text string) (solana.PublicKey, bool) {
	if len(text) > 44 {
		return solana.PublicKey{}, false
	}
	key, err := solana.PublicKeyFromBase58(text)
	return key, err == nil && key.String() == text
}

func (f TokenDeltaFactsV2) canonicalValue() (semanticValue, error) {
	if err := f.Validate(); err != nil {
		return semanticValue{}, err
	}
	type keyedFact struct {
		key  solana.PublicKey
		fact TokenAccountDeltaFactV2
	}
	facts := make([]keyedFact, len(f.OrderedTokenAccountFacts))
	for index, fact := range f.OrderedTokenAccountFacts {
		key, _ := tokenDeltaPublicKey(fact.AccountKey)
		facts[index] = keyedFact{key, fact}
	}
	sort.Slice(facts, func(i, j int) bool { return bytes.Compare(facts[i].key[:], facts[j].key[:]) < 0 })
	values := make([]semanticValue, len(facts))
	for index, entry := range facts {
		fact := entry.fact
		values[index] = semanticArray(semanticText(fact.AccountKey), semanticText(fact.TokenProgram),
			semanticText(fact.Mint), semanticText(fact.Owner), semanticText(strconv.FormatUint(uint64(fact.Decimals), 10)),
			semanticText(strconv.FormatUint(fact.PreAmountRaw, 10)), semanticText(strconv.FormatUint(fact.PostAmountRaw, 10)),
			semanticBool(fact.Closed))
	}
	return semanticArray(semanticText(f.Version), semanticArray(values...)), nil
}

func (f TokenDeltaFactsV2) CanonicalJSON() ([]byte, error) {
	value, err := f.canonicalValue()
	if err != nil {
		return nil, err
	}
	return encodeSemantic(value)
}

func (f TokenDeltaFactsV2) Digest() (string, error) {
	value, err := f.canonicalValue()
	if err != nil {
		return "", err
	}
	return semanticDigest("nerau/token-delta-facts/v2", value)
}

func (f TokenDeltaFactsV2) MarshalJSON() ([]byte, error) { return f.CanonicalJSON() }

// UnmarshalJSON is atomic. ParseTokenDeltaFactsV2 must receive original bytes
// when raw canonicality matters; enclosing JSON decoders may eat whitespace.
func (f *TokenDeltaFactsV2) UnmarshalJSON(data []byte) error {
	if f == nil {
		return semanticError("nil token delta receiver")
	}
	parsed, err := ParseTokenDeltaFactsV2(data)
	if err != nil {
		return err
	}
	*f = parsed
	return nil
}

func ParseTokenDeltaFactsV2(data []byte) (TokenDeltaFactsV2, error) {
	value, err := decodeSemantic(data)
	if err != nil {
		return TokenDeltaFactsV2{}, err
	}
	if value.kind != semanticArrayKind || len(value.items) != 2 ||
		value.items[0].kind != semanticStringKind || value.items[1].kind != semanticArrayKind {
		return TokenDeltaFactsV2{}, semanticError("token delta shape invalid")
	}
	f := TokenDeltaFactsV2{Version: value.items[0].text,
		OrderedTokenAccountFacts: make([]TokenAccountDeltaFactV2, len(value.items[1].items))}
	for index, row := range value.items[1].items {
		if row.kind != semanticArrayKind || len(row.items) != 8 || row.items[7].kind != semanticBoolKind {
			return TokenDeltaFactsV2{}, semanticError("token delta account shape invalid")
		}
		for _, field := range row.items[:7] {
			if field.kind != semanticStringKind {
				return TokenDeltaFactsV2{}, semanticError("token delta account field type invalid")
			}
		}
		decimals, err := parseSemanticUint(row.items[4].text)
		if err != nil || decimals > 255 {
			return TokenDeltaFactsV2{}, semanticError("token delta decimals invalid")
		}
		pre, err := parseSemanticUint(row.items[5].text)
		if err != nil {
			return TokenDeltaFactsV2{}, err
		}
		post, err := parseSemanticUint(row.items[6].text)
		if err != nil {
			return TokenDeltaFactsV2{}, err
		}
		f.OrderedTokenAccountFacts[index] = TokenAccountDeltaFactV2{
			AccountKey: row.items[0].text, TokenProgram: row.items[1].text, Mint: row.items[2].text,
			Owner: row.items[3].text, Decimals: uint8(decimals), PreAmountRaw: pre, PostAmountRaw: post,
			Closed: row.items[7].boolean}
	}
	canonical, err := f.CanonicalJSON()
	if err != nil {
		return TokenDeltaFactsV2{}, err
	}
	if string(canonical) != string(data) {
		return TokenDeltaFactsV2{}, semanticError("token delta encoding or account order noncanonical")
	}
	return f, nil
}
