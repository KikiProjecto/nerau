package model

import (
	"fmt"
	"math"
	"time"
)

type SettingsRevision int64
type PauseEpoch int64
type AdmissionOwnerGeneration int64

// AdmissionSettings is a value snapshot, not an authoritative settings store.
// Counters use PostgreSQL BIGINT's range; timestamps never define ordering.
type AdmissionSettings struct {
	Settings   Settings
	Revision   SettingsRevision
	PauseEpoch PauseEpoch
}

func (s AdmissionSettings) Validate() error {
	if s.Settings.ChatID == 0 || s.Revision < 0 || s.PauseEpoch < 0 || int64(s.PauseEpoch) > int64(s.Revision) {
		return fmt.Errorf("%w: invalid admission tenant or counters", ErrUnavailable)
	}
	for _, update := range []SettingUpdate{
		{Field: SettingBuy, Value: s.Settings.AutoBuyAmount},
		{Field: SettingSlippage, Value: s.Settings.SlippagePct},
		{Field: SettingTip, Value: s.Settings.JitoTipSOL},
		{Field: SettingMinScore, Value: float64(s.Settings.MinScore)},
	} {
		if err := update.Validate(); err != nil {
			return err
		}
	}
	if s.Settings.MinKOLs < 0 || s.Settings.MaxTokenAgeMin < 0 || int64(s.Settings.MaxTokenAgeMin) > math.MaxInt64/int64(time.Minute) {
		return fmt.Errorf("%w: invalid admission confluence or age", ErrUnavailable)
	}
	return nil
}

// Apply projects one effective operator mutation. Persistence must serialize
// this transition with authoritative admission; calling it creates no fence.
func (s AdmissionSettings) Apply(update SettingUpdate) (AdmissionSettings, error) {
	if err := s.Validate(); err != nil {
		return AdmissionSettings{}, err
	}
	settings, err := update.Apply(s.Settings)
	if err != nil {
		return AdmissionSettings{}, err
	}
	if settings == s.Settings {
		return s, nil
	}
	runningChanged := settings.EngineRunning != s.Settings.EngineRunning
	if s.Revision == SettingsRevision(math.MaxInt64) || runningChanged && s.PauseEpoch == PauseEpoch(math.MaxInt64) {
		return AdmissionSettings{}, fmt.Errorf("%w: admission counter exhausted", ErrUnavailable)
	}
	next := s
	next.Settings = settings
	next.Revision++
	if runningChanged {
		next.PauseEpoch++
	}
	return next, nil
}

// AdmissionCapture binds the analysis inputs. Callers must authenticate their
// provenance; syntactically valid identities and hashes are not attestation.
type AdmissionCapture struct {
	Snapshot        AdmissionSettings
	Intent          OrderIntent
	EvidenceDigest  string
	OwnerGeneration AdmissionOwnerGeneration
}

func (c AdmissionCapture) validate() (string, error) {
	if err := c.Snapshot.Validate(); err != nil {
		return "", err
	}
	if !c.Snapshot.Settings.EngineRunning || c.OwnerGeneration <= 0 || !orderHash(c.EvidenceDigest) || c.Intent.Side != SideBuy {
		return "", fmt.Errorf("%w: admission paused or binding unavailable", ErrUnavailable)
	}
	return c.Intent.Digest()
}

// AdmissionCandidate retains a copy captured before analysis. Its private
// fields prevent callers from refreshing expectations in place. This pure
// record/check grants no authorization, preparation claim or send capability.
type AdmissionCandidate struct {
	capture      AdmissionCapture
	intentDigest string
}

func CaptureAdmission(capture AdmissionCapture) (AdmissionCandidate, error) {
	digest, err := capture.validate()
	if err != nil {
		return AdmissionCandidate{}, err
	}
	return AdmissionCandidate{capture: capture, intentDigest: digest}, nil
}

func (c AdmissionCandidate) Snapshot() AdmissionSettings { return c.capture.Snapshot }

func (c AdmissionCandidate) IntentDigest() string { return c.intentDigest }

func (c AdmissionCandidate) EvidenceDigest() string { return c.capture.EvidenceDigest }

func (c AdmissionCandidate) OwnerGeneration() AdmissionOwnerGeneration {
	return c.capture.OwnerGeneration
}

// Check compares frozen expectations; it never replaces them with current
// values. A successful comparison still requires a durable authority/fences.
func (c AdmissionCandidate) Check(current AdmissionCapture) error {
	storedDigest, err := c.capture.validate()
	if err != nil || storedDigest != c.intentDigest {
		return fmt.Errorf("%w: invalid captured admission", ErrUnavailable)
	}
	digest, err := current.validate()
	if err != nil {
		return err
	}
	expected, actual := c.capture.Snapshot, current.Snapshot
	expected.Settings.UpdatedAt, actual.Settings.UpdatedAt = time.Time{}, time.Time{}
	if expected != actual || digest != c.intentDigest || current.EvidenceDigest != c.capture.EvidenceDigest || current.OwnerGeneration != c.capture.OwnerGeneration {
		return fmt.Errorf("%w: stale or conflicting admission binding", ErrUnavailable)
	}
	return nil
}
