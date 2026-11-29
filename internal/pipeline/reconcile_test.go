package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"

	"nerau/internal/config"
	"nerau/internal/exec"
	"nerau/internal/model"
	"nerau/internal/source"
	"nerau/internal/store"
)

type fakeBalances struct {
	balances map[string]exec.TokenBalance
	errs     map[string]error
}

func (f fakeBalances) Balance(_ context.Context, mint string) (exec.TokenBalance, error) {
	if err := f.errs[mint]; err != nil {
		return exec.TokenBalance{}, err
	}
	return f.balances[mint], nil
}

func reconcilePipeline(t *testing.T, balances TokenBalanceReader, store positionStore) *Pipeline {
	t.Helper()
	return &Pipeline{
		cfg:       &config.Config{TelegramChatID: 7},
		positions: store,
		balances:  balances,
	}
}

func openTestPosition(t *testing.T, store positionStore, token string, quantity float64) model.Position {
	t.Helper()
	pos := model.Position{
		ChatID: 7, Chain: model.ChainSolana, Token: token,
		EntryPriceUSD: 0.001, Quantity: quantity, CostSOL: 0.1,
		PeakPriceUSD: 0.001, OpenedAt: time.Now().UTC(),
	}
	ok, err := store.OpenPosition(context.Background(), pos)
	if err != nil || !ok {
		t.Fatalf("open position: ok=%v err=%v", ok, err)
	}
	positions, err := store.Positions(context.Background(), 7)
	if err != nil || len(positions) != 1 {
		t.Fatalf("load positions: %v %v", positions, err)
	}
	return positions[0]
}

func TestReconcileAdjustsQuantityToOnchainBalance(t *testing.T) {
	store := newMemPositions()
	openTestPosition(t, store, "mint-a", 1000)
	pipe := reconcilePipeline(t, fakeBalances{balances: map[string]exec.TokenBalance{
		"mint-a": {Raw: 500, Decimals: 0, UIAmount: 500},
	}}, store)

	result, err := pipe.Reconcile(context.Background())
	if err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	if result.Checked != 1 || result.Adjusted != 1 || result.Closed != 0 {
		t.Fatalf("result = %+v, want one adjusted", result)
	}
	positions, _ := store.Positions(context.Background(), 7)
	if len(positions) != 1 || positions[0].Quantity != 500 {
		t.Fatalf("positions = %+v, want quantity 500", positions)
	}
}

func TestReconcileLeavesMatchingQuantityUntouched(t *testing.T) {
	store := newMemPositions()
	openTestPosition(t, store, "mint-a", 1000)
	pipe := reconcilePipeline(t, fakeBalances{balances: map[string]exec.TokenBalance{
		"mint-a": {Raw: 1000, Decimals: 0, UIAmount: 1000},
	}}, store)

	result, err := pipe.Reconcile(context.Background())
	if err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	if result != (ReconcileResult{Checked: 1}) {
		t.Fatalf("result = %+v, want only checked", result)
	}
}

func TestReconcileClosesMissingBalanceWithoutPnL(t *testing.T) {
	store := newMemPositions()
	openTestPosition(t, store, "mint-a", 1000)
	pipe := reconcilePipeline(t, fakeBalances{balances: map[string]exec.TokenBalance{
		"mint-a": {Raw: 0},
	}}, store)

	result, err := pipe.Reconcile(context.Background())
	if err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	if result.Checked != 1 || result.Closed != 1 {
		t.Fatalf("result = %+v, want one closed", result)
	}
	positions, _ := store.Positions(context.Background(), 7)
	if len(positions) != 0 {
		t.Fatalf("positions = %+v, want ledger row removed", positions)
	}
	pnl, err := store.RealizedPnL(context.Background(), 7, time.Now().Add(-time.Hour))
	if err != nil || pnl != 0 {
		t.Fatalf("realized pnl = %v, %v; want zero and no fabricated loss", pnl, err)
	}
}

