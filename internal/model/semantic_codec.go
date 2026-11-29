package model

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"
)

// CoreIdentityV2 is a syntactic, scoped identity, not an approved semantic
// intent, trusted network observation, or authorization to sign or send. V1
// identities and their object-based digests remain unchanged.
type CoreIdentityV2 struct {
	Version     string
	Chain       Chain
	Network     string
	GenesisHash string
	Wallet      string
	OperatorID  int64
	OrderID     string
	OriginID    string
}

// Validate reuses v1's base58 and stable-ID validators and scope value rules.
// V1 has no standalone identity validator; no synthetic financial intent is
// manufactured to validate this nonfinancial record.
func (i CoreIdentityV2) Validate() error {
	if i.Version != "2" || i.Chain != ChainSolana || i.OperatorID <= 0 ||
		!orderID(i.OrderID, 128) || !orderID(i.OriginID, 256) {
		return semanticError("identity version, scope or stable ID invalid")
	}
	switch i.Network {
	case "mainnet-beta", "devnet", "testnet", "localnet":
	default:
		return semanticError("identity network invalid")
	}
	// Check the 32-byte base58 textual ceiling before the v1 decoder can
	// allocate for an arbitrarily large caller-created typed field.
	if len(i.GenesisHash) > 44 || len(i.Wallet) > 44 ||
		!orderBase58(i.GenesisHash, false) || !orderBase58(i.Wallet, false) {
		return semanticError("identity genesis or payer invalid")
	}
	return nil
}

func (i CoreIdentityV2) canonicalValue() (semanticValue, error) {
	if err := i.Validate(); err != nil {
		return semanticValue{}, err
	}
	return semanticArray(semanticText(i.Version), semanticText(string(i.Chain)),
		semanticText(i.Network), semanticText(i.GenesisHash), semanticText(i.Wallet),
		semanticText(strconv.FormatInt(i.OperatorID, 10)), semanticText(i.OrderID),
		semanticText(i.OriginID)), nil
}

// CanonicalJSON returns the complete schema-ordered v2 array, with no outer
// whitespace. Hash these bytes, not a re-encoded JSON representation.
func (i CoreIdentityV2) CanonicalJSON() ([]byte, error) {
	value, err := i.canonicalValue()
	if err != nil {
		return nil, err
	}
	return encodeSemantic(value)
}

// Digest identifies the validated canonical record. It proves no chain facts
// and accepts no caller-supplied hash in place of the record.
func (i CoreIdentityV2) Digest() (string, error) {
	value, err := i.canonicalValue()
	if err != nil {
		return "", err
	}
	return semanticDigest("nerau/core-identity/v2", value)
}

func (i CoreIdentityV2) MarshalJSON() ([]byte, error) { return i.CanonicalJSON() }

// UnmarshalJSON replaces the receiver only on success. For canonical raw input
// use ParseCoreIdentityV2 on the original bytes: an enclosing standard JSON
// decoder may consume outer whitespace before calling a custom unmarshaler.
func (i *CoreIdentityV2) UnmarshalJSON(data []byte) error {
	if i == nil {
		return semanticError("nil identity receiver")
	}
	parsed, err := ParseCoreIdentityV2(data)
	if err != nil {
		return err
	}
	*i = parsed
	return nil
}

// ParseCoreIdentityV2 requires exactly eight canonical string fields in the
// declared array order. Object input (including duplicate/unknown keys), numbers,
// extra fields, noncanonical escapes and trailing/outer whitespace are refused.
func ParseCoreIdentityV2(data []byte) (CoreIdentityV2, error) {
	value, err := decodeSemantic(data)
	if err != nil {
		return CoreIdentityV2{}, err
	}
	if len(value.items) != 8 {
		return CoreIdentityV2{}, semanticError("identity array arity invalid")
	}
	for _, field := range value.items {
		if field.kind != semanticStringKind {
			return CoreIdentityV2{}, semanticError("identity field must be a string")
		}
	}
	operator, err := parseSemanticUint(value.items[5].text)
	if err != nil || operator == 0 || operator > math.MaxInt64 {
		return CoreIdentityV2{}, semanticError("identity operator ID invalid")
	}
	i := CoreIdentityV2{Version: value.items[0].text, Chain: Chain(value.items[1].text),
		Network: value.items[2].text, GenesisHash: value.items[3].text,
		Wallet: value.items[4].text, OperatorID: int64(operator),
		OrderID: value.items[6].text, OriginID: value.items[7].text}
	if err := i.Validate(); err != nil {
		return CoreIdentityV2{}, err
	}
	return i, nil
}

