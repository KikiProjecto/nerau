// Package pipeline glues Modules 1 through 4 together: stream in, analysis,
// decision, execution, notification out.
package pipeline

import (
	"context"
	"fmt"
	"log/slog"
	"math"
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
	LookupSettings(context.Context, int64) (model.Settings, error)
}

// Stats is the process telemetry behind /status.
type Stats = model.PipelineStats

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

	started                     time.Time
	events                      atomic.Uint64
	signals                     atomic.Uint64
	approved                    atomic.Uint64
	traded                      atomic.Uint64
	recordedBuys, recordedExits atomic.Uint64
	walletsMu                   sync.RWMutex
	wallets                     []string
	// tradeMu serialises the risk check, buy and position write so two workers
	// cannot both pass the caps on the same stale position snapshot.
	tradeMu sync.Mutex
	exitMu  sync.Mutex
	// An exit can complete between the two ledger reads or while settings
	// are being refreshed. Such a snapshot cannot authorize another buy.
	exitRevision atomic.Uint64
	pendingMu    sync.Mutex
	pendingExits map[int64]pendingExit
	// A verified fill whose accounting failed requires reconciliation. Never
	// auto-cleared during this pipeline's lifetime; does not block position exits.
	// Keep separate from unresolved so known holdings can still be exited.
	buyAccountingFailed atomic.Bool
	// exitMu guards sell ownership and completion. An emergency exit has no
	// position ID, so identify it by the verified purchase signature instead.
	exiting       map[int64]bool
	soldPositions map[int64]bool
	flattenedBuys map[string]bool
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
func New(cfg *config.Config, set source.Set, eng *engine.Engine, state walletState, pg *store.Postgres, ex Executor, n Notifier, balances TokenBalanceReader) *Pipeline {
	// Preserve the old concrete-pointer nil behavior after accepting walletState
	// as an interface for isolated synthetic fixtures.
	if redis, ok := state.(*store.Redis); ok && redis == nil {
		state = nil
	}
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
	var settings settingsReader
	if pg != nil {
		settings = pg
	}
	return &Pipeline{
		cfg: cfg, sources: set, engine: eng, state: state, pg: pg, settingsStore: settings,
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

	minScore := p.effectiveThresholds(settings).MinScore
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
	amount := settings.AutoBuyAmount
	if amount > p.cfg.Risk.MaxPositionSOL {
		amount = p.cfg.Risk.MaxPositionSOL
	}
	if err := p.checkBuyRisk(ctx, settings, sig, amount); err != nil {
		slog.Info("risk gate rejected signal", "token", sig.Token, "err", err)
		return
	}
	quote, err := p.nativeQuote(ctx)
	if err != nil {
		slog.Warn("SOL/USD unavailable; refusing new buy", "token", sig.Token)
		return
	}
	// Re-read after the quote. Never hold exitMu across a provider, ledger
	// or settings read, since the monitor must be able to exit independently.
	revision := p.exitRevision.Load()
	if err := p.checkBuyRisk(ctx, settings, sig, amount); err != nil {
		slog.Info("buy risk changed during admission", "token", sig.Token, "err", err)
		return
	}
	latest := p.settings(ctx)
	if !sameAdmissionSettings(settings, latest) {
		slog.Info("settings changed during buy admission", "token", sig.Token)
		return
	}
	now := p.currentTime()
	if err := p.validateBuyAdmission(latest, sig, now); err != nil {
		slog.Info("buy evidence invalid during admission", "token", sig.Token, "err", err)
		return
	}
	if err := quote.Validate(now, config.NativePriceMaxAge); err != nil {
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
	if !p.admitBuy(ctx, revision) {
		slog.Info("buy canceled or risk state changed during admission", "token", sig.Token)
		return
	}
	res, err := p.executor.Buy(ctx, req)
	if err != nil {
		if p.noteUncertain(req, err) {
			p.notify(ctx, reconciliationAlert("buy outcome unknown for "+sig.Token+". Reconcile the submission before any retry.", nil))
		} else {
			p.notify(ctx, model.Notification{Kind: "error", Text: "buy failed for " + sig.Token + ". No fill was recorded."})
		}
		return
	}
	if err := p.validateReceipt(req, res); err != nil {
		p.unresolved.Store(tradeKey(req.Chain, req.Token), true)
		p.notify(ctx, reconciliationAlert("buy receipt invalid for "+sig.Token+". Reconcile before continuing.", nil))
		return
	}
	p.traded.Add(1)
	tradeRecorded := true
	if p.ledger != nil {
		if err := p.ledger.SaveTrade(ctx, settings.ChatID, req, *res); err != nil {
			tradeRecorded = false
			p.buyAccountingFailed.Store(true)
			slog.Error("buy trade accounting failed; new buys blocked pending reconciliation", "token", sig.Token, "err", err)
			// Attempt position storage before a slow notifier can delay the
			// known holding becoming visible to the independent exit monitor.
			defer p.notify(ctx, reconciliationAlert("buy fill confirmed for "+sig.Token+" but trade accounting could not be persisted. All new buys blocked pending reconciliation. Do not restart to clear this state. Fill signature: "+res.Signature, res))
		}
	}
	pos, err := positionFromBuy(settings.ChatID, req, res)
	if err != nil {
		defer p.notify(ctx, reconciliationAlert("buy accounting unavailable for "+sig.Token+". Review the fill and any subsequent sell.", res))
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
		p.buyAccountingFailed.Store(true)
		slog.Error("record position after buy", "token", sig.Token, "err", err)
		p.notify(ctx, reconciliationAlert("buy fill confirmed for "+sig.Token+" but position persistence is uncertain. New buys blocked pending reconciliation. No automatic sell was attempted.", res))
	} else if !opened {
		p.buyAccountingFailed.Store(true)
		p.notify(ctx, reconciliationAlert("buy fill confirmed for "+sig.Token+" but a conflicting position already exists. New buys blocked pending reconciliation.", res))
	}
	if opened && err == nil && tradeRecorded {
		p.recordedBuys.Add(1)
		if !p.buyAccountingFailed.Load() {
			p.notify(ctx, model.Notification{Kind: "trade", Signal: sig, Trade: res})
		}
	}
}

// admitBuy orders local admission against exits without delaying the monitor
// for a buy's execution. A concurrent exit invalidates the pending decision.
func (p *Pipeline) admitBuy(ctx context.Context, revision uint64) bool {
	if !p.exitMu.TryLock() {
		return false
	}
	defer p.exitMu.Unlock()
	if ctx.Err() != nil || len(p.exiting) != 0 || revision != p.exitRevision.Load() || p.buyAccountingFailed.Load() || p.hasUnresolved() {
		return false
	}
	p.approved.Add(1)
	return true
}

func (p *Pipeline) checkBuyRisk(ctx context.Context, settings model.Settings, sig *model.Signal, amount float64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if p.buyAccountingFailed.Load() {
		return fmt.Errorf("buy accounting requires reconciliation")
	}
	if p.hasUnresolved() {
		return fmt.Errorf("unresolved execution requires reconciliation")
	}
	open, err := p.positions.Positions(ctx, settings.ChatID)
	if err != nil {
		return fmt.Errorf("load open positions: %w", err)
	}
	realized, err := p.positions.RealizedPnL(ctx, settings.ChatID, p.currentTime().Add(-24*time.Hour))
	if err != nil {
		return fmt.Errorf("load daily realized PnL: %w", err)
	}
	realized += p.unsavedPnL()
	return checkBuy(open, realized, amount, sig.Chain, sig.Token, p.cfg.Risk)
}

// flattenUnrecorded handles a known fill with no usable position basis before
// any position write. An ambiguous write must never trigger an automatic sell.
func (p *Pipeline) flattenUnrecorded(ctx context.Context, settings model.Settings, sig *model.Signal, res *model.TradeResult) {
	if n := p.attemptFlatten(ctx, settings, sig, res); n.Kind != "" {
		p.notify(ctx, n)
	}
}

func (p *Pipeline) attemptFlatten(ctx context.Context, settings model.Settings, sig *model.Signal, res *model.TradeResult) model.Notification {
	key := tradeKey(sig.Chain, sig.Token)
	buy := model.TradeRequest{Chain: sig.Chain, Token: sig.Token, Side: model.SideBuy}
	if p.validateReceipt(buy, res) != nil || !p.liveExecution {
		// This path has no reliable USD basis. A simulator cannot use the
		// unusable entry mark to invent a second fill or realized proceeds.
		p.unresolved.Store(key, true)
		return reconciliationAlert("unrecorded holding lacks a verified buy receipt for "+sig.Token+". No emergency sell attempted.", res)
	}
	p.exitMu.Lock()
	if p.flattenedBuys[res.Signature] {
		p.exitMu.Unlock()
		return model.Notification{}
	}
	_, pending := p.unresolved.LoadOrStore(key, true)
	p.exitMu.Unlock()
	if pending {
		return reconciliationAlert("unrecorded holding already requires reconciliation. No duplicate sell submitted for "+sig.Token, nil)
	}
	if ctx.Err() != nil || p.executor == nil {
		return reconciliationAlert("no emergency sell attempted for "+sig.Token+". Reconcile the unrecorded holding.", res)
	}
	// As with a monitored exit, fetch the conversion outside the sell lock.
	// The token hold protects the unrecorded holding throughout this wait.
	quote, _ := p.nativeQuote(ctx)
	p.exitMu.Lock()
	defer p.exitMu.Unlock()
	if ctx.Err() != nil {
		return reconciliationAlert("emergency sell canceled for "+sig.Token+". Reconcile the unrecorded holding.", res)
	}
	if quote.Validate(p.currentTime(), config.NativePriceMaxAge) != nil {
		quote = nil
	}
	req := model.TradeRequest{
		Chain:       sig.Chain,
		Token:       sig.Token,
		Side:        model.SideSell,
		AmountToken: res.AmountToken,
		USDQuote:    quote,
		SlippagePct: settings.SlippagePct,
		TipSOL:      settings.JitoTipSOL,
		Reason:      "unrecorded position",
	}
	defer p.exitRevision.Add(1)
	sold, err := p.executor.Sell(ctx, req)
	if err != nil {
		// The hold was installed before the attempt. Keep it even on a
		// pre-submission failure because this holding has no position row.
		return reconciliationAlert("no confirmed exit for unrecorded "+sig.Token+". Reconcile the sell attempt and holdings before any retry.", nil)
	}
	if err := p.validateReceipt(req, sold); err != nil {
		return reconciliationAlert("unrecorded flatten receipt invalid for "+sig.Token+". Reconcile before another sell.", nil)
	}
	if p.flattenedBuys == nil {
		p.flattenedBuys = make(map[string]bool)
	}
	p.flattenedBuys[res.Signature] = true
	sold.PnLSOL = sold.AmountSOL - res.AmountSOL
	if !model.Finite(sold.PnLSOL) {
		p.buyAccountingFailed.Store(true)
		return reconciliationAlert("emergency sell confirmed for "+sig.Token+" but net PnL is out of range. Reconcile accounting.", sold)
	}
	if p.ledger != nil {
		if err := p.ledger.SaveTrade(ctx, settings.ChatID, req, *sold); err != nil {
			p.buyAccountingFailed.Store(true)
			slog.Error("persist unrecorded flatten", "token", sig.Token, "err", err)
			p.addUnsavedPnL(sold.PnLSOL)
			return reconciliationAlert("flatten fill confirmed for "+sig.Token+" but trade accounting could not be persisted. Reconcile before enabling new buys.", sold)
		}
	}
	p.unresolved.Delete(key)
	return model.Notification{Kind: "trade", Signal: sig, Trade: sold}
}

func (p *Pipeline) addUnsavedPnL(pnlSOL float64) {
	// Unknown commit outcomes may already be reflected by the ledger. Preserve
	// only adverse PnL so this fallback can never manufacture buying headroom.
	if !model.Finite(pnlSOL) || pnlSOL >= 0 {
		return
	}
	p.pnlMu.Lock()
	updated := p.unsavedPnLSOL + pnlSOL
	if !math.IsInf(updated, -1) {
		p.unsavedPnLSOL = updated
	} else {
		p.unsavedPnLSOL = -math.MaxFloat64
	}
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

func (p *Pipeline) configuredSettings() model.Settings {
	s := model.DefaultSettings(p.cfg.TelegramChatID)
	s.AutoBuyAmount = p.cfg.Trade.AmountSOL
	s.SlippagePct = p.cfg.Trade.SlippagePct
	s.JitoTipSOL = p.cfg.Trade.TipSOL
	s.MinScore = p.cfg.Limits.MinScore
	s.MinKOLs = p.cfg.Limits.MinKOLs
	s.MaxTokenAgeMin = p.cfg.Limits.MaxTokenAgeMin
	return s
}

// OperatorSettings observes one row without creating it. A missing or unreadable
// row cannot tell the operator whether an intentional pause is in effect.
func (p *Pipeline) OperatorSettings(ctx context.Context, chatID int64) (model.OperatorSettings, error) {
	if p.cfg == nil || chatID <= 0 || chatID != p.cfg.TelegramChatID || ctx == nil || ctx.Err() != nil {
		return model.OperatorSettings{}, model.ErrUnavailable
	}
	var s model.Settings
	if p.settingsStore == nil {
		if p.cfg.Postgres.Enabled {
			return model.OperatorSettings{}, model.ErrUnavailable
		}
		s = p.configuredSettings()
	} else {
		var err error
		s, err = p.settingsStore.LookupSettings(ctx, chatID)
		if err != nil || ctx.Err() != nil || s.ChatID != chatID {
			return model.OperatorSettings{}, model.ErrUnavailable
		}
	}
	s = p.effectiveThresholds(s)
	if s.MinKOLs < 1 || s.MaxTokenAgeMin < 1 || (model.AdmissionSettings{Settings: s}).Validate() != nil {
		return model.OperatorSettings{}, model.ErrUnavailable
	}
	return model.OperatorSettings{Effective: s, FromStore: p.settingsStore != nil}, nil
}

func (p *Pipeline) settings(ctx context.Context) model.Settings {
	if p.settingsStore == nil {
		s := p.configuredSettings()
		if p.cfg.Postgres.Enabled {
			// A missing configured adapter must not silently switch to
			// configuration-backed buys. Preserve the monitor's operator ID.
			s.EngineRunning = false
		}
		return s
	}
	s, err := p.settingsStore.Settings(ctx, p.cfg.TelegramChatID)
	if err != nil {
		// Fail closed: an unreadable settings row must not re-enable buying.
		slog.Error("settings unavailable, pausing new buys")
		s = model.DefaultSettings(p.cfg.TelegramChatID)
		s.EngineRunning = false
		return s
	}
	return s
}

func reconciliationAlert(text string, fill *model.TradeResult) model.Notification {
	return model.Notification{Kind: "error", ReconciliationRequired: true, Text: text, Trade: fill}
}

func (p *Pipeline) notify(ctx context.Context, n model.Notification) {
	if p.notifier == nil {
		return
	}
	// Bound delivery without shortening the execution or accounting context.
	if p.cfg != nil && p.cfg.APIs.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, p.cfg.APIs.Timeout)
		defer cancel()
	}
	n.At = time.Now().UTC()
	if err := p.notifier.Notify(ctx, n); err != nil {
		slog.Warn("notification delivery failed", "kind", n.Kind, "reconciliation_required", n.ReconciliationRequired)
	}
}

// ProcessStats includes reconciliation holds without probing either store.
func (p *Pipeline) ProcessStats() Stats {
	p.walletsMu.RLock()
	n := len(p.wallets)
	p.walletsMu.RUnlock()

	st := Stats{
		Wallets:        n,
		Events:         p.events.Load(),
		Signals:        p.signals.Load(),
		Approved:       p.approved.Load(),
		Trades:         p.traded.Load(),
		Simulated:      !p.liveExecution,
		RecordedBuys:   p.recordedBuys.Load(),
		RecordedExits:  p.recordedExits.Load(),
		AccountingHold: p.buyAccountingFailed.Load(),
		Uptime:         time.Since(p.started).Round(time.Second),
	}
	p.pendingMu.Lock()
	st.PendingExits = len(p.pendingExits)
	p.pendingMu.Unlock()
	p.unresolved.Range(func(_, _ any) bool { st.UnresolvedTokens++; return true })
	return st
}

// Stats adds store health probes for /status. A failed ping also has an
// elapsed time, which must not be displayed as a successful measurement.
func (p *Pipeline) Stats(ctx context.Context) Stats {
	st := p.ProcessStats()
	if p.state != nil {
		if elapsed, err := p.state.Ping(ctx); err == nil {
			st.RedisPing = elapsed
		}
	}
	if p.pg != nil {
		if elapsed, err := p.pg.Ping(ctx); err == nil {
			st.PostgresPing = elapsed
		}
	}
	return st
}
