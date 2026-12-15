package source

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"nerau/internal/config"
	"nerau/internal/model"
)

func bal(owner, mint, raw string) tokenBalance {
	var b tokenBalance
	b.Owner = owner
	b.Mint = mint
	b.UI.Amount = raw
	b.UI.Decimals = model.Ptr(0)
	return b
}

func TestDiffBalancesPicksLargestIncrease(t *testing.T) {
	wallets := map[string]struct{}{"KOL1": {}, "KOL2": {}}
	pre := []tokenBalance{bal("KOL1", "MINT", "0"), bal("KOL2", "MINT", "500")}
	post := []tokenBalance{bal("KOL1", "MINT", "1000"), bal("KOL2", "MINT", "700"), bal("STRANGER", "MINT", "99999")}

	mint, owner, delta, err := diffBalances(pre, post, wallets)
	if err != nil {
		t.Fatalf("diffBalances: %v", err)
	}
	if mint != "MINT" || owner != "KOL1" || delta != 1000 {
		t.Fatalf("got (%s, %s, %d), want (MINT, KOL1, 1000)", mint, owner, delta)
	}
}

func TestDiffBalancesIgnoresSellsAndUntrackedWallets(t *testing.T) {
	wallets := map[string]struct{}{"KOL1": {}}
	pre := []tokenBalance{bal("KOL1", "MINT", "1000")}
	post := []tokenBalance{bal("KOL1", "MINT", "400"), bal("RANDOM", "MINT", "1000")}

	if _, _, _, err := diffBalances(pre, post, wallets); err == nil {
		t.Fatal("a sell and an untracked wallet were reported as a buy")
	}
}

func TestDiffBalancesIgnoresQuoteMints(t *testing.T) {
	wallets := map[string]struct{}{"KOL1": {}}
	pre := []tokenBalance{bal("KOL1", usdcMint, "100")}
	post := []tokenBalance{bal("KOL1", usdcMint, "500")}

	if _, _, _, err := diffBalances(pre, post, wallets); err == nil {
		t.Fatal("stablecoin balance increase reported as a token buy")
	}
}

func nativeSpendFixture(pre, post, fee uint64) *txMeta {
	return &txMeta{Fee: &fee, PreBalances: []*uint64{&pre}, PostBalances: []*uint64{&post}}
}

func TestSpentQuoteRequiresPayment(t *testing.T) {
	keys := []accountKey{{PubKey: "KOL"}}
	solSpend := nativeSpendFixture(1_000_000, 900_000, 5000)
	if !spentQuote(solSpend, keys, "KOL") {
		t.Fatal("SOL spend above the fee was not detected")
	}
	feeOnly := nativeSpendFixture(1_000_000, 995_000, 5000)
	if spentQuote(feeOnly, keys, "KOL") {
		t.Fatal("fee-only balance decrease counted as a buy")
	}
	stablecoin := &txMeta{
		PreTokenBalances:  []tokenBalance{bal("KOL", usdcMint, "100")},
		PostTokenBalances: []tokenBalance{bal("KOL", usdcMint, "40")},
	}
	if !spentQuote(stablecoin, nil, "KOL") {
		t.Fatal("stablecoin spend not detected")
	}
	receiveOnly := &txMeta{
		PreTokenBalances:  []tokenBalance{bal("KOL", usdcMint, "40")},
		PostTokenBalances: []tokenBalance{bal("KOL", usdcMint, "100")},
	}
	if spentQuote(receiveOnly, nil, "KOL") {
		t.Fatal("stablecoin received counted as a buy")
	}
}

