package exec

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"

	"nerau/internal/config"
	"nerau/internal/model"
)

// unsignedTx builds a one-signer transaction paid by wallet, matching the shape
// Jupiter returns before signing.
func unsignedTx(t *testing.T, payer solana.PublicKey) string {
	t.Helper()
	tx, err := solana.NewTransaction(
		[]solana.Instruction{solana.NewInstruction(solana.SystemProgramID, nil, []byte{0, 0, 0, 0})},
		solana.Hash{}, solana.TransactionPayer(payer))
	if err != nil {
		t.Fatalf("build tx: %v", err)
	}
	encoded, err := tx.ToBase64()
	if err != nil {
		t.Fatalf("encode tx: %v", err)
	}
	return encoded
}

func testBuilder(t *testing.T, jupiterURL string, wallet solana.PublicKey, key solana.PrivateKey, rpcURL string) *SolanaBuilder {
	t.Helper()
	cfg := &config.Config{Trade: config.Trade{MaxPriceImpactPct: 15, JupiterBaseURL: jupiterURL}}
	return newSolanaBuilder(cfg, wallet, key, rpc.New(rpcURL))
}

func TestBuildBuyForwardsQuoteAndSigns(t *testing.T) {
	wallet, key := newTestWallet(t)
	rawTx := unsignedTx(t, wallet)
	var sent map[string]json.RawMessage
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/swap/v1/quote"):
			if got := r.URL.Query().Get("amount"); got != "100000000" {
				t.Errorf("quote amount = %q, want 100000000", got)
			}
			if got := r.URL.Query().Get("slippageBps"); got != "500" {
				t.Errorf("slippageBps = %q, want 500", got)
			}
			_, _ = io.WriteString(w, `{"priceImpactPct":"0.001","otherAmountThreshold":"4000000","routePlan":[{"swapInfo":{"label":"Raydium"}}]}`)
		case r.URL.Path == "/swap/v1/swap":
			body, _ := io.ReadAll(r.Body)
			if err := json.Unmarshal(body, &sent); err != nil {
				t.Fatalf("swap request: %v", err)
			}
			_, _ = io.WriteString(w, `{"swapTransaction":"`+rawTx+`","simulationError":{}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	b := testBuilder(t, srv.URL, wallet, key, "http://unused")
	built, err := b.BuildBuy(context.Background(), model.TradeRequest{
		Token: solana.SolMint.String(), AmountSOL: 0.1, SlippagePct: 5, TipSOL: 0.005,
	})
	if err != nil {
		t.Fatalf("BuildBuy: %v", err)
	}
	if built.InRaw != 100000000 || built.MinOutRaw != 4000000 {
		t.Errorf("bounds = (%d,%d), want (100000000,4000000)", built.InRaw, built.MinOutRaw)
	}
	var quote map[string]json.RawMessage
	if err := json.Unmarshal(sent["quoteResponse"], &quote); err != nil {
		t.Fatalf("forwarded quote: %v", err)
	}
	if _, ok := quote["routePlan"]; !ok {
		t.Error("quoteResponse lost routePlan: it was not forwarded verbatim")
	}
	var fee struct {
		JitoTipLamports uint64 `json:"jitoTipLamports"`
	}
	if err := json.Unmarshal(sent["prioritizationFeeLamports"], &fee); err != nil {
		t.Fatalf("tip: %v", err)
	}
	if fee.JitoTipLamports != 5000000 {
		t.Errorf("jito tip = %d, want 5000000", fee.JitoTipLamports)
	}
	tx, err := solana.TransactionFromBase64(built.Base64)
	if err != nil {
		t.Fatalf("decode built tx: %v", err)
	}
	if !tx.Message.AccountKeys[0].Equals(wallet) {
		t.Error("fee payer is not the configured wallet")
	}
	if len(tx.Signatures) == 0 || tx.Signatures[0].IsZero() {
		t.Error("transaction was not signed")
	}
}

func TestBuildBuyRejectsHighPriceImpact(t *testing.T) {
	wallet, key := newTestWallet(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"priceImpactPct":"0.20","otherAmountThreshold":"1"}`)
	}))
	defer srv.Close()

	b := testBuilder(t, srv.URL, wallet, key, "http://unused")
	_, err := b.BuildBuy(context.Background(), model.TradeRequest{Token: solana.SolMint.String(), AmountSOL: 0.1, SlippagePct: 5})
	if err == nil || !strings.Contains(err.Error(), "exceeds limit") {
		t.Fatalf("err = %v, want price impact rejection", err)
	}
}

