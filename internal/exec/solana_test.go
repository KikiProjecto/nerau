package exec

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/gagliardetto/solana-go/rpc/jsonrpc"

	"nerau/internal/config"
	"nerau/internal/model"
)

// unsignedTx is a synthetic unsigned message used only to prove the signing
// boundary refuses input; it is not a supported Jupiter route fixture.
func unsignedTx(t *testing.T, payer solana.PublicKey) string {
	t.Helper()
	tx, err := solana.NewTransaction(
		[]solana.Instruction{solana.NewInstruction(solana.SystemProgramID, nil, []byte{0, 0, 0, 0})},
		solana.Hash{1}, solana.TransactionPayer(payer))
	if err != nil {
		t.Fatalf("build tx: %v", err)
	}
	encoded, err := tx.ToBase64()
	if err != nil {
		t.Fatalf("encode tx: %v", err)
	}
	return encoded
}

func unsignedV0WithUnresolvedLookup(t *testing.T, payer solana.PublicKey) string {
	t.Helper()
	tx, err := solana.NewTransaction(
		[]solana.Instruction{solana.NewInstruction(solana.SystemProgramID, nil, []byte{0, 0, 0, 0})},
		solana.Hash{1}, solana.TransactionPayer(payer))
	if err != nil {
		t.Fatalf("build v0 tx: %v", err)
	}
	if _, err := tx.Message.SetVersion(solana.MessageVersionV0); err != nil {
		t.Fatalf("set v0 message: %v", err)
	}
	tx.Message.SetAddressTableLookups([]solana.MessageAddressTableLookup{{
		AccountKey:      solana.NewWallet().PublicKey(),
		WritableIndexes: []byte{0},
	}})
	encoded, err := tx.ToBase64()
	if err != nil {
		t.Fatalf("encode v0 tx: %v", err)
	}
	return encoded
}

func unsignedTxWithExtraSigner(t *testing.T, payer, extra solana.PublicKey) string {
	t.Helper()
	instruction := solana.NewInstruction(
		solana.SystemProgramID,
		solana.AccountMetaSlice{
			solana.NewAccountMeta(payer, true, true),
			solana.NewAccountMeta(extra, true, true),
		},
		[]byte{0},
	)
	tx, err := solana.NewTransaction([]solana.Instruction{instruction}, solana.Hash{1}, solana.TransactionPayer(payer))
	if err != nil {
		t.Fatalf("build extra-signer tx: %v", err)
	}
	encoded, err := tx.ToBase64()
	if err != nil {
		t.Fatalf("encode extra-signer tx: %v", err)
	}
	return encoded
}

func testBuilder(t *testing.T, jupiterURL string, wallet solana.PublicKey, key solana.PrivateKey, rpcURL string) *SolanaBuilder {
	t.Helper()
	cfg := &config.Config{Trade: config.Trade{MaxPriceImpactPct: 15, JupiterBaseURL: jupiterURL}}
	return newSolanaBuilder(cfg, wallet, key, rpc.New(rpcURL))
}

type builderRoundTripFunc func(*http.Request) (*http.Response, error)