func TestReconcileKeepsLedgerOnRPCError(t *testing.T) {
	store := newMemPositions()
	openTestPosition(t, store, "mint-a", 1000)
	readErr := errors.New("rpc unavailable")
	pipe := reconcilePipeline(t, fakeBalances{
		balances: map[string]exec.TokenBalance{},
		errs:     map[string]error{"mint-a": readErr},
	}, store)

	result, err := pipe.Reconcile(context.Background())
	if !errors.Is(err, readErr) {
		t.Fatalf("err = %v, want wrapped rpc error", err)
	}
	if result.Checked != 1 || result.Closed != 0 || result.Adjusted != 0 {
		t.Fatalf("result = %+v, want untouched ledger", result)
	}
	positions, _ := store.Positions(context.Background(), 7)
	if len(positions) != 1 {
		t.Fatalf("positions = %+v, want entry kept", positions)
	}
}

func TestReconcileKeepsLedgerOnInconsistentRPCBalance(t *testing.T) {
	mint := solana.PublicKey{2}.String()
	ledger := &reconcileMutationProbe{memPositions: newMemPositions()}
	before := openTestPosition(t, ledger, mint, 17)
	reader, assertCalls := reconcileRPCFixture(t, mint, `{"amount":"1500000","decimals":6,"uiAmountString":"1500"}`)
	result, err := reconcilePipeline(t, reader, ledger).Reconcile(context.Background())
	if err == nil || !strings.Contains(err.Error(), "display amount disagrees with raw amount and decimals") || result != (ReconcileResult{Checked: 1}) {
		t.Fatalf("Reconcile = %+v, %v; want exact disagreement and no mutation", result, err)
	}
	assertCalls()
	assertReconcileUnchanged(t, ledger, before)
}

type reconcileMutationProbe struct {
	*memPositions
	quantityWrites, closes int
}

func (s *reconcileMutationProbe) UpdatePositionQuantity(ctx context.Context, id int64, quantity float64) error {
	s.quantityWrites++
	return s.memPositions.UpdatePositionQuantity(ctx, id, quantity)
}

func (s *reconcileMutationProbe) ClosePosition(ctx context.Context, id int64, pnl float64, at time.Time) error {
	s.closes++
	return s.memPositions.ClosePosition(ctx, id, pnl, at)
}

func assertReconcileUnchanged(t *testing.T, ledger *reconcileMutationProbe, before model.Position) {
	t.Helper()
	positions, err := ledger.Positions(context.Background(), 7)
	if err != nil || len(positions) != 1 || positions[0] != before || ledger.quantityWrites != 0 || ledger.closes != 0 {
		t.Fatalf("positions = %+v, %v; writes=%d closes=%d; want unchanged original %+v", positions, err, ledger.quantityWrites, ledger.closes, before)
	}
}

func reconcileRPCFixture(t *testing.T, mint, value string) (*exec.BalanceReader, func()) {
	t.Helper()
	wallet := solana.PublicKey{1}
	ata, _, err := solana.FindAssociatedTokenAddressWithProgram(wallet, solana.MustPublicKeyFromBase58(mint), solana.TokenProgramID)
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var methods []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var call struct {
			ID     json.RawMessage   `json:"id"`
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&call); err != nil {
			t.Errorf("decode RPC call: %v", err)
			http.Error(w, "invalid fixture request", http.StatusBadRequest)
			return
		}
		mu.Lock()
		methods = append(methods, call.Method)
		mu.Unlock()
		var address string
		if len(call.Params) == 0 || json.Unmarshal(call.Params[0], &address) != nil {
			t.Error("RPC request lacks an address")
			http.Error(w, "missing address", http.StatusBadRequest)
			return
		}
		var result string
		switch call.Method {
		case "getAccountInfo":
			if address != mint {
				t.Errorf("account request = %q, want mint %q", address, mint)
			}
			result = fmt.Sprintf(`{"context":{"slot":1},"value":{"data":["","base64"],"executable":false,"lamports":1,"owner":"%s","rentEpoch":0,"space":82}}`, solana.TokenProgramID)
		case "getTokenAccountBalance":
			if address != ata.String() {
				t.Errorf("balance request = %q, want derived ATA %q", address, ata)
			}
			var opts struct{ Commitment string }
			if len(call.Params) != 2 || json.Unmarshal(call.Params[1], &opts) != nil || opts.Commitment != "confirmed" {
				t.Errorf("balance commitment = %s, want confirmed", call.Params)
			}
			result = fmt.Sprintf(`{"context":{"slot":1},"value":%s}`, value)
		default:
			t.Errorf("unexpected RPC method %q", call.Method)
			http.Error(w, "unexpected method", http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(struct {
			Version string          `json:"jsonrpc"`
			ID      json.RawMessage `json:"id"`
			Result  json.RawMessage `json:"result"`
		}{"2.0", call.ID, json.RawMessage(result)})
	}))
	t.Cleanup(srv.Close)
	reader, err := exec.NewBalanceReader(srv.URL, wallet.String())
	if err != nil {
		t.Fatal(err)
	}
	return reader, func() {
		t.Helper()
		mu.Lock()
		defer mu.Unlock()
		if want := []string{"getAccountInfo", "getTokenAccountBalance"}; !reflect.DeepEqual(methods, want) {
			t.Fatalf("RPC methods = %v, want exactly %v", methods, want)
		}
	}
}