func TestDiffBalancesAggregatesAccounts(t *testing.T) {
	for _, tt := range []struct {
		name       string
		pre, post  []tokenBalance
		wantDelta  uint64
		wantWallet string
		wantMint   string
	}{
		{"redistributed", []tokenBalance{bal("KOL", "MINT", "60"), bal("KOL", "MINT", "40")}, []tokenBalance{bal("KOL", "MINT", "100")}, 0, "", ""},
		{"net decrease", []tokenBalance{bal("KOL", "MINT", "60"), bal("KOL", "MINT", "40")}, []tokenBalance{bal("KOL", "MINT", "90")}, 0, "", ""},
		{"net increase", []tokenBalance{bal("KOL", "MINT", "60"), bal("KOL", "MINT", "40")}, []tokenBalance{bal("KOL", "MINT", "80"), bal("KOL", "MINT", "50")}, 30, "KOL", "MINT"},
		{"new account", nil, []tokenBalance{bal("KOL", "MINT", "25")}, 25, "KOL", "MINT"},
		{"closed account", []tokenBalance{bal("KOL", "MINT", "25")}, nil, 0, "", ""},
		{"untracked malformed", []tokenBalance{bal("OTHER", "MINT", "bad")}, []tokenBalance{bal("KOL", "MINT", "25"), bal("OTHER", "MINT", "bad")}, 25, "KOL", "MINT"},
		{"quote only", nil, []tokenBalance{bal("KOL", usdcMint, "100")}, 0, "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			mint, wallet, delta, err := diffBalances(tt.pre, tt.post, map[string]struct{}{"KOL": {}})
			if (tt.wantDelta == 0) != (err != nil) || mint != tt.wantMint || wallet != tt.wantWallet || delta != tt.wantDelta {
				t.Fatalf("got (%q,%q,%d,%v), want (%q,%q,%d)", mint, wallet, delta, err, tt.wantMint, tt.wantWallet, tt.wantDelta)
			}
		})
	}
}

func TestSpentQuoteAggregatesAccounts(t *testing.T) {
	for _, tt := range []struct {
		name      string
		pre, post []tokenBalance
		want      bool
	}{
		{"redistributed", []tokenBalance{bal("KOL", usdcMint, "100")}, []tokenBalance{bal("KOL", usdcMint, "60"), bal("KOL", usdcMint, "40")}, false},
		{"net increase", []tokenBalance{bal("KOL", usdcMint, "100")}, []tokenBalance{bal("KOL", usdcMint, "80"), bal("KOL", usdcMint, "40")}, false},
		{"net spend", []tokenBalance{bal("KOL", usdcMint, "60"), bal("KOL", usdcMint, "40")}, []tokenBalance{bal("KOL", usdcMint, "45"), bal("KOL", usdcMint, "45")}, true},
		{"closed account", []tokenBalance{bal("KOL", usdcMint, "25")}, nil, true},
		{"new account", nil, []tokenBalance{bal("KOL", usdcMint, "25")}, false},
		{"other owner malformed", []tokenBalance{bal("OTHER", usdcMint, "bad"), bal("KOL", usdcMint, "25")}, nil, true},
		{"non quote malformed", []tokenBalance{bal("KOL", "MINT", "bad"), bal("KOL", usdcMint, "25")}, nil, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			meta := &txMeta{PreTokenBalances: tt.pre, PostTokenBalances: tt.post}
			if got := spentQuote(meta, nil, "KOL"); got != tt.want {
				t.Fatalf("spentQuote=%v want %v", got, tt.want)
			}
		})
	}
}

func TestTokenDeltasRejectMalformedRelevantAmounts(t *testing.T) {
	badAmounts := []string{"", "bad", "-1", "+1", " 1", "1.0", "18446744073709551616"}
	for _, amount := range badAmounts {
		for _, badPre := range []bool{true, false} {
			t.Run(fmt.Sprintf("%q/pre=%v", amount, badPre), func(t *testing.T) {
				pre, post := []tokenBalance{bal("KOL", "MINT", "10")}, []tokenBalance{bal("KOL", "MINT", "20")}
				if badPre {
					pre[0].UI.Amount = amount
				} else {
					post[0].UI.Amount = amount
				}
				if _, _, _, err := diffBalances(pre, post, map[string]struct{}{"KOL": {}}); err == nil {
					t.Fatal("malformed relevant token amount accepted")
				}
				pre[0].Mint, post[0].Mint = usdcMint, usdcMint
				meta := nativeSpendFixture(100, 1, 0)
				meta.PreTokenBalances, meta.PostTokenBalances = pre, post
				if spentQuote(meta, []accountKey{{PubKey: "KOL"}}, "KOL") {
					t.Fatal("malformed quote amount accepted despite native spend")
				}
			})
		}
	}
}

