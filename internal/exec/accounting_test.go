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
	"sync/atomic"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"

	"nerau/internal/config"
	"nerau/internal/model"
)

type accountingBuilder struct {
	built BuiltTransaction
	calls int
}

func (b *accountingBuilder) BuildBuy(context.Context, model.TradeRequest) (BuiltTransaction, error) {
	b.calls++
	return b.built, nil
}

func (b *accountingBuilder) BuildSell(ctx context.Context, req model.TradeRequest) (BuiltTransaction, error) {
	return b.BuildBuy(ctx, req)
}

type accountingVerifier struct{ fill Fill }

func (v accountingVerifier) VerifyFill(context.Context, string, string, model.Side) (Fill, error) {
	return v.fill, nil
}

func accountingExecutor(t *testing.T, built BuiltTransaction, fill Fill) *JitoExecutor {
	t.Helper()
	fixture := newStageFixture(t)
	built.Base64 = fixture.payload
	fill.MessageDigest = fixture.approval.simulationMessageDigest
	binding, err := bindSignedTransaction(built.Base64)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/bundles":
			io.WriteString(w, `{"result":"local-bundle"}`)
		case "/api/v1/getBundleStatuses":
			fmt.Fprintf(w, `{"result":{"value":[{"transactions":["%s"],"confirmation_status":"confirmed","err":{"Ok":null}}]}}`, binding.signature)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	j := NewJitoExecutor(&config.Config{Trade: config.Trade{JitoURL: srv.URL, SubWallet: fixture.intent.Identity.Wallet}}, &accountingBuilder{built: built}, accountingVerifier{fill})
	j.http = srv.Client()
	return j
}

func accountingRequest(side model.Side) model.TradeRequest {
	return model.TradeRequest{
		Chain: model.ChainSolana, Token: "local-mint", Side: side,
		AmountSOL: 0.1, AmountToken: 1500, PriceUSD: 0.01,
		USDQuote: &model.NativePrice{USDPerSOL: 150, ObservedAt: time.Now().UTC().Add(-time.Second)},
	}
}

type identityVerifier struct {
	fill      Fill
	signature string
	calls     int
}

func (v *identityVerifier) VerifyFill(_ context.Context, signature, _ string, _ model.Side) (Fill, error) {
	v.calls++
	v.signature = signature
	return v.fill, nil
}

