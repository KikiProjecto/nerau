// Package pipeline glues Modules 1 through 4 together: stream in, analysis,
// decision, execution, notification out.
package pipeline

import (
	"context"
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
	Wallets    int           `json:"wallets"`
	RedisPing  time.Duration `json:"redis_ping"`
	PostgresPing time.Duration `json:"postgres_ping"`
	Events     uint64        `json:"events"`
	Signals    uint64        `json:"signals"`
	Approved   uint64        `json:"approved"`
	Trades     uint64        `json:"trades"`
	Uptime     time.Duration `json:"uptime"`
}

// Pipeline is the running system.
type Pipeline struct {
	cfg      *config.Config
	sources  source.Set
	engine   *engine.Engine
	state    *store.Redis
	pg       *store.Postgres
	executor Executor
	notifier Notifier

	started   time.Time
	events    atomic.Uint64
	signals   atomic.Uint64
	approved  atomic.Uint64
	traded    atomic.Uint64
	walletsMu sync.RWMutex
	wallets   []string
}

// New assembles the pipeline.
func New(cfg *config.Config, set source.Set, eng *engine.Engine, state *store.Redis, pg *store.Postgres, ex Executor, n Notifier) *Pipeline {
	return &Pipeline{
		cfg: cfg, sources: set, engine: eng, state: state, pg: pg,
		executor: ex, notifier: n, started: time.Now(),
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
	slog.Info("pipeline starting", "wallets", len(wallets), "workers", p.cfg.Limits.Workers, "chain", p.cfg.Solana.Chain)

	events := make(chan model.BuyEvent, 4096)
	errs := make(chan error, 1)
	go func() { errs <- p.sources.Listener.Run(ctx, wallets, events) }()

	var wg sync.WaitGroup
	for i := 0; i < p.cfg.Limits.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p.consume(ctx, events)
		}()
	}

	select {
	case <-ctx.Done():
	case err := <-errs:
		if err != nil && ctx.Err() == nil {
			wg.Wait()
			return err
		}
	}
	wg.Wait()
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
	sig, err := p.engine.HandleBuy(ctx, ev)
	if err != nil {
		slog.Warn("handle buy", "token", ev.Token, "err", err)
		return
	}
	if sig == nil {
		return
	}
	p.signals.Add(1)

	settings := p.settings(ctx)
	minScore := settings.MinScore
	if minScore == 0 {
		minScore = p.cfg.Limits.MinScore
	}
	if sig.Score < minScore || !settings.EngineRunning {
		slog.Debug("signal rejected", "token", sig.Token, "score", sig.Score, "min", minScore, "running", settings.EngineRunning)
		return
	}
	p.approved.Add(1)

	req := model.TradeRequest{
		Chain:       sig.Chain,
		Token:       sig.Token,
		Side:        model.SideBuy,
		AmountSOL:   settings.AutoBuyAmount,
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

	if p.pg != nil {
		if err := p.pg.SaveTrade(ctx, settings.ChatID, req, *res); err != nil {
			slog.Error("persist trade", "err", err)
		}
	}
	p.notify(ctx, model.Notification{Kind: "trade", Signal: sig, Trade: res})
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
		return s
	}
	s, err := p.pg.Settings(ctx, p.cfg.TelegramChatID)
	if err != nil {
		slog.Warn("load settings", "err", err)
		return model.DefaultSettings(p.cfg.TelegramChatID)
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
		Wallets:   n,
		Events:    p.events.Load(),
		Signals:   p.signals.Load(),
		Approved:  p.approved.Load(),
		Trades:    p.traded.Load(),
		Uptime:    time.Since(p.started).Round(time.Second),
	}
	st.RedisPing, _ = p.state.Ping(ctx)
	if p.pg != nil {
		st.PostgresPing, _ = p.pg.Ping(ctx)
	}
	return st
}
