package pipeline

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"nerau/internal/config"
	"nerau/internal/exec"
	"nerau/internal/model"
	"nerau/internal/store"
)

// positionStore is satisfied by store.Postgres and by memPositions when
// Postgres is disabled. Open positions gate every new buy, and realised PnL
// feeds the daily loss cap.
type positionStore interface {
	Positions(ctx context.Context, chatID int64) ([]model.Position, error)
	OpenPosition(ctx context.Context, pos model.Position) (bool, error)
	UpdatePositionPeak(ctx context.Context, id int64, peak float64) error
	UpdatePositionQuantity(ctx context.Context, id int64, quantity float64) error
	ClosePosition(ctx context.Context, id int64, pnlSOL float64, closedAt time.Time) error
	RealizedPnL(ctx context.Context, chatID int64, since time.Time) (float64, error)
}

func ensureSimulationLedgerEmpty(ctx context.Context, ledger positionStore, chatID int64) error {
	positions, err := ledger.Positions(ctx, chatID)
	if err != nil {
		return fmt.Errorf("cannot establish that simulation is isolated from persistent holdings: %w", err)
	}
	if len(positions) > 0 {
		return fmt.Errorf("persistent positions require live monitoring or operator recovery; simulation startup refused")
	}
	return nil
}

// memPositions keeps the position ledger in memory for runs without Postgres.
// Position state is lost on restart, so it is only safe while trading stays
// simulated.
type memPositions struct {
	mu     sync.Mutex
	nextID int64
	open   []model.Position
	closed []closedPosition
}

type closedPosition struct {
	chatID int64
	at     time.Time
	pnl    float64
}

func newMemPositions() *memPositions { return &memPositions{} }

func (m *memPositions) Positions(_ context.Context, chatID int64) ([]model.Position, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]model.Position, 0, len(m.open))
	for _, pos := range m.open {
		if pos.ChatID == chatID {
			out = append(out, pos)
		}
	}
	return out, nil
}

func (m *memPositions) OpenPosition(_ context.Context, pos model.Position) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, existing := range m.open {
		if existing.ChatID == pos.ChatID && existing.Chain == pos.Chain && existing.Token == pos.Token {
			return false, nil
		}
	}
	m.nextID++
	pos.ID = m.nextID
	m.open = append(m.open, pos)
	return true, nil
}

