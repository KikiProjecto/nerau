package model

import (
	"strconv"

	"github.com/gagliardetto/solana-go"
)

// NativeReserveAssetV2 describes one measured native-reserve generation. Its
// references and digest identify claims; they do not authenticate chain facts.
type NativeReserveAssetV2 struct {
	Version              string
	GenesisHash          string
	Wallet               string
	AccountKey           string
	AssetGeneration      string
	OwnerProgram         string
	Mint                 string
	PrincipalLamports    uint64
	CreationEvidenceHash string
	State                string
	ReleaseEvidenceHash  string
	Revision             uint64
}

func (a NativeReserveAssetV2) Validate() error {
	if a.Version != "2" || !semanticNonzeroPublicKey(a.GenesisHash) ||
		!semanticNonzeroPublicKey(a.Wallet) || !semanticPublicKey(a.AccountKey) ||
		!orderID(a.AssetGeneration, 128) || !semanticPublicKey(a.OwnerProgram) ||
		!semanticNonzeroPublicKey(a.Mint) || a.PrincipalLamports == 0 ||
		!semanticHash(a.CreationEvidenceHash) || a.Revision == 0 {
		return semanticError("native reserve asset identity or creation fact invalid")
	}
	switch a.State {
	case "LOCKED":
		if a.ReleaseEvidenceHash != "" {
			return semanticError("locked native reserve has release evidence")
		}
	case "RELEASED":
		if !semanticHash(a.ReleaseEvidenceHash) {
			return semanticError("released native reserve lacks release evidence")
		}
	default:
		return semanticError("native reserve state invalid")
	}
	return nil
}

func (a NativeReserveAssetV2) canonicalValue() (semanticValue, error) {
	if err := a.Validate(); err != nil {
		return semanticValue{}, err
	}
	var release semanticValue
	if a.ReleaseEvidenceHash == "" {
		release = semanticArray(semanticBool(false))
	} else {
		release = semanticArray(semanticBool(true), semanticText(a.ReleaseEvidenceHash))
	}
	return semanticArray(
		semanticText(a.Version), semanticText(a.GenesisHash), semanticText(a.Wallet),
		semanticText(a.AccountKey), semanticText(a.AssetGeneration),
		semanticText(a.OwnerProgram), semanticText(a.Mint),
		semanticText(strconv.FormatUint(a.PrincipalLamports, 10)),
		semanticText(a.CreationEvidenceHash), semanticText(a.State), release,
		semanticText(strconv.FormatUint(a.Revision, 10)),
	), nil
}

func (a NativeReserveAssetV2) CanonicalJSON() ([]byte, error) {
	value, err := a.canonicalValue()
	if err != nil {
		return nil, err
	}
	return encodeSemantic(value)
}

func (a NativeReserveAssetV2) Digest() (string, error) {
	value, err := a.canonicalValue()
	if err != nil {
		return "", err
	}
	return semanticDigest("nerau/native-reserve-asset/v2", value)
}

func (a NativeReserveAssetV2) ValidateTransition(next NativeReserveAssetV2) error {
	if err := a.Validate(); err != nil {
		return err
	}
	if err := next.Validate(); err != nil {
		return err
	}
	if a == next {
		return nil
	}
	if a.State != "LOCKED" || next.State != "RELEASED" ||
		a.Revision == ^uint64(0) || next.Revision != a.Revision+1 ||
		a.Version != next.Version || a.GenesisHash != next.GenesisHash ||
		a.Wallet != next.Wallet || a.AccountKey != next.AccountKey ||
		a.AssetGeneration != next.AssetGeneration || a.OwnerProgram != next.OwnerProgram ||
		a.Mint != next.Mint || a.PrincipalLamports != next.PrincipalLamports ||
		a.CreationEvidenceHash != next.CreationEvidenceHash || next.ReleaseEvidenceHash == "" {
		return semanticError("native reserve transition changes identity or is not a one-time release")
	}
	return nil
}

func (a NativeReserveAssetV2) MarshalJSON() ([]byte, error) { return a.CanonicalJSON() }

func (a *NativeReserveAssetV2) UnmarshalJSON(data []byte) error {
	if a == nil {
		return semanticError("nil native reserve asset receiver")
	}
	parsed, err := ParseNativeReserveAssetV2(data)
	if err != nil {
		return err
	}
	*a = parsed
	return nil
}

func ParseNativeReserveAssetV2(data []byte) (NativeReserveAssetV2, error) {
	value, err := decodeSemantic(data)
	if err != nil {
		return NativeReserveAssetV2{}, err
	}
	if len(value.items) != 12 {
		return NativeReserveAssetV2{}, semanticError("native reserve asset array arity invalid")
	}
	for index, item := range value.items {
		if index == 10 {
			if item.kind != semanticArrayKind || (len(item.items) != 1 && len(item.items) != 2) || item.items[0].kind != semanticBoolKind {
				return NativeReserveAssetV2{}, semanticError("native reserve release option invalid")
			}
			if (len(item.items) == 1 && item.items[0].boolean) || (len(item.items) == 2 && !item.items[0].boolean) || (len(item.items) == 2 && item.items[1].kind != semanticStringKind) {
				return NativeReserveAssetV2{}, semanticError("native reserve release option is noncanonical")
			}
		} else if item.kind != semanticStringKind {
			return NativeReserveAssetV2{}, semanticError("native reserve asset field must be a string")
		}
	}
	principal, err := parseSemanticUint(value.items[7].text)
	if err != nil {
		return NativeReserveAssetV2{}, err
	}
	revision, err := parseSemanticUint(value.items[11].text)
	if err != nil {
		return NativeReserveAssetV2{}, err
	}
	asset := NativeReserveAssetV2{
		Version: value.items[0].text, GenesisHash: value.items[1].text,
		Wallet: value.items[2].text, AccountKey: value.items[3].text,
		AssetGeneration: value.items[4].text, OwnerProgram: value.items[5].text,
		Mint: value.items[6].text, PrincipalLamports: principal,
		CreationEvidenceHash: value.items[8].text, State: value.items[9].text,
		Revision: revision,
	}
	if len(value.items[10].items) == 2 {
		asset.ReleaseEvidenceHash = value.items[10].items[1].text
	}
	if err := asset.Validate(); err != nil {
		return NativeReserveAssetV2{}, err
	}
	return asset, nil
}

func semanticPublicKey(text string) bool {
	if len(text) > 44 {
		return false
	}
	key, err := solana.PublicKeyFromBase58(text)
	return err == nil && key.String() == text
}

func semanticNonzeroPublicKey(text string) bool {
	return semanticPublicKey(text) && text != solana.PublicKey{}.String()
}

func semanticHash(text string) bool {
	if len(text) != 64 {
		return false
	}
	for _, ch := range text {
		if !(ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'f') {
			return false
		}
	}
	return true
}
