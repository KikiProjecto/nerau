package store

import (
	"encoding/json"
	"math"
	"strconv"
	"unicode/utf8"

	"nerau/internal/model"
)

type journalJSONKind uint8

const (
	journalJSONString journalJSONKind = iota
	journalJSONAmount
	journalJSONID
	journalJSONByte
	journalJSONFloat
	journalJSONBool
	journalJSONObject
	journalJSONQuote
	journalJSONReceiptVersion
)

type journalJSONField struct {
	name     string
	kind     journalJSONKind
	children []journalJSONField
	optional bool
}

var journalIdentityFields = []journalJSONField{
	{name: "chain", kind: journalJSONString},
	{name: "network", kind: journalJSONString},
	{name: "genesis_hash", kind: journalJSONString},
	{name: "wallet", kind: journalJSONString},
	{name: "operator_id", kind: journalJSONID},
	{name: "order_id", kind: journalJSONString},
	{name: "origin_id", kind: journalJSONString},
}

var journalBoundsFields = []journalJSONField{
	{name: "input_raw", kind: journalJSONAmount},
	{name: "min_output_raw", kind: journalJSONAmount},
	{name: "max_sol_debit_lamports", kind: journalJSONAmount},
	{name: "max_fee_lamports", kind: journalJSONAmount},
}

var journalPositionFields = []journalJSONField{
	{name: "id", kind: journalJSONID},
	{name: "generation", kind: journalJSONString},
	{name: "quantity_raw", kind: journalJSONAmount},
	{name: "cost_lamports", kind: journalJSONAmount},
}

var journalIntentFields = []journalJSONField{
	{name: "identity", kind: journalJSONObject, children: journalIdentityFields},
	{name: "token", kind: journalJSONString},
	{name: "side", kind: journalJSONString},
	{name: "bounds", kind: journalJSONObject, children: journalBoundsFields},
	{name: "position", kind: journalJSONObject, children: journalPositionFields},
}

var journalPreparationFields = []journalJSONField{
	{name: "intent_digest", kind: journalJSONString},
	{name: "signature", kind: journalJSONString},
	{name: "message_digest", kind: journalJSONString},
	{name: "recent_blockhash", kind: journalJSONString},
	{name: "last_valid_block_height", kind: journalJSONAmount},
}

var journalReceiptFields = []journalJSONField{
	{name: "version", kind: journalJSONReceiptVersion},
	{name: "intent_digest", kind: journalJSONString},
	{name: "preparation_digest", kind: journalJSONString},
	{name: "signature", kind: journalJSONString},
	{name: "input_raw", kind: journalJSONAmount},
	{name: "input_observed", kind: journalJSONBool},
	{name: "output_raw", kind: journalJSONAmount},
	{name: "output_observed", kind: journalJSONBool},
	{name: "base_fee_lamports", kind: journalJSONAmount},
	{name: "base_fee_observed", kind: journalJSONBool},
	{name: "priority_fee_lamports", kind: journalJSONAmount},
	{name: "priority_fee_observed", kind: journalJSONBool},
	{name: "tip_lamports", kind: journalJSONAmount},
	{name: "tip_observed", kind: journalJSONBool},
	{name: "rent_locked_lamports", kind: journalJSONAmount},
	{name: "rent_locked_observed", kind: journalJSONBool},
	{name: "rent_released_lamports", kind: journalJSONAmount},
	{name: "rent_released_observed", kind: journalJSONBool},
	{name: "wallet_before_lamports", kind: journalJSONAmount},
	{name: "wallet_before_observed", kind: journalJSONBool},
	{name: "wallet_after_lamports", kind: journalJSONAmount},
	{name: "wallet_after_observed", kind: journalJSONBool},
}

var journalEvidenceFields = []journalJSONField{
	{name: "preparation_digest", kind: journalJSONString},
	{name: "signature", kind: journalJSONString},
	{name: "outcome", kind: journalJSONString},
	{name: "commitment", kind: journalJSONString},
	{name: "slot", kind: journalJSONAmount},
	{name: "input_raw", kind: journalJSONAmount},
	{name: "output_raw", kind: journalJSONAmount},
	{name: "native_delta_observed", kind: journalJSONBool},
	{name: "sol_debit_lamports", kind: journalJSONAmount},
	{name: "sol_credit_lamports", kind: journalJSONAmount},
	{name: "fee_lamports", kind: journalJSONAmount},
	{name: "failure_digest", kind: journalJSONString},
	{name: "receipt_profile", kind: journalJSONObject, children: journalReceiptFields, optional: true},
	{name: "receipt_digest", kind: journalJSONString, optional: true},
}

