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

// Executor is the Solana execution contract, defined at the consumer.
type Executor interface {
	Buy(ctx context.Context, req model.TradeRequest) (*model.TradeResult, error)
	Sell(ctx context.Context, req model.TradeRequest) (*model.TradeResult, error)
}

// Notifier is what Module 5 must satisfy.
type Notifier interface {
	Notify(ctx context.Context, n model.Notification) error
}

// tradeLedger records verified fills independently of the open-position store.
type tradeLedger interface {
	SaveTrade(ctx context.Context, chatID int64, req model.TradeRequest, res model.TradeResult) error
}

type walletState interface {
	Wallets(context.Context) ([]string, error)
	AddWallet(context.Context, string) error
	Ping(context.Context) (time.Duration, error)
}

type settingsReader interface {
	Settings(context.Context, int64) (model.Settings, error)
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
	cfg           *config.Config
	sources       source.Set
	engine        *engine.Engine
	state         walletState
	pg            *store.Postgres
	settingsStore settingsReader
	now           func() time.Time
	executor      Executor
	notifier      Notifier
	positions     positionStore
	balances      TokenBalanceReader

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
	exitMu  sync.Mutex
	// A verified buy whose trade write failed requires accounting recovery.
	// Protected by tradeMu; never auto-cleared during this pipeline's lifetime.
	// Keep separate from unresolved so known holdings can still be exited.
	buyAccountingFailed bool
	// A filled sell must not be submitted again if the ledger close fails.
	soldPositions map[int64]bool
	// Only the position monitor accesses this once-per-position alert state.
	basisAlerted map[int64]bool
	// Unknown submission outcomes stop new buys and repeated sells of that
	// token until reconciled. Durable recovery is still required across crashes.
	unresolved sync.Map
	// pnlMu guards realised PnL that Postgres rejected, keeping the daily loss
	// cap honest while the trade log is unwritable.
	pnlMu         sync.Mutex
	unsavedPnLSOL float64
	// Simulations never share persistent trade or position accounting.
	ledger        tradeLedger
	liveExecution bool
}

// New assembles the pipeline.
func New(cfg *config.Config, set source.Set, eng *engine.Engine, state *store.Redis, pg *store.Postgres, ex Executor, n Notifier, balances TokenBalanceReader) *Pipeline {
	var positions positionStore = newMemPositions()
	live := cfg.Trade.Enabled && !cfg.Trade.DryRun
	var ledger tradeLedger
	if pg != nil && live {
		positions = pg
		ledger = pg
	}
	if !live {
		balances = nil
	}
	var wallets walletState
	if state != nil {
		wallets = state
	}
	var settings settingsReader
	if pg != nil {
		settings = pg
	}
	return &Pipeline{
		cfg: cfg, sources: set, engine: eng, state: wallets, pg: pg, settingsStore: settings,
		executor: ex, notifier: n, positions: positions, balances: balances, started: time.Now(),
		ledger: ledger, liveExecution: live,
	}
}

// Run blocks until the context is cancelled.
func (p *Pipeline) Run(ctx context.Context) error {
	if p.liveExecution {
		if err := p.validateLiveStartup(); err != nil {
			return err
		}
	}
	if p.pg != nil && !p.liveExecution {
		if err := ensureSimulationLedgerEmpty(ctx, p.pg, p.cfg.TelegramChatID); err != nil {
			return err
		}
	}
	var wallets []string
	if !p.liveExecution {
		var err error
		wallets, err = p.loadWallets(ctx)
		if err != nil {
			return err
		}
		p.walletsMu.Lock()
		p.wallets = wallets
		p.walletsMu.Unlock()
	}

	reconciled, err := p.Reconcile(ctx)
	if err != nil {
		if p.liveExecution {
			return fmt.Errorf("live startup reconciliation failed; refusing to start listener: %w", err)
		}
		slog.Error("startup position reconciliation incomplete; review open positions", "err", err)
	} else if reconciled.Checked > 0 {
		slog.Info("startup position reconciliation", "checked", reconciled.Checked, "closed", reconciled.Closed, "adjusted", reconciled.Adjusted)
	}
	if p.liveExecution {
		wallets, err = p.loadWallets(ctx)
		if err != nil {
			return err
		}
		p.walletsMu.Lock()
		p.wallets = wallets
		p.walletsMu.Unlock()
	}

	slog.Info("pipeline starting", "wallets", len(wallets), "workers", p.cfg.Limits.Workers, "chain", p.cfg.Solana.Chain)

	// The listener may stop while workers are blocked on an empty channel, so
	// the workers run on a child context that Run cancels before waiting.
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	events := make(chan model.BuyEvent, 4096)
	errs := make(chan error, 1)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		errs <- p.sources.Listener.Run(runCtx, wallets, events)
	}()
	for i := 0; i < p.cfg.Limits.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p.consume(runCtx, events)
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		p.managePositions(runCtx)
	}()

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

