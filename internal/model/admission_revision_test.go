package model

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"
)

func admissionCaptureFixture() AdmissionCapture {
	return AdmissionCapture{
		Snapshot: AdmissionSettings{Settings: DefaultSettings(-42)},
		Intent:   orderIntentFixture(SideBuy), EvidenceDigest: strings.Repeat("ab", 32), OwnerGeneration: 1,
	}
}

func TestAdmissionEffectiveAndRepeatedUpdates(t *testing.T) {
	for _, update := range []SettingUpdate{
		{Field: SettingBuy, Value: 0.05}, {Field: SettingSlippage, Value: 2},
		{Field: SettingTip, Value: 0.001}, {Field: SettingMinScore, Value: 70},
		{Field: SettingEngineRunning, Running: false}, {Field: SettingEngineToggle},
	} {
		t.Run(string(update.Field), func(t *testing.T) {
			before := admissionCaptureFixture().Snapshot
			before.Revision, before.PauseEpoch = 9, 4
			original := before
			after, err := before.Apply(update)
			wantSettings, wantErr := update.Apply(before.Settings)
			wantEpoch := before.PauseEpoch
			if wantSettings.EngineRunning != before.Settings.EngineRunning {
				wantEpoch++
			}
			if err != nil || wantErr != nil || before != original || after.Settings != wantSettings || after.Revision != 10 || after.PauseEpoch != wantEpoch {
				t.Fatalf("transition = %+v, %v; prior = %+v", after, err, before)
			}
			if update.Field == SettingEngineToggle {
				update = SettingUpdate{Field: SettingEngineRunning, Running: after.Settings.EngineRunning}
			}
			repeated, err := after.Apply(update)
			if err != nil || repeated != after {
				t.Fatalf("repeated explicit update = %+v, %v; want %+v", repeated, err, after)
			}
		})
	}
}

func TestAdmissionPauseResumeABA(t *testing.T) {
	for _, schedule := range []string{"during-dependency", "completed-before-final-check"} {
		t.Run(schedule, func(t *testing.T) {
			capture := admissionCaptureFixture()
			candidate, err := CaptureAdmission(capture)
			if err != nil {
				t.Fatal(err)
			}
			paused, err := capture.Snapshot.Apply(SettingUpdate{Field: SettingEngineRunning})
			if err != nil {
				t.Fatal(err)
			}
			current := capture
			current.Snapshot = paused
			if schedule == "during-dependency" && candidate.Check(current) == nil {
				t.Fatal("paused candidate accepted")
			}
			resumed, err := paused.Apply(SettingUpdate{Field: SettingEngineRunning, Running: true})
			if err != nil || resumed.Settings != capture.Snapshot.Settings || resumed.Revision != 2 || resumed.PauseEpoch != 2 {
				t.Fatalf("ABA projection = %+v, %v", resumed, err)
			}
			current.Snapshot = resumed
			if candidate.Check(current) == nil || candidate.Snapshot() != capture.Snapshot {
				t.Fatal("ABA accepted or captured expectations refreshed")
			}
			fresh, err := CaptureAdmission(current)
			if err != nil || fresh.Check(current) != nil {
				t.Fatalf("distinct fresh analysis refused: %v", err)
			}
		})
	}
}

func TestAdmissionImmutableCopyAndMetadata(t *testing.T) {
	capture := admissionCaptureFixture()
	candidate, err := CaptureAdmission(capture)
	if err != nil || candidate.Check(capture) != nil {
		t.Fatalf("unchanged binding refused: %v", err)
	}
	wantDigest, err := capture.Intent.Digest()
	if err != nil || candidate.IntentDigest() != wantDigest || candidate.EvidenceDigest() != capture.EvidenceDigest || candidate.OwnerGeneration() != 1 {
		t.Fatal("captured binding accessors disagree")
	}
	capture.Snapshot.Settings.UpdatedAt = time.Unix(123, 0)
	if candidate.Check(capture) != nil {
		t.Fatal("metadata alone invalidated candidate")
	}
	copy := candidate.Snapshot()
	copy.Revision = 100
	copy.Settings.EngineRunning = false
	capture.Intent.Identity.OrderID = "different"
	if candidate.Check(capture) == nil || candidate.Snapshot().Revision != 0 || !candidate.Snapshot().Settings.EngineRunning {
		t.Fatal("caller mutation changed captured expectations")
	}
	if (AdmissionCandidate{}).Check(admissionCaptureFixture()) == nil {
		t.Fatal("zero candidate accepted")
	}
}

