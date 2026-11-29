package exec

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gagliardetto/solana-go"
)

func TestBalanceReaderReturnsRawAndUIAmount(t *testing.T) {
	wallet, _ := newTestWallet(t)
	mint := solana.NewWallet().PublicKey()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var call struct {
			Method string `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&call)
		switch call.Method {
		case "getAccountInfo":
			_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":1,"result":{"context":{"slot":1},"value":{"data":["","base64"],"executable":false,"lamports":1,"owner":"%s","rentEpoch":0,"space":82}}}`, solana.TokenProgramID)
		case "getTokenAccountBalance":
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"context":{"slot":1},"value":{"amount":"1500000","decimals":6,"uiAmount":1.5,"uiAmountString":"1.5"}}}`))
		default:
			t.Errorf("unexpected rpc method %q", call.Method)
			http.Error(w, "unexpected", http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	reader, err := NewBalanceReader(srv.URL, wallet.String())
	if err != nil {
		t.Fatalf("NewBalanceReader: %v", err)
	}
	balance, err := reader.Balance(context.Background(), mint.String())
	if err != nil {
		t.Fatalf("Balance: %v", err)
	}
	want := TokenBalance{Raw: 1_500_000, Decimals: 6, UIAmount: 1.5}
	if balance != want {
		t.Fatalf("balance = %+v, want %+v", balance, want)
	}
}

func TestBalanceReaderMissingMintIsZero(t *testing.T) {
	wallet, _ := newTestWallet(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"context":{"slot":1},"value":null}}`))
	}))
	defer srv.Close()

	reader, err := NewBalanceReader(srv.URL, wallet.String())
	if err != nil {
		t.Fatalf("NewBalanceReader: %v", err)
	}
	balance, err := reader.Balance(context.Background(), solana.NewWallet().PublicKey().String())
	if err != nil {
		t.Fatalf("Balance: %v", err)
	}
	if balance.Raw != 0 {
		t.Fatalf("balance = %+v, want zero", balance)
	}
}

func TestBalanceReaderRejectsMalformedUIAmount(t *testing.T) {
	wallet, _ := newTestWallet(t)
	mint := solana.NewWallet().PublicKey()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var call struct {
			Method string `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&call)
		if call.Method == "getAccountInfo" {
			_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":1,"result":{"context":{"slot":1},"value":{"data":["","base64"],"executable":false,"lamports":1,"owner":"%s","rentEpoch":0,"space":82}}}`, solana.TokenProgramID)
			return
		}
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"context":{"slot":1},"value":{"amount":"1500000","decimals":6,"uiAmountString":"nope"}}}`))
	}))
	defer srv.Close()

	reader, err := NewBalanceReader(srv.URL, wallet.String())
	if err != nil {
		t.Fatalf("NewBalanceReader: %v", err)
	}
	if _, err := reader.Balance(context.Background(), mint.String()); err == nil {
		t.Fatal("Balance accepted a malformed ui amount")
	}
}

func TestBalanceAmountCanonicalUnits(t *testing.T) {
	for _, tc := range []struct {
		name, raw, display string
		decimals           uint8
		wantRaw            uint64
		wantUI             float64
	}{
		{"ordinary", "1500000", "1.5", 6, 1_500_000, 1.5},
		{"equivalent trailing zeros", "1500000", "1.500000", 6, 1_500_000, 1.5},
		{"zero", "0", "0.000000", 6, 0, 0},
		{"one base unit", "1", "0.000000001", 9, 1, 1e-9},
		{"all uint8 decimals", "1", "0." + strings.Repeat("0", 254) + "1", 255, 1, 1e-255},
		{"uint64 maximum rounds once", "18446744073709551615", "18446744073709551615", 0, math.MaxUint64, 18446744073709551616.0},
		{"integer float boundary", "9007199254740993", "9007199254740993", 0, 9_007_199_254_740_993, 9_007_199_254_740_992.0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, ui, err := balanceAmount(tc.raw, tc.decimals, tc.display)
			if err != nil || raw != tc.wantRaw || ui != tc.wantUI {
				t.Fatalf("balanceAmount = (%d, %.18g, %v), want (%d, %.18g)", raw, ui, err, tc.wantRaw, tc.wantUI)
			}
		})
	}
}

func TestBalanceReaderRejectsInconsistentOrInvalidBalances(t *testing.T) {
	wallet, _ := newTestWallet(t)
	mint := solana.NewWallet().PublicKey()
	for _, tc := range []struct {
		name, value string
	}{
		{"scaled display mismatch", `{"amount":"1500000","decimals":6,"uiAmountString":"1500"}`},
		{"nonzero raw zero display", `{"amount":"1","decimals":6,"uiAmountString":"0"}`},
		{"zero raw positive display", `{"amount":"0","decimals":6,"uiAmountString":"1"}`},
		{"rounded false equality", `{"amount":"9007199254740993","decimals":0,"uiAmountString":"9007199254740992"}`},
		{"negative decimals", `{"amount":"1","decimals":-1,"uiAmountString":"1"}`},
		{"out of range decimals", `{"amount":"1","decimals":256,"uiAmountString":"1"}`},
		{"fractional decimals", `{"amount":"1","decimals":0.5,"uiAmountString":"1"}`},
		{"missing decimals nonzero", `{"amount":"1","uiAmountString":"1"}`},
		{"null decimals nonzero", `{"amount":"1","decimals":null,"uiAmountString":"1"}`},
		{"missing decimals zero", `{"amount":"0","uiAmountString":"0"}`},
		{"null decimals zero", `{"amount":"0","decimals":null,"uiAmountString":"0"}`},
		{"raw overflow", `{"amount":"18446744073709551616","decimals":0,"uiAmountString":"18446744073709551616"}`},
		{"signed raw", `{"amount":"+1","decimals":0,"uiAmountString":"1"}`},
		{"display exponent", `{"amount":"1","decimals":6,"uiAmountString":"1e-6"}`},
		{"display rational", `{"amount":"1","decimals":1,"uiAmountString":"1/10"}`},
		{"display absent", `{"amount":"1","decimals":0}`},
		{"display nonfinite", `{"amount":"1","decimals":0,"uiAmountString":"NaN"}`},
		{"display excessive", `{"amount":"0","decimals":0,"uiAmountString":"` + strings.Repeat("0", 278) + `"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var call struct{ Method string }
				if err := json.NewDecoder(r.Body).Decode(&call); err != nil {
					t.Error(err)
					return
				}
				if call.Method == "getAccountInfo" {
					_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":1,"result":{"context":{"slot":1},"value":{"data":["","base64"],"executable":false,"lamports":1,"owner":"%s","rentEpoch":0,"space":82}}}`, solana.TokenProgramID)
					return
				}
				_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":1,"result":{"context":{"slot":1},"value":%s}}`, tc.value)
			}))
			defer srv.Close()
			reader, err := NewBalanceReader(srv.URL, wallet.String())
			if err != nil {
				t.Fatal(err)
			}
			balance, err := reader.Balance(context.Background(), mint.String())
			if err == nil || balance != (TokenBalance{}) {
				t.Fatalf("Balance = %+v, %v; want error and no usable balance", balance, err)
			}
		})
	}
}
