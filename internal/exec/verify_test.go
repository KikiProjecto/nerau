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
		{AccountIndex: 0, Owner: &wallet, Mint: mint, UiTokenAmount: amount("100")},
		{AccountIndex: 1, Owner: &wallet, Mint: mint, UiTokenAmount: amount("250")},
		{AccountIndex: 2, Owner: &other, Mint: mint, UiTokenAmount: amount("999")},
		{AccountIndex: 3, Mint: other, UiTokenAmount: amount("777")},
	}
	observation, err := tokenTotal(balances, wallet, mint)
	if err != nil {
		t.Fatalf("tokenTotal: %v", err)
	}
	if !observation.walletKnown || !observation.mintKnown || observation.total != 350 || observation.decimals != 6 {
		t.Errorf("tokenTotal = %+v, want 350/6/known mint and wallet", observation)
	}
}

func TestTokenTotalRejectsAmbiguousBalances(t *testing.T) {
	wallet, mint := solana.PublicKey{1}, solana.PublicKey{2}
	for _, reversed := range []bool{false, true} {
		for _, kind := range []string{"decimals", "foreign owner decimals", "duplicate account", "noncanonical amount", "missing owner", "missing amount", "overflow"} {
			t.Run(fmt.Sprintf("%s/reversed=%t", kind, reversed), func(t *testing.T) {
				balances := []rpc.TokenBalance{
					{AccountIndex: 1, Owner: &wallet, Mint: mint, UiTokenAmount: &rpc.UiTokenAmount{Amount: "100", Decimals: 6}},
					{AccountIndex: 2, Owner: &wallet, Mint: mint, UiTokenAmount: &rpc.UiTokenAmount{Amount: "250", Decimals: 6}},
				}
				switch kind {
				case "decimals":
					balances[1].UiTokenAmount.Decimals = 9
				case "foreign owner decimals":
					other := solana.PublicKey{4}
					balances[1].Owner = &other
					balances[1].UiTokenAmount.Decimals = 9
				case "duplicate account":
					balances[1].AccountIndex = 1
				case "noncanonical amount":
					balances[1].UiTokenAmount.Amount = "0250"
				case "missing owner":
					balances[1].Owner = nil
				case "missing amount":
					balances[1].UiTokenAmount = nil
				case "overflow":
					balances[1].UiTokenAmount.Amount = "18446744073709551615"
				}
				if reversed {
					balances[0], balances[1] = balances[1], balances[0]
				}
				observation, err := tokenTotal(balances, wallet, mint)
				if err == nil || observation != (tokenBalanceObservation{}) {
					t.Fatalf("ambiguous balances produced usable totals: %+v, %v", observation, err)
				}
			})
		}
	}
}

func TestVerifyRequiresConsistentTokenDecimals(t *testing.T) {
	wallet, key := newTestWallet(t)
	mint := solana.PublicKey{3}
	tx := signedTx(t, wallet, key)
	for _, side := range []model.Side{model.SideBuy, model.SideSell} {
		for _, conflict := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/conflict=%t", side, conflict), func(t *testing.T) {
				pre, post := "0", "5"
				if side == model.SideSell {
					pre, post = post, pre
				}
				postDecimals := 0
				if conflict {
					postDecimals = 6
				}
				meta := fmt.Sprintf(`{"err":null,"fee":0,"preBalances":[100],"postBalances":[90],
					"preTokenBalances":[{"accountIndex":1,"owner":"%s","mint":"%s","uiTokenAmount":{"amount":"%s","decimals":0}}],
					"postTokenBalances":[{"accountIndex":1,"owner":"%s","mint":"%s","uiTokenAmount":{"amount":"%s","decimals":%d}}]}`,
					wallet, mint, pre, wallet, mint, post, postDecimals)
				srv, sig := verifyServer(t, tx, meta)
				defer srv.Close()
				v, err := NewRPCVerifier(srv.URL, wallet.String())
				if err != nil {
					t.Fatal(err)
				}
				fill, err := v.VerifyFill(context.Background(), sig, mint.String(), side)
				if conflict {
					if err == nil || fill != (Fill{}) || !strings.Contains(err.Error(), "decimals") {
						t.Fatalf("conflicting decimals accepted: %+v %v", fill, err)
					}
				} else if err != nil || fill.Decimals != 0 || fill.TokenRaw != 5 {
					t.Fatalf("consistent zero decimals refused: %+v %v", fill, err)
				}
			})
		}
	}
}