func (p *Pipeline) validateLiveStartup() error {
	if p.cfg == nil || !p.cfg.Postgres.Enabled || strings.TrimSpace(p.cfg.Postgres.DSN) == "" {
		return fmt.Errorf("live mode requires POSTGRES_ENABLED=true and a configured POSTGRES_DSN")
	}
	if p.pg == nil || p.ledger == nil || p.ledger != p.pg || p.positions == nil {
		return fmt.Errorf("live mode requires durable position and trade storage")
	}
	if _, inMemory := p.positions.(*memPositions); inMemory {
		return fmt.Errorf("live mode refuses in-memory position storage")
	}
	if p.balances == nil {
		return fmt.Errorf("live mode requires an on-chain balance reader for startup reconciliation")
	}
	return nil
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
	if !sig.Approved || sig.Score < minScore || !settings.EngineRunning {
		slog.Debug("signal rejected", "token", sig.Token, "score", sig.Score, "min", minScore, "running", settings.EngineRunning)
		return
	}
	if sig.Market == nil || !model.Finite(sig.Market.PriceUSD) || sig.Market.PriceUSD <= 0 {
		slog.Warn("signal has no price; refusing to trade blind", "token", sig.Token)
		return
	}
	p.executeBuy(ctx, sig)
}

// executeBuy serialises an approved signal's risk, execution and accounting.
func (p *Pipeline) executeBuy(ctx context.Context, sig *model.Signal) {
	if ctx.Err() != nil {
		return
	}
	p.tradeMu.Lock()
	defer p.tradeMu.Unlock()
	if ctx.Err() != nil {
		return
	}
	settings := p.settings(ctx)
	if err := p.validateBuyAdmission(settings, sig, p.currentTime()); err != nil {
		slog.Info("final buy admission rejected", "err", err)
		return
	}
	if p.buyAccountingFailed {
		slog.Warn("buy accounting requires reconciliation; refusing new buy", "token", sig.Token)
		return
	}
	if p.hasUnresolved() {
		slog.Warn("unresolved execution; refusing new buy", "token", sig.Token)
		return
	}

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
	quote, err := p.nativeQuote(ctx)
	if err != nil {
		slog.Warn("SOL/USD unavailable; refusing new buy", "token", sig.Token)
		return
	}
	quantity := amount * quote.USDPerSOL / sig.Market.PriceUSD
	if !model.Finite(quantity) || quantity <= 0 {
		slog.Warn("invalid estimated buy quantity", "token", sig.Token)
		return
	}

	req := model.TradeRequest{
		Chain:       sig.Chain,
		Token:       sig.Token,
		Side:        model.SideBuy,
		AmountSOL:   amount,
		AmountToken: quantity,
		PriceUSD:    sig.Market.PriceUSD,
		USDQuote:    quote,
		SlippagePct: settings.SlippagePct,
		TipSOL:      settings.JitoTipSOL,
		Score:       sig.Score,
		Reason:      strings.Join(sig.Reasons, " | "),
	}
	latest := p.settings(ctx)
	if !sameAdmissionSettings(settings, latest) {
		slog.Info("settings changed during buy admission; signal must be re-analyzed", "token", sig.Token)
		return
	}
	if err := p.validateBuyAdmission(latest, sig, p.currentTime()); err != nil {
		slog.Info("buy evidence expired during admission", "token", sig.Token, "err", err)
		return
	}
	if err := quote.Validate(p.currentTime(), config.NativePriceMaxAge); err != nil || ctx.Err() != nil {
		return
	}
	p.approved.Add(1)
	res, err := p.executor.Buy(ctx, req)
	if err != nil {
		p.noteUncertain(req, err)
		slog.Error("execution failed", "token", sig.Token, "err", err)
		p.notify(ctx, model.Notification{Kind: "error", Text: "execution failed for " + sig.Token + ": " + err.Error()})
		return
	}
	if err := p.validateReceipt(req, res); err != nil {
		p.unresolved.Store(tradeKey(req.Chain, req.Token), true)
		p.notify(ctx, model.Notification{Kind: "error", Text: "buy receipt invalid; reconcile before continuing: " + err.Error()})
		return
	}
	p.traded.Add(1)
	if p.ledger != nil {
		if err := p.ledger.SaveTrade(ctx, settings.ChatID, req, *res); err != nil {
			p.buyAccountingFailed = true
			slog.Error("buy trade accounting failed; new buys blocked pending reconciliation", "token", sig.Token, "err", err)
			// Attempt position storage before a slow notifier can delay the
			// known holding becoming visible to the independent exit monitor.
			defer p.notify(ctx, model.Notification{
				Kind: "error", Trade: res,
				Text: "buy fill confirmed for " + sig.Token + " but trade accounting could not be persisted; all new buys blocked pending reconciliation. Do not restart to clear this state. Fill signature: " + res.Signature,
			})
		}
	}
	pos, err := positionFromBuy(settings.ChatID, req, res)
	if err != nil {
		p.notify(ctx, model.Notification{Kind: "error", Text: "buy accounting unavailable for " + sig.Token + "; review the fill: " + err.Error()})
		if receiptMatches(req, res) == nil {
			p.flattenUnrecorded(ctx, settings, sig, res)
		} else {
			p.unresolved.Store(tradeKey(req.Chain, req.Token), true)
		}
		return
	}
	if sig.Security.Validate() == nil && sig.Bubble.Validate() == nil {
		pos.EntryHoneypot = *sig.Security.Honeypot
		pos.EntryMintRevoked = *sig.Security.MintRevoked
		pos.EntryFreezeRevoked = *sig.Security.FreezeRevoked
		pos.EntryTop10Pct = *sig.Bubble.Top10Pct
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
	if !p.buyAccountingFailed {
		p.notify(ctx, model.Notification{Kind: "trade", Signal: sig, Trade: res})
	}
}

// flattenUnrecorded sells a fill whose position row could not be written.
// Holding tokens that no exit rule can see is worse than paying a round trip.
func (p *Pipeline) flattenUnrecorded(ctx context.Context, settings model.Settings, sig *model.Signal, res *model.TradeResult) {
	key := tradeKey(sig.Chain, sig.Token)
	if _, pending := p.unresolved.LoadOrStore(key, true); pending {
		p.notify(ctx, model.Notification{Kind: "error", Text: "unrecorded holding already requires reconciliation; no duplicate sell submitted"})
		return
	}
	quote, _ := p.nativeQuote(ctx)
	req := model.TradeRequest{
		Chain:       sig.Chain,
		Token:       sig.Token,
		Side:        model.SideSell,
		AmountToken: res.AmountToken,
		PriceUSD:    res.PriceUSD,
		USDQuote:    quote,
		SlippagePct: settings.SlippagePct,
		TipSOL:      settings.JitoTipSOL,
		Reason:      "unrecorded position",
	}
	sold, err := p.executor.Sell(ctx, req)
	if err != nil {
		p.noteUncertain(req, err)
		slog.Error("flatten unrecorded position", "token", sig.Token, "err", err)
		p.notify(ctx, model.Notification{Kind: "error", Text: "could not sell unrecorded " + sig.Token + "; sell it manually: " + err.Error()})
		return
	}
	if err := p.validateReceipt(req, sold); err != nil {
		p.unresolved.Store(tradeKey(req.Chain, req.Token), true)
		p.notify(ctx, model.Notification{Kind: "error", Text: "unrecorded flatten receipt invalid for " + sig.Token + "; reconcile before another sell: " + err.Error()})
		return
	}
	if sold.Simulated != res.Simulated {
		p.notify(ctx, model.Notification{Kind: "error", Text: "flatten receipt execution mode does not match the buy; reconcile holding"})
		return
	}
	p.unresolved.Delete(key)
	sold.PnLSOL = sold.AmountSOL - res.AmountSOL
	if p.ledger != nil {
		if err := p.ledger.SaveTrade(ctx, settings.ChatID, req, *sold); err != nil {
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
	if p.state == nil {
		return nil, fmt.Errorf("wallet state unavailable")
	}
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
	if p.settingsStore == nil {
		s := model.DefaultSettings(p.cfg.TelegramChatID)
		s.AutoBuyAmount = p.cfg.Trade.AmountSOL
		s.SlippagePct = p.cfg.Trade.SlippagePct
		s.JitoTipSOL = p.cfg.Trade.TipSOL
		s.MinScore = p.cfg.Limits.MinScore
		s.MinKOLs = p.cfg.Limits.MinKOLs
		s.MaxTokenAgeMin = p.cfg.Limits.MaxTokenAgeMin
		return s
	}
	s, err := p.settingsStore.Settings(ctx, p.cfg.TelegramChatID)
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
	if p.state != nil {
		st.RedisPing, _ = p.state.Ping(ctx)
	}
	if p.pg != nil {
		st.PostgresPing, _ = p.pg.Ping(ctx)
	}
	return st
}
