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
	"nerau/internal/model"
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
	at  time.Time
	pnl float64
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
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.open {
		if m.open[i].ID == id {
			m.open[i].PeakPriceUSD = peak
			return nil
		}
	}
	return fmt.Errorf("position %d not found", id)
}

func (m *memPositions) UpdatePositionQuantity(_ context.Context, id int64, quantity float64) error {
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
			m.closed = append(m.closed, closedPosition{at: closedAt, pnl: pnlSOL})
			return nil
		}
	}
	return fmt.Errorf("position %d not found", id)
}

func (m *memPositions) RealizedPnL(_ context.Context, chatID int64, since time.Time) (float64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var total float64
	// Closed rows carry no chat ID; memPositions is only used for the single
	// operator chat, so every row belongs to it.
	_ = chatID
	for _, c := range m.closed {
		if !c.at.Before(since) {
			total += c.pnl
		}
	}
	return total, nil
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

type stalePosition struct {
	since   time.Time
	alerted bool
}

// managePositions runs the autonomous exit loop. It keeps working when the
// engine is paused: stopping new buys must never leave open positions without
// a stop.
func (p *Pipeline) managePositions(ctx context.Context) {
	ticker := time.NewTicker(time.Duration(p.cfg.Risk.MonitorSeconds) * time.Second)
	defer ticker.Stop()
	stale := make(map[int64]*stalePosition)
	escapeAlerted := make(map[int64]bool)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.manageOpenPositions(ctx, stale, escapeAlerted)
		}
	}
}

func (p *Pipeline) manageOpenPositions(ctx context.Context, stale map[int64]*stalePosition, escapeAlerted map[int64]bool) {
	settings := p.settings(ctx)
	positions, err := p.positions.Positions(ctx, settings.ChatID)
	if err != nil {
		slog.Error("load open positions", "err", err)
		return
	}
	now := time.Now().UTC()
	for _, pos := range positions {
		p.managePosition(ctx, settings, pos, now, stale, escapeAlerted)
	}
}

func (p *Pipeline) managePosition(ctx context.Context, settings model.Settings, pos model.Position, now time.Time, stale map[int64]*stalePosition, escapeAlerted map[int64]bool) {
	basisKnown := pos.PriceBasisKnown()
	if !basisKnown {
		p.noteUnknownBasis(ctx, pos)
	}
	metrics, err := p.sources.Market.Metrics(ctx, pos.Token, pos.Chain)
	var price float64
	if metrics != nil {
		price = metrics.PriceUSD
	}
	priceKnown := err == nil && model.Finite(price) && price > 0
	if priceKnown {
		delete(stale, pos.ID)
		if basisKnown && price > pos.PeakPriceUSD {
			if err := p.positions.UpdatePositionPeak(ctx, pos.ID, price); err != nil {
				slog.Error("update position peak", "token", pos.Token, "err", err)
			}
			pos.PeakPriceUSD = price
		}
	} else {
		price = 0 // Partial evidence is not a usable mark for exits or estimates.
	}

	// Security changes must close a position even when the price feed is down;
	// the sell builder sizes from the on-chain balance, not from the quote.
	if pos.EntrySecurityKnown {
		sec, secErr := p.sources.Security.Check(ctx, pos.Token, pos.Chain)
		bub, bubErr := p.sources.Bubble.Analyze(ctx, pos.Token, pos.Chain)
		secErr = errors.Join(secErr, sec.Validate())
		bubErr = errors.Join(bubErr, bub.Validate())
		if err := errors.Join(secErr, bubErr); err != nil {
			p.noteEscapeUnavailable(ctx, pos, escapeAlerted, err)
		}
		if severity, detail := escapeSeverity(pos, sec, bub); severity >= escapeSeverityThreshold {
			p.exitPosition(ctx, settings, pos, now, price, "security escape: "+detail)
			return
		}
	}

	if !priceKnown {
		p.noteStalePrice(ctx, pos, now, stale, err)
	}
	reason, exit := exitDecision(pos, price, now, p.cfg.Risk)
	if !exit {
		return
	}
	p.exitPosition(ctx, settings, pos, now, price, reason)
}

