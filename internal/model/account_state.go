package model

import "strconv"

// AccountStateV2 wraps the ACCOUNT prerequisite payload. It records claims,
// not authenticated measurements, account coverage, freshness or authorization.
type AccountStateV2 struct {
	Version string
	Fact    AccountStateFactV2
}

type AccountStateFactV2 struct {
	AccountKey  string
	ContextSlot uint64
	// Nil means an absent/unobserved response, which cannot be encoded.
	Body *AccountStateBodyV2
}

// AccountStateBodyV2 explicitly distinguishes a claimed measured null
// (Present=false, Account=nil) from a present account. Neither proves a source
// actually returned the measurement; consumers must establish that separately.
type AccountStateBodyV2 struct {
	Present bool
	Account *PresentAccountStateV2
}

type PresentAccountStateV2 struct {
	Owner        string
	Executable   bool
	Lamports     uint64
	DataHash     string
	DecodedState DecodedAccountStateV2
}

// DecodedAccountStateV2 permits exactly the branch named by Kind.
// NATIVE_WALLET has no branch payload. Unknown kinds fail closed.
type DecodedAccountStateV2 struct {
	Kind  string
	Mint  *MintAccountStateV2
	Token *TokenAccountStateV2
}

type MintAccountStateV2 struct {
	Decimals        uint8
	Supply          uint64
	IsInitialized   bool
	MintAuthority   *string
	FreezeAuthority *string
}

type TokenAccountStateV2 struct {
	Mint               string
	Owner              string
	Amount             uint64
	State              string
	Delegate           *string
	DelegatedAmountRaw uint64
	CloseAuthority     *string
	NativeReserve      *uint64
}

// Validate checks only representation and the contract's local consistency
// rules. Uninitialized/frozen descriptors remain representable; candidate,
// program/role binding and data-hash verification require trusted consumers.
func (a AccountStateV2) Validate() error {
	if a.Version != "2" || !semanticPublicKey(a.Fact.AccountKey) || a.Fact.Body == nil {
		return semanticError("account state version, key or observation missing")
	}
	body := a.Fact.Body
	if !body.Present {
		if body.Account != nil {
			return semanticError("null account state has ignored payload")
		}
		return nil
	}
	account := body.Account
	if account == nil || !semanticPublicKey(account.Owner) || !semanticHash(account.DataHash) {
		return semanticError("present account state incomplete or invalid")
	}
	state := account.DecodedState
	switch state.Kind {
	case "MINT":
		if state.Mint == nil || state.Token != nil {
			return semanticError("mint account state union invalid")
		}
		for _, key := range []*string{state.Mint.MintAuthority, state.Mint.FreezeAuthority} {
			if key != nil && !semanticPublicKey(*key) {
				return semanticError("mint account authority invalid")
			}
		}
	case "TOKEN":
		if state.Token == nil || state.Mint != nil {
			return semanticError("token account state union invalid")
		}
		token := state.Token
		if !semanticPublicKey(token.Mint) || !semanticPublicKey(token.Owner) {
			return semanticError("token account mint or owner invalid")
		}
		switch token.State {
		case "UNINITIALIZED", "INITIALIZED", "FROZEN":
		default:
			return semanticError("token account state enum invalid")
		}
		for _, key := range []*string{token.Delegate, token.CloseAuthority} {
			if key != nil && !semanticPublicKey(*key) {
				return semanticError("token account authority invalid")
			}
		}
		if token.Delegate == nil && token.DelegatedAmountRaw != 0 {
			return semanticError("absent delegate has nonzero delegated amount")
		}
	case "NATIVE_WALLET":
		if state.Mint != nil || state.Token != nil || account.Executable ||
			account.Owner != "11111111111111111111111111111111" {
			return semanticError("native wallet payload or role invalid")
		}
	default:
		return semanticError("account state kind unsupported")
	}
	return nil
}

func accountStateUint(value uint64) semanticValue {
	return semanticText(strconv.FormatUint(value, 10))
}

func accountStateKeyOption(key *string) semanticValue {
	if key == nil {
		return semanticOption(nil)
	}
	value := semanticText(*key)
	return semanticOption(&value)
}

