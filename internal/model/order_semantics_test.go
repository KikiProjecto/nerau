package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
)

const nativeReserveLockedGolden = `["2","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","rent-gen-1","11111111111111111111111111111111","So11111111111111111111111111111111111111112","2039280","aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","LOCKED",[false],"1"]`
const nativeReserveReleasedGolden = `["2","4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM","8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh","rent-gen-1","11111111111111111111111111111111","So11111111111111111111111111111111111111112","2039280","aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","RELEASED",[true,"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"],"2"]`

func nativeReserveFixture() NativeReserveAssetV2 {
	return NativeReserveAssetV2{
		Version: "2", GenesisHash: "4uQeVj5tqViQh7yWWGStvkEG1Zmhx6uasJtWCJziofM",
		Wallet:          "8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh",
		AccountKey:      "8opHzTAnfzRpPEx21XtnrVTX28YQuCpAjcn1PczScKh",
		AssetGeneration: "rent-gen-1", OwnerProgram: "11111111111111111111111111111111",
		Mint: "So11111111111111111111111111111111111111112", PrincipalLamports: 2039280,
		CreationEvidenceHash: strings.Repeat("a", 64), State: "LOCKED", Revision: 1,
	}
}

func TestNativeReserveAssetV2GoldenAndRoundTrip(t *testing.T) {
	asset := nativeReserveFixture()
	encoded, err := asset.CanonicalJSON()
	if err != nil || string(encoded) != nativeReserveLockedGolden {
		t.Fatalf("canonical reserve asset: %s %v", encoded, err)
	}
	if got, err := asset.Digest(); err != nil || got != "b0873b95956f2966d43543ad9cff31e856c042623cf99710c5c6f23b1d0e99e8" {
		t.Fatalf("reserve asset digest: %s %v", got, err)
	}
	parsed, err := ParseNativeReserveAssetV2(encoded)
	if err != nil || parsed != asset {
		t.Fatalf("reserve asset parse: %+v %v", parsed, err)
	}
	marshaled, err := json.Marshal(asset)
	if err != nil || !bytes.Equal(marshaled, encoded) {
		t.Fatalf("reserve asset JSON: %s %v", marshaled, err)
	}
	var restored NativeReserveAssetV2
	if err := json.Unmarshal(encoded, &restored); err != nil || restored != asset {
		t.Fatalf("reserve asset JSON round trip: %+v %v", restored, err)
	}
	encoded[0] = 'x'
	if fresh, err := asset.CanonicalJSON(); err != nil || string(fresh) != nativeReserveLockedGolden {
		t.Fatalf("canonical bytes alias caller memory: %s %v", fresh, err)
	}
}