func TestTokenDeltasRejectOverflowAndDecimalMismatch(t *testing.T) {
	for _, badPre := range []bool{true, false} {
		for _, decimals := range []bool{true, false} {
			t.Run(fmt.Sprintf("pre=%v/decimals=%v", badPre, decimals), func(t *testing.T) {
				pre, post := []tokenBalance{bal("KOL", "MINT", "10")}, []tokenBalance{bal("KOL", "MINT", "20")}
				if decimals {
					pre[0].UI.Decimals, post[0].UI.Decimals = model.Ptr(6), model.Ptr(9)
				} else if badPre {
					pre = []tokenBalance{bal("KOL", "MINT", "18446744073709551615"), bal("KOL", "MINT", "1")}
				} else {
					post = []tokenBalance{bal("KOL", "MINT", "18446744073709551615"), bal("KOL", "MINT", "1")}
				}
				if _, _, _, err := diffBalances(pre, post, map[string]struct{}{"KOL": {}}); err == nil {
					t.Fatal("inconsistent totals accepted")
				}
				for i := range pre {
					pre[i].Mint = usdcMint
				}
				for i := range post {
					post[i].Mint = usdcMint
				}
				if spentQuote(&txMeta{PreTokenBalances: pre, PostTokenBalances: post}, nil, "KOL") {
					t.Fatal("inconsistent quote totals accepted")
				}
			})
		}
	}
	if mint, wallet, delta, err := diffBalances(nil, []tokenBalance{bal("KOL", "MINT", "18446744073709551615")}, map[string]struct{}{"KOL": {}}); err != nil || mint != "MINT" || wallet != "KOL" || delta != ^uint64(0) {
		t.Fatalf("uint64 boundary: (%q,%q,%d,%v)", mint, wallet, delta, err)
	}
}

func TestTokenDeltasRejectInvalidOrMixedAccountDecimals(t *testing.T) {
	for _, decimals := range []int{-1, 256, 6} {
		for _, badPre := range []bool{true, false} {
			t.Run(fmt.Sprintf("decimals=%d/pre=%v", decimals, badPre), func(t *testing.T) {
				bad := []tokenBalance{bal("KOL", "MINT", "5"), bal("KOL", "MINT", "5")}
				bad[0].UI.Decimals = model.Ptr(decimals)
				pre, post := bad, []tokenBalance{bal("KOL", "MINT", "20")}
				if !badPre {
					pre, post = post, pre
				}
				if _, _, _, err := diffBalances(pre, post, map[string]struct{}{"KOL": {}}); err == nil {
					t.Fatal("invalid or mixed account decimals accepted")
				}
				for i := range pre {
					pre[i].Mint = usdcMint
				}
				for i := range post {
					post[i].Mint = usdcMint
				}
				meta := nativeSpendFixture(100, 1, 0)
				meta.PreTokenBalances, meta.PostTokenBalances = pre, post
				if spentQuote(meta, []accountKey{{PubKey: "KOL"}}, "KOL") {
					t.Fatal("invalid quote decimals accepted despite native spend")
				}
			})
		}
	}
	if spentQuote(nil, nil, "KOL") {
		t.Fatal("nil transaction metadata reports quote spend")
	}
	rows := []tokenBalance{bal("A", "MINT", "10"), bal("B", "MINT", "20")}
	rows[0].UI.Decimals, rows[1].UI.Decimals = model.Ptr(6), model.Ptr(9)
	if _, _, _, err := diffBalances(nil, rows, map[string]struct{}{"A": {}, "B": {}}); err == nil {
		t.Fatal("same mint with different decimals across tracked owners accepted")
	}
}

func TestDiffBalancesStableTiesAndPermutations(t *testing.T) {
	wallets := map[string]struct{}{"A": {}, "B": {}}
	rows := []tokenBalance{bal("B", "MINT", "10"), bal("A", "Z", "10"), bal("A", "MINT", "4"), bal("A", "MINT", "6")}
	for rotation := range rows {
		post := append(append([]tokenBalance{}, rows[rotation:]...), rows[:rotation]...)
		mint, wallet, delta, err := diffBalances(nil, post, wallets)
		if err != nil || mint != "MINT" || wallet != "A" || delta != 10 {
			t.Fatalf("rotation %d: (%q,%q,%d,%v)", rotation, mint, wallet, delta, err)
		}
	}
}

