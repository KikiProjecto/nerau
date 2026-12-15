package pipeline

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"nerau/internal/config"
	"nerau/internal/engine"
	"nerau/internal/model"
	"nerau/internal/source"
)

func TestSocketlessHarnessApprovedSyntheticLifecycle(t *testing.T) {
	effects := &harnessEffects{}
	transport := http.DefaultTransport
	http.DefaultTransport = effects
	t.Cleanup(func() { http.DefaultTransport = transport })
	synctest.Test(t, func(t *testing.T) {
		got, err := RunOfflineSelfTest(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		want := OfflineSelfTestReport{Events: 10, Signals: 3, Approved: 1, Trades: 1, Score: 100,
			RealizedPnLSOL: 0.1, BuyRequests: 1, SellRequests: 1, OpenPositions: 0,
			ExitReason: "take profit", ExecutionMode: "simulated", MissingTaxHeld: true, PausedBuyHeld: true}
		if got != want {
			t.Fatalf("unexpected synthetic trace: %+v", got)
		}
	})
	if calls := effects.http.Load(); calls != 0 {
		t.Fatalf("attempted %d outbound HTTP requests", calls)
	}
	t.Log("SYNTHETIC_SOCKETLESS_PIPELINE_APPROVAL events=10 signals=3 duplicate=1 missing_tax_held=1 paused_buy_held=1 buy=1 sell=1 recorded_entries=1 recorded_exits=1 notify=2 native_quote=2 default_http=0 joined=true")
}

func TestSocketlessHarnessRefusalHasZeroSideEffects(t *testing.T) {
	cfg := &config.Config{
		Limits: config.Limits{Workers: 1, MinKOLs: 3, WindowSeconds: 60, MinScore: 85, MaxTokenAgeMin: 1440},
		Risk:   config.Risk{MonitorSeconds: 1}, TelegramChatID: 7,
	}
	cfg.Solana.Chain = model.ChainSolana
	at := time.Now().UTC().Truncate(time.Millisecond)
	wallets := []string{"synthetic-wallet-1", "synthetic-wallet-2", "synthetic-wallet-3"}
	events := make([]model.BuyEvent, 0, 4)
	for index, wallet := range wallets {
		events = append(events, model.BuyEvent{Wallet: wallet, Token: "synthetic-mint", Chain: model.ChainSolana, Signature: wallet + "-event", Slot: uint64(index + 1), At: at})
	}
	events = append(events, events[2])
	state := &harnessHotState{seen: make(map[string]bool), buys: make(map[string]map[string]time.Time), recorded: make(chan model.BuyEvent)}
	listener := &harnessListener{events: events, recorded: state.recorded, delivered: make(chan struct{}), stopped: make(chan struct{}), release: make(chan struct{}), finished: make(chan struct{})}
	pillars, effects := &harnessUnavailablePillars{}, &harnessEffects{}
	transport := http.DefaultTransport
	http.DefaultTransport = effects
	t.Cleanup(func() { http.DefaultTransport = transport })
	set := source.Set{Listener: listener, Market: pillars, Security: pillars, Bubble: pillars, Virality: pillars, NativePrice: effects}
	eng := engine.New(cfg, state, pillars, pillars, pillars, pillars)
	pipeline := New(cfg, set, eng, nil, nil, effects, effects, nil)
	if pipeline.liveExecution || pipeline.ledger != nil || pipeline.pg != nil || pipeline.balances != nil || pipeline.settingsStore != nil {
		t.Fatal("refusal harness escaped simulation isolation")
	}
	memory, ok := pipeline.positions.(*memPositions)
	if !ok {
		t.Fatal("constructor did not select in-memory positions")
	}
	positions := &harnessPositions{memPositions: memory, entered: make(chan struct{}), stopped: make(chan struct{}), release: make(chan struct{}), finished: make(chan struct{})}
	pipeline.positions, pipeline.state = positions, harnessWallets{wallets: wallets}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	joined := make(chan struct{})
	var releaseListener, releaseMonitor sync.Once
	go func() { defer close(joined); done <- pipeline.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		releaseListener.Do(func() { close(listener.release) })
		releaseMonitor.Do(func() { close(positions.release) })
		lifecycleWait(t, joined)
	})
	lifecycleWait(t, listener.delivered)
	lifecycleWait(t, positions.entered)
	cancel()
	lifecycleWait(t, listener.stopped)
	lifecycleWait(t, positions.stopped)
	select {
	case err := <-done:
		t.Fatalf("Run returned before fixture resources were released: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	releaseListener.Do(func() { close(listener.release) })
	releaseMonitor.Do(func() { close(positions.release) })
	lifecycleWait(t, joined)
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("Run lost cancellation: %v", err)
	}
	lifecycleWait(t, listener.finished)
	lifecycleWait(t, positions.finished)
	stats := pipeline.Stats(context.Background())
	if stats.Events != 4 || stats.Signals != 1 || stats.Approved != 0 || stats.Trades != 0 || stats.Wallets != 3 {
		t.Fatalf("unexpected refusal counters: %+v", stats)
	}
	if !reflect.DeepEqual(state.events, events) || !reflect.DeepEqual(state.counts, []int64{1, 2, 3}) || len(state.seen) != 3 || len(state.cached) != 1 {
		t.Fatal("event identity, confluence, or exact-duplicate suppression changed")
	}
	signal := state.cached[0]
	if signal.Token != events[0].Token || signal.Chain != model.ChainSolana || signal.KOLCount != 3 || signal.Approved || signal.Score != 0 || signal.Market != nil || signal.Security != nil || signal.Bubble != nil || signal.Virality != nil || signal.Advice != nil || signal.DetectedAt.Before(at) || signal.DecidedAt.Before(signal.DetectedAt) {
		t.Fatalf("unavailable observations became an approved/fabricated signal: %+v", signal)
	}
	unavailable := make(map[string]bool)
	for _, check := range signal.Checks {
		if check.Status == "unavailable" {
			unavailable[check.Name] = true
		}
	}
	if !reflect.DeepEqual(unavailable, map[string]bool{"market": true, "security": true, "holders": true, "virality": true}) || pillars.market.Load() != 1 || pillars.security.Load() != 1 || pillars.holders.Load() != 1 || pillars.virality.Load() != 1 {
		t.Fatal("four unavailable pillars did not each run exactly once")
	}
	if effects.buy.Load() != 0 || effects.sell.Load() != 0 || effects.notify.Load() != 0 || effects.native.Load() != 0 || effects.http.Load() != 0 || positions.writes.Load() != 0 || len(memory.open) != 0 || len(memory.closed) != 0 || pipeline.unsavedPnL() != 0 || pipeline.buyAccountingFailed.Load() || len(pipeline.soldPositions) != 0 || pipeline.hasUnresolved() {
		t.Fatal("rejected signal caused execution, accounting, notification, or outbound effects")
	}
	t.Log("SYNTHETIC_SOCKETLESS_PIPELINE_REJECTION events=4 signals=1 approved=0 trades=0 cached_rejected=1 pillar_calls=1,1,1,1 buy=0 sell=0 position_writes=0 notify=0 native_quote=0 default_http=0 joined=true")
}