func TestExecutorBindsStatusAndFillToSubmittedTransaction(t *testing.T) {
	for _, change := range []string{"other signature", "extra transaction", "extra bundle", "wrong message", "missing message", "matching"} {
		t.Run(change, func(t *testing.T) {
			f := newStageFixture(t)
			binding, err := bindSignedTransaction(f.payload)
			if err != nil {
				t.Fatal(err)
			}
			transactions := []string{binding.signature}
			switch change {
			case "other signature":
				transactions[0] = (solana.Signature{1}).String()
			case "extra transaction":
				transactions = append(transactions, binding.signature)
			}
			entry := map[string]any{"transactions": transactions, "confirmation_status": "confirmed", "err": map[string]any{"Ok": nil}}
			entries := []any{entry}
			if change == "extra bundle" {
				entries = append(entries, entry)
			}
			sends := 0
			transport := builderRoundTripFunc(func(r *http.Request) (*http.Response, error) {
				body := `{"result":"identity-bundle"}`
				if r.URL.Path == "/api/v1/bundles" {
					sends++
				} else {
					if r.URL.Path != "/api/v1/getBundleStatuses" {
						t.Fatalf("unexpected path %s", r.URL.Path)
					}
					encoded, err := json.Marshal(map[string]any{"result": map[string]any{"value": entries}})
					if err != nil {
						t.Fatal(err)
					}
					body = string(encoded)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
			})
			verifier := &identityVerifier{fill: Fill{TokenRaw: 600, Decimals: 0, SOLDelta: -1100, MessageDigest: binding.messageDigest}}
			if change == "wrong message" {
				verifier.fill.MessageDigest = strings.Repeat("cd", 32)
			} else if change == "missing message" {
				verifier.fill.MessageDigest = ""
			}
			j := NewJitoExecutor(&config.Config{Trade: config.Trade{JitoURL: "https://identity.invalid", SubWallet: binding.payer.String()}},
				&accountingBuilder{built: BuiltTransaction{Base64: f.payload, InRaw: 1000, MinOutRaw: 600}}, verifier)
			j.http = &http.Client{Transport: transport}
			result, err := j.Buy(context.Background(), accountingRequest(model.SideBuy))
			if change == "matching" {
				if err != nil || result == nil || !result.Verified || result.Signature != binding.signature {
					t.Fatalf("matching transaction refused: %+v %v", result, err)
				}
			} else {
				var uncertain *UncertainOutcome
				if result != nil || !errors.As(err, &uncertain) || uncertain.Signature != binding.signature {
					t.Fatalf("substitution produced receipt or lost local identity: %+v %v", result, err)
				}
			}
			wantVerify := 0
			if change == "wrong message" || change == "missing message" || change == "matching" {
				wantVerify = 1
			}
			if sends != 1 || verifier.calls != wantVerify || (verifier.calls != 0 && verifier.signature != binding.signature) {
				t.Fatalf("unexpected dispatch/verification: sends=%d verifier=%+v", sends, verifier)
			}
		})
	}
}

func TestExecutorRejectsInvalidSubmittedIdentityBeforeIO(t *testing.T) {
	for _, change := range []string{"invalid encoding", "noncanonical encoding", "oversized", "unsigned", "invalid signature", "wrong wallet"} {
		t.Run(change, func(t *testing.T) {
			f := newStageFixture(t)
			payload, payer := f.payload, f.intent.Identity.Wallet
			switch change {
			case "invalid encoding":
				payload = "fixture"
			case "noncanonical encoding":
				payload += "\n"
			case "oversized":
				payload = strings.Repeat("A", 6000)
			case "unsigned", "invalid signature":
				tx, err := solana.TransactionFromBase64(payload)
				if err != nil {
					t.Fatal(err)
				}
				if change == "unsigned" {
					tx.Signatures = nil
				} else {
					tx.Signatures[0][0]++
				}
				payload, err = tx.ToBase64()
				if err != nil {
					t.Fatal(err)
				}
			case "wrong wallet":
				payer = (solana.PublicKey{1}).String()
			}
			calls := 0
			verifier := &identityVerifier{}
			j := NewJitoExecutor(&config.Config{Trade: config.Trade{JitoURL: "https://identity.invalid", SubWallet: payer}},
				&accountingBuilder{built: BuiltTransaction{Base64: payload, InRaw: 1000, MinOutRaw: 600}}, verifier)
			j.http = &http.Client{Transport: builderRoundTripFunc(func(*http.Request) (*http.Response, error) {
				calls++
				return nil, errors.New("unexpected inert transport call")
			})}
			result, err := j.Buy(context.Background(), accountingRequest(model.SideBuy))
			var uncertain *UncertainOutcome
			if result != nil || err == nil || errors.As(err, &uncertain) || calls != 0 || verifier.calls != 0 {
				t.Fatalf("invalid local identity reached dispatch: %+v %v, calls=%d verify=%d", result, err, calls, verifier.calls)
			}
		})
	}
}

func TestSendBundleDeclaresBase64EncodingAndPreservesTransaction(t *testing.T) {
	const transaction = "AQIDBA=="
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/bundles" || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("unexpected bundle request: method=%s path=%s content-type=%s", r.Method, r.URL.Path, r.Header.Get("Content-Type"))
		}
		var request struct {
			JSONRPC string            `json:"jsonrpc"`
			ID      int               `json:"id"`
			Method  string            `json:"method"`
			Params  []json.RawMessage `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode bundle request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if request.JSONRPC != "2.0" || request.ID != 1 || request.Method != "sendBundle" || len(request.Params) != 2 {
			t.Errorf("unexpected bundle envelope: %+v", request)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var transactions []string
		if err := json.Unmarshal(request.Params[0], &transactions); err != nil || len(transactions) != 1 || transactions[0] != transaction {
			t.Errorf("bundle transaction changed: %q error=%v", transactions, err)
		}
		var options map[string]string
		if err := json.Unmarshal(request.Params[1], &options); err != nil || len(options) != 1 || options["encoding"] != "base64" {
			t.Errorf("explicit base64 encoding missing: %+v error=%v", options, err)
		}
		io.WriteString(w, `{"result":"local-bundle"}`)
	}))
	defer srv.Close()
	j := NewJitoExecutor(&config.Config{Trade: config.Trade{JitoURL: srv.URL}}, nil, nil)
	j.http = srv.Client()
	bundleID, err := j.sendBundle(context.Background(), transaction)
	if err != nil || bundleID != "local-bundle" {
		t.Fatalf("bundleID=%q error=%v", bundleID, err)
	}
}

func TestBuyRejectsInvalidSendBundleResponsesBeforeStatusPolling(t *testing.T) {
	tests := []struct {
		name     string
		response string
	}{
		{name: "missing result", response: `{"jsonrpc":"2.0","id":1}`},
		{name: "null result", response: `{"result":null}`},
		{name: "empty result", response: `{"result":""}`},
		{name: "whitespace result", response: `{"result":" \t\n "}`},
		{name: "surrounding whitespace", response: `{"result":" local-bundle "}`},
		{name: "non-string result", response: `{"result":42}`},
		{name: "malformed JSON", response: `{"result":`},
		{name: "JSON-RPC error", response: `{"error":{"code":-32000,"message":"fixture rejected"}}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var statusPolls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/v1/bundles":
					_, _ = io.WriteString(w, tc.response)
				case "/api/v1/getBundleStatuses":
					statusPolls.Add(1)
					_, _ = io.WriteString(w, `{"result":{"value":[]}}`)
				default:
					t.Errorf("unexpected request path %q", r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer srv.Close()

			fixture := newStageFixture(t)
			j := NewJitoExecutor(
				&config.Config{Trade: config.Trade{JitoURL: srv.URL, SubWallet: fixture.intent.Identity.Wallet}},
				&accountingBuilder{built: BuiltTransaction{Base64: fixture.payload, InRaw: 100, MinOutRaw: 1}},
				accountingVerifier{},
			)
			j.http = srv.Client()
			ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
			defer cancel()
			_, err := j.Buy(ctx, accountingRequest(model.SideBuy))
			var uncertain *UncertainOutcome
			if !errors.As(err, &uncertain) || uncertain.BundleID != "" {
				t.Fatalf("Buy() error = %v, want uncertain submission without bundle ID", err)
			}
			if got := statusPolls.Load(); got != 0 {
				t.Fatalf("getBundleStatuses called %d times for invalid sendBundle result", got)
			}
		})
	}
}

