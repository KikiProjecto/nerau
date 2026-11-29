package model

import (
	"math"
	"testing"
	"time"
)

func TestSettingUpdatePreservesEveryUnselectedField(t *testing.T) {
	before := Settings{ChatID: 42, EngineRunning: false, AutoBuyAmount: 0.02,
		SlippagePct: 2, JitoTipSOL: 0.0002, MinScore: 99, MaxTokenAgeMin: 7,
		MinKOLs: 8, UpdatedAt: time.Unix(123, 0)}
	for _, tc := range []struct {
		update SettingUpdate
		change func(*Settings)
	}{
		{SettingUpdate{Field: SettingBuy, Value: 0.05}, func(s *Settings) { s.AutoBuyAmount = 0.05 }},
		{SettingUpdate{Field: SettingSlippage, Value: 5}, func(s *Settings) { s.SlippagePct = 5 }},
		{SettingUpdate{Field: SettingTip, Value: 0.001}, func(s *Settings) { s.JitoTipSOL = 0.001 }},
		{SettingUpdate{Field: SettingMinScore, Value: 90}, func(s *Settings) { s.MinScore = 90 }},
		{SettingUpdate{Field: SettingEngineToggle}, func(s *Settings) { s.EngineRunning = true }},
		{SettingUpdate{Field: SettingEngineRunning, Running: true}, func(s *Settings) { s.EngineRunning = true }},
		{SettingUpdate{Field: SettingEngineRunning}, func(s *Settings) { s.EngineRunning = false }},
	} {
		t.Run(string(tc.update.Field), func(t *testing.T) {
			want := before
			tc.change(&want)
			got, err := tc.update.Apply(before)
			if err != nil || got != want {
				t.Fatalf("Apply = %+v, %v; want %+v", got, err, want)
			}
		})
	}
}

func TestSettingUpdateParserRejectsMalformedPayloads(t *testing.T) {
	for _, tc := range []struct{ key, value string }{
		{"score", "90.5"}, {"score", "9e1"}, {"score", "NaN"}, {"score", "101"}, {"score", "-1"},
		{"score", ""}, {"score", "99999999999999999999999999999999999"}, {"toggle", "true"},
		{"toggle", ":"}, {"buy", "NaN"}, {"buy", "0"}, {"buy", "10.1"}, {"slip", "Inf"},
		{"slip", "0"}, {"slip", "51"}, {"tip", "-0.1"}, {"tip", "0.10001"},
		{"unknown", "1"}, {"running", "true"},
	} {
		t.Run(tc.key+"/"+tc.value, func(t *testing.T) {
			got, err := ParseSettingUpdate(tc.key, tc.value)
			if err == nil || got != (SettingUpdate{}) {
				t.Fatalf("invalid payload parsed as %+v, %v", got, err)
			}
		})
	}
}

func TestSettingUpdateParserBoundaries(t *testing.T) {
	for _, tc := range []struct{ key, value string }{
		{"score", "0"}, {"score", "100"}, {"buy", "0.000001"}, {"buy", "10"},
		{"slip", "0.000001"}, {"slip", "50"}, {"tip", "0"}, {"tip", "0.1"}, {"toggle", ""},
	} {
		t.Run(tc.key+"/"+tc.value, func(t *testing.T) {
			got, err := ParseSettingUpdate(tc.key, tc.value)
			if err != nil || got.Validate() != nil {
				t.Fatalf("valid boundary refused: %+v, %v", got, err)
			}
		})
	}
}

func TestSettingUpdateDirectValuesFailClosed(t *testing.T) {
	for _, u := range []SettingUpdate{
		{}, {Field: "auto_buy_amount = 0; --", Value: 1},
		{Field: SettingBuy, Value: math.NaN()}, {Field: SettingTip, Value: math.Inf(1)},
		{Field: SettingMinScore, Value: 90.5}, {Field: SettingBuy, Value: 1, Running: true},
		{Field: SettingEngineToggle, Running: true}, {Field: SettingEngineToggle, Value: 1},
		{Field: SettingEngineRunning, Value: 1},
	} {
		if u.Validate() == nil {
			t.Fatalf("invalid direct update accepted: %+v", u)
		}
		if got, err := u.Apply(DefaultSettings(42)); err == nil || got != (Settings{}) {
			t.Fatalf("invalid update projected a usable state: %+v, %v", got, err)
		}
	}
}

func TestSettingUpdatesKeepPauseAndScoreAcrossUnrelatedEdits(t *testing.T) {
	s := DefaultSettings(42)
	for _, u := range []SettingUpdate{
		{Field: SettingEngineRunning, Running: false},
		{Field: SettingMinScore, Value: 55},
		{Field: SettingBuy, Value: 0.05},
	} {
		var err error
		s, err = u.Apply(s)
		if err != nil {
			t.Fatal(err)
		}
	}
	if s.EngineRunning || s.MinScore != 55 || s.AutoBuyAmount != 0.05 {
		t.Fatalf("unrelated edit overwrote pause/score: %+v", s)
	}
}