func (a AccountStateV2) canonicalValue() (semanticValue, error) {
	if err := a.Validate(); err != nil {
		return semanticValue{}, err
	}
	body := semanticOption(nil)
	if a.Fact.Body.Present {
		account := a.Fact.Body.Account
		state := account.DecodedState
		fields := semanticArray()
		switch state.Kind {
		case "MINT":
			m := state.Mint
			fields = semanticArray(accountStateUint(uint64(m.Decimals)), accountStateUint(m.Supply),
				semanticBool(m.IsInitialized), accountStateKeyOption(m.MintAuthority), accountStateKeyOption(m.FreezeAuthority))
		case "TOKEN":
			t := state.Token
			reserve := semanticOption(nil)
			if t.NativeReserve != nil {
				value := accountStateUint(*t.NativeReserve)
				reserve = semanticOption(&value)
			}
			fields = semanticArray(semanticText(t.Mint), semanticText(t.Owner), accountStateUint(t.Amount),
				semanticText(t.State), accountStateKeyOption(t.Delegate), accountStateUint(t.DelegatedAmountRaw),
				accountStateKeyOption(t.CloseAuthority), reserve)
		}
		value := semanticArray(semanticText(account.Owner), semanticBool(account.Executable),
			accountStateUint(account.Lamports), semanticText(account.DataHash), semanticArray(semanticText(state.Kind), fields))
		body = semanticOption(&value)
	}
	return semanticArray(semanticText(a.Version), semanticArray(semanticText(a.Fact.AccountKey),
		accountStateUint(a.Fact.ContextSlot), body)), nil
}

func (a AccountStateV2) CanonicalJSON() ([]byte, error) {
	value, err := a.canonicalValue()
	if err != nil {
		return nil, err
	}
	return encodeSemantic(value)
}

func (a AccountStateV2) Digest() (string, error) {
	value, err := a.canonicalValue()
	if err != nil {
		return "", err
	}
	return semanticDigest("nerau/account-state/v2", value)
}

func (a AccountStateV2) MarshalJSON() ([]byte, error) { return a.CanonicalJSON() }

// UnmarshalJSON replaces the receiver only after complete validation. For exact
// canonical raw bytes, use ParseAccountStateV2: enclosing standard JSON decoders
// may consume outer whitespace before invoking this method.
func (a *AccountStateV2) UnmarshalJSON(data []byte) error {
	if a == nil {
		return semanticError("nil account state receiver")
	}
	parsed, err := ParseAccountStateV2(data)
	if err != nil {
		return err
	}
	*a = parsed
	return nil
}

func accountStateArray(value semanticValue, count int) bool {
	return value.kind == semanticArrayKind && len(value.items) == count
}

func readAccountStateUint(value semanticValue) (uint64, error) {
	if value.kind != semanticStringKind {
		return 0, semanticError("account state integer type invalid")
	}
	return parseSemanticUint(value.text)
}

func readAccountStateKeyOption(value semanticValue) (*string, error) {
	field, present, err := readSemanticOption(value)
	if err != nil || !present {
		return nil, err
	}
	if field.kind != semanticStringKind || !semanticPublicKey(field.text) {
		return nil, semanticError("account state optional key invalid")
	}
	key := field.text
	return &key, nil
}