func TestAdmissionRejectsChangedBindings(t *testing.T) {
	mutations := map[string]func(*AdmissionCapture){
		"tenant":              func(c *AdmissionCapture) { c.Snapshot.Settings.ChatID-- },
		"revision":            func(c *AdmissionCapture) { c.Snapshot.Revision++ },
		"epoch":               func(c *AdmissionCapture) { c.Snapshot.PauseEpoch++ },
		"unversioned-setting": func(c *AdmissionCapture) { c.Snapshot.Settings.AutoBuyAmount *= 2 },
		"confluence":          func(c *AdmissionCapture) { c.Snapshot.Settings.MinKOLs++ },
		"age":                 func(c *AdmissionCapture) { c.Snapshot.Settings.MaxTokenAgeMin++ },
		"owner":               func(c *AdmissionCapture) { c.OwnerGeneration++ },
		"evidence":            func(c *AdmissionCapture) { c.EvidenceDigest = strings.Repeat("cd", 32) },
		"network":             func(c *AdmissionCapture) { c.Intent.Identity.Network = "devnet" },
		"genesis":             func(c *AdmissionCapture) { c.Intent.Identity.GenesisHash = (solana.Hash{10}).String() },
		"wallet":              func(c *AdmissionCapture) { c.Intent.Identity.Wallet = (solana.PublicKey{11}).String() },
		"operator":            func(c *AdmissionCapture) { c.Intent.Identity.OperatorID++ },
		"order":               func(c *AdmissionCapture) { c.Intent.Identity.OrderID += ":new" },
		"origin":              func(c *AdmissionCapture) { c.Intent.Identity.OriginID += ":new" },
		"mint":                func(c *AdmissionCapture) { c.Intent.Token = (solana.PublicKey{12}).String() },
		"input":               func(c *AdmissionCapture) { c.Intent.Bounds.InputRaw-- },
		"minimum-output":      func(c *AdmissionCapture) { c.Intent.Bounds.MinOutputRaw++ },
		"maximum-debit":       func(c *AdmissionCapture) { c.Intent.Bounds.MaxSOLDebitLamports++ },
		"maximum-fee":         func(c *AdmissionCapture) { c.Intent.Bounds.MaxFeeLamports-- },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			capture := admissionCaptureFixture()
			capture.Snapshot.Revision, capture.Snapshot.PauseEpoch = 9, 4
			candidate, err := CaptureAdmission(capture)
			if err != nil {
				t.Fatal(err)
			}
			mutate(&capture)
			if _, err := CaptureAdmission(capture); err != nil {
				t.Fatalf("mutation should remain individually valid: %v", err)
			}
			if candidate.Check(capture) == nil {
				t.Fatal("changed binding accepted")
			}
		})
	}
}