func TestNativeReserveAssetV2ValidationAndStrictDecode(t *testing.T) {
	for name, edit := range map[string]func(*NativeReserveAssetV2){
		"unknown version":          func(a *NativeReserveAssetV2) { a.Version = "3" },
		"zero genesis":             func(a *NativeReserveAssetV2) { a.GenesisHash = strings.Repeat("1", 32) },
		"zero wallet":              func(a *NativeReserveAssetV2) { a.Wallet = strings.Repeat("1", 32) },
		"malformed account":        func(a *NativeReserveAssetV2) { a.AccountKey = "not-a-key" },
		"empty generation":         func(a *NativeReserveAssetV2) { a.AssetGeneration = "" },
		"zero owner program":       func(a *NativeReserveAssetV2) { a.OwnerProgram = "not-a-key" },
		"zero mint":                func(a *NativeReserveAssetV2) { a.Mint = strings.Repeat("1", 32) },
		"zero principal":           func(a *NativeReserveAssetV2) { a.PrincipalLamports = 0 },
		"bad creation digest":      func(a *NativeReserveAssetV2) { a.CreationEvidenceHash = strings.Repeat("A", 64) },
		"locked with release":      func(a *NativeReserveAssetV2) { a.ReleaseEvidenceHash = strings.Repeat("b", 64) },
		"released without release": func(a *NativeReserveAssetV2) { a.State = "RELEASED" },
		"unknown state":            func(a *NativeReserveAssetV2) { a.State = "UNKNOWN" },
		"zero revision":            func(a *NativeReserveAssetV2) { a.Revision = 0 },
	} {
		t.Run(name, func(t *testing.T) {
			asset := nativeReserveFixture()
			edit(&asset)
			if err := asset.Validate(); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("invalid reserve asset validated: %v", err)
			}
			if data, err := asset.CanonicalJSON(); err == nil || len(data) != 0 {
				t.Fatalf("invalid reserve asset encoded: %s %v", data, err)
			}
			if digest, err := asset.Digest(); err == nil || digest != "" {
				t.Fatalf("invalid reserve asset acquired digest: %s %v", digest, err)
			}
		})
	}

	for _, raw := range []string{
		`null`, `{}`, strings.Replace(nativeReserveLockedGolden, `"2039280"`, `2039280`, 1),
		strings.Replace(nativeReserveLockedGolden, `[false]`, `[true]`, 1),
		strings.Replace(nativeReserveLockedGolden, `"2039280"`, `"02039280"`, 1),
		strings.TrimSpace(nativeReserveLockedGolden) + " ",
		strings.Replace(nativeReserveLockedGolden, `,"1"]`, `,"18446744073709551616"]`, 1),
	} {
		if _, err := ParseNativeReserveAssetV2([]byte(raw)); err == nil {
			t.Fatalf("strict parser accepted malformed reserve record: %s", raw)
		}
	}
	asset := nativeReserveFixture()
	asset.PrincipalLamports, asset.Revision = math.MaxUint64, math.MaxUint64
	data, err := asset.CanonicalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if parsed, err := ParseNativeReserveAssetV2(data); err != nil || parsed != asset {
		t.Fatalf("uint64 boundary did not round-trip: %+v %v", parsed, err)
	}
}

func TestNativeReserveAssetV2ReleaseIsOneWayAndRevisioned(t *testing.T) {
	locked := nativeReserveFixture()
	released := locked
	released.State = "RELEASED"
	released.ReleaseEvidenceHash = strings.Repeat("b", 64)
	released.Revision = 2
	if err := locked.ValidateTransition(released); err != nil {
		t.Fatalf("valid reserve release rejected: %v", err)
	}
	encoded, err := released.CanonicalJSON()
	if err != nil || string(encoded) != nativeReserveReleasedGolden {
		t.Fatalf("canonical released reserve: %s %v", encoded, err)
	}
	if got, err := released.Digest(); err != nil || got != "b9f2178cc20942faf94d00eaad7d1b743923bac40f45cc769a7488c2021d61ba" {
		t.Fatalf("released reserve digest: %s %v", got, err)
	}
	parsed, err := ParseNativeReserveAssetV2(encoded)
	if err != nil || parsed != released {
		t.Fatalf("released reserve parse: %+v %v", parsed, err)
	}
	if err := released.ValidateTransition(released); err != nil {
		t.Fatalf("identical release readback rejected: %v", err)
	}
	for name, edit := range map[string]func(*NativeReserveAssetV2){
		"revision skipped":  func(a *NativeReserveAssetV2) { a.Revision++ },
		"new generation":    func(a *NativeReserveAssetV2) { a.AssetGeneration = "rent-gen-2" },
		"principal changed": func(a *NativeReserveAssetV2) { a.PrincipalLamports++ },
		"creation changed":  func(a *NativeReserveAssetV2) { a.CreationEvidenceHash = strings.Repeat("c", 64) },
		"release omitted":   func(a *NativeReserveAssetV2) { a.ReleaseEvidenceHash = "" },
	} {
		t.Run(name, func(t *testing.T) {
			bad := released
			edit(&bad)
			if err := locked.ValidateTransition(bad); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("invalid release transition accepted: %v", err)
			}
		})
	}
	if err := released.ValidateTransition(locked); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("released asset was relocked: %v", err)
	}
	if err := locked.ValidateTransition(locked); err != nil {
		t.Fatalf("identical lock readback rejected: %v", err)
	}
}