func TestVerifyTokenAccountCreationAndClosure(t *testing.T) {
	wallet, key := newTestWallet(t)
	mint := solana.PublicKey{3}
	tx := signedTx(t, wallet, key)
	for _, side := range []model.Side{model.SideBuy, model.SideSell} {
		t.Run(string(side), func(t *testing.T) {
			balances := fmt.Sprintf(`[{"accountIndex":1,"owner":"%s","mint":"%s","uiTokenAmount":{"amount":"5","decimals":0}}]`, wallet, mint)
			pre, post := "[]", balances
			if side == model.SideSell {
				pre, post = balances, "[]"
			}
			meta := fmt.Sprintf(`{"err":null,"fee":0,"preBalances":[100],"postBalances":[90],"preTokenBalances":%s,"postTokenBalances":%s}`, pre, post)
			srv, sig := verifyServer(t, tx, meta)
			defer srv.Close()
			v, err := NewRPCVerifier(srv.URL, wallet.String())
			if err != nil {
				t.Fatal(err)
			}
			fill, err := v.VerifyFill(context.Background(), sig, mint.String(), side)
			if err != nil || fill.TokenRaw != 5 || fill.Decimals != 0 {
				t.Fatalf("valid one-sided account history refused: %+v %v", fill, err)
			}
		})
	}
}

func TestVerifyForeignOwnerMintDecimalsRemainBinding(t *testing.T) {
	wallet, key := newTestWallet(t)
	other, mint := solana.PublicKey{4}, solana.PublicKey{3}
	tx := signedTx(t, wallet, key)
	for _, side := range []model.Side{model.SideBuy, model.SideSell} {
		for _, conflict := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/conflict=%t", side, conflict), func(t *testing.T) {
				preOwner, postOwner := other, wallet
				preAmount, postAmount := "0", "5"
				if side == model.SideSell {
					preOwner, postOwner = wallet, other
					preAmount, postAmount = "5", "0"
				}
				postDecimals := 0
				if conflict {
					postDecimals = 6
				}
				meta := fmt.Sprintf(`{"err":null,"fee":0,"preBalances":[100],"postBalances":[90],
					"preTokenBalances":[{"accountIndex":1,"owner":"%s","mint":"%s","uiTokenAmount":{"amount":"%s","decimals":0}}],
					"postTokenBalances":[{"accountIndex":2,"owner":"%s","mint":"%s","uiTokenAmount":{"amount":"%s","decimals":%d}}]}`,
					preOwner, mint, preAmount, postOwner, mint, postAmount, postDecimals)
				srv, sig := verifyServer(t, tx, meta)
				defer srv.Close()
				v, err := NewRPCVerifier(srv.URL, wallet.String())
				if err != nil {
					t.Fatal(err)
				}
				fill, err := v.VerifyFill(context.Background(), sig, mint.String(), side)
				if conflict {
					if err == nil || fill != (Fill{}) || !strings.Contains(err.Error(), "decimals") {
						t.Fatalf("foreign-owner decimal contradiction accepted: %+v %v", fill, err)
					}
				} else if err != nil || fill.Decimals != 0 || fill.TokenRaw != 5 {
					t.Fatalf("consistent foreign-owner mint facts refused: %+v %v", fill, err)
				}
			})
		}
	}
}

func TestVerifyBindsReturnedSignatureAndMessage(t *testing.T) {
	wallet, key := newTestWallet(t)
	mint := solana.PublicKey{3}
	original := signedTx(t, wallet, key)
	encoded, err := original.ToBase64()
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range []string{"requested signature", "message", "signature", "extra signature", "matching"} {
		t.Run(change, func(t *testing.T) {
			tx, err := solana.TransactionFromBase64(encoded)
			if err != nil {
				t.Fatal(err)
			}
			requested := original.Signatures[0].String()
			switch change {
			case "requested signature":
				requested = (solana.Signature{1}).String()
			case "message":
				tx.Message.RecentBlockhash[0]++
			case "signature":
				tx.Signatures[0][0]++
				requested = tx.Signatures[0].String()
			case "extra signature":
				tx.Signatures = append(tx.Signatures, tx.Signatures[0])
			}
			meta := fmt.Sprintf(`{"err":null,"fee":0,"preBalances":[100],"postBalances":[90],"preTokenBalances":[],
				"postTokenBalances":[{"accountIndex":1,"owner":"%s","mint":"%s","uiTokenAmount":{"amount":"5","decimals":0}}]}`, wallet, mint)
			srv, _ := verifyServer(t, tx, meta)
			defer srv.Close()
			v, err := NewRPCVerifier(srv.URL, wallet.String())
			if err != nil {
				t.Fatal(err)
			}
			fill, err := v.VerifyFill(context.Background(), requested, mint.String(), model.SideBuy)
			if change == "matching" {
				if err != nil || fill.TokenRaw != 5 {
					t.Fatalf("matching signed message refused: %+v %v", fill, err)
				}
			} else if err == nil || fill != (Fill{}) || !strings.Contains(err.Error(), "signature") {
				t.Fatalf("substituted signature/message accepted: %+v %v", fill, err)
			}
		})
	}
}
