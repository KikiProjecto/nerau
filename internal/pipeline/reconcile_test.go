package pipeline

import (
	"context"
	"errors"
	"testing"
	"time"

	"nerau/internal/config"
	"nerau/internal/exec"
	"nerau/internal/model"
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