func TestSignRejectsForeignFeePayer(t *testing.T) {
	wallet, key := newTestWallet(t)
	other, _ := newTestWallet(t)
	b := newSolanaBuilder(&config.Config{}, wallet, key, rpc.New("http://unused"))
	_, err := b.sign(unsignedTx(t, other))
	if err == nil || !strings.Contains(err.Error(), "fee payer") {
		t.Fatalf("err = %v, want fee payer rejection", err)
	}
}

func TestBuildSellUsesOnchainBalance(t *testing.T) {
	wallet, key := newTestWallet(t)
	mint := solana.NewWallet().PublicKey()
	rawTx := unsignedTx(t, wallet)
	var quotedAmount, gotMint string
	rpcSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var call struct {
			ID     int    `json:"id"`
			Method string `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&call)
		switch call.Method {
		case "getAccountInfo":
			_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":1,"result":{"context":{"slot":1},"value":{"data":["","base64"],"executable":false,"lamports":1,"owner":"`+solana.TokenProgramID.String()+`","rentEpoch":0,"space":82}}}`)
		case "getTokenAccountBalance":
			_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":1,"result":{"context":{"slot":1},"value":{"amount":"12345","decimals":6,"uiAmount":0.012345,"uiAmountString":"0.012345"}}}`)
		default:
			t.Errorf("unexpected rpc method %q", call.Method)
			http.Error(w, "unexpected", http.StatusInternalServerError)
		}
	}))
	defer rpcSrv.Close()

	jupSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/swap/v1/quote"):
			quotedAmount = r.URL.Query().Get("amount")
			gotMint = r.URL.Query().Get("inputMint")
			_, _ = io.WriteString(w, `{"priceImpactPct":"0.001","otherAmountThreshold":"1"}`)
		case r.URL.Path == "/swap/v1/swap":
			_, _ = io.WriteString(w, `{"swapTransaction":"`+rawTx+`"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer jupSrv.Close()

	b := testBuilder(t, jupSrv.URL, wallet, key, rpcSrv.URL)
	built, err := b.BuildSell(context.Background(), model.TradeRequest{Token: mint.String(), SlippagePct: 5})
	if err != nil {
		t.Fatalf("BuildSell: %v", err)
	}
	if built.InRaw != 12345 {
		t.Errorf("InRaw = %d, want on-chain balance 12345", built.InRaw)
	}
	if quotedAmount != "12345" {
		t.Errorf("quoted amount = %q, want 12345", quotedAmount)
	}
	if gotMint != mint.String() {
		t.Errorf("inputMint = %q, want %s", gotMint, mint)
	}
}

func TestToRaw(t *testing.T) {
	for _, tc := range []struct {
		amount  float64
		want    uint64
		wantErr bool
	}{
		{0.1, 100000000, false},
		{0.000000001, 1, false},
		{0, 0, true},
		{-1, 0, true},
		{1e30, 0, true},
	} {
		got, err := toRaw(tc.amount, 9, "x")
		if (err != nil) != tc.wantErr {
			t.Errorf("toRaw(%v) err = %v, wantErr %v", tc.amount, err, tc.wantErr)
			continue
		}
		if !tc.wantErr && got != tc.want {
			t.Errorf("toRaw(%v) = %d, want %d", tc.amount, got, tc.want)
		}
	}
}

func newTestWallet(t *testing.T) (solana.PublicKey, solana.PrivateKey) {
	t.Helper()
	w := solana.NewWallet()
	return w.PublicKey(), w.PrivateKey
}
