// Package pipeline glues Modules 1 through 4 together: stream in, analysis,
// decision, execution, notification out.
package pipeline

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"nerau/internal/config"
	"nerau/internal/engine"
	"nerau/internal/model"
	"nerau/internal/source"
	"nerau/internal/store"
)

// Executor is what Module 4 must satisfy. Defined here, at the consumer,
// so exec and any future EVM executor only need matching method sets.
type Executor interface {
	Buy(ctx context.Context, req model.TradeRequest) (*model.TradeResult, error)
	Sell(ctx context.Context, req model.TradeRequest) (*model.TradeResult, error)
}

// Notifier is what Module 5 must satisfy.
type Notifier interface {
	Notify(ctx context.Context, n model.Notification) error
}

// Stats is the live telemetry behind /status.
type Stats struct {
	Wallets      int           `json:"wallets"`
	RedisPing    time.Duration `json:"redis_ping"`
	PostgresPing time.Duration `json:"postgres_ping"`
	Events       uint64        `json:"events"`
	Signals      uint64        `json:"signals"`
	Approved     uint64        `json:"approved"`
	Trades       uint64        `json:"trades"`
	Uptime       time.Duration `json:"uptime"`
}

// Pipeline is the running system.
type Pipeline struct {
	cfg       *config.Config
	sources   source.Set
	engine    *engine.Engine
	state     *store.Redis
	pg        *store.Postgres
	executor  Executor
	notifier  Notifier
	positions positionStore
	balances  TokenBalanceReader

	started   time.Time
	events    atomic.Uint64
	signals   atomic.Uint64
	approved  atomic.Uint64
	traded    atomic.Uint64
	walletsMu sync.RWMutex
	wallets   []string
	// tradeMu serialises the risk check, buy and position write so two workers
	// cannot both pass the caps on the same stale position snapshot.
	tradeMu sync.Mutex
	// pnlMu guards realised PnL that Postgres rejected, keeping the daily loss
	// cap honest while the trade log is unwritable.
	pnlMu         sync.Mutex
	unsavedPnLSOL float64
}

// New assembles the pipeline.
func New(cfg *config.Config, set source.Set, eng *engine.Engine, state *store.Redis, pg *store.Postgres, ex Executor, n Notifier, balances TokenBalanceReader) *Pipeline {
	var positions positionStore = newMemPositions()
	if pg != nil {
		positions = pg
	}
	return &Pipeline{
		cfg: cfg, sources: set, engine: eng, state: state, pg: pg,
		executor: ex, notifier: n, positions: positions, balances: balances, started: time.Now(),
	}
}

// Run blocks until the context is cancelled.
func (p *Pipeline) Run(ctx context.Context) error {
	wallets, err := p.loadWallets(ctx)
	if err != nil {
		return err
	}
	p.walletsMu.Lock()
	p.wallets = wallets
	p.walletsMu.Unlock()

	reconciled, err := p.Reconcile(ctx)
	if err != nil {
		slog.Error("startup position reconciliation incomplete; review open positions", "err", err)
	} else if reconciled.Checked > 0 {
		slog.Info("startup position reconciliation", "checked", reconciled.Checked, "closed", reconciled.Closed, "adjusted", reconciled.Adjusted)
	}

	slog.Info("pipeline starting", "wallets", len(wallets), "workers", p.cfg.Limits.Workers, "chain", p.cfg.Solana.Chain)

	// The listener may stop while workers are blocked on an empty channel, so
	// the workers run on a child context that Run cancels before waiting.
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	events := make(chan model.BuyEvent, 4096)
	errs := make(chan error, 1)
	go func() { errs <- p.sources.Listener.Run(runCtx, wallets, events) }()

	var wg sync.WaitGroup
	for i := 0; i < p.cfg.Limits.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p.consume(runCtx, events)
		}()
	}
	go p.managePositions(runCtx)

	var runErr error
	select {
	case <-ctx.Done():
	case err := <-errs:
		if ctx.Err() == nil {
			if err == nil {
				err = fmt.Errorf("market listener stopped unexpectedly")
			}
			runErr = err
		}
	}
	cancel()
	wg.Wait()
	if runErr != nil {
		return runErr
	}
	return ctx.Err()
}

func (p *Pipeline) consume(ctx context.Context, events <-chan model.BuyEvent) {
	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-events:
			if !ok {
				return
			}
			p.events.Add(1)
			p.handle(ctx, ev)
		}
	}
}

