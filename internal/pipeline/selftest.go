package pipeline

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync/atomic"
	"time"

	"nerau/internal/config"
	"nerau/internal/engine"
	"nerau/internal/exec"
	"nerau/internal/model"
	"nerau/internal/source"
)

// OfflineSelfTestReport contains only the observed results of a fixed, synthetic
// scenario. Trades is the pipeline's count of successful entries.
type OfflineSelfTestReport struct {
	Events         uint64  `json:"events"`
	Signals        uint64  `json:"signals"`
	Approved       uint64  `json:"approved"`
	Trades         uint64  `json:"trades"`
	Score          int     `json:"score"`
	RealizedPnLSOL float64 `json:"realized_pnl_sol"`
	BuyRequests    int32   `json:"buy_requests"`
	SellRequests   int32   `json:"sell_requests"`
	OpenPositions  int     `json:"open_positions"`
	ExitReason     string  `json:"exit_reason"`
	ExecutionMode  string  `json:"execution_mode"`
	MissingTaxHeld bool    `json:"missing_tax_held"`
	PausedBuyHeld  bool    `json:"paused_buy_held"`
}

const (
	missingTaxMint = "synthetic-missing-tax"
	entryMint      = "synthetic-entry"
	pausedMint     = "synthetic-paused"
)

// RunOfflineSelfTest is deliberately closed to caller-supplied configuration,
// sources and executors. It uses the normal worker and position monitor loops.
func RunOfflineSelfTest(parent context.Context) (OfflineSelfTestReport, error) {
	if parent == nil {
		return OfflineSelfTestReport{}, errors.New("offline self-test requires a context")
	}
	if err := parent.Err(); err != nil {
		return OfflineSelfTestReport{}, err
	}
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()
	cfg := &config.Config{
		TelegramChatID: 7,
		Redis:          config.Redis{Addr: "unused"},
		Solana:         config.Solana{Chain: model.ChainSolana, ReconnectMinMs: 500, ReconnectMaxMs: 15000},
		APIs:           config.APIs{UseMocks: true, Timeout: 4 * time.Second},
		Trade:          config.Trade{DryRun: true, AmountSOL: 0.1, SlippagePct: 5, TipSOL: 0.005},
		Limits: config.Limits{
			Workers: 1, WindowSeconds: 60, MinKOLs: 3, MinScore: 85, MaxTokenAgeMin: 1440,
			MinLiquidityUSD: 20_000, MinVolume5mUSD: 50_000, VolumeSurgePct: 200,
			MinLPLockedPct: 80, MaxTaxPct: 5, MaxDevHoldPct: 10, MaxTop10Pct: 20,
			MaxInsiderPct: 5, MaxClusterPct: 15, MinMentions15m: 10,
		},
		Risk: config.Risk{
			MaxOpenPositions: 5, MaxExposureSOL: 0.5, MaxDailyLossSOL: 0.25, MaxPositionSOL: 0.2,
			StopLossPct: 20, TakeProfitPct: 50, TrailingStopPct: 25, MaxHoldMinutes: 30,
			MonitorSeconds: 1, StaleDataMinutes: 10,
		},
	}
	if err := cfg.Validate(); err != nil {
		return OfflineSelfTestReport{}, fmt.Errorf("invalid offline fixture: %w", err)
	}
	fixture := &offlineScenario{cancel: cancel, seen: make(map[string]bool), buys: make(map[string]map[string]time.Time)}
	set := source.Set{Listener: fixture, Market: fixture, Security: fixture, Bubble: fixture, Virality: fixture, NativePrice: fixture}
	eng := engine.New(cfg, fixture, set.Market, set.Security, set.Bubble, set.Virality)
	p := New(cfg, set, eng, fixture, nil, fixture, fixture, nil)
	p.settingsStore = fixture
	// Run joins the listener, worker and monitor even on timeout or a failed
	// assertion. Only read their unshared results after they have all returned.
	err := p.Run(ctx)
	if parent.Err() != nil {
		return OfflineSelfTestReport{}, parent.Err()
	}
	if !errors.Is(err, context.Canceled) {
		return OfflineSelfTestReport{}, fmt.Errorf("offline pipeline stopped before exit: %v", err)
	}
	return fixture.report(p)
}

// One worker owns detection and signal history. The independent monitor sees
// only the two atomic phase transitions and writes the exit notification.
type offlineScenario struct {
	cancel                              context.CancelFunc
	seen                                map[string]bool
	buys                                map[string]map[string]time.Time
	signals                             []model.Signal
	paused, drained, unexpected         atomic.Bool
	buyRequests, sellRequests           atomic.Int32
	quotes, notifications               atomic.Int32
	market, security, holders, virality atomic.Int32
	listenerStopped                     atomic.Bool
	entry, exit                         model.Notification
}