// exitPosition sells the position and removes it from the ledger. An unknown
// price still sells the full on-chain quantity; the reason records why.
func (p *Pipeline) exitPosition(ctx context.Context, settings model.Settings, pos model.Position, now time.Time, price float64, reason string) {
	p.exitMu.Lock()
	defer p.exitMu.Unlock()
	if p.soldPositions[pos.ID] {
		return
	}
	if _, pending := p.unresolved.Load(tradeKey(pos.Chain, pos.Token)); pending {
		return
	}
	quote, _ := p.nativeQuote(ctx)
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
	res, err := p.executor.Sell(ctx, req)
	if err != nil {
		p.noteUncertain(req, err)
		slog.Error("exit execution failed", "token", pos.Token, "reason", reason, "err", err)
		p.notify(ctx, model.Notification{Kind: "error", Text: "exit failed for " + pos.Token + " (" + reason + "): " + err.Error()})
		return
	}
	if err := p.validateReceipt(req, res); err != nil {
		p.unresolved.Store(tradeKey(req.Chain, req.Token), true)
		p.notify(ctx, model.Notification{Kind: "error", Text: "exit receipt invalid for " + pos.Token + "; reconcile before another sell: " + err.Error()})
		return
	}
	if p.soldPositions == nil {
		p.soldPositions = make(map[int64]bool)
	}
	p.soldPositions[pos.ID] = true
	res.PnLSOL = res.AmountSOL - pos.CostSOL

	if p.ledger != nil {
		if err := p.ledger.SaveTrade(ctx, settings.ChatID, req, *res); err != nil {
			slog.Error("persist exit", "token", pos.Token, "err", err)
			p.addUnsavedPnL(res.PnLSOL)
		}
	}
	if err := p.positions.ClosePosition(ctx, pos.ID, res.PnLSOL, res.At); err != nil {
		// The sell landed but the ledger still shows an open position; a later
		// tick could sell the same tokens twice.
		slog.Error("close position after sell", "token", pos.Token, "err", err)
		p.notify(ctx, model.Notification{Kind: "error", Text: "sold " + pos.Token + " but could not close the position ledger: " + err.Error()})
		return
	}
	p.notify(ctx, model.Notification{Kind: "exit", Text: reason, Trade: res, Position: &pos})
}

func (p *Pipeline) noteUnknownBasis(ctx context.Context, pos model.Position) {
	if p.basisAlerted[pos.ID] {
		return
	}
	if p.basisAlerted == nil {
		p.basisAlerted = make(map[int64]bool)
	}
	p.basisAlerted[pos.ID] = true
	p.notify(ctx, model.Notification{Kind: "error", Text: "USD cost basis unavailable for " + pos.Token + "; review legacy accounting. USD price exits unavailable; security and max-hold checks remain active"})
}

// noteEscapeUnavailable alerts once per position. The price exits keep
// running, so a missing security provider is not allowed to stop the loop.
func (p *Pipeline) noteEscapeUnavailable(ctx context.Context, pos model.Position, alerted map[int64]bool, cause error) {
	if alerted[pos.ID] {
		return
	}
	alerted[pos.ID] = true
	slog.Error("escape monitor data unavailable", "token", pos.Token, "err", cause)
	p.notify(ctx, model.Notification{
		Kind: "error",
		Text: "security data unavailable for open position " + pos.Token + "; price exits still active: " + cause.Error(),
	})
}

func (p *Pipeline) noteStalePrice(ctx context.Context, pos model.Position, now time.Time, stale map[int64]*stalePosition, cause error) {
	state, ok := stale[pos.ID]
	if !ok {
		state = &stalePosition{since: now}
		stale[pos.ID] = state
	}
	if state.alerted || p.cfg.Risk.StaleDataMinutes <= 0 {
		return
	}
	if now.Sub(state.since) < time.Duration(p.cfg.Risk.StaleDataMinutes)*time.Minute {
		return
	}
	state.alerted = true
	text := fmt.Sprintf("no price for open position %s for %dm; USD price exits unavailable, security and max-hold checks remain active", pos.Token, p.cfg.Risk.StaleDataMinutes)
	if cause != nil {
		text += ": " + cause.Error()
	}
	slog.Error("stale position price", "token", pos.Token, "err", cause)
	p.notify(ctx, model.Notification{Kind: "error", Text: text})
}