// handle runs one detection all the way through the decision and execution
// path. A slow provider only blocks its own worker.
func (p *Pipeline) handle(ctx context.Context, ev model.BuyEvent) {
	settings := p.settings(ctx)
	sig, err := p.engine.HandleBuy(ctx, ev, settings)
	if err != nil {
		slog.Warn("handle buy", "token", ev.Token, "err", err)
		return
	}
	if sig == nil {
		return
	}
	p.signals.Add(1)

	minScore := settings.MinScore
	if minScore == 0 {
		minScore = p.cfg.Limits.MinScore
	}
	if sig.Score < minScore || !settings.EngineRunning {
		slog.Debug("signal rejected", "token", sig.Token, "score", sig.Score, "min", minScore, "running", settings.EngineRunning)
		return
	}
	if sig.Market == nil || sig.Market.PriceUSD <= 0 {
		slog.Warn("signal has no price; refusing to trade blind", "token", sig.Token)
		return
	}
	p.approved.Add(1)

	p.tradeMu.Lock()
	defer p.tradeMu.Unlock()

	amount := settings.AutoBuyAmount
	if amount > p.cfg.Risk.MaxPositionSOL {
		amount = p.cfg.Risk.MaxPositionSOL
	}
	open, err := p.positions.Positions(ctx, settings.ChatID)
	if err != nil {
		slog.Error("load positions before buy", "err", err)
		return
	}
	realized, err := p.positions.RealizedPnL(ctx, settings.ChatID, time.Now().UTC().Add(-24*time.Hour))
	if err != nil {
		slog.Error("load daily pnl before buy", "err", err)
		return
	}
	realized += p.unsavedPnL()
	if err := checkBuy(open, realized, amount, sig.Chain, sig.Token, p.cfg.Risk); err != nil {
		slog.Info("risk gate rejected signal", "token", sig.Token, "err", err)
		return
	}

	req := model.TradeRequest{
		Chain:       sig.Chain,
		Token:       sig.Token,
		Side:        model.SideBuy,
		AmountSOL:   amount,
		AmountToken: amount / sig.Market.PriceUSD,
		PriceUSD:    sig.Market.PriceUSD,
		SlippagePct: settings.SlippagePct,
		TipSOL:      settings.JitoTipSOL,
		Score:       sig.Score,
		Reason:      strings.Join(sig.Reasons, " | "),
	}
	res, err := p.executor.Buy(ctx, req)
	if err != nil {
		slog.Error("execution failed", "token", sig.Token, "err", err)
		p.notify(ctx, model.Notification{Kind: "error", Text: "execution failed for " + sig.Token + ": " + err.Error()})
		return
	}
	p.traded.Add(1)
	if res.PriceUSD <= 0 {
		res.PriceUSD = req.PriceUSD
	}
	if res.AmountToken <= 0 && res.PriceUSD > 0 {
		res.AmountToken = res.AmountSOL / res.PriceUSD
	}

	if p.pg != nil {
		if err := p.pg.SaveTrade(ctx, settings.ChatID, req, *res); err != nil {
			slog.Error("persist trade", "err", err)
		}
	}
	pos := model.Position{
		ChatID:        settings.ChatID,
		Chain:         sig.Chain,
		Token:         sig.Token,
		EntryPriceUSD: res.PriceUSD,
		Quantity:      res.AmountToken,
		CostSOL:       res.AmountSOL,
		PeakPriceUSD:  res.PriceUSD,
		OpenedAt:      res.At,
	}
	if sig.Security != nil && sig.Bubble != nil {
		pos.EntryHoneypot = sig.Security.Honeypot
		pos.EntryMintRevoked = sig.Security.MintRevoked
		pos.EntryFreezeRevoked = sig.Security.FreezeRevoked
		pos.EntryTop10Pct = sig.Bubble.Top10Pct
		pos.EntrySecurityKnown = true
	}
	opened, err := p.positions.OpenPosition(ctx, pos)
	if err != nil {
		slog.Error("record position after buy", "token", sig.Token, "err", err)
		p.notify(ctx, model.Notification{Kind: "error", Text: "bought " + sig.Token + " but could not record the position; selling it back: " + err.Error()})
		p.flattenUnrecorded(ctx, settings, sig, res)
	} else if !opened {
		p.notify(ctx, model.Notification{Kind: "error", Text: "bought " + sig.Token + " while a position was already open; exposure may exceed the cap"})
	}
	p.notify(ctx, model.Notification{Kind: "trade", Signal: sig, Trade: res})
}