// Schema-v2 hard ceilings. Route-specific limits may only lower these. Depth
// counts nested arrays (root = 1); scalar leaves add no container level. The
// separate 64-observations-per-order rule belongs to its future typed consumer,
// not to arbitrary lists or this identity-only foundation.
const (
	semanticMaxRecord = 262144
	semanticMaxString = 4096 // decoded UTF-8 bytes
	semanticMaxList   = 256
	semanticMaxDepth  = 16
)

type semanticKind uint8

const (
	semanticStringKind semanticKind = iota + 1
	semanticBoolKind
	semanticArrayKind
)

// This private syntax tree deliberately has no map, null, float or numeric
// token. Typed consumers must additionally validate field types, arity, tags,
// references and value rules; generic canonical syntax grants no semantic trust.
type semanticValue struct {
	kind    semanticKind
	text    string
	boolean bool
	items   []semanticValue
}

func semanticText(s string) semanticValue { return semanticValue{kind: semanticStringKind, text: s} }
func semanticBool(b bool) semanticValue   { return semanticValue{kind: semanticBoolKind, boolean: b} }
func semanticArray(items ...semanticValue) semanticValue {
	return semanticValue{kind: semanticArrayKind, items: items}
}

func semanticOption(value *semanticValue) semanticValue {
	if value == nil {
		return semanticArray(semanticBool(false))
	}
	return semanticArray(semanticBool(true), *value)
}

func readSemanticOption(value semanticValue) (semanticValue, bool, error) {
	if value.kind != semanticArrayKind || len(value.items) == 0 || value.items[0].kind != semanticBoolKind {
		return semanticValue{}, false, semanticError("option tag invalid")
	}
	known := value.items[0].boolean
	if !known && len(value.items) == 1 {
		return semanticValue{}, false, nil
	}
	if known && len(value.items) == 2 {
		return value.items[1], true, nil
	}
	return semanticValue{}, false, semanticError("option array arity invalid")
}

func semanticError(reason string) error {
	// Do not echo untrusted payloads (which might contain secrets) in errors.
	return fmt.Errorf("%w: semantic v2 %s", ErrUnavailable, reason)
}

func parseSemanticUint(text string) (uint64, error) {
	if len(text) > 20 || !semanticMagnitude(text) {
		return 0, semanticError("noncanonical unsigned integer")
	}
	n, err := strconv.ParseUint(text, 10, 64)
	if err != nil {
		return 0, semanticError("unsigned integer overflow")
	}
	return n, nil
}

// Signed monetary deltas use arbitrary precision, within the scalar byte cap.
func parseSemanticSigned(text string) (*big.Int, error) {
	if len(text) == 0 || len(text) > semanticMaxString {
		return nil, semanticError("signed integer length invalid")
	}
	magnitude := text
	if text[0] == '-' {
		magnitude = text[1:]
		if magnitude == "0" {
			return nil, semanticError("negative zero")
		}
	}
	if !semanticMagnitude(magnitude) {
		return nil, semanticError("noncanonical signed integer")
	}
	n, ok := new(big.Int).SetString(text, 10)
	if !ok {
		return nil, semanticError("signed integer invalid")
	}
	return n, nil
}

// Exact nonnegative decimals have no exponent, leading integer zeros or
// trailing fractional zeros. Domain-specific positivity/ranges are separate.
func parseSemanticDecimal(text string) (*big.Rat, error) {
	if len(text) == 0 || len(text) > semanticMaxString {
		return nil, semanticError("decimal length invalid")
	}
	whole, fraction, dotted := strings.Cut(text, ".")
	if !semanticMagnitude(whole) || (dotted && (!semanticDigits(fraction) || fraction[len(fraction)-1] == '0')) {
		return nil, semanticError("noncanonical nonnegative decimal")
	}
	n, ok := new(big.Rat).SetString(text)
	if !ok {
		return nil, semanticError("decimal invalid")
	}
	return n, nil
}

