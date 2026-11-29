package source

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"

	"nerau/internal/model"
)

func publicAddress(n byte) string { var p solana.PublicKey; p[0] = n; p[31] = 1; return p.String() }

func holderAccounts(program string) []any {
	var rows []any
	for n := byte(1); n <= 12; n++ {
		owner := n
		if n == 2 {
			owner = 1
		}
		rows = append(rows, map[string]any{"pubkey": publicAddress(n), "account": map[string]any{"owner": program, "data": map[string]any{"parsed": map[string]any{"type": "account", "info": map[string]any{
			"mint": testMint, "owner": publicAddress(owner + 30), "tokenAmount": map[string]any{"amount": "100", "decimals": 6},
		}}}}})
	}
	return rows
}

func holderFixture(t *testing.T, program string, mutate func([]any) []any) (*model.BubbleReport, error) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req accountInfoRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
		}
		switch req.Method {
		case "getAccountInfo":
			json.NewEncoder(w).Encode(mintEnvelope(mintInfo(), program))
		case "getProgramAccounts":
			if req.Params[0] != program {
				t.Error("wrong token program")
			}
			options := req.Params[1].(map[string]any)
			if options["withContext"] != true || options["minContextSlot"] != float64(100) || options["encoding"] != "jsonParsed" {
				t.Errorf("unsafe scan options=%v", options)
			}
			filters := options["filters"].([]any)
			want := 1
			if program == splTokenProgramID {
				want = 2
			}
			if len(filters) != want {
				t.Error("wrong Token-2022/legacy account filters")
			}
			rows := holderAccounts(program)
			if mutate != nil {
				rows = mutate(rows)
			}
			json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": map[string]any{"context": map[string]any{"slot": 101}, "value": rows}})
		default:
			t.Errorf("unexpected RPC method=%s", req.Method)
		}
	}))
	defer srv.Close()
	s := &RPCBubble{Mint: &RPCMintSecurity{api: NewAPIClient(time.Second), endpoint: srv.URL}}
	return s.Analyze(context.Background(), testMint, model.ChainSolana)
}

func TestRPCHolderScanAggregatesOwnersAndReconcilesSupply(t *testing.T) {
	for _, program := range []string{splTokenProgramID, splToken2022ProgramID} {
		r, err := holderFixture(t, program, nil)
		if err != nil {
			t.Fatal(err)
		}
		if r.Top10Pct == nil || math.Abs(*r.Top10Pct-1100.0/1200*100) > 1e-9 || r.HolderCount == nil || *r.HolderCount != 11 || r.ObservedAt.IsZero() {
			t.Fatalf("report=%+v", r)
		}
		if r.InsiderPct != nil || r.MaxClusterPct != nil || !errors.Is(r.Validate(), model.ErrUnavailable) {
			t.Fatal("ownership scan invented cluster evidence")
		}
		if r.SupplyRaw != "1200" || r.SupplyDecimals == nil || *r.SupplyDecimals != 6 || r.SupplySlot != 100 {
			t.Fatal("exact mint supply/context was not retained")
		}
	}
}

func TestRPCHolderScanRejectsIncompleteAndMalformedAccounts(t *testing.T) {
	cases := []struct {
		name   string
		mutate func([]any) []any
	}{
		{"truncated", func(r []any) []any { return r[:11] }},
		{"empty", func(r []any) []any { return nil }},
		{"duplicated", func(r []any) []any { return append(r, r[0]) }},
		{"wrong mint", func(r []any) []any { holderInfo(r[0])["mint"] = splTokenProgramID; return r }},
		{"missing amount", func(r []any) []any { delete(holderInfo(r[0])["tokenAmount"].(map[string]any), "amount"); return r }},
		{"negative amount", func(r []any) []any { holderInfo(r[0])["tokenAmount"].(map[string]any)["amount"] = "-100"; return r }},
		{"wrong decimals", func(r []any) []any { holderInfo(r[0])["tokenAmount"].(map[string]any)["decimals"] = 0; return r }},
		{"unknown owner", func(r []any) []any { holderInfo(r[0])["owner"] = "invalid"; return r }},
		{"above supply", func(r []any) []any { holderInfo(r[0])["tokenAmount"].(map[string]any)["amount"] = "1300"; return r }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r, err := holderFixture(t, splTokenProgramID, tc.mutate)
			if r == nil || r.Top10Pct != nil || r.HolderCount != nil || r.SupplyRaw != "1200" || !errors.Is(err, model.ErrUnavailable) || !errors.Is(r.Validate(), model.ErrUnavailable) {
				t.Fatalf("report=%+v error=%v", r, err)
			}
		})
	}
}

func holderInfo(row any) map[string]any {
	return row.(map[string]any)["account"].(map[string]any)["data"].(map[string]any)["parsed"].(map[string]any)["info"].(map[string]any)
}

func TestRawAmountNeverRoundsOrOverflows(t *testing.T) {
	for _, raw := range []string{"", "-1", "+1", "1.5", "1e9", "18446744073709551616", " 1"} {
		if _, err := rawAmount(raw); err == nil {
			t.Fatalf("accepted %q", raw)
		}
	}
	n, err := rawAmount("18446744073709551615")
	if err != nil || n.String() != "18446744073709551615" {
		t.Fatalf("max uint64: %v %v", n, err)
	}
}