func (*offlineScenario) Wallets(context.Context) ([]string, error) {
	return []string{"synthetic-A", "synthetic-B", "synthetic-C"}, nil
}
func (*offlineScenario) AddWallet(context.Context, string) error     { return model.ErrUnavailable }
func (*offlineScenario) Ping(context.Context) (time.Duration, error) { return 0, nil }

func (f *offlineScenario) Settings(ctx context.Context, chatID int64) (model.Settings, error) {
	return f.LookupSettings(ctx, chatID)
}

func (f *offlineScenario) LookupSettings(_ context.Context, chatID int64) (model.Settings, error) {
	s := model.DefaultSettings(chatID)
	s.EngineRunning = !f.paused.Load()
	return s, nil
}

func (f *offlineScenario) Run(ctx context.Context, wallets []string, out chan<- model.BuyEvent) error {
	defer f.listenerStopped.Store(true)
	var ev model.BuyEvent
	for _, mint := range []string{missingTaxMint, entryMint, pausedMint} {
		for _, wallet := range wallets {
			ev = model.BuyEvent{Chain: model.ChainSolana, Wallet: wallet, Token: mint,
				Signature: mint + "-" + wallet, Slot: ev.Slot + 1, At: time.Now().UTC()}
			select {
			case out <- ev:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
	// A final duplicate reaches RecordBuy only after the single worker has
	// finished handling the paused candidate. It must produce no fourth signal.
	select {
	case out <- ev:
	case <-ctx.Done():
		return ctx.Err()
	}
	<-ctx.Done()
	return ctx.Err()
}

func (f *offlineScenario) RecordBuy(_ context.Context, ev model.BuyEvent) (bool, error) {
	if f.seen[ev.Signature] {
		f.drained.Store(true)
		return false, nil
	}
	f.seen[ev.Signature] = true
	if f.buys[ev.Token] == nil {
		f.buys[ev.Token] = make(map[string]time.Time)
	}
	f.buys[ev.Token][ev.Wallet] = ev.At
	return true, nil
}

func (f *offlineScenario) KOLCount(_ context.Context, token string, window time.Duration, now time.Time) (int64, error) {
	var count int64
	for _, at := range f.buys[token] {
		if !at.Before(now.Add(-window)) && !at.After(now) {
			count++
		}
	}
	return count, nil
}

func (f *offlineScenario) CacheSignal(_ context.Context, sig model.Signal) error {
	f.signals = append(f.signals, sig)
	return nil
}

func (f *offlineScenario) Metrics(_ context.Context, token string, chain model.Chain) (*model.MarketMetrics, error) {
	f.market.Add(1)
	price := 1.0
	if token == entryMint && f.drained.Load() {
		price = 2
	}
	now := time.Now().UTC()
	return &model.MarketMetrics{Token: token, Chain: chain, Source: "synthetic", ObservedAt: now,
		CreatedAt: now.Add(-5 * time.Minute), LiquidityUSD: 100_000, Volume5mUSD: 300_000,
		PrevVolumeUSD: model.Ptr(100_000.0), PriceUSD: price}, nil
}

func (f *offlineScenario) Check(ctx context.Context, token string, _ model.Chain) (*model.SecurityReport, error) {
	f.security.Add(1)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s := &model.SecurityReport{
		MintRevoked: model.Ptr(true), FreezeRevoked: model.Ptr(true), Honeypot: model.Ptr(false),
		BuyTaxPct: model.Ptr(0.0), SellTaxPct: model.Ptr(0.0), LPLockedPct: model.Ptr(95.0), DevHoldPct: model.Ptr(2.0),
	}
	if token == missingTaxMint {
		s.SellTaxPct = nil
	}
	return s, nil
}

func (f *offlineScenario) Analyze(ctx context.Context, _ string, _ model.Chain) (*model.BubbleReport, error) {
	f.holders.Add(1)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &model.BubbleReport{Top10Pct: model.Ptr(10.0), InsiderPct: model.Ptr(2.0), MaxClusterPct: model.Ptr(5.0),
		HolderCount: model.Ptr(1000), ObservedAt: time.Now().UTC()}, nil
}

func (f *offlineScenario) Signal(ctx context.Context, _ string, _ model.Chain) (*model.ViralityReport, error) {
	f.virality.Add(1)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &model.ViralityReport{Mentions15m: model.Ptr(20), DexPaid: model.Ptr(true)}, nil
}

func (f *offlineScenario) SOLUSD(ctx context.Context) (*model.NativePrice, error) {
	f.quotes.Add(1)
	return (source.MockNativePrice{}).SOLUSD(ctx)
}

func (f *offlineScenario) Buy(ctx context.Context, req model.TradeRequest) (*model.TradeResult, error) {
	f.buyRequests.Add(1)
	return (exec.MockExecutor{}).Buy(ctx, req)
}

func (f *offlineScenario) Sell(ctx context.Context, req model.TradeRequest) (*model.TradeResult, error) {
	f.sellRequests.Add(1)
	return (exec.MockExecutor{}).Sell(ctx, req)
}

func (f *offlineScenario) Notify(_ context.Context, n model.Notification) error {
	f.notifications.Add(1)
	switch n.Kind {
	case "trade":
		f.entry = n
		f.paused.Store(true)
	case "exit":
		f.exit = n
		f.cancel()
	default:
		f.unexpected.Store(true)
		f.cancel()
	}
	return nil
}

func (f *offlineScenario) report(p *Pipeline) (OfflineSelfTestReport, error) {
	var report OfflineSelfTestReport
	ctx := context.Background()
	open, err := p.positions.Positions(ctx, p.cfg.TelegramChatID)
	realized, realizedErr := p.positions.RealizedPnL(ctx, p.cfg.TelegramChatID, time.Time{})
	if err != nil || len(open) != 0 || realizedErr != nil || !model.Finite(realized) || math.Abs(realized-0.1) > 1e-12 ||
		p.liveExecution || p.ledger != nil || p.pg != nil || p.balances != nil || p.hasUnresolved() || p.buyAccountingFailed.Load() {
		return report, errors.New("offline position isolation or closure failed")
	}
	stats := p.Stats(ctx)
	if !f.listenerStopped.Load() || len(p.exiting) != 0 || !stats.Simulated || stats.PendingExits != 0 || stats.RecordedBuys != 1 || stats.RecordedExits != 1 || f.quotes.Load() != 2 || f.notifications.Load() != 2 {
		return report, errors.New("offline lifecycle, quote or accounting milestones incomplete")
	}
	// The monitor can check the open position before the final duplicate is
	// consumed on a slow machine. Each such tick adds three reads and no trade.
	if reads := f.market.Load(); reads < 4 || f.security.Load() != reads || f.holders.Load() != reads || f.virality.Load() != 3 {
		return report, errors.New("offline provider calls differ from the expected analysis and monitor passes")
	}
	if stats.Wallets != 3 || stats.Events != 10 || len(f.seen) != 9 || !f.drained.Load() || stats.Signals != 3 || len(f.signals) != 3 || stats.Approved != 1 || stats.Trades != 1 || f.buyRequests.Load() != 1 || f.sellRequests.Load() != 1 || f.unexpected.Load() {
		return report, errors.New("offline detection or execution counts differ from the fixture")
	}
	rejected, approved, paused := f.signals[0], f.signals[1], f.signals[2]
	if rejected.Token != missingTaxMint || rejected.Approved || rejected.Score != 0 || rejected.Security == nil || rejected.Security.SellTaxPct != nil || len(rejected.Checks) != 5 || rejected.Checks[2].Status != "unavailable" {
		return report, errors.New("missing tax evidence did not produce a refusal")
	}
	if approved.Token != entryMint || !approved.Approved || approved.Score != 100 || approved.KOLCount != 3 || !f.paused.Load() || paused.Token != pausedMint || !paused.Approved || paused.Score != 100 {
		return report, errors.New("offline approval or pause check failed")
	}
	buy, sell := f.entry.Trade, f.exit.Trade
	if buy == nil || !buy.Simulated || buy.Verified || buy.Token != entryMint || buy.Side != model.SideBuy || buy.AmountSOL != 0.1 || buy.AmountToken != 15 || !buy.USDValuationKnown() {
		return report, errors.New("offline entry accounting failed")
	}
	if sell == nil || !sell.Simulated || sell.Verified || sell.Token != entryMint || sell.Side != model.SideSell || sell.AmountToken != 15 || sell.AmountSOL != 0.2 || sell.PnLSOL != 0.1 || !sell.USDValuationKnown() || f.exit.Text != "take profit" || f.exit.Position == nil || !f.exit.Position.EntrySecurityKnown {
		return report, errors.New("offline exit accounting failed")
	}
	return OfflineSelfTestReport{Events: stats.Events, Signals: stats.Signals, Approved: stats.Approved,
		Trades: stats.Trades, Score: approved.Score, RealizedPnLSOL: realized, BuyRequests: f.buyRequests.Load(), SellRequests: f.sellRequests.Load(),
		OpenPositions: len(open), ExitReason: f.exit.Text, ExecutionMode: "simulated", MissingTaxHeld: true, PausedBuyHeld: true}, nil
}
