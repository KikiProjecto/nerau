package exec

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"

	"nerau/internal/model"
)

func signedTx(t *testing.T, wallet solana.PublicKey, key solana.PrivateKey) *solana.Transaction {
	t.Helper()
	tx, err := solana.NewTransaction(
		[]solana.Instruction{solana.NewInstruction(solana.SystemProgramID, nil, []byte{0, 0, 0, 0})},
		solana.Hash{}, solana.TransactionPayer(wallet))
	if err != nil {
		t.Fatalf("build tx: %v", err)
	}
	if _, err := tx.Sign(func(k solana.PublicKey) *solana.PrivateKey {
		if k.Equals(wallet) {
			return &key
		}
		return nil
	}); err != nil {
		t.Fatalf("sign tx: %v", err)
	}
	return tx
}

func verifyServer(t *testing.T, tx *solana.Transaction, meta string) (*httptest.Server, string) {
	t.Helper()
	encoded, err := tx.ToBase64()
	if err != nil {
		t.Fatalf("encode tx: %v", err)
	}
	body := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"result":{"slot":42,"transaction":["%s","base64"],"meta":%s,"version":0}}`, encoded, meta)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var call struct {
			Method string `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&call)
		if call.Method != "getTransaction" {
			t.Errorf("unexpected rpc method %q", call.Method)
			http.Error(w, "unexpected", http.StatusInternalServerError)
			return
		}
		_, _ = io.WriteString(w, body)
	}))
	return srv, tx.Signatures[0].String()
}

func TestVerifyBuyCreditsTokens(t *testing.T) {
	wallet, key := newTestWallet(t)
	mint := solana.NewWallet().PublicKey()
	tx := signedTx(t, wallet, key)
	meta := fmt.Sprintf(`{"err":null,"fee":5000,
		"preBalances":[1000000000],"postBalances":[899995000],
		"preTokenBalances":[],
		"postTokenBalances":[{"accountIndex":1,"owner":"%s","mint":"%s",
			"uiTokenAmount":{"amount":"5000000","decimals":6,"uiAmount":5,"uiAmountString":"5"}}]}`,
		wallet, mint)
	srv, sig := verifyServer(t, tx, meta)
	defer srv.Close()

	v, err := NewRPCVerifier(srv.URL, wallet.String())
	if err != nil {
		t.Fatalf("NewRPCVerifier: %v", err)
	}
	fill, err := v.VerifyFill(context.Background(), sig, mint.String(), model.SideBuy)
	if err != nil {
		t.Fatalf("VerifyFill: %v", err)
	}
	if fill.TokenRaw != 5000000 || fill.Decimals != 6 {
		t.Errorf("fill = %d/%d, want 5000000/6", fill.TokenRaw, fill.Decimals)
	}
	if fill.SOLDelta != -100005000 {
		t.Errorf("SOLDelta = %d, want -100005000", fill.SOLDelta)
	}
	if fill.Slot != 42 {
		t.Errorf("Slot = %d, want 42", fill.Slot)
	}
}

func TestVerifySellDebitsTokens(t *testing.T) {
	wallet, key := newTestWallet(t)
	mint := solana.NewWallet().PublicKey()
	tx := signedTx(t, wallet, key)
	meta := fmt.Sprintf(`{"err":null,"fee":5000,
		"preBalances":[900000000],"postBalances":[999995000],
		"preTokenBalances":[{"accountIndex":1,"owner":"%s","mint":"%s",
			"uiTokenAmount":{"amount":"5000000","decimals":6,"uiAmount":5,"uiAmountString":"5"}}],
		"postTokenBalances":[{"accountIndex":1,"owner":"%s","mint":"%s",
			"uiTokenAmount":{"amount":"0","decimals":6,"uiAmount":0,"uiAmountString":"0"}}]}`,
		wallet, mint, wallet, mint)
	srv, sig := verifyServer(t, tx, meta)
	defer srv.Close()

	v, err := NewRPCVerifier(srv.URL, wallet.String())
	if err != nil {
		t.Fatalf("NewRPCVerifier: %v", err)
	}
	fill, err := v.VerifyFill(context.Background(), sig, mint.String(), model.SideSell)
	if err != nil {
		t.Fatalf("VerifyFill: %v", err)
	}
	if fill.TokenRaw != 5000000 {
		t.Errorf("TokenRaw = %d, want 5000000", fill.TokenRaw)
	}
	if fill.SOLDelta != 99995000 {
		t.Errorf("SOLDelta = %d, want 99995000", fill.SOLDelta)
	}
}

func TestVerifyRejectsFailedTransaction(t *testing.T) {
	wallet, key := newTestWallet(t)
	mint := solana.NewWallet().PublicKey()
	tx := signedTx(t, wallet, key)
	meta := `{"err":{"InstructionError":[0,{"Custom":1}]},"fee":5000,
		"preBalances":[1000000000],"postBalances":[999995000],
		"preTokenBalances":[],"postTokenBalances":[]}`
	srv, sig := verifyServer(t, tx, meta)
	defer srv.Close()

	v, err := NewRPCVerifier(srv.URL, wallet.String())
	if err != nil {
		t.Fatalf("NewRPCVerifier: %v", err)
	}
	_, err = v.VerifyFill(context.Background(), sig, mint.String(), model.SideBuy)
	if err == nil || !strings.Contains(err.Error(), "failed on chain") {
		t.Fatalf("err = %v, want on-chain failure", err)
	}
}

func TestVerifyRejectsForeignFeePayer(t *testing.T) {
	wallet, _ := newTestWallet(t)
	other, otherKey := newTestWallet(t)
	mint := solana.NewWallet().PublicKey()
	tx := signedTx(t, other, otherKey)
	meta := `{"err":null,"fee":5000,"preBalances":[1],"postBalances":[1],
		"preTokenBalances":[],"postTokenBalances":[]}`
	srv, sig := verifyServer(t, tx, meta)
	defer srv.Close()

	v, err := NewRPCVerifier(srv.URL, wallet.String())
	if err != nil {
		t.Fatalf("NewRPCVerifier: %v", err)
	}
	_, err = v.VerifyFill(context.Background(), sig, mint.String(), model.SideBuy)
	if err == nil || !strings.Contains(err.Error(), "fee payer") {
		t.Fatalf("err = %v, want fee payer rejection", err)
	}
}

func TestTokenTotalSumsAccountsAndSkipsOtherOwners(t *testing.T) {
	wallet := solana.NewWallet().PublicKey()
	other := solana.NewWallet().PublicKey()
	mint := solana.NewWallet().PublicKey()
	amount := func(raw string) *rpc.UiTokenAmount {
		return &rpc.UiTokenAmount{Amount: raw, Decimals: 6}
	}
	balances := []rpc.TokenBalance{
		{Owner: &wallet, Mint: mint, UiTokenAmount: amount("100")},
		{Owner: &wallet, Mint: mint, UiTokenAmount: amount("250")},
		{Owner: &other, Mint: mint, UiTokenAmount: amount("999")},
		{Mint: mint, UiTokenAmount: amount("777")},
	}
	total, decimals, found, err := tokenTotal(balances, wallet, mint)
	if err != nil {
		t.Fatalf("tokenTotal: %v", err)
	}
	if !found || total != 350 || decimals != 6 {
		t.Errorf("tokenTotal = %d/%d/%v, want 350/6/true", total, decimals, found)
	}
}