func (f builderRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestSolanaBuilderRefusesRedirects(t *testing.T) {
	const origin = "https://builder.invalid"
	const dummyKey = "DUMMY_JUPITER_REDIRECT_KEY"
	for _, endpoint := range []string{"quote", "swap", "tip-floor"} {
		for _, destination := range []struct {
			name string
			url  string
		}{
			{"same-origin", origin + "/redirected"},
			{"cross-origin", "https://other.invalid/redirected"},
			{"downgrade", "http://other.invalid/redirected"},
		} {
			for _, status := range []int{301, 302, 303, 307, 308} {
				t.Run(fmt.Sprintf("%s/%s/%d", endpoint, destination.name, status), func(t *testing.T) {
					cfg := &config.Config{Trade: config.Trade{
						JupiterBaseURL: origin, JupiterAPIKey: dummyKey,
						JitoTipFloorURL: origin + "/tip-floor",
					}}
					b := newSolanaBuilder(cfg, solana.PublicKey{}, nil, nil)
					initialCalls, redirectedCalls, forwardedKeys := 0, 0, 0
					transport := builderRoundTripFunc(func(r *http.Request) (*http.Response, error) {
						path := "/swap/v1/" + endpoint
						if endpoint == "tip-floor" {
							path = "/tip-floor"
						}
						if r.URL.Scheme != "https" || r.URL.Host != "builder.invalid" || r.URL.Path != path {
							redirectedCalls++
							if r.Header.Get("x-api-key") != "" {
								forwardedKeys++
							}
							return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header),
								Body: io.NopCloser(strings.NewReader(`{}`)), Request: r}, nil
						}
						initialCalls++
						wantKey, wantMethod := dummyKey, http.MethodGet
						if endpoint == "tip-floor" {
							wantKey = ""
						} else if endpoint == "swap" {
							wantMethod = http.MethodPost
						}
						if r.Header.Get("x-api-key") != wantKey || r.Method != wantMethod {
							t.Error("initial request did not preserve its method/credential policy")
						}
						return &http.Response{StatusCode: status, Header: http.Header{"Location": {destination.url}},
							Body: io.NopCloser(strings.NewReader("redirect refused")), Request: r}, nil
					})
					b.http.Transport = transport
					b.fees.http.Transport = transport
					var err error
					switch endpoint {
					case "quote":
						_, _, err = b.quote(context.Background(), "input", "output", 1, 1)
					case "swap":
						var built BuiltTransaction
						built, err = b.swap(context.Background(), json.RawMessage(`{}`), 0)
						if built.Base64 != "" {
							t.Error("redirect returned a built transaction")
						}
					case "tip-floor":
						_, err = b.fees.tipLamports(context.Background())
					}
					if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("status %d", status)) {
						t.Errorf("error = %v, want original redirect status", err)
					}
					if err != nil && strings.Contains(err.Error(), dummyKey) {
						t.Error("redirect error exposed the dummy API key")
					}
					if initialCalls != 1 || redirectedCalls != 0 || forwardedKeys != 0 {
						t.Errorf("request counts: initial=%d redirected=%d forwarded-keys=%d, want 1/0/0",
							initialCalls, redirectedCalls, forwardedKeys)
					}
				})
			}
		}
	}
}

func TestSolanaBuilderDirectResponsesAndTipRedirectFallback(t *testing.T) {
	const dummyKey = "DUMMY_JUPITER_DIRECT_KEY"
	cfg := &config.Config{Trade: config.Trade{
		JupiterBaseURL: "https://builder.invalid", JupiterAPIKey: dummyKey,
		MaxPriceImpactPct: 15, JitoTipFloorURL: "https://floor.invalid/tip-floor",
	}}
	b := newSolanaBuilder(cfg, solana.SolMint, nil, nil)
	if b.http.Timeout != jupiterTimeout || b.fees.http.Timeout != tipFloorTimeout {
		t.Fatal("builder HTTP timeouts changed")
	}
	var quoteCalls, swapCalls, floorCalls, redirectedCalls int
	b.http.Transport = builderRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("x-api-key") != dummyKey {
			t.Error("initial Jupiter request missing dummy API key")
		}
		var body string
		switch r.URL.Path {
		case "/swap/v1/quote":
			quoteCalls++
			body = `{"priceImpactPct":"0.001","otherAmountThreshold":"1"}`
		case "/swap/v1/swap":
			swapCalls++
			// A valid synthetic message still cannot cross the signing boundary.
			body = `{"swapTransaction":"` + unsignedTx(t, b.wallet) + `"}`
		default:
			t.Errorf("unexpected Jupiter path %q", r.URL.Path)
		}
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header),
			Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})
	if _, _, err := b.quote(context.Background(), "input", "output", 1, 1); err != nil {
		t.Fatalf("direct quote: %v", err)
	}
	built, err := b.swap(context.Background(), json.RawMessage(`{}`), 0)
	if err != errJupiterV1IntentUnavailable || built.Base64 != "" {
		t.Fatalf("direct swap = %v, want unchanged intent refusal and no payload", err)
	}
	redirectFloor := false
	b.fees.http.Transport = builderRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("x-api-key") != "" {
			t.Error("Jupiter credential attached to tip floor")
		}
		if r.URL.Host != "floor.invalid" {
			redirectedCalls++
			return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header),
				Body: io.NopCloser(strings.NewReader(`[{"landed_tips_50th_percentile":0.0001}]`)), Request: r}, nil
		}
		floorCalls++
		if !redirectFloor {
			return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header),
				Body: io.NopCloser(strings.NewReader(`[{"landed_tips_50th_percentile":0.0002}]`)), Request: r}, nil
		}
		return &http.Response{StatusCode: http.StatusTemporaryRedirect,
			Header: http.Header{"Location": {"https://other.invalid/redirected"}},
			Body:   io.NopCloser(strings.NewReader("redirect refused")), Request: r}, nil
	})
	if got, err := b.tipLamports(context.Background(), 0.005); err != nil || got != 200_000 {
		t.Fatalf("direct tip floor = %d, %v; want 200000", got, err)
	}
	redirectFloor = true
	if got, err := b.tipLamports(context.Background(), 0.005); err != nil || got != 5_000_000 {
		t.Fatalf("tip fallback = %d, %v; want configured 5000000", got, err)
	}
	if quoteCalls != 1 || swapCalls != 1 || floorCalls != 2 || redirectedCalls != 0 {
		t.Fatalf("request counts: quote=%d swap=%d floor=%d redirected=%d, want 1/1/2/0",
			quoteCalls, swapCalls, floorCalls, redirectedCalls)
	}
}