func TestListenerResolveAcceptsSupportedVersions(t *testing.T) {
	for _, version := range []string{`"legacy"`, `"\u006cegacy"`, `0`, `1`} {
		t.Run(version, func(t *testing.T) {
			response := listenerResolveFixture(version)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var request struct {
					JSONRPC string            `json:"jsonrpc"`
					ID      int               `json:"id"`
					Method  string            `json:"method"`
					Params  []json.RawMessage `json:"params"`
				}
				if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" {
					t.Errorf("unexpected request method or content type")
				}
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Errorf("request decode: %v", err)
				} else if request.JSONRPC != "2.0" || request.ID != 1 || request.Method != "getTransaction" || len(request.Params) != 2 {
					t.Errorf("unexpected getTransaction envelope: %+v", request)
				} else {
					var signature string
					var options struct {
						Encoding   string `json:"encoding"`
						Commitment string `json:"commitment"`
						MaxVersion int    `json:"maxSupportedTransactionVersion"`
					}
					if err := json.Unmarshal(request.Params[0], &signature); err != nil || signature != "requested-signature" {
						t.Errorf("requested signature mismatch")
					}
					if err := json.Unmarshal(request.Params[1], &options); err != nil || options.MaxVersion != 1 || options.Encoding != "jsonParsed" || options.Commitment != "confirmed" {
						t.Errorf("unsupported request options: %+v, %v", options, err)
					}
				}
				_, _ = w.Write([]byte(response))
			}))
			defer srv.Close()
			cfg := &config.Config{}
			cfg.Solana.RPCURL, cfg.APIs.Timeout = srv.URL, time.Second
			mint, wallet, delta, err := NewSolanaListener(cfg).resolve(context.Background(), "requested-signature", map[string]struct{}{"KOL": {}})
			if err != nil || mint != "MINT" || wallet != "KOL" || delta != 10 {
				t.Fatalf("got (%q,%q,%d,%v)", mint, wallet, delta, err)
			}
		})
	}
}

