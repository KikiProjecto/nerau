package pipeline

import (
	"fmt"
	"time"

	"nerau/internal/config"
	"nerau/internal/model"
)

func (p *Pipeline) currentTime() time.Time {
	if p.now != nil {
		return p.now().UTC()
	}
	return time.Now().UTC()
}

func sameAdmissionSettings(a, b model.Settings) bool {
	// A metadata-only timestamp change does not alter an order's bounds.
	a.UpdatedAt, b.UpdatedAt = time.Time{}, time.Time{}
	return a == b
}

// validateBuyAdmission bounds reuse of an already approved analysis. It does not
// replace fresh provider re-analysis or make the settings read atomic with Buy.
func (p *Pipeline) validateBuyAdmission(s model.Settings, sig *model.Signal, now time.Time) error {
	if p.cfg == nil || p.executor == nil || sig == nil || !sig.Approved || sig.Chain != model.ChainSolana || sig.Token == "" {
		return fmt.Errorf("approved Solana signal and executor required")
	}
	if s.ChatID != p.cfg.TelegramChatID || !s.EngineRunning {
		return fmt.Errorf("operator settings unavailable or new buys paused")
	}
	for _, u := range []model.SettingUpdate{
		{Field: model.SettingBuy, Value: s.AutoBuyAmount},
		{Field: model.SettingSlippage, Value: s.SlippagePct},
		{Field: model.SettingTip, Value: s.JitoTipSOL},
		{Field: model.SettingMinScore, Value: float64(s.MinScore)},
	} {
		if err := u.Validate(); err != nil {
			return fmt.Errorf("invalid operator execution bounds")
		}
	}
	minScore, minKOLs, maxAge := s.MinScore, s.MinKOLs, s.MaxTokenAgeMin
	if minKOLs < 0 || maxAge < 0 {
		return fmt.Errorf("invalid operator confluence or age bounds")
	}
	if minScore == 0 {
		minScore = p.cfg.Limits.MinScore
	}
	if minKOLs <= 0 {
		minKOLs = p.cfg.Limits.MinKOLs
	}
	if maxAge <= 0 {
		maxAge = p.cfg.Limits.MaxTokenAgeMin
	}
	if minScore < 0 || minScore > 100 || minKOLs < 1 || maxAge < 1 || int64(maxAge) > (1<<63-1)/int64(time.Minute) || sig.Score < minScore || sig.Score > 100 || sig.KOLCount < minKOLs {
		return fmt.Errorf("signal does not meet current score, confluence or age bounds")
	}
	for _, at := range []time.Time{sig.DetectedAt, sig.DecidedAt} {
		if at.IsZero() || at.After(now) || now.Sub(at) > config.NativePriceMaxAge {
			return fmt.Errorf("analysis timestamp missing, stale or future-dated")
		}
	}
	if sig.DecidedAt.Before(sig.DetectedAt) {
		return fmt.Errorf("analysis timestamps out of order")
	}
	m := sig.Market
	if err := m.Validate(now); err != nil {
		return err
	}
	if m.Token != sig.Token || m.Chain != sig.Chain || m.ObservedAt.IsZero() || m.ObservedAt.After(now) || now.Sub(m.ObservedAt) > config.NativePriceMaxAge {
		return fmt.Errorf("market identity or retrieval timestamp invalid")
	}
	if m.Age(now) > time.Duration(maxAge)*time.Minute || m.LiquidityUSD < p.cfg.Limits.MinLiquidityUSD || m.Volume5mUSD < p.cfg.Limits.MinVolume5mUSD {
		return fmt.Errorf("market no longer meets current bounds")
	}
	return nil
}
