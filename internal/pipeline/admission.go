package pipeline

import (
	"fmt"
	"time"

	"nerau/internal/config"
	"nerau/internal/engine"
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

// Keep the original row intact for change detection. Only these three zero
// values inherit configuration. Negative values must still be rejected.
func (p *Pipeline) effectiveThresholds(s model.Settings) model.Settings {
	if s.MinScore == 0 {
		s.MinScore = p.cfg.Limits.MinScore
	}
	if s.MinKOLs == 0 {
		s.MinKOLs = p.cfg.Limits.MinKOLs
	}
	if s.MaxTokenAgeMin == 0 {
		s.MaxTokenAgeMin = p.cfg.Limits.MaxTokenAgeMin
	}
	return s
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
	if s.MinKOLs < 0 || s.MaxTokenAgeMin < 0 {
		return fmt.Errorf("invalid operator confluence or age bounds")
	}
	s = p.effectiveThresholds(s)
	minScore, minKOLs, maxAge := s.MinScore, s.MinKOLs, s.MaxTokenAgeMin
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
	limits := p.cfg.Limits
	limits.MinKOLs, limits.MaxTokenAgeMin = minKOLs, maxAge
	return engine.RecheckEvidence(sig, limits, now)
}