func TestListenerResolveRejectsUntrustedResponses(t *testing.T) {
	valid := listenerResolveFixture(`1`)
	for _, tt := range []struct {
		name   string
		body   string
		status int
	}{
		{"missing version", strings.Replace(valid, `"version":1,`, ``, 1), 200},
		{"future version", listenerResolveFixture(`2`), 200},
		{"negative version", listenerResolveFixture(`-1`), 200},
		{"fractional version", listenerResolveFixture(`1.0`), 200},
		{"string version", listenerResolveFixture(`"1"`), 200},
		{"null version", listenerResolveFixture(`null`), 200},
		{"object version", listenerResolveFixture(`{}`), 200},
		{"array version", listenerResolveFixture(`[]`), 200},
		{"boolean version", listenerResolveFixture(`true`), 200},
		{"unknown legacy", listenerResolveFixture(`"LEGACY"`), 200},
		{"wrong jsonrpc", strings.Replace(valid, `"jsonrpc":"2.0"`, `"jsonrpc":"1.0"`, 1), 200},
		{"missing jsonrpc", strings.Replace(valid, `"jsonrpc":"2.0",`, ``, 1), 200},
		{"wrong id", strings.Replace(valid, `"id":1`, `"id":2`, 1), 200},
		{"missing id", strings.Replace(valid, `"id":1,`, ``, 1), 200},
		{"null id", strings.Replace(valid, `"id":1`, `"id":null`, 1), 200},
		{"string id", strings.Replace(valid, `"id":1`, `"id":"1"`, 1), 200},
		{"rpc error", `{"jsonrpc":"2.0","id":1,"error":{"code":-32015,"message":"opaque-test-marker"}}`, 200},
		{"mixed result and error", strings.Replace(valid, `"result":`, `"error":{"code":-32015,"message":"opaque-test-marker"},"result":`, 1), 200},
		{"malformed rpc error", strings.Replace(valid, `"result":`, `"error":false,"result":`, 1), 200},
		{"malformed rpc error code", strings.Replace(valid, `"result":`, `"error":{"code":"-32015"},"result":`, 1), 200},
		{"null result", `{"jsonrpc":"2.0","id":1,"result":null}`, 200},
		{"missing result", `{"jsonrpc":"2.0","id":1}`, 200},
		{"null response", `null`, 200},
		{"null meta", strings.Replace(valid, `"meta":{`, `"meta":null,"ignored":{`, 1), 200},
		{"transaction failed", strings.Replace(valid, `"err":null`, `"err":{"InstructionError":[0,"opaque-test-marker"]}`, 1), 200},
		{"missing transaction error", strings.Replace(valid, `"err":null,`, ``, 1), 200},
		{"malformed transaction error", strings.Replace(valid, `"err":null`, `"err":false`, 1), 200},
		{"duplicate transaction error", strings.Replace(valid, `"err":null`, `"err":{"InstructionError":[0,"opaque-test-marker"]},"err":null`, 1), 200},
		{"aliased transaction error", strings.Replace(valid, `"err":null`, `"Err":{"InstructionError":[0,"opaque-test-marker"]},"err":null`, 1), 200},
		{"escaped transaction error", strings.Replace(valid, `"err":null`, `"e\u0072r":{"InstructionError":[0,"opaque-test-marker"]},"err":null`, 1), 200},
		{"duplicate rpc error", strings.Replace(valid, `"result":`, `"error":{"code":-32015},"error":null,"result":`, 1), 200},
		{"aliased rpc error", strings.Replace(valid, `"result":`, `"Error":{"code":-32015},"error":null,"result":`, 1), 200},
		{"duplicate version", strings.Replace(valid, `"version":1`, `"version":2,"version":1`, 1), 200},
		{"aliased version", strings.Replace(valid, `"version":1`, `"Version":2,"version":1`, 1), 200},
		{"duplicate id", strings.Replace(valid, `"id":1`, `"id":2,"id":1`, 1), 200},
		{"aliased id", strings.Replace(valid, `"id":1`, `"ID":2,"id":1`, 1), 200},
		{"duplicate signatures", strings.Replace(valid, `"signatures":["requested-signature"]`, `"signatures":["other-signature"],"signatures":["requested-signature"]`, 1), 200},
		{"aliased signatures", strings.Replace(valid, `"signatures":["requested-signature"]`, `"Signatures":["other-signature"],"signatures":["requested-signature"]`, 1), 200},
		{"unicode aliased signatures", strings.Replace(valid, `"signatures":["requested-signature"]`, `"ſignatures":["other-signature"],"signatures":["requested-signature"]`, 1), 200},
		{"unicode aliased account keys", strings.Replace(valid, `"accountKeys":`, `"accountKeys":[],"accountKeys":`, 1), 200},
		{"duplicate owner", strings.Replace(valid, `"owner":"KOL"`, `"owner":"OTHER","owner":"KOL"`, 1), 200},
		{"duplicate amount", strings.Replace(valid, `"amount":"10"`, `"amount":"not-an-amount","amount":"10"`, 1), 200},
		{"nested unknown duplicate", strings.Replace(valid, `"futureResult":{}`, `"futureResult":{"field":false,"field":true}`, 1), 200},
		{"excessive depth", strings.Replace(valid, `"futureResult":{}`, `"futureResult":`+strings.Repeat(`[`, 65)+`0`+strings.Repeat(`]`, 65), 1), 200},
		{"excessive tokens", strings.Replace(valid, `"futureResult":{}`, `"futureResult":[`+strings.Repeat(`0,`, 100000)+`0]`, 1), 200},
		{"wrong signature", strings.Replace(valid, `"requested-signature"`, `"other-signature"`, 1), 200},
		{"wrong first signature", strings.Replace(valid, `"signatures":["requested-signature"]`, `"signatures":["other-signature","requested-signature"]`, 1), 200},
		{"missing signature", strings.Replace(valid, `"signatures":["requested-signature"],`, ``, 1), 200},
		{"empty signatures", strings.Replace(valid, `"signatures":["requested-signature"]`, `"signatures":[]`, 1), 200},
		{"null transaction", strings.Replace(valid, `"transaction":{`, `"transaction":null,"ignored":{`, 1), 200},
		{"http rate limit", valid, 429},
		{"http redirect", valid, 302},
		{"http server error", valid, 500},
		{"oversized", strings.Repeat(" ", 1<<20) + valid, 200},
		{"trailing json", valid + `{}`, 200},
		{"trailing garbage", valid + ` trailing`, 200},
		{"malformed", `{`, 200},
	} {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.status == http.StatusFound {
					if r.URL.Path == "/followed" {
						_, _ = w.Write([]byte(tt.body))
						return
					}
					w.Header().Set("Location", "/followed")
				}
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()
			cfg := &config.Config{}
			cfg.Solana.RPCURL, cfg.APIs.Timeout = srv.URL, time.Second
			mint, wallet, delta, err := NewSolanaListener(cfg).resolve(context.Background(), "requested-signature", map[string]struct{}{"KOL": {}})
			if err == nil || mint != "" || wallet != "" || delta != 0 {
				t.Fatalf("accepted response: (%q,%q,%d,%v)", mint, wallet, delta, err)
			}
			if strings.Contains(err.Error(), "opaque-test-marker") {
				t.Fatal("error exposed provider response text")
			}
			if tt.name == "rpc error" && !strings.Contains(err.Error(), "-32015") {
				t.Fatal("RPC compatibility error code was lost")
			}
		})
	}
}

