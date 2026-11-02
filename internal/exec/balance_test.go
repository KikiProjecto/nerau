package exec

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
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