func TestVerifiedBuyAccountsForNativeFeesThenConvertsUSD(t *testing.T) {
	j := accountingExecutor(t, BuiltTransaction{Base64: "fixture", InRaw: 100000000, MinOutRaw: 1490000000}, Fill{TokenRaw: 1500000000, Decimals: 6, SOLDelta: -100005000})
	req := accountingRequest(model.SideBuy)
	res, err := j.Buy(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Verified || res.Simulated || res.AmountSOL != 0.100005 || res.AmountToken != 1500 || math.Abs(res.PriceUSD-0.0100005) > 1e-12 || math.Abs(res.AmountUSD-15.00075) > 1e-12 || !res.USDValuationKnown() {
		t.Fatalf("wrong filled accounting: %+v", res)
	}
	if res.At.Before(req.USDQuote.ObservedAt) || !res.USDQuote.ObservedAt.Equal(req.USDQuote.ObservedAt) {
		t.Fatal("receipt lost observation time")
	}
}

func TestBuyRequiresFreshConversionBeforeBuilding(t *testing.T) {
	for _, quote := range []*model.NativePrice{
		nil,
		{USDPerSOL: 150, ObservedAt: time.Now().Add(-time.Minute)},
		{USDPerSOL: 150, ObservedAt: time.Now().Add(time.Hour)},
		{USDPerSOL: math.NaN(), ObservedAt: time.Now().Add(-time.Second)},
	} {
		b := &accountingBuilder{}
		j := NewJitoExecutor(&config.Config{}, b, accountingVerifier{})
		req := accountingRequest(model.SideBuy)
		req.USDQuote = quote
		if _, err := j.Buy(context.Background(), req); err == nil || b.calls != 0 {
			t.Fatalf("built a buy with unusable USD evidence: calls=%d err=%v", b.calls, err)
		}
	}
}

func TestEmergencySellKeepsSignedNativeProceedsWithoutUSD(t *testing.T) {
	for _, delta := range []int64{100000000, 0, -5000} {
		t.Run(fmt.Sprint(delta), func(t *testing.T) {
			j := accountingExecutor(t, BuiltTransaction{Base64: "fixture", InRaw: 1500000000}, Fill{TokenRaw: 1500000000, Decimals: 6, SOLDelta: delta})
			req := accountingRequest(model.SideSell)
			req.USDQuote = nil
			res, err := j.Sell(context.Background(), req)
			if err != nil {
				t.Fatal(err)
			}
			if !res.Verified || res.AmountSOL != float64(delta)/1e9 || res.PriceUSD != 0 || res.AmountUSD != 0 || res.USDQuote != nil {
				t.Fatalf("sell invented USD or hid a fee loss: %+v", res)
			}
		})
	}
}

func TestVerifiedFillCannotFallBackToRequestedAmounts(t *testing.T) {
	for _, tc := range []struct {
		name string
		side model.Side
		fill Fill
	}{
		{"buy no SOL debit", model.SideBuy, Fill{TokenRaw: 1500000000, Decimals: 6}},
		{"buy underfilled", model.SideBuy, Fill{TokenRaw: 1, SOLDelta: -100000000}},
		{"sell partial", model.SideSell, Fill{TokenRaw: 1499999999, SOLDelta: 100000000}},
		{"sell overdebit", model.SideSell, Fill{TokenRaw: 1500000001, SOLDelta: 100000000}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			j := accountingExecutor(t, BuiltTransaction{Base64: "fixture", InRaw: 1500000000, MinOutRaw: 1490000000}, tc.fill)
			res, err := j.execute(context.Background(), accountingRequest(tc.side), j.builder.BuildBuy)
			if err == nil || res != nil {
				t.Fatalf("invalid fill reported success: %+v err=%v", res, err)
			}
			var uncertain *UncertainOutcome
			binding, bindErr := bindSignedTransaction(j.builder.(*accountingBuilder).built.Base64)
			if bindErr != nil || !errors.As(err, &uncertain) || uncertain.Signature != binding.signature || uncertain.BundleID != "local-bundle" {
				t.Fatalf("landed but unverified fill lost reconciliation evidence: %v", err)
			}
		})
	}
}