func semanticMagnitude(s string) bool {
	return semanticDigits(s) && (len(s) == 1 || s[0] != '0')
}

func semanticDigits(s string) bool {
	if s == "" {
		return false
	}
	for n := 0; n < len(s); n++ {
		if s[n] < '0' || s[n] > '9' {
			return false
		}
	}
	return true
}

func semanticDigest(domain string, value semanticValue) (string, error) {
	const prefix, suffix = "nerau/", "/v2"
	if !strings.HasPrefix(domain, prefix) || !strings.HasSuffix(domain, suffix) {
		return "", semanticError("digest domain invalid")
	}
	name := strings.TrimSuffix(strings.TrimPrefix(domain, prefix), suffix)
	if len(name) == 0 || len(name) > 128 {
		return "", semanticError("digest domain name invalid")
	}
	for _, ch := range name {
		if !(ch >= 'a' && ch <= 'z' || ch >= '0' && ch <= '9' || ch == '-') {
			return "", semanticError("digest domain name invalid")
		}
	}
	data, err := encodeSemantic(value)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	_, _ = h.Write([]byte(domain + "\n"))
	_, _ = h.Write(data)
	return hex.EncodeToString(h.Sum(nil)), nil
}

type semanticEncoder struct{ data []byte }

func encodeSemantic(value semanticValue) ([]byte, error) {
	if value.kind != semanticArrayKind {
		return nil, semanticError("record must be an array")
	}
	var encoder semanticEncoder
	if err := encoder.value(value, 0); err != nil {
		return nil, err
	}
	return encoder.data, nil
}

func (e *semanticEncoder) append(text string) error {
	if len(text) > semanticMaxRecord-len(e.data) {
		return semanticError("record byte ceiling exceeded")
	}
	e.data = append(e.data, text...)
	return nil
}

func (e *semanticEncoder) value(value semanticValue, depth int) error {
	switch value.kind {
	case semanticStringKind:
		if len(value.text) > semanticMaxString || !utf8.ValidString(value.text) {
			return semanticError("string byte ceiling or UTF-8 invalid")
		}
		if err := e.append(`"`); err != nil {
			return err
		}
		for n := 0; n < len(value.text); n++ {
			b := value.text[n]
			var escaped string
			switch b {
			case '"':
				escaped = `\"`
			case '\\':
				escaped = `\\`
			case '\b':
				escaped = `\b`
			case '\t':
				escaped = `\t`
			case '\n':
				escaped = `\n`
			case '\f':
				escaped = `\f`
			case '\r':
				escaped = `\r`
			default:
				if b < 0x20 {
					const hexDigits = "0123456789abcdef"
					escaped = `\u00` + string([]byte{hexDigits[b>>4], hexDigits[b&15]})
				} else {
					escaped = value.text[n : n+1]
				}
			}
			if err := e.append(escaped); err != nil {
				return err
			}
		}
		return e.append(`"`)
	case semanticBoolKind:
		if value.boolean {
			return e.append("true")
		}
		return e.append("false")
	case semanticArrayKind:
		if depth >= semanticMaxDepth || len(value.items) > semanticMaxList {
			return semanticError("array depth or element ceiling exceeded")
		}
		if err := e.append("["); err != nil {
			return err
		}
		for n, item := range value.items {
			if n > 0 {
				if err := e.append(","); err != nil {
					return err
				}
			}
			if err := e.value(item, depth+1); err != nil {
				return err
			}
		}
		return e.append("]")
	default:
		return semanticError("value kind unsupported")
	}
}

type semanticParser struct {
	data []byte
	pos  int
}