func TestAdmissionInvalidStateReturnsZero(t *testing.T) {
	mutations := map[string]func(*AdmissionCapture){
		"zero-tenant":            func(c *AdmissionCapture) { c.Snapshot.Settings.ChatID = 0 },
		"negative-revision":      func(c *AdmissionCapture) { c.Snapshot.Revision = -1 },
		"negative-epoch":         func(c *AdmissionCapture) { c.Snapshot.PauseEpoch = -1 },
		"epoch-exceeds-revision": func(c *AdmissionCapture) { c.Snapshot.PauseEpoch = 1 },
		"negative-owner":         func(c *AdmissionCapture) { c.OwnerGeneration = -1 },
		"zero-owner":             func(c *AdmissionCapture) { c.OwnerGeneration = 0 },
		"paused":                 func(c *AdmissionCapture) { c.Snapshot.Settings.EngineRunning = false },
		"buy-nan":                func(c *AdmissionCapture) { c.Snapshot.Settings.AutoBuyAmount = math.NaN() },
		"slippage-inf":           func(c *AdmissionCapture) { c.Snapshot.Settings.SlippagePct = math.Inf(1) },
		"negative-tip":           func(c *AdmissionCapture) { c.Snapshot.Settings.JitoTipSOL = -1 },
		"invalid-score":          func(c *AdmissionCapture) { c.Snapshot.Settings.MinScore = 101 },
		"negative-confluence":    func(c *AdmissionCapture) { c.Snapshot.Settings.MinKOLs = -1 },
		"negative-age":           func(c *AdmissionCapture) { c.Snapshot.Settings.MaxTokenAgeMin = -1 },
		"overflow-age": func(c *AdmissionCapture) {
			c.Snapshot.Settings.MaxTokenAgeMin = int(math.MaxInt64/int64(time.Minute) + 1)
		},
		"missing-evidence":   func(c *AdmissionCapture) { c.EvidenceDigest = "" },
		"zero-evidence":      func(c *AdmissionCapture) { c.EvidenceDigest = strings.Repeat("0", 64) },
		"uppercase-evidence": func(c *AdmissionCapture) { c.EvidenceDigest = strings.Repeat("AB", 32) },
		"malformed-evidence": func(c *AdmissionCapture) { c.EvidenceDigest = strings.Repeat("z", 64) },
		"invalid-chain":      func(c *AdmissionCapture) { c.Intent.Identity.Chain = Chain("other") },
		"missing-operator":   func(c *AdmissionCapture) { c.Intent.Identity.OperatorID = 0 },
		"missing-wallet":     func(c *AdmissionCapture) { c.Intent.Identity.Wallet = "" },
		"sell":               func(c *AdmissionCapture) { c.Intent = orderIntentFixture(SideSell) },
		"missing-intent":     func(c *AdmissionCapture) { c.Intent = OrderIntent{} },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			capture := admissionCaptureFixture()
			valid, err := CaptureAdmission(capture)
			if err != nil {
				t.Fatal(err)
			}
			mutate(&capture)
			got, err := CaptureAdmission(capture)
			if err == nil || got != (AdmissionCandidate{}) || valid.Check(capture) == nil {
				t.Fatal("invalid state produced a usable candidate or passed check")
			}
		})
	}
}

func TestAdmissionCounterLimitsAndNoEffectErrors(t *testing.T) {
	for _, counters := range [][2]int64{{math.MaxInt64, 0}, {math.MaxInt64, math.MaxInt64}} {
		before := admissionCaptureFixture().Snapshot
		before.Revision, before.PauseEpoch = SettingsRevision(counters[0]), PauseEpoch(counters[1])
		for _, update := range []SettingUpdate{{Field: SettingBuy, Value: 1}, {Field: SettingEngineToggle}, {Field: SettingEngineRunning}} {
			original := before
			got, err := before.Apply(update)
			if err == nil || got != (AdmissionSettings{}) || before != original {
				t.Fatalf("overflow did not fail without effect: %+v, %v", got, err)
			}
		}
		unchanged, err := before.Apply(SettingUpdate{Field: SettingEngineRunning, Running: true})
		if err != nil || unchanged != before {
			t.Fatalf("no-op at limit refused: %+v, %v", unchanged, err)
		}
	}
	before := admissionCaptureFixture().Snapshot
	before.Revision, before.PauseEpoch = SettingsRevision(math.MaxInt64-1), PauseEpoch(math.MaxInt64-1)
	after, err := before.Apply(SettingUpdate{Field: SettingEngineToggle})
	if err != nil || after.Revision != SettingsRevision(math.MaxInt64) || after.PauseEpoch != PauseEpoch(math.MaxInt64) {
		t.Fatalf("last valid increment refused: %+v, %v", after, err)
	}
	for _, update := range []SettingUpdate{{}, {Field: SettingBuy, Value: math.NaN()}, {Field: SettingEngineRunning, Value: 1}} {
		got, err := before.Apply(update)
		if err == nil || got != (AdmissionSettings{}) {
			t.Fatal("invalid update produced usable state")
		}
	}
	invalid := before
	invalid.Revision = -1
	if got, err := invalid.Apply(SettingUpdate{Field: SettingEngineToggle}); err == nil || got != (AdmissionSettings{}) {
		t.Fatal("invalid prior accepted")
	}
	for _, raw := range []string{`9223372036854775808`, `-9223372036854775809`, `1.5`} {
		var revision SettingsRevision
		if json.Unmarshal([]byte(raw), &revision) == nil {
			t.Fatalf("narrowing or fractional counter accepted: %s", raw)
		}
	}
	defaults := admissionCaptureFixture().Snapshot
	defaults.Settings.MinScore, defaults.Settings.MinKOLs, defaults.Settings.MaxTokenAgeMin = 0, 0, 0
	if defaults.Validate() != nil {
		t.Fatal("configured-default sentinel refused")
	}
}
