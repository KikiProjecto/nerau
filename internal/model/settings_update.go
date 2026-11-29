package model

import (
	"fmt"
	"math"
	"strconv"
)

// SettingField identifies one independently persisted operator setting.
type SettingField string

const (
	SettingBuy           SettingField = "buy"
	SettingSlippage      SettingField = "slip"
	SettingTip           SettingField = "tip"
	SettingMinScore      SettingField = "score"
	SettingEngineRunning SettingField = "running"
	SettingEngineToggle  SettingField = "toggle"
)

// SettingUpdate changes one field, never a snapshot of the entire row. Value
// belongs to numeric fields; Running belongs only to SettingEngineRunning.
type SettingUpdate struct {
	Field   SettingField
	Value   float64
	Running bool
}

// ParseSettingUpdate accepts the existing inline-keyboard payload vocabulary.
// Explicit engine state is reserved for pause/resume commands.
func ParseSettingUpdate(key, value string) (SettingUpdate, error) {
	u := SettingUpdate{Field: SettingField(key)}
	var err error
	switch u.Field {
	case SettingEngineToggle:
		if value != "" {
			return SettingUpdate{}, fmt.Errorf("invalid setting")
		}
	case SettingMinScore:
		var score int
		score, err = strconv.Atoi(value)
		u.Value = float64(score)
	case SettingBuy, SettingSlippage, SettingTip:
		u.Value, err = strconv.ParseFloat(value, 64)
	default:
		return SettingUpdate{}, fmt.Errorf("invalid setting")
	}
	if err != nil {
		return SettingUpdate{}, fmt.Errorf("invalid setting")
	}
	if err := u.Validate(); err != nil {
		return SettingUpdate{}, err
	}
	return u, nil
}

// Validate is also required at the storage boundary; callers need not originate
// from the keyboard parser.
func (u SettingUpdate) Validate() error {
	valid := false
	if math.IsNaN(u.Value) || math.IsInf(u.Value, 0) {
		return fmt.Errorf("invalid setting")
	}
	switch u.Field {
	case SettingEngineRunning:
		valid = u.Value == 0
	case SettingEngineToggle:
		valid = u.Value == 0 && !u.Running
	case SettingBuy:
		valid = !u.Running && u.Value > 0 && u.Value <= 10
	case SettingSlippage:
		valid = !u.Running && u.Value > 0 && u.Value <= 50
	case SettingTip:
		valid = !u.Running && u.Value >= 0 && u.Value <= 0.1
	case SettingMinScore:
		valid = !u.Running && u.Value >= 0 && u.Value <= 100 && math.Trunc(u.Value) == u.Value
	}
	if !valid {
		return fmt.Errorf("invalid setting")
	}
	return nil
}

// Apply is a pure projection, used to build an initial insert and by inert test
// stores. Persisted updates must operate on the current row atomically.
func (u SettingUpdate) Apply(s Settings) (Settings, error) {
	if err := u.Validate(); err != nil {
		return Settings{}, err
	}
	switch u.Field {
	case SettingBuy:
		s.AutoBuyAmount = u.Value
	case SettingSlippage:
		s.SlippagePct = u.Value
	case SettingTip:
		s.JitoTipSOL = u.Value
	case SettingMinScore:
		s.MinScore = int(u.Value)
	case SettingEngineRunning:
		s.EngineRunning = u.Running
	case SettingEngineToggle:
		s.EngineRunning = !s.EngineRunning
	}
	return s, nil
}