func TestMissingVerifierRefusesBeforeBuilder(t *testing.T) {
	b := &accountingBuilder{}
	j := NewJitoExecutor(&config.Config{}, b, nil)
	if _, err := j.Buy(context.Background(), accountingRequest(model.SideBuy)); err == nil || b.calls != 0 {
		t.Fatalf("unverifiable order built or submitted: calls=%d err=%v", b.calls, err)
	}
}

func TestSubmissionErrorsRequireReconciliation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `{"error":{"message":"fixture submission interrupted"}}`)
	}))
	defer srv.Close()
	fixture := newStageFixture(t)
	b := &accountingBuilder{built: BuiltTransaction{Base64: fixture.payload, InRaw: 1}}
	j := NewJitoExecutor(&config.Config{Trade: config.Trade{JitoURL: srv.URL, SubWallet: fixture.intent.Identity.Wallet}}, b, accountingVerifier{})
	_, err := j.Sell(context.Background(), accountingRequest(model.SideSell))
	var uncertain *UncertainOutcome
	binding, bindErr := bindSignedTransaction(fixture.payload)
	if bindErr != nil || !errors.As(err, &uncertain) || uncertain.Signature != binding.signature {
		t.Fatalf("submission error classified as safe to retry: %v", err)
	}
}

func TestSimulatedRoundTripUsesEachSOLUSDObservation(t *testing.T) {
	for _, dryRun := range []bool{false, true} {
		t.Run(fmt.Sprint("dry-run=", dryRun), func(t *testing.T) {
			var buy, sell func(context.Context, model.TradeRequest) (*model.TradeResult, error)
			if dryRun {
				j := NewJitoExecutor(&config.Config{Trade: config.Trade{DryRun: true}}, nil, nil)
				buy, sell = j.Buy, j.Sell
			} else {
				mock := MockExecutor{}
				buy, sell = mock.Buy, mock.Sell
			}
			req := accountingRequest(model.SideBuy)
			req.AmountToken = 999 // An old dimensionally wrong estimate is ignored.
			bought, err := buy(context.Background(), req)
			if err != nil || bought.AmountToken != 1500 || !bought.Simulated || bought.Verified || !bought.USDValuationKnown() {
				t.Fatalf("bad simulated buy: %+v err=%v", bought, err)
			}
			req.Side, req.AmountToken, req.AmountSOL = model.SideSell, 1500, 999
			req.USDQuote = &model.NativePrice{USDPerSOL: 100, ObservedAt: time.Now().UTC().Add(-time.Second)}
			sold, err := sell(context.Background(), req)
			if err != nil || sold.AmountSOL != 0.15 || math.Abs(sold.PriceUSD-0.01) > 1e-12 || !sold.Simulated || sold.Verified {
				t.Fatalf("bad simulated sell: %+v err=%v", sold, err)
			}
			req.USDQuote = nil
			if _, err := sell(context.Background(), req); err == nil {
				t.Fatal("simulation fabricated a sale without a conversion")
			}
		})
	}
}