// flattenUnrecorded sells a fill whose position row could not be written.
// Holding tokens that no exit rule can see is worse than paying a round trip.
func (p *Pipeline) flattenUnrecorded(ctx context.Context, settings model.Settings, sig *model.Signal, res *model.TradeResult) {
	req := model.TradeRequest{
		Chain:       sig.Chain,
		Token:       sig.Token,
		Side:        model.SideSell,
		AmountSOL:   res.AmountSOL,
		AmountToken: res.AmountToken,
		PriceUSD:    res.PriceUSD,
		SlippagePct: settings.SlippagePct,
		TipSOL:      settings.JitoTipSOL,
		Reason:      "unrecorded position",
	}
	sold, err := p.executor.Sell(ctx, req)
	if err != nil {
		slog.Error("flatten unrecorded position", "token", sig.Token, "err", err)
		p.notify(ctx, model.Notification{Kind: "error", Text: "could not sell unrecorded " + sig.Token + "; sell it manually: " + err.Error()})
		return
	}
	sold.PnLSOL = sold.AmountSOL - res.AmountSOL
	if p.pg != nil {
		if err := p.pg.SaveTrade(ctx, settings.ChatID, req, *sold); err != nil {
			slog.Error("persist unrecorded flatten", "token", sig.Token, "err", err)
			p.addUnsavedPnL(sold.PnLSOL)
		}
	}
	p.notify(ctx, model.Notification{Kind: "trade", Signal: sig, Trade: sold})
}

func (p *Pipeline) addUnsavedPnL(pnlSOL float64) {
	p.pnlMu.Lock()
	p.unsavedPnLSOL += pnlSOL
	p.pnlMu.Unlock()
}

func (p *Pipeline) unsavedPnL() float64 {
	p.pnlMu.Lock()
	defer p.pnlMu.Unlock()
	return p.unsavedPnLSOL
}

// loadWallets reads the tracked KOL list, falling back to the seed list in
// the environment so a fresh deployment is not idle.
func (p *Pipeline) loadWallets(ctx context.Context) ([]string, error) {
	wallets, err := p.state.Wallets(ctx)
	if err != nil {
		return nil, err
	}
	if len(wallets) == 0 && len(p.cfg.SeedWallets) > 0 {
		for _, w := range p.cfg.SeedWallets {
			if err := p.state.AddWallet(ctx, w); err != nil {
				return nil, err
			}
		}
		wallets = p.cfg.SeedWallets
	}
	return wallets, nil
}

func (p *Pipeline) settings(ctx context.Context) model.Settings {
	if p.pg == nil {
		s := model.DefaultSettings(p.cfg.TelegramChatID)
		s.AutoBuyAmount = p.cfg.Trade.AmountSOL
		s.SlippagePct = p.cfg.Trade.SlippagePct
		s.JitoTipSOL = p.cfg.Trade.TipSOL
		s.MinScore = p.cfg.Limits.MinScore
		s.MinKOLs = p.cfg.Limits.MinKOLs
		s.MaxTokenAgeMin = p.cfg.Limits.MaxTokenAgeMin
		return s
	}
	s, err := p.pg.Settings(ctx, p.cfg.TelegramChatID)
	if err != nil {
		// Fail closed: an unreadable settings row must not re-enable buying.
		slog.Error("load settings; pausing new buys", "err", err)
		s = model.DefaultSettings(p.cfg.TelegramChatID)
		s.EngineRunning = false
		return s
	}
	return s
}

func (p *Pipeline) notify(ctx context.Context, n model.Notification) {
	if p.notifier == nil {
		return
	}
	n.At = time.Now().UTC()
	if err := p.notifier.Notify(ctx, n); err != nil {
		slog.Warn("notify", "err", err)
	}
}

// Stats reports live telemetry for /status.
func (p *Pipeline) Stats(ctx context.Context) Stats {
	p.walletsMu.RLock()
	n := len(p.wallets)
	p.walletsMu.RUnlock()

	st := Stats{
		Wallets:  n,
		Events:   p.events.Load(),
		Signals:  p.signals.Load(),
		Approved: p.approved.Load(),
		Trades:   p.traded.Load(),
		Uptime:   time.Since(p.started).Round(time.Second),
	}
	st.RedisPing, _ = p.state.Ping(ctx)
	if p.pg != nil {
		st.PostgresPing, _ = p.pg.Ping(ctx)
	}
	return st
}