func listenerResolveFixture(version string) string {
	return fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"result":{"version":%s,"transaction":{"signatures":["requested-signature"],"message":{"accountKeys":[{"pubkey":"KOL","signer":true,"writable":true,"source":"transaction"}],"config":{"priorityFee":7},"futureField":{"value":"ignored"}}},"meta":{"err":null,"fee":5,"preBalances":[1000],"postBalances":[900],"preTokenBalances":[{"owner":"KOL","mint":"MINT","uiTokenAmount":{"amount":"0","decimals":6}}],"postTokenBalances":[{"owner":"KOL","mint":"MINT","uiTokenAmount":{"amount":"10","decimals":6}}],"futureMeta":{}},"futureResult":{}}}`, version)
}

type listenerSessionContext struct {
	context.Context
	done   chan struct{}
	active atomic.Int64
}

func (c *listenerSessionContext) Done() <-chan struct{} { return c.done }

func (c *listenerSessionContext) AfterFunc(func()) func() bool {
	c.active.Add(1)
	var stopped atomic.Bool
	return func() bool {
		if !stopped.CompareAndSwap(false, true) {
			return false
		}
		c.active.Add(-1)
		return true
	}
}

func TestListenerSessionReleasesCancellationOnEveryDisconnect(t *testing.T) {
	upgrader := websocket.Upgrader{}
	subscribed := make(chan struct{})
	disconnect := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade: %v", err)
			return
		}
		defer conn.Close()
		if _, _, err := conn.ReadMessage(); err != nil {
			t.Errorf("subscription: %v", err)
			return
		}
		subscribed <- struct{}{}
		<-disconnect
	}))
	defer srv.Close()
	cfg := &config.Config{}
	cfg.APIs.Timeout = 4 * time.Second
	cfg.Solana.WSURL = "ws" + strings.TrimPrefix(srv.URL, "http")
	l := NewSolanaListener(cfg)
	ctx := &listenerSessionContext{Context: context.Background(), done: make(chan struct{})}
	defer close(ctx.done)
	for i := int64(1); i <= 12; i++ {
		result := make(chan error, 1)
		go func() { result <- l.session(ctx, []string{"KOL"}, make(chan model.BuyEvent)) }()
		select {
		case <-subscribed:
		case <-time.After(10 * time.Second):
			t.Fatal("listener did not subscribe")
		}
		active := ctx.active.Load()
		disconnect <- struct{}{}
		var err error
		select {
		case err = <-result:
		case <-time.After(10 * time.Second):
			t.Fatal("listener did not finish after peer disconnect")
		}
		if err == nil {
			t.Fatal("peer disconnect returned no error")
		}
		if active != 1 {
			t.Fatalf("session %d owns %d active cancellation registrations, want 1", i, active)
		}
		if got := ctx.active.Load(); got != 0 {
			t.Fatalf("session %d retained %d cancellation registrations", i, got)
		}
	}
	if ctx.Err() != nil {
		t.Fatal("session cleanup canceled the parent")
	}
}

func TestListenerSessionCancellationClosesQuietRead(t *testing.T) {
	upgrader := websocket.Upgrader{}
	subscribed := make(chan struct{})
	peerClosed := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade: %v", err)
			return
		}
		defer conn.Close()
		if _, _, err := conn.ReadMessage(); err != nil {
			t.Errorf("subscription: %v", err)
			return
		}
		close(subscribed)
		_, _, _ = conn.ReadMessage()
		close(peerClosed)
	}))
	defer srv.Close()
	cfg := &config.Config{}
	cfg.APIs.Timeout = 4 * time.Second
	cfg.Solana.WSURL = "ws" + strings.TrimPrefix(srv.URL, "http")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- NewSolanaListener(cfg).session(ctx, []string{"KOL"}, make(chan model.BuyEvent)) }()
	select {
	case <-subscribed:
	case <-time.After(10 * time.Second):
		t.Fatal("listener did not subscribe")
	}
	select {
	case err := <-result:
		t.Fatalf("quiet live session terminated: %v", err)
	default:
	}
	cancel()
	select {
	case err := <-result:
		if err == nil {
			t.Fatal("canceled read returned no error")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("cancellation did not close active read")
	}
	select {
	case <-peerClosed:
	case <-time.After(3 * time.Second):
		t.Fatal("peer still connected after session completed")
	}
}

func TestListenerSessionMessageLimitIncludesFragments(t *testing.T) {
	for _, oversized := range []bool{false, true} {
		t.Run(fmt.Sprintf("oversized=%v", oversized), func(t *testing.T) {
			upgrader := websocket.Upgrader{WriteBufferSize: 1024}
			payload := strings.Replace(logFrame(81), `"logs":[]`, `"logs":[""]`, 1)
			size := 1 << 20
			if oversized {
				size++
			}
			payload = strings.Replace(payload, `"logs":[""]`, `"logs":["`+strings.Repeat("x", size-len(payload))+`"]`, 1)
			if len(payload) != size {
				t.Fatal("fixture size mismatch")
			}
			serverDone := make(chan struct{})
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/rpc" {
					_, _ = w.Write([]byte(strings.ReplaceAll(listenerResolveFixture(`1`), "requested-signature", logTestSignature)))
					return
				}
				conn, err := upgrader.Upgrade(w, r, nil)
				if err != nil {
					t.Errorf("upgrade: %v", err)
					return
				}
				defer conn.Close()
				defer close(serverDone)
				if _, _, err := conn.ReadMessage(); err != nil {
					t.Errorf("subscription: %v", err)
					return
				}
				if err := conn.WriteJSON(map[string]any{"jsonrpc": "2.0", "id": 1, "result": 81}); err != nil {
					t.Error(err)
					return
				}
				writer, err := conn.NextWriter(websocket.TextMessage)
				if err != nil {
					t.Errorf("message writer: %v", err)
					return
				}
				// Small writes plus the 1 KiB write buffer force continuation frames.
				for offset := 0; offset < len(payload); offset += 512 {
					end := min(offset+512, len(payload))
					if _, err := writer.Write([]byte(payload[offset:end])); err != nil {
						if !oversized {
							t.Errorf("allowed message write: %v", err)
						}
						return
					}
				}
				if err := writer.Close(); err != nil && !oversized {
					t.Errorf("allowed message close: %v", err)
				}
				_, _, _ = conn.ReadMessage()
			}))
			defer srv.Close()
			cfg := &config.Config{}
			cfg.Solana.WSURL = "ws" + strings.TrimPrefix(srv.URL, "http")
			cfg.Solana.RPCURL, cfg.APIs.Timeout = srv.URL+"/rpc", time.Second
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			out := make(chan model.BuyEvent, 1)
			result := make(chan error, 1)
			go func() { result <- NewSolanaListener(cfg).session(ctx, []string{"KOL"}, out) }()
			if oversized {
				select {
				case err := <-result:
					if !errors.Is(err, websocket.ErrReadLimit) {
						t.Fatalf("oversized fragmented message: got %v, want ErrReadLimit", err)
					}
				case <-time.After(10 * time.Second):
					cancel()
					t.Fatal("oversized fragmented message not refused")
				}
				if len(out) != 0 {
					t.Fatal("oversized message emitted an event")
				}
			} else {
				select {
				case event := <-out:
					if event.Wallet != "KOL" || event.Token != "MINT" || event.Signature != logTestSignature || event.Slot != 321 {
						t.Fatalf("allowed message event = %+v", event)
					}
				case err := <-result:
					t.Fatalf("maximum-sized legitimate message refused: %v", err)
				case <-time.After(10 * time.Second):
					t.Fatal("maximum-sized legitimate message did not resolve")
				}
				cancel()
				select {
				case <-result:
				case <-time.After(10 * time.Second):
					t.Fatal("listener did not finish after cancellation")
				}
			}
			select {
			case <-serverDone:
			case <-time.After(10 * time.Second):
				t.Fatal("fake peer retained after session completed")
			}
		})
	}
}