var journalSnapshotFields = []journalJSONField{
	{name: "intent", kind: journalJSONObject, children: journalIntentFields},
	{name: "state", kind: journalJSONString},
	{name: "submission_fenced", kind: journalJSONBool},
	{name: "prepared", kind: journalJSONObject, children: journalPreparationFields},
	{name: "evidence", kind: journalJSONObject, children: journalEvidenceFields},
}

var journalQuoteFields = []journalJSONField{
	{name: "usd_per_sol", kind: journalJSONFloat},
	{name: "observed_at", kind: journalJSONString},
}

var journalProjectionFields = []journalJSONField{
	{name: "token_decimals_known", kind: journalJSONBool},
	{name: "token_decimals", kind: journalJSONByte},
	{name: "usd_quote", kind: journalJSONQuote, children: journalQuoteFields},
	{name: "entry_security_known", kind: journalJSONBool},
	{name: "entry_honeypot", kind: journalJSONBool},
	{name: "entry_mint_revoked", kind: journalJSONBool},
	{name: "entry_freeze_revoked", kind: journalJSONBool},
	{name: "entry_top10_pct", kind: journalJSONFloat},
}

type journalJSONLimits struct {
	bytes, depth, perObject, members, objects int
}

var journalSnapshotLimits = journalJSONLimits{bytes: 32768, depth: 3, perObject: 22, members: 66, objects: 8}
var journalProjectionLimits = journalJSONLimits{bytes: 4096, depth: 2, perObject: 8, members: 10, objects: 2}

func decodeJournalPayload(snapshot, projection []byte) (model.OrderAttempt, OrderProjection, error) {
	if !journalJSONValid(snapshot, journalSnapshotFields, journalSnapshotLimits) ||
		!journalJSONValid(projection, journalProjectionFields, journalProjectionLimits) {
		return model.OrderAttempt{}, OrderProjection{}, ErrJournalConflict
	}
	var attempt model.OrderAttempt
	var valuation OrderProjection
	if json.Unmarshal(snapshot, &attempt) != nil || json.Unmarshal(projection, &valuation) != nil ||
		attempt.Validate() != nil || valuation.validate(attempt.Intent.Side) != nil {
		return model.OrderAttempt{}, OrderProjection{}, ErrJournalConflict
	}
	return attempt, valuation, nil
}

type journalJSONScanner struct {
	raw                     []byte
	index, members, objects int
	limits                  journalJSONLimits
}

func journalJSONValid(raw []byte, fields []journalJSONField, limits journalJSONLimits) bool {
	if len(raw) == 0 || len(raw) > limits.bytes || !utf8.Valid(raw) {
		return false
	}
	scanner := journalJSONScanner{raw: raw, limits: limits}
	scanner.space()
	if !scanner.object(fields, 1) {
		return false
	}
	scanner.space()
	return scanner.index == len(raw)
}

func (s *journalJSONScanner) space() {
	for s.index < len(s.raw) {
		switch s.raw[s.index] {
		case ' ', '\t', '\r', '\n':
			s.index++
		default:
			return
		}
	}
}

func (s *journalJSONScanner) take(b byte) bool {
	if s.index >= len(s.raw) || s.raw[s.index] != b {
		return false
	}
	s.index++
	return true
}

func (s *journalJSONScanner) object(fields []journalJSONField, depth int) bool {
	if depth > s.limits.depth || !s.take('{') {
		return false
	}
	s.objects++
	if s.objects > s.limits.objects {
		return false
	}
	var seen, required, optional uint32
	for i, field := range fields {
		if field.optional {
			optional |= 1 << i
		} else {
			required |= 1 << i
		}
	}
	count := 0
	s.space()
	if !s.take('}') {
		for {
			count++
			s.members++
			if count > s.limits.perObject || s.members > s.limits.members {
				return false
			}
			name, ok := s.text()
			if !ok {
				return false
			}
			fieldIndex := -1
			for i, field := range fields {
				if field.name == name {
					fieldIndex = i
					break
				}
			}
			if fieldIndex < 0 || seen&(1<<fieldIndex) != 0 {
				return false
			}
			seen |= 1 << fieldIndex
			s.space()
			if !s.take(':') {
				return false
			}
			s.space()
			if !s.value(fields[fieldIndex], depth) {
				return false
			}
			s.space()
			if s.take('}') {
				break
			}
			if !s.take(',') {
				return false
			}
			s.space()
		}
	}
	return seen&required == required && (seen&optional == 0 || seen&optional == optional)
}