func TestLivePipelineRunRefusesInconsistentRealRPCBeforeListener(t *testing.T) {
	for _, tc := range []struct{ name, value, reason string }{
		{"disagreement", `{"amount":"1500000","decimals":6,"uiAmountString":"1500"}`, "display amount disagrees"},
		{"missing decimals", `{"amount":"1","uiAmountString":"1"}`, "missing decimals"},
		{"null decimals", `{"amount":"0","decimals":null,"uiAmountString":"0"}`, "missing decimals"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mint := solana.PublicKey{2}.String()
			ledger := &reconcileMutationProbe{memPositions: newMemPositions()}
			before := openTestPosition(t, ledger, mint, 17)
			reader, assertCalls := reconcileRPCFixture(t, mint, tc.value)
			listener := &countingListener{}
			cfg := liveStartupConfig()
			cfg.TelegramChatID = 7
			p := New(cfg, source.Set{Listener: listener}, nil, nil, &store.Postgres{}, nil, nil, reader)
			// This wrapper supplies an in-memory oracle past the concrete memory-store
			// startup check. It proves ordering, not Postgres persistence.
			p.positions = ledger
			err := p.Run(context.Background())
			if err == nil || !strings.Contains(err.Error(), "startup reconciliation") || !strings.Contains(err.Error(), tc.reason) {
				t.Fatalf("Run = %v, want startup reconciliation refusal for %q", err, tc.reason)
			}
			if got := listener.calls.Load(); got != 0 {
				t.Fatalf("listener started %d times after rejected RPC evidence", got)
			}
			assertCalls()
			assertReconcileUnchanged(t, ledger, before)
		})
	}
}

func TestReconcileConsistentRealRPCAppliesExpectedMutation(t *testing.T) {
	for _, tc := range []struct {
		name, value    string
		want           ReconcileResult
		writes, closes int
		remaining      int
		quantity       float64
	}{
		{"adjust", `{"amount":"1500000","decimals":6,"uiAmountString":"1.5"}`, ReconcileResult{Checked: 1, Adjusted: 1}, 1, 0, 1, 1.5},
		{"matching", `{"amount":"17000000","decimals":6,"uiAmountString":"17"}`, ReconcileResult{Checked: 1}, 0, 0, 1, 17},
		{"explicit zero decimals", `{"amount":"17","decimals":0,"uiAmountString":"17"}`, ReconcileResult{Checked: 1}, 0, 0, 1, 17},
		{"empty balance", `{"amount":"0","decimals":6,"uiAmountString":"0"}`, ReconcileResult{Checked: 1, Closed: 1}, 0, 1, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mint := solana.PublicKey{2}.String()
			ledger := &reconcileMutationProbe{memPositions: newMemPositions()}
			openTestPosition(t, ledger, mint, 17)
			reader, assertCalls := reconcileRPCFixture(t, mint, tc.value)
			got, err := reconcilePipeline(t, reader, ledger).Reconcile(context.Background())
			if err != nil || got != tc.want || ledger.quantityWrites != tc.writes || ledger.closes != tc.closes {
				t.Fatalf("Reconcile = %+v, %v; writes=%d closes=%d; want %+v writes=%d closes=%d", got, err, ledger.quantityWrites, ledger.closes, tc.want, tc.writes, tc.closes)
			}
			positions, err := ledger.Positions(context.Background(), 7)
			if err != nil || len(positions) != tc.remaining || (len(positions) == 1 && positions[0].Quantity != tc.quantity) {
				t.Fatalf("positions = %+v, %v; want count=%d quantity=%g", positions, err, tc.remaining, tc.quantity)
			}
			assertCalls()
		})
	}
}