func readDecodedAccountState(value semanticValue) (DecodedAccountStateV2, error) {
	if !accountStateArray(value, 2) || value.items[0].kind != semanticStringKind || value.items[1].kind != semanticArrayKind {
		return DecodedAccountStateV2{}, semanticError("decoded account state shape invalid")
	}
	state := DecodedAccountStateV2{Kind: value.items[0].text}
	fields := value.items[1]
	switch state.Kind {
	case "MINT":
		if !accountStateArray(fields, 5) || fields.items[2].kind != semanticBoolKind {
			return DecodedAccountStateV2{}, semanticError("mint account fields invalid")
		}
		decimals, err := readAccountStateUint(fields.items[0])
		if err != nil || decimals > 255 {
			return DecodedAccountStateV2{}, semanticError("mint account decimals invalid")
		}
		supply, err := readAccountStateUint(fields.items[1])
		if err != nil {
			return DecodedAccountStateV2{}, err
		}
		mintAuthority, err := readAccountStateKeyOption(fields.items[3])
		if err != nil {
			return DecodedAccountStateV2{}, err
		}
		freezeAuthority, err := readAccountStateKeyOption(fields.items[4])
		if err != nil {
			return DecodedAccountStateV2{}, err
		}
		state.Mint = &MintAccountStateV2{Decimals: uint8(decimals), Supply: supply,
			IsInitialized: fields.items[2].boolean, MintAuthority: mintAuthority, FreezeAuthority: freezeAuthority}
	case "TOKEN":
		if !accountStateArray(fields, 8) || fields.items[0].kind != semanticStringKind ||
			fields.items[1].kind != semanticStringKind || fields.items[3].kind != semanticStringKind {
			return DecodedAccountStateV2{}, semanticError("token account fields invalid")
		}
		amount, err := readAccountStateUint(fields.items[2])
		if err != nil {
			return DecodedAccountStateV2{}, err
		}
		delegate, err := readAccountStateKeyOption(fields.items[4])
		if err != nil {
			return DecodedAccountStateV2{}, err
		}
		delegated, err := readAccountStateUint(fields.items[5])
		if err != nil {
			return DecodedAccountStateV2{}, err
		}
		closeAuthority, err := readAccountStateKeyOption(fields.items[6])
		if err != nil {
			return DecodedAccountStateV2{}, err
		}
		rawReserve, present, err := readSemanticOption(fields.items[7])
		if err != nil {
			return DecodedAccountStateV2{}, err
		}
		var reserve *uint64
		if present {
			n, err := readAccountStateUint(rawReserve)
			if err != nil {
				return DecodedAccountStateV2{}, err
			}
			reserve = &n
		}
		state.Token = &TokenAccountStateV2{Mint: fields.items[0].text, Owner: fields.items[1].text,
			Amount: amount, State: fields.items[3].text, Delegate: delegate, DelegatedAmountRaw: delegated,
			CloseAuthority: closeAuthority, NativeReserve: reserve}
	case "NATIVE_WALLET":
		if len(fields.items) != 0 {
			return DecodedAccountStateV2{}, semanticError("native wallet fields not empty")
		}
	default:
		return DecodedAccountStateV2{}, semanticError("decoded account state kind unsupported")
	}
	return state, nil
}

func ParseAccountStateV2(data []byte) (AccountStateV2, error) {
	value, err := decodeSemantic(data)
	if err != nil {
		return AccountStateV2{}, err
	}
	if !accountStateArray(value, 2) || value.items[0].kind != semanticStringKind || !accountStateArray(value.items[1], 3) {
		return AccountStateV2{}, semanticError("account state wrapper or fact shape invalid")
	}
	fact := value.items[1].items
	if fact[0].kind != semanticStringKind {
		return AccountStateV2{}, semanticError("account state key type invalid")
	}
	slot, err := readAccountStateUint(fact[1])
	if err != nil {
		return AccountStateV2{}, err
	}
	body, present, err := readSemanticOption(fact[2])
	if err != nil {
		return AccountStateV2{}, err
	}
	a := AccountStateV2{Version: value.items[0].text,
		Fact: AccountStateFactV2{AccountKey: fact[0].text, ContextSlot: slot, Body: &AccountStateBodyV2{Present: present}}}
	if present {
		if !accountStateArray(body, 5) || body.items[0].kind != semanticStringKind ||
			body.items[1].kind != semanticBoolKind || body.items[3].kind != semanticStringKind {
			return AccountStateV2{}, semanticError("present account state shape invalid")
		}
		lamports, err := readAccountStateUint(body.items[2])
		if err != nil {
			return AccountStateV2{}, err
		}
		state, err := readDecodedAccountState(body.items[4])
		if err != nil {
			return AccountStateV2{}, err
		}
		a.Fact.Body.Account = &PresentAccountStateV2{Owner: body.items[0].text, Executable: body.items[1].boolean,
			Lamports: lamports, DataHash: body.items[3].text, DecodedState: state}
	}
	canonical, err := a.CanonicalJSON()
	if err != nil {
		return AccountStateV2{}, err
	}
	if string(canonical) != string(data) {
		return AccountStateV2{}, semanticError("account state encoding noncanonical")
	}
	return a, nil
}
