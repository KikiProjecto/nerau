package pipeline

import (
	"context"
	"fmt"
	"log/slog"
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
	ClosePosition(ctx context.Context, id int64, pnlSOL float64, closedAt time.Time) error
	RealizedPnL(ctx context.Context, chatID int64, since time.Time) (float64, error)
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
	if amountSOL <= 0 {
		return fmt.Errorf("buy amount must be > 0")
	}
	if amountSOL > r.MaxPositionSOL {
		return fmt.Errorf("buy amount %.4f SOL above per-position cap %.4f", amountSOL, r.MaxPositionSOL)
	}
	var exposure float64
	for _, pos := range positions {
		if pos.Chain == chain && pos.Token == token {
			return fmt.Errorf("position already open for %s", token)
		}
		exposure += pos.CostSOL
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
	if price <= 0 || pos.EntryPriceUSD <= 0 {
		return "", false
	}
	switch {
	case r.StopLossPct > 0 && price <= pos.EntryPriceUSD*(1-r.StopLossPct/100):
		return "stop loss", true
	case r.TakeProfitPct > 0 && price >= pos.EntryPriceUSD*(1+r.TakeProfitPct/100):
		return "take profit", true
	case r.TrailingStopPct > 0 && pos.PeakPriceUSD > pos.EntryPriceUSD &&
		price <= pos.PeakPriceUSD*(1-r.TrailingStopPct/100):
		return "trailing stop", true
	case r.MaxHoldMinutes > 0 && now.Sub(pos.OpenedAt) >= time.Duration(r.MaxHoldMinutes)*time.Minute:
		return "max hold time", true
	}
	return "", false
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

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.manageOpenPositions(ctx, stale)
		}
	}
}

func (p *Pipeline) manageOpenPositions(ctx context.Context, stale map[int64]*stalePosition) {
	settings := p.settings(ctx)
	positions, err := p.positions.Positions(ctx, settings.ChatID)
	if err != nil {
		slog.Error("load open positions", "err", err)
		return
	}
	now := time.Now().UTC()
	for _, pos := range positions {
		p.managePosition(ctx, settings, pos, now, stale)
	}
}

func (p *Pipeline) managePosition(ctx context.Context, settings model.Settings, pos model.Position, now time.Time, stale map[int64]*stalePosition) {
	metrics, err := p.sources.Market.Metrics(ctx, pos.Token, pos.Chain)
	if err != nil || metrics.PriceUSD <= 0 {
		p.noteStalePrice(ctx, pos, now, stale, err)
		return
	}
	delete(stale, pos.ID)

	if metrics.PriceUSD > pos.PeakPriceUSD {
		if err := p.positions.UpdatePositionPeak(ctx, pos.ID, metrics.PriceUSD); err != nil {
			slog.Error("update position peak", "token", pos.Token, "err", err)
		}
		pos.PeakPriceUSD = metrics.PriceUSD
	}

	reason, exit := exitDecision(pos, metrics.PriceUSD, now, p.cfg.Risk)
	if !exit {
		return
	}

	proceeds := pos.CostSOL
	if pos.EntryPriceUSD > 0 {
		proceeds = pos.CostSOL * (metrics.PriceUSD / pos.EntryPriceUSD)
	}
	req := model.TradeRequest{
		Chain:       pos.Chain,
		Token:       pos.Token,
		Side:        model.SideSell,
		AmountSOL:   proceeds,
		AmountToken: pos.Quantity,
		PriceUSD:    metrics.PriceUSD,
		SlippagePct: settings.SlippagePct,
		TipSOL:      settings.JitoTipSOL,
		Reason:      reason,
	}
	res, err := p.executor.Sell(ctx, req)
	if err != nil {
		slog.Error("exit execution failed", "token", pos.Token, "reason", reason, "err", err)
		p.notify(ctx, model.Notification{Kind: "error", Text: "exit failed for " + pos.Token + " (" + reason + "): " + err.Error()})
		return
	}
	if res.PriceUSD <= 0 {
		res.PriceUSD = metrics.PriceUSD
	}
	if res.AmountToken <= 0 {
		res.AmountToken = pos.Quantity
	}
	res.PnLSOL = res.AmountSOL - pos.CostSOL

	if p.pg != nil {
		if err := p.pg.SaveTrade(ctx, settings.ChatID, req, *res); err != nil {
			slog.Error("persist exit", "token", pos.Token, "err", err)
		}
	}
	if err := p.positions.ClosePosition(ctx, pos.ID, res.PnLSOL, now); err != nil {
		// The sell landed but the ledger still shows an open position; a later
		// tick could sell the same tokens twice.
		slog.Error("close position after sell", "token", pos.Token, "err", err)
		p.notify(ctx, model.Notification{Kind: "error", Text: "sold " + pos.Token + " but could not close the position ledger: " + err.Error()})
		return
	}
	p.notify(ctx, model.Notification{Kind: "exit", Text: reason, Trade: res})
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
	text := fmt.Sprintf("no price for open position %s for %dm; exit rules cannot run", pos.Token, p.cfg.Risk.StaleDataMinutes)
	if cause != nil {
		text += ": " + cause.Error()
	}
	slog.Error("stale position price", "token", pos.Token, "err", cause)
	p.notify(ctx, model.Notification{Kind: "error", Text: text})
}
