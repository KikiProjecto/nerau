package source

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"nerau/internal/config"
)

func resolveBalanceFixture(t *testing.T, body string) (string, string, uint64, error) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	cfg := &config.Config{}
	cfg.Solana.RPCURL, cfg.APIs.Timeout = srv.URL, time.Second
	return NewSolanaListener(cfg).resolve(t.Context(), "requested-signature", map[string]struct{}{"KOL": {}})
}

const priorTokenRow = `"preTokenBalances":[{"owner":"KOL","mint":"MINT","uiTokenAmount":{"amount":"0","decimals":6}}],`

func TestListenerRefusesUnknownBalanceEvidence(t *testing.T) {
	valid := listenerResolveFixture(`0`)
	feeOnly := strings.Replace(valid, `"postBalances":[900]`, `"postBalances":[995]`, 1)
	// The unattributed prior holding is exactly as large as the supposed gain.
	unknownOwner := `"preTokenBalances":[{"mint":"MINT","uiTokenAmount":{"amount":"10","decimals":6}}],`
	for _, tc := range []struct{ name, original, field, replacement string }{
		{"absent_fee", feeOnly, `"fee":5,`, ``},
		{"null_fee", feeOnly, `"fee":5`, `"fee":null`},
		{"null_native_balance", valid, `"postBalances":[900]`, `"postBalances":[null]`},
		{"extra_native_balance", valid, `"preBalances":[1000]`, `"preBalances":[1000,10]`},
		{"absent_token_history", valid, priorTokenRow, ``},
		{"null_token_history", valid, priorTokenRow, `"preTokenBalances":null,`},
		{"null_token_row", valid, priorTokenRow, `"preTokenBalances":[null],`},
		{"absent_owner", valid, priorTokenRow, unknownOwner},
		{"blank_mint", valid, `"mint":"MINT"`, `"mint":" "`},
		{"null_decimals", valid, `"decimals":6`, `"decimals":null`},
		{"absent_decimals", valid, `,"decimals":6`, ``},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.ReplaceAll(tc.original, tc.field, tc.replacement)
			if body == tc.original {
				t.Fatal("balance fixture was not changed")
			}
			mint, owner, delta, err := resolveBalanceFixture(t, body)
			if err == nil || mint != "" || owner != "" || delta != 0 {
				t.Fatalf("incomplete evidence returned (%q, %q, %d, %v)", mint, owner, delta, err)
			}
		})
	}
}

func TestListenerMeasuredBalances(t *testing.T) {
	valid := listenerResolveFixture(`0`)
	duplicate := strings.NewReplacer(`"accountKeys":[`, `"accountKeys":[{"pubkey":"KOL"},`,
		`[1000]`, `[1000,1000]`, `[900]`, `[900,900]`).Replace(valid)
	priorQuote := strings.NewReplacer("MINT", usdcMint, `"amount":"0"`, `"amount":"50"`).Replace(priorTokenRow)
	quote := strings.NewReplacer(`[900]`, `[995]`, priorTokenRow, priorQuote).Replace(valid)
	for _, tc := range []struct {
		name, body string
		accept     bool
	}{
		{"zero_fee", strings.Replace(valid, `"fee":5`, `"fee":0`, 1), true},
		{"zero_decimals", strings.ReplaceAll(valid, `"decimals":6`, `"decimals":0`), true},
		{"zero_native_balance", strings.Replace(valid, `[900]`, `[0]`, 1), true},
		{"empty_token_history", strings.Replace(valid, priorTokenRow, `"preTokenBalances":[],`, 1), true},
		{"quote_account_closed", quote, true},
		{"fee_only", strings.Replace(valid, `[900]`, `[995]`, 1), false},
		{"duplicate_account", duplicate, false},
		{"null_account", strings.Replace(valid, `"pubkey":"KOL"`, `"pubkey":null`, 1), false},
		{"null_native_before", strings.Replace(valid, `[1000]`, `[null]`, 1), false},
		{"missing_native_after", strings.Replace(quote, `"postBalances":[995],`, ``, 1), false},
		{"missing_token_amount", strings.Replace(valid, `"amount":"10",`, ``, 1), false},
		{"unknown_quote_owner", strings.Replace(quote, `"owner":"KOL"`, `"owner":null`, 1), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.body == valid {
				t.Fatal("fixture was not changed")
			}
			mint, owner, delta, err := resolveBalanceFixture(t, tc.body)
			if tc.accept {
				if err != nil || mint != "MINT" || owner != "KOL" || delta != 10 {
					t.Fatalf("measured balance returned (%q, %q, %d, %v)", mint, owner, delta, err)
				}
			} else if err == nil || mint != "" || owner != "" || delta != 0 {
				t.Fatalf("unexpected candidate (%q, %q, %d, %v)", mint, owner, delta, err)
			}
		})
	}
}