func TestBuildBuyForwardsQuoteButRefusesUnverifiedTransaction(t *testing.T) {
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
	if err == nil || !strings.Contains(err.Error(), "intent validation unavailable") {
		t.Fatalf("BuildBuy error = %v, want fail-closed intent validation error", err)
	}
	if built.Base64 != "" {
		t.Fatal("refused transaction returned a built payload")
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

func TestSignFailsClosedWithoutIntentVerifier(t *testing.T) {
	wallet, key := newTestWallet(t)
	b := newSolanaBuilder(&config.Config{}, wallet, key, rpc.New("http://unused"))
	_, err := b.sign(unsignedTx(t, wallet))
	if err == nil || !strings.Contains(err.Error(), "intent validation unavailable") {
		t.Fatalf("err = %v, want fail-closed intent validation error", err)
	}
}

func TestSignRetainsMalformedForeignPayerAndExtraSignerChecks(t *testing.T) {
	wallet, key := newTestWallet(t)
	other, _ := newTestWallet(t)
	extra := solana.NewWallet().PublicKey()
	b := newSolanaBuilder(&config.Config{}, wallet, key, rpc.New("http://unused"))
	for name, tc := range map[string]struct {
		encoded string
		want    string
	}{
		"malformed transaction": {"%%%", "decode jupiter transaction"},
		"foreign fee payer":     {unsignedTx(t, other), "fee payer"},
		"extra signer":          {unsignedTxWithExtraSigner(t, wallet, extra), "requires 2 signers"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := b.sign(tc.encoded); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("sign error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestSignRejectsZeroBlockhash(t *testing.T) {
	wallet, key := newTestWallet(t)
	tx, err := solana.NewTransaction(
		[]solana.Instruction{solana.NewInstruction(solana.SystemProgramID, nil, []byte{0})},
		solana.Hash{}, solana.TransactionPayer(wallet))
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := tx.ToBase64()
	if err != nil {
		t.Fatal(err)
	}
	b := newSolanaBuilder(&config.Config{}, wallet, key, rpc.New("http://unused"))
	if _, err := b.sign(encoded); err == nil || !strings.Contains(err.Error(), "zero recent blockhash") {
		t.Fatalf("sign error = %v, want zero-blockhash rejection", err)
	}
}

func TestSignFailsClosedForUnresolvedLookupTableMessage(t *testing.T) {
	wallet, key := newTestWallet(t)
	b := newSolanaBuilder(&config.Config{}, wallet, key, rpc.New("http://unused"))
	_, err := b.sign(unsignedV0WithUnresolvedLookup(t, wallet))
	if err == nil || !strings.Contains(err.Error(), "address lookup tables are not resolved") {
		t.Fatalf("err = %v, want unresolved-lookup rejection", err)
	}
}

func TestSignFailsClosedForUnverifiedMessageShapes(t *testing.T) {
	wallet, key := newTestWallet(t)
	extra := solana.NewWallet().PublicKey()
	b := newSolanaBuilder(&config.Config{}, wallet, key, rpc.New("http://unused"))
	for name, encoded := range map[string]string{
		"malformed transaction":      "%%%",
		"unknown system instruction": unsignedTx(t, wallet),
		"unresolved lookup table":    unsignedV0WithUnresolvedLookup(t, wallet),
		"extra signer":               unsignedTxWithExtraSigner(t, wallet, extra),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := b.sign(encoded); err == nil {
				t.Fatal("unverified message was accepted")
			}
		})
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
	if err == nil || !strings.Contains(err.Error(), "intent validation unavailable") {
		t.Fatalf("BuildSell error = %v, want fail-closed intent validation error", err)
	}
	if built.Base64 != "" {
		t.Fatal("refused transaction returned a built payload")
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

func TestToRawRejectsUnrepresentableAmounts(t *testing.T) {
	for _, tc := range []struct {
		name     string
		amount   float64
		decimals int
		want     uint64
		wantErr  bool
	}{
		{"exclusive upper bound", math.Exp2(64), 0, 0, true},
		{"upper bound after scaling", math.Exp2(64) / 1e9, 9, 0, true},
		{"nearest float below bound", math.Nextafter(math.Exp2(64), 0), 0, math.MaxUint64 - 2047, false},
		{"positive infinity", math.Inf(1), 9, 0, true},
		{"negative infinity", math.Inf(-1), 9, 0, true},
		{"NaN", math.NaN(), 9, 0, true},
		{"scaled overflow", math.MaxFloat64, 9, 0, true},
		{"rounds to zero", 0.49, 0, 0, true},
		{"rounds to one", 0.5, 0, 1, false},
		{"smallest positive", math.SmallestNonzeroFloat64, 9, 0, true},
		{"negative decimals", 10, -1, 0, true},
		{"decimals beyond token representation", 1e-255, 256, 0, true},
		{"largest token decimal representation", 1e-255, 255, 1, false},
		{"overflowing decimal scale", 1, 309, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := toRaw(tc.amount, tc.decimals, "test amount")
			if (err != nil) != tc.wantErr || got != tc.want {
				t.Fatalf("toRaw(%v,%d) = %d, %v; want %d, error %v", tc.amount, tc.decimals, got, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestSolanaBuilderRejectsInvalidParametersBeforeIO(t *testing.T) {
	for _, tc := range []struct {
		name string
		slip float64
		tip  float64
	}{
		{"negative slippage", -1, 0},
		{"slippage above 100", 100.01, 0},
		{"NaN slippage", math.NaN(), 0},
		{"positive infinite slippage", math.Inf(1), 0},
		{"negative infinite slippage", math.Inf(-1), 0},
		{"negative tip", 0, -1},
		{"NaN tip", 0, math.NaN()},
		{"positive infinite tip", 0, math.Inf(1)},
		{"negative infinite tip", 0, math.Inf(-1)},
		{"overflowing tip", 0, math.Exp2(64) / 1e9},
		{"tip rounds to zero", 0, 1e-20},
	} {
		for _, entry := range []string{"buy", "sell", "quote", "swap"} {
			if (entry == "quote" && tc.tip != 0) || (entry == "swap" && tc.slip != 0) {
				continue
			}
			t.Run(tc.name+"/"+entry, func(t *testing.T) {
				calls := 0
				transport := builderRoundTripFunc(func(*http.Request) (*http.Response, error) {
					calls++
					return nil, errors.New("unexpected inert transport call")
				})
				client := &http.Client{Transport: transport}
				rpcClient := rpc.NewWithCustomRPCClient(jsonrpc.NewClientWithOpts("https://rpc.invalid", &jsonrpc.RPCClientOpts{HTTPClient: client}))
				wallet, key := newTestWallet(t)
				b := newSolanaBuilder(&config.Config{Trade: config.Trade{JupiterBaseURL: "https://quote.invalid"}}, wallet, key, rpcClient)
				b.http = client
				request := model.TradeRequest{Token: solana.SolMint.String(), AmountSOL: 0.1, SlippagePct: tc.slip, TipSOL: tc.tip}
				var err error
				switch entry {
				case "buy":
					_, err = b.BuildBuy(context.Background(), request)
				case "sell":
					_, err = b.BuildSell(context.Background(), request)
				case "quote":
					_, _, err = b.quote(context.Background(), solana.SolMint.String(), request.Token, 100, tc.slip)
				case "swap":
					_, err = b.swap(context.Background(), json.RawMessage(`{}`), tc.tip)
				}
				if err == nil || calls != 0 {
					t.Fatalf("invalid parameters reached I/O: %d calls, %v", calls, err)
				}
			})
		}
	}
	for _, slip := range []float64{0, 100} {
		for _, tip := range []float64{0, 1e-9, 0.005, 0.01} {
			if err := validateSwapParameters(slip, tip); err != nil {
				t.Fatalf("valid parameters refused: %v/%v: %v", slip, tip, err)
			}
		}
	}
}

func newTestWallet(t *testing.T) (solana.PublicKey, solana.PrivateKey) {
	t.Helper()
	w := solana.NewWallet()
	return w.PublicKey(), w.PrivateKey
}