func (s *journalJSONScanner) value(field journalJSONField, depth int) bool {
	switch field.kind {
	case journalJSONObject:
		return s.object(field.children, depth+1)
	case journalJSONQuote:
		return s.literal("null") || s.object(field.children, depth+1)
	case journalJSONBool:
		return s.literal("true") || s.literal("false")
	case journalJSONString, journalJSONAmount, journalJSONID:
		text, ok := s.text()
		if !ok {
			return false
		}
		if field.kind == journalJSONAmount {
			value, err := strconv.ParseUint(text, 10, 64)
			return err == nil && strconv.FormatUint(value, 10) == text
		}
		if field.kind == journalJSONID {
			value, err := strconv.ParseInt(text, 10, 64)
			return err == nil && value >= 0 && strconv.FormatInt(value, 10) == text
		}
		return true
	case journalJSONByte, journalJSONReceiptVersion, journalJSONFloat:
		token, ok := s.number()
		if !ok {
			return false
		}
		if field.kind == journalJSONFloat {
			value, err := strconv.ParseFloat(token, 64)
			return err == nil && !math.IsInf(value, 0) && !math.IsNaN(value)
		}
		value, err := strconv.ParseUint(token, 10, 8)
		return err == nil && (field.kind != journalJSONReceiptVersion || value == uint64(model.OrderReceiptProfileV1))
	default:
		return false
	}
}

func (s *journalJSONScanner) literal(text string) bool {
	if len(s.raw)-s.index < len(text) || string(s.raw[s.index:s.index+len(text)]) != text {
		return false
	}
	s.index += len(text)
	return true
}

func (s *journalJSONScanner) number() (string, bool) {
	start := s.index
	s.take('-')
	if !s.take('0') && !s.digits() {
		return "", false
	}
	if s.take('.') && !s.digits() {
		return "", false
	}
	if s.take('e') || s.take('E') {
		if !s.take('+') {
			s.take('-')
		}
		if !s.digits() {
			return "", false
		}
	}
	return string(s.raw[start:s.index]), true
}

func (s *journalJSONScanner) digits() bool {
	start := s.index
	for s.index < len(s.raw) && s.raw[s.index] >= '0' && s.raw[s.index] <= '9' {
		s.index++
	}
	return s.index > start
}

func (s *journalJSONScanner) hexWord() (uint16, bool) {
	if len(s.raw)-s.index < 4 {
		return 0, false
	}
	var value uint16
	for range 4 {
		b := s.raw[s.index]
		s.index++
		value <<= 4
		switch {
		case b >= '0' && b <= '9':
			value |= uint16(b - '0')
		case b >= 'a' && b <= 'f':
			value |= uint16(b-'a') + 10
		case b >= 'A' && b <= 'F':
			value |= uint16(b-'A') + 10
		default:
			return 0, false
		}
	}
	return value, true
}

func (s *journalJSONScanner) text() (string, bool) {
	start := s.index
	if !s.take('"') {
		return "", false
	}
	for s.index < len(s.raw) {
		b := s.raw[s.index]
		s.index++
		switch {
		case b == '"':
			var text string
			if json.Unmarshal(s.raw[start:s.index], &text) != nil {
				return "", false
			}
			return text, true
		case b < 0x20:
			return "", false
		case b == '\\':
			if s.index == len(s.raw) {
				return "", false
			}
			escape := s.raw[s.index]
			s.index++
			switch escape {
			case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
			case 'u':
				word, ok := s.hexWord()
				if !ok {
					return "", false
				}
				if word >= 0xd800 && word <= 0xdbff {
					if !s.take('\\') || !s.take('u') {
						return "", false
					}
					low, ok := s.hexWord()
					if !ok || low < 0xdc00 || low > 0xdfff {
						return "", false
					}
				} else if word >= 0xdc00 && word <= 0xdfff {
					return "", false
				}
			default:
				return "", false
			}
		}
	}
	return "", false
}