func (m *memPositions) UpdatePositionPeak(_ context.Context, id int64, peak float64) error {
	if !model.Finite(peak) || peak <= 0 {
		return fmt.Errorf("update position peak: invalid price")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.open {
		if m.open[i].ID == id {
			m.open[i].PeakPriceUSD = max(m.open[i].PeakPriceUSD, peak)
			return nil
		}
	}
	return fmt.Errorf("position %d not found: %w", id, store.ErrPositionConflict)
}

func (m *memPositions) UpdatePositionQuantity(_ context.Context, id int64, quantity float64) error {
	if !model.Finite(quantity) || quantity <= 0 {
		return fmt.Errorf("update position quantity: invalid quantity")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.open {
		if m.open[i].ID == id {
			m.open[i].Quantity = quantity
			return nil
		}
	}
	return fmt.Errorf("position %d not found", id)
}

func (m *memPositions) ClosePosition(_ context.Context, id int64, pnlSOL float64, closedAt time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, pos := range m.open {
		if pos.ID == id {
			m.open = append(m.open[:i], m.open[i+1:]...)
			m.closed = append(m.closed, closedPosition{chatID: pos.ChatID, at: closedAt, pnl: pnlSOL})
			return nil
		}
	}
	return fmt.Errorf("position %d not found", id)
}

func (m *memPositions) RealizedPnL(_ context.Context, chatID int64, since time.Time) (float64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var total float64
	for _, c := range m.closed {
		if c.chatID == chatID && !c.at.Before(since) {
			total += c.pnl
		}
	}
	return total, nil
}

// SimulatedPortfolio returns (nil, nil) only for a live configuration.
// A failed simulation read must never fall back to persisted trade history.
func (p *Pipeline) SimulatedPortfolio(ctx context.Context, chatID int64) (*model.SimulatedPortfolio, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if p.cfg == nil || chatID <= 0 || chatID != p.cfg.TelegramChatID {
		return nil, model.ErrUnavailable
	}
	if p.liveExecution {
		return nil, nil
	}
	m, ok := p.positions.(*memPositions)
	if !ok || m == nil {
		return nil, model.ErrUnavailable
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	view := &model.SimulatedPortfolio{ReconciliationRequired: p.buyAccountingFailed.Load() || p.hasUnresolved()}
	for _, pos := range m.open {
		if pos.ChatID != chatID {
			continue
		}
		if pos.Chain != model.ChainSolana || pos.Token == "" || !model.Finite(pos.Quantity) || pos.Quantity <= 0 || !model.Finite(pos.CostSOL) || pos.CostSOL <= 0 || pos.OpenedAt.IsZero() {
			return nil, model.ErrUnavailable
		}
		if pos.EntryUSDQuote != nil {
			quote := *pos.EntryUSDQuote
			pos.EntryUSDQuote = &quote
		}
		view.Open = append(view.Open, pos)
	}
	for _, c := range m.closed {
		if c.chatID == chatID {
			view.Closed++
			view.RealizedPnLSOL += c.pnl
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !model.Finite(view.RealizedPnLSOL) {
		return nil, model.ErrUnavailable
	}
	return view, nil
}

// checkBuy enforces exposure, position count and the daily loss cap before a
// signal can spend any SOL.
func checkBuy(positions []model.Position, dailyPnL, amountSOL float64, chain model.Chain, token string, r config.Risk) error {
	if !model.Finite(dailyPnL) {
		return fmt.Errorf("daily PnL unavailable")
	}
	if !model.Finite(amountSOL) || amountSOL <= 0 {
		return fmt.Errorf("buy amount must be finite and > 0")
	}
	if amountSOL > r.MaxPositionSOL {
		return fmt.Errorf("buy amount %.4f SOL above per-position cap %.4f", amountSOL, r.MaxPositionSOL)
	}
	var exposure float64
	for _, pos := range positions {
		if !model.Finite(pos.CostSOL) || pos.CostSOL <= 0 {
			return fmt.Errorf("open position cost unavailable")
		}
		if pos.Chain == chain && pos.Token == token {
			return fmt.Errorf("position already open for %s", token)
		}
		exposure += pos.CostSOL
	}
	if !model.Finite(exposure) {
		return fmt.Errorf("open exposure out of range")
	}
	if len(positions) >= r.MaxOpenPositions {
		return fmt.Errorf("%d open positions (max %d)", len(positions), r.MaxOpenPositions)
	}
	if exposure+amountSOL > r.MaxExposureSOL {
		return fmt.Errorf("exposure %.4f SOL + %.4f above cap %.4f", exposure, amountSOL, r.MaxExposureSOL)
	}
	if r.MaxDailyLossSOL > 0 && dailyPnL <= -r.MaxDailyLossSOL {
		return fmt.Errorf("daily PnL %.4f SOL at loss cap %.4f", dailyPnL, r.MaxDailyLossSOL)
	}
	return nil
}

// exitDecision returns the first risk rule that closes the position.
func exitDecision(pos model.Position, price float64, now time.Time, r config.Risk) (string, bool) {
	if pos.PriceBasisKnown() && model.Finite(price) && price > 0 {
		switch {
		case r.StopLossPct > 0 && price <= pos.EntryPriceUSD*(1-r.StopLossPct/100):
			return "stop loss", true
		case r.TakeProfitPct > 0 && price >= pos.EntryPriceUSD*(1+r.TakeProfitPct/100):
			return "take profit", true
		case r.TrailingStopPct > 0 && model.Finite(pos.PeakPriceUSD) && pos.PeakPriceUSD > pos.EntryPriceUSD &&
			price <= pos.PeakPriceUSD*(1-r.TrailingStopPct/100):
			return "trailing stop", true
		}
	}
	// Time exits do not depend on any price feed or legacy price units.
	if r.MaxHoldMinutes > 0 && !pos.OpenedAt.IsZero() && now.Sub(pos.OpenedAt) >= time.Duration(r.MaxHoldMinutes)*time.Minute {
		return "max hold time", true
	}
	return "", false
}

// escapeSeverityThreshold is the score at which a post-entry security change
// overrides the normal price exits.
const escapeSeverityThreshold = 70

// escapeSeverity scores only changes against the entry snapshot: a token that
// was already risky when bought must not trigger a false escape.
func escapeSeverity(pos model.Position, sec *model.SecurityReport, bub *model.BubbleReport) (int, string) {
	if !pos.EntrySecurityKnown {
		return 0, ""
	}
	severity := 0
	var reasons []string
	if sec != nil {
		if sec.Honeypot != nil && *sec.Honeypot && !pos.EntryHoneypot {
			severity += 70
			reasons = append(reasons, "honeypot enabled")
		}
		if pos.EntryMintRevoked && sec.MintRevoked != nil && !*sec.MintRevoked {
			severity += 55
			reasons = append(reasons, "mint authority live")
		}
	}
	if bub != nil && model.Percent("top10", bub.Top10Pct) == nil && *bub.Top10Pct-pos.EntryTop10Pct > 15 {
		severity += 22
		reasons = append(reasons, fmt.Sprintf("top10 rose %.1fpp", *bub.Top10Pct-pos.EntryTop10Pct))
	}
	return severity, strings.Join(reasons, ", ")
}

// The monitor owns done. Only the active worker for this position ID accesses
// the remaining fields, which persist across observations of that position.
type positionWatch struct {
	done                                      chan struct{}
	staleSince                                time.Time
	staleAlerted, basisAlerted, escapeAlerted bool
	observedPeak                              float64
	peakAlerted                               bool
}

type pendingExit struct {
	reason           string
	transientAlerted bool
}

func (p *Pipeline) rememberPendingExit(id int64, reason string) string {
	p.pendingMu.Lock()
	defer p.pendingMu.Unlock()
	if p.pendingExits == nil {
		p.pendingExits = make(map[int64]pendingExit)
	}
	state, ok := p.pendingExits[id]
	if !ok {
		state.reason = reason
		p.pendingExits[id] = state
	}
	return p.pendingExits[id].reason
}

func (p *Pipeline) pendingExitReason(id int64) (string, bool) {
	p.pendingMu.Lock()
	defer p.pendingMu.Unlock()
	state, ok := p.pendingExits[id]
	return state.reason, ok
}

func (p *Pipeline) markTransientAlerted(id int64) bool {
	p.pendingMu.Lock()
	defer p.pendingMu.Unlock()
	state, ok := p.pendingExits[id]
	if !ok || state.transientAlerted {
		return false
	}
	state.transientAlerted = true
	p.pendingExits[id] = state
	return true
}

func (p *Pipeline) clearPendingExit(id int64) {
	p.pendingMu.Lock()
	delete(p.pendingExits, id)
	p.pendingMu.Unlock()
}

// managePositions runs the autonomous exit loop. It keeps working when the
// engine is paused: stopping new buys must never leave open positions without
// a stop.
func (p *Pipeline) managePositions(ctx context.Context) {
	ticker := time.NewTicker(time.Duration(p.cfg.Risk.MonitorSeconds) * time.Second)
	defer ticker.Stop()
	// A separate pool leaves room for another position even with a single
	// analysis worker. No tick can queue a second check for an active ID.
	slots := make(chan struct{}, max(2, p.cfg.Limits.Workers))
	watches := make(map[int64]*positionWatch)
	var workers sync.WaitGroup
	defer workers.Wait()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}

		// Take inventory only after deciding which checks finished. A check
		// that closes a position during the read must not reuse a stale row.
		next := make(map[int64]*positionWatch)
		for id, watch := range watches {
			select {
			case <-watch.done:
			default:
				next[id] = watch
			}
		}
		settings := p.settings(ctx)
		positions, err := p.positions.Positions(ctx, settings.ChatID)
		if err != nil {
			slog.Error("load open positions", "err", err)
			continue
		}
		for _, pos := range positions {
			if next[pos.ID] != nil {
				continue
			}
			select {
			case <-ctx.Done():
				return
			case slots <- struct{}{}:
			}
			watch := watches[pos.ID]
			if watch == nil {
				watch = &positionWatch{}
			}
			watch.done = make(chan struct{})
			next[pos.ID] = watch
			workers.Add(1)
			go func() {
				defer workers.Done()
				defer func() { <-slots }()
				defer close(watch.done)
				p.managePosition(ctx, settings, pos, p.currentTime(), watch)
			}()
		}
		watches = next
	}
}

// The next inventory read can still carry an older peak after a lost write.
// Keep the high-water mark for this watch and only retry a monotonic update.
func (p *Pipeline) observePeak(ctx context.Context, pos *model.Position, price float64, watch *positionWatch) string {
	stored := pos.PeakPriceUSD
	watch.observedPeak = max(watch.observedPeak, price)
	valid := model.Finite(stored) && stored >= 0
	if valid {
		watch.observedPeak = max(watch.observedPeak, stored)
	}
	pos.PeakPriceUSD = watch.observedPeak
	if valid {
		if stored == watch.observedPeak {
			return ""
		}
		err := p.positions.UpdatePositionPeak(ctx, pos.ID, watch.observedPeak)
		if err == nil {
			return ""
		}
		if errors.Is(err, store.ErrPositionConflict) {
			// A missing lot cannot authorize a sale from this stale snapshot.
			if _, held := p.unresolved.LoadOrStore(tradeKey(pos.Chain, pos.Token), true); !held {
				p.buyAccountingFailed.Store(true)
				watch.peakAlerted = true
				return "Position missing or conflicting during peak update for " + pos.Token + ". Sales for this token and new buys blocked pending reconciliation."
			}
		}
	}
	p.buyAccountingFailed.Store(true)
	if watch.peakAlerted {
		return ""
	}
	watch.peakAlerted = true
	return "Position peak unconfirmed for " + pos.Token + ". New buys blocked. Reconcile the position and its peak before restart."
}

func (p *Pipeline) managePosition(ctx context.Context, settings model.Settings, pos model.Position, now time.Time, watch *positionWatch) {
	if ctx.Err() != nil {
		return
	}
	basisKnown := pos.PriceBasisKnown()
	if !basisKnown && !watch.basisAlerted {
		watch.basisAlerted = true
		p.notify(ctx, model.Notification{Kind: "error", Text: "USD cost basis unavailable for " + pos.Token + ". Review legacy accounting. USD price exits unavailable. Security and max-hold checks remain active."})
	}
	var metrics *model.MarketMetrics
	var err error
	if p.sources.Market == nil {
		err = model.ErrUnavailable
	} else {
		metrics, err = p.sources.Market.Metrics(ctx, pos.Token, pos.Chain)
	}
	if ctx.Err() != nil {
		return
	}
	markNow := p.currentTime()
	var price float64
	var markObservedAt time.Time
	if metrics != nil {
		price = metrics.PriceUSD
	}
	priceKnown := err == nil && metrics != nil && metrics.Token == pos.Token && metrics.Chain == pos.Chain &&
		freshExitMark(metrics.ObservedAt, markNow) && metrics.Validate(markNow) == nil
	if priceKnown {
		markObservedAt = metrics.ObservedAt
		watch.staleSince, watch.staleAlerted = time.Time{}, false
		if basisKnown {
			if warning := p.observePeak(ctx, &pos, price, watch); warning != "" {
				slog.Error("position peak unconfirmed", "position_id", pos.ID)
				// Finish risk checks before waiting on the notifier.
				defer p.notify(ctx, reconciliationAlert(warning, nil))
			}
		}
	} else {
		price = 0 // Partial evidence is not a usable mark for exits or estimates.
		p.noteStalePrice(ctx, pos, now, watch)
	}

	// A risk exit remains pending through outages or transient recovery of the
	// triggering evidence. In simulation, no sale is estimated without a mark.
	if reason, pending := p.pendingExitReason(pos.ID); pending {
		p.exitPosition(ctx, settings, pos, markObservedAt, price, reason)
		return
	}

	// Security changes must close a position even when the price feed is down;
	// the sell builder sizes from the on-chain balance, not from the quote.
	if pos.EntrySecurityKnown {
		var sec *model.SecurityReport
		var bub *model.BubbleReport
		var secErr, bubErr error
		if p.sources.Security == nil {
			secErr = model.ErrUnavailable
		} else {
			sec, secErr = p.sources.Security.Check(ctx, pos.Token, pos.Chain)
		}
		if ctx.Err() != nil {
			return
		}
		if p.sources.Bubble == nil {
			bubErr = model.ErrUnavailable
		} else {
			bub, bubErr = p.sources.Bubble.Analyze(ctx, pos.Token, pos.Chain)
		}
		secErr = errors.Join(secErr, sec.Validate())
		bubErr = errors.Join(bubErr, bub.Validate())
		if (secErr != nil || bubErr != nil) && !watch.escapeAlerted {
			watch.escapeAlerted = true
			p.notify(ctx, model.Notification{Kind: "error", Text: "security data unavailable for open position " + pos.Token + ". Price exits still active."})
		}
		if severity, detail := escapeSeverity(pos, sec, bub); severity >= escapeSeverityThreshold {
			p.exitPosition(ctx, settings, pos, markObservedAt, price, "security escape: "+detail)
			return
		}
	}

	reason, exit := exitDecision(pos, price, now, p.cfg.Risk)
	if !exit {
		return
	}
	p.exitPosition(ctx, settings, pos, markObservedAt, price, reason)
}

// exitPosition retains the original trigger until a measured exit succeeds.
// Only simulation needs a current market mark to estimate proceeds. Emergency
// live exits still use the token quantity and require a verified receipt.
func (p *Pipeline) exitPosition(ctx context.Context, settings model.Settings, pos model.Position, markObservedAt time.Time, price float64, reason string) {
	// Delivery can block on the operator's connection. Complete accounting,
	// publish the revision and release all sell locks before notifying.
	if n := p.attemptExit(ctx, settings, pos, markObservedAt, price, reason); n.Kind != "" {
		p.notify(ctx, n)
	}
}

func (p *Pipeline) attemptExit(ctx context.Context, settings model.Settings, pos model.Position, markObservedAt time.Time, price float64, reason string) model.Notification {
	key := tradeKey(pos.Chain, pos.Token)
	p.exitMu.Lock()
	_, unresolved := p.unresolved.Load(key)
	if ctx.Err() != nil || p.soldPositions[pos.ID] || p.exiting[pos.ID] || unresolved {
		p.exitMu.Unlock()
		return model.Notification{}
	}
	if p.exiting == nil {
		p.exiting = make(map[int64]bool)
	}
	p.exiting[pos.ID] = true
	p.exitMu.Unlock()

	// Keep the admission guard active during the quote without blocking other
	// positions. Reserve execution and accounting for one sell at a time.
	reason = p.rememberPendingExit(pos.ID, reason)
	var quote *model.NativePrice
	if p.executor != nil && (p.liveExecution || (model.Finite(price) && price > 0 && freshExitMark(markObservedAt, p.currentTime()))) {
		quote, _ = p.nativeQuote(ctx)
	}
	p.exitMu.Lock()
	defer p.exitMu.Unlock()
	defer delete(p.exiting, pos.ID)
	if _, held := p.unresolved.Load(key); held || ctx.Err() != nil {
		return model.Notification{}
	}
	if p.executor == nil {
		return p.transientExitWarning(pos.ID, "exit for "+pos.Token+" remains pending. Execution is unavailable.")
	}
	// Both observations can expire during the conversion or while waiting
	// for a different position's accounting write.
	now := p.currentTime()
	if quote.Validate(now, config.NativePriceMaxAge) != nil {
		quote = nil
	}
	if !p.liveExecution && (quote == nil || !freshExitMark(markObservedAt, now)) {
		return p.missingExitMark(pos, reason)
	}
	req := model.TradeRequest{
		Chain:       pos.Chain,
		Token:       pos.Token,
		Side:        model.SideSell,
		AmountToken: pos.Quantity,
		PriceUSD:    price,
		USDQuote:    quote,
		SlippagePct: settings.SlippagePct,
		TipSOL:      settings.JitoTipSOL,
		Reason:      reason,
	}
	// Publish the completed attempt before unlocking, even if its result is
	// uncertain or the accounting write fails.
	defer p.exitRevision.Add(1)
	res, err := p.executor.Sell(ctx, req)
	if err != nil {
		slog.Error("exit execution failed", "token", pos.Token, "reason", reason)
		// A terminal alert must survive any earlier transient warning.
		if p.noteUncertain(req, err) {
			return reconciliationAlert("exit outcome unknown for "+pos.Token+". Please reconcile the submission before any retry.", nil)
		}
		if errors.Is(err, exec.ErrSimulationMarkUnavailable) {
			return p.missingExitMark(pos, reason)
		}
		return p.transientExitWarning(pos.ID, "exit for "+pos.Token+" ("+reason+") remains pending. No successful fill was recorded.")
	}
	if err := p.validateReceipt(req, res); err != nil {
		p.unresolved.Store(key, true)
		return reconciliationAlert("exit receipt invalid for "+pos.Token+". Please reconcile before another sell.", nil)
	}
	if !model.Finite(pos.CostSOL) || pos.CostSOL <= 0 {
		p.unresolved.Store(key, true)
		return reconciliationAlert("sell fill confirmed for "+pos.Token+" but cost basis is unavailable. Please reconcile accounting before closing the position.", res)
	}
	if p.soldPositions == nil {
		p.soldPositions = make(map[int64]bool)
	}
	p.soldPositions[pos.ID] = true
	res.PnLSOL = res.AmountSOL - pos.CostSOL
	if !model.Finite(res.PnLSOL) {
		p.buyAccountingFailed.Store(true)
		return reconciliationAlert("sell fill confirmed for "+pos.Token+" but net PnL is out of range. Reconcile accounting before closing the position.", res)
	}

	var accountingErr error
	if p.ledger != nil {
		if err := p.ledger.SaveTrade(ctx, settings.ChatID, req, *res); err != nil {
			p.buyAccountingFailed.Store(true)
			slog.Error("persist exit", "token", pos.Token, "err", err)
			p.addUnsavedPnL(res.PnLSOL)
			accountingErr = err
		}
	}
	if err := p.positions.ClosePosition(ctx, pos.ID, res.PnLSOL, res.At); err != nil {
		// The sell landed but the ledger still shows an open position; a later
		// tick could sell the same tokens twice.
		slog.Error("close position after sell", "token", pos.Token, "err", err)
		p.buyAccountingFailed.Store(true)
		return reconciliationAlert("sell fill confirmed for "+pos.Token+" but the position ledger could not close. No repeat sell will be submitted. Reconcile the ledger.", res)
	}
	p.clearPendingExit(pos.ID)
	if accountingErr != nil {
		return reconciliationAlert("sell fill confirmed for "+pos.Token+" but trade accounting could not be persisted. Reconcile before enabling new buys.", res)
	}
	p.recordedExits.Add(1)
	return model.Notification{Kind: "exit", Text: reason, Trade: res, Position: &pos}
}

func freshExitMark(observedAt, now time.Time) bool {
	return !observedAt.IsZero() && !observedAt.After(now) && now.Sub(observedAt) <= config.NativePriceMaxAge
}

func (p *Pipeline) transientExitWarning(id int64, text string) model.Notification {
	if !p.markTransientAlerted(id) {
		return model.Notification{}
	}
	return model.Notification{Kind: "error", Text: text}
}

func (p *Pipeline) missingExitMark(pos model.Position, reason string) model.Notification {
	return p.transientExitWarning(pos.ID, "simulated exit for "+pos.Token+" ("+reason+") remains pending. Mark or SOL/USD conversion unavailable, no fill, proceeds, or PnL recorded.")
}

func (p *Pipeline) noteStalePrice(ctx context.Context, pos model.Position, now time.Time, watch *positionWatch) {
	if watch.staleSince.IsZero() {
		watch.staleSince = now
	}
	minutes := p.cfg.Risk.StaleDataMinutes
	if watch.staleAlerted || minutes <= 0 || now.Sub(watch.staleSince) < time.Duration(minutes)*time.Minute {
		return
	}
	watch.staleAlerted = true
	text := fmt.Sprintf("no price for open position %s for %dm. USD price exits unavailable. Security and max-hold checks remain active.", pos.Token, minutes)
	slog.Error("stale position price", "token", pos.Token)
	p.notify(ctx, model.Notification{Kind: "error", Text: text})
}
