package exec

import "fmt"

// UncertainOutcome means submission was attempted, but a complete verified
// receipt could not be established. Retrying can spend or sell twice. The
// signature/bundle are evidence for reconciliation, never proof of a fill.
type UncertainOutcome struct {
	BundleID  string
	Signature string
	Cause     error
}

func (e *UncertainOutcome) Error() string {
	return fmt.Sprintf("execution requires reconciliation (bundle %q, signature %q): %v", e.BundleID, e.Signature, e.Cause)
}

func (e *UncertainOutcome) Unwrap() error { return e.Cause }