// The bounded parser accepts only the canonical spelling. It does not use
// encoding/json's lossy invalid-UTF8/surrogate replacement or allocate an
// unbounded intermediate map/interface tree before checking resource limits.
func decodeSemantic(data []byte) (semanticValue, error) {
	if len(data) == 0 || len(data) > semanticMaxRecord || data[0] != '[' || !utf8.Valid(data) {
		return semanticValue{}, semanticError("record bytes, UTF-8 or root invalid")
	}
	p := semanticParser{data: data}
	value, err := p.value(0)
	if err != nil {
		return semanticValue{}, err
	}
	if p.pos != len(data) {
		return semanticValue{}, semanticError("trailing record bytes")
	}
	return value, nil
}

func (p *semanticParser) value(depth int) (semanticValue, error) {
	if p.pos >= len(p.data) {
		return semanticValue{}, semanticError("truncated value")
	}
	switch p.data[p.pos] {
	case '[':
		if depth >= semanticMaxDepth {
			return semanticValue{}, semanticError("array depth ceiling exceeded")
		}
		p.pos++
		value := semanticArray()
		if p.pos < len(p.data) && p.data[p.pos] == ']' {
			p.pos++
			return value, nil
		}
		for {
			// Check before parsing/allocating the next nested element.
			if len(value.items) >= semanticMaxList {
				return semanticValue{}, semanticError("array element ceiling exceeded")
			}
			item, err := p.value(depth + 1)
			if err != nil {
				return semanticValue{}, err
			}
			value.items = append(value.items, item)
			if p.pos >= len(p.data) {
				return semanticValue{}, semanticError("truncated array")
			}
			separator := p.data[p.pos]
			p.pos++
			if separator == ']' {
				return value, nil
			}
			if separator != ',' {
				return semanticValue{}, semanticError("array separator invalid")
			}
		}
	case '"':
		return p.text()
	case 't', 'f':
		for _, word := range []string{"true", "false"} {
			if len(p.data)-p.pos >= len(word) && string(p.data[p.pos:p.pos+len(word)]) == word {
				p.pos += len(word)
				return semanticBool(word == "true"), nil
			}
		}
	}
	return semanticValue{}, semanticError("value token unsupported")
}

func (p *semanticParser) text() (semanticValue, error) {
	p.pos++ // opening quote
	var decoded []byte
	for p.pos < len(p.data) {
		b := p.data[p.pos]
		if b == '"' {
			p.pos++
			return semanticText(string(decoded)), nil
		}
		if len(decoded) >= semanticMaxString {
			return semanticValue{}, semanticError("decoded string byte ceiling exceeded")
		}
		if b < 0x20 {
			return semanticValue{}, semanticError("unescaped control byte")
		}
		p.pos++
		if b == '\\' {
			if p.pos >= len(p.data) {
				return semanticValue{}, semanticError("truncated string escape")
			}
			escaped := p.data[p.pos]
			p.pos++
			switch escaped {
			case '"', '\\':
				b = escaped
			case 'b':
				b = '\b'
			case 't':
				b = '\t'
			case 'n':
				b = '\n'
			case 'f':
				b = '\f'
			case 'r':
				b = '\r'
			case 'u':
				if len(p.data)-p.pos < 4 || p.data[p.pos] != '0' || p.data[p.pos+1] != '0' {
					return semanticValue{}, semanticError("noncanonical Unicode escape")
				}
				hi, lo := semanticHex(p.data[p.pos+2]), semanticHex(p.data[p.pos+3])
				if hi < 0 || lo < 0 {
					return semanticValue{}, semanticError("noncanonical Unicode hex")
				}
				b = byte(hi*16 + lo)
				if b >= 0x20 || b == '\b' || b == '\t' || b == '\n' || b == '\f' || b == '\r' {
					return semanticValue{}, semanticError("noncanonical control escape")
				}
				p.pos += 4
			default:
				return semanticValue{}, semanticError("string escape unsupported")
			}
		}
		decoded = append(decoded, b)
	}
	return semanticValue{}, semanticError("unterminated string")
}

func semanticHex(b byte) int {
	if b >= '0' && b <= '9' {
		return int(b - '0')
	}
	if b >= 'a' && b <= 'f' {
		return int(b-'a') + 10
	}
	return -1
}
