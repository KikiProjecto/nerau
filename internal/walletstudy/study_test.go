package walletstudy

import (
	"encoding/json"
	"fmt"
	"math/big"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

const testWallet = "11111111111111111111111111111112"
const testMint = "11111111111111111111111111111113"
const testCapture = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func signature(n int) string {
	x := big.NewInt(int64(n))
	out := ""
	base := big.NewInt(58)
	rem := new(big.Int)
	bytes := len(x.Bytes())
	for x.Sign() > 0 {
		x.QuoRem(x, base, rem)
		out = string("123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"[rem.Int64()]) + out
	}
	return strings.Repeat("1", 64-bytes) + out
}

func fixture() (Policy, Candidate) {
	p := Policy{Schema: "nerau-wallet-study-policy-v1", StudyID: "synthetic-study", PolicyID: "synthetic-policy", Genesis: "5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2N9d", WindowStart: "2026-10-28T00:00:00Z", Cutoff: "2026-11-27T00:00:00Z", ActiveStart: "2026-11-20T00:00:00Z", FrozenAt: "2026-11-27T02:00:00Z", MinimumResolved: "1", WinNumerator: "7", WinDenominator: "10", Synthetic: true, Admissions: []Admission{}}
	c := Candidate{Schema: "nerau-wallet-study-candidate-v1", StudyID: p.StudyID, Wallet: testWallet, Genesis: p.Genesis, CapturedAt: "2026-11-27T01:00:00Z", CaptureSHA256: testCapture, Synthetic: true, Coverage: Coverage{From: p.WindowStart, To: p.Cutoff, History: "complete", Opening: "complete", Closing: "complete", Costs: "complete", Semantics: "complete", Universe: "memecoin", Gaps: []string{}}, Opening: []Balance{}, Closing: []Balance{{Mint: testMint, Decimals: "0", Quantity: "0"}}, OpeningRentLamports: "0", ClosingRentLamports: "0", Events: []Event{}}
	return p, c
}

func event(n int, kind, id, ref, quantity, gross, cost, native string) Event {
	e := Event{ID: id, Signature: signature(n), Slot: strconv.Itoa(n), Index: "0", Time: "2026-11-26T00:00:00Z", AvailableAt: "2026-11-26T00:01:00Z", Finality: "finalized", Kind: kind, Mint: testMint, Decimals: "0", TokenRaw: quantity, GrossLamports: gross, CostLamports: cost, CostState: "known", NativeDeltaLamports: native, EpisodeRef: ref, RentRef: ""}
	if kind == "failed" || strings.HasPrefix(kind, "rent_") {
		e.Mint = ""
		e.Decimals = ""
	}
	return e
}

func admitted(t *testing.T, p Policy, c Candidate) (Policy, []byte) {
	t.Helper()
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	p.Admissions = []Admission{{Wallet: c.Wallet, EvidenceSHA256: digest(data), CaptureSHA256: c.CaptureSHA256, ReviewReference: "synthetic-reviewed-oracle", ReviewedAt: "2026-11-27T01:30:00Z"}}
	return p, data
}

func evaluateFixture(t *testing.T, p Policy, c Candidate) Report {
	t.Helper()
	p, data := admitted(t, p, c)
	r, err := Evaluate(p, data, map[string]bool{testCapture: true})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func assertFraction(t *testing.T, got Fraction, n, d string) {
	t.Helper()
	if got != (Fraction{n, d}) {
		t.Fatalf("fraction=%+v want %s/%s", got, n, d)
	}
}

func hasReason(r Report, s string) bool {
	for _, v := range r.Reasons {
		if v == s {
			return true
		}
	}
	return false
}
func criterion(r Report, name string) string {
	for _, v := range r.Criteria {
		if v.Name == name {
			return v.State
		}
	}
	return ""
}

func TestWalletStudyPartialSaleLiteralOracle(t *testing.T) {
	p, c := fixture()
	c.Events = []Event{
		event(1, "buy", "b1", "b1", "3", "10", "0", "-10"),
		event(2, "buy", "b2", "b1", "3", "20", "0", "-20"),
		event(3, "sell", "s1", "b1", "2", "15", "1", "14"),
		event(4, "sell", "s2", "b1", "1", "1", "1", "0"),
		event(5, "sell", "s3", "b1", "3", "10", "1", "9"),
	}
	r := evaluateFixture(t, p, c)
	if r.Status != "unqualified" || r.Wins != "0" || r.Losses != "1" || r.Resolved != "1" || len(r.Episodes) != 1 || r.Episodes[0].NetLamports != "-7" {
		t.Fatalf("unexpected %+v", r)
	}
	assertFraction(t, r.PeriodNet, "-7", "1")
	assertFraction(t, r.Episodes[0].DisposedGrossBasis, "30", "1")
	if r.Open != "0" || r.FailedAttempts != "0" {
		t.Fatalf("unexpected counts %+v", r)
	}
}

func TestWalletStudyOpenFIFOExactRationalOracle(t *testing.T) {
	p, c := fixture()
	c.Closing[0].Quantity = "2"
	c.Events = []Event{event(1, "buy", "b", "b", "3", "10", "2", "-12"), event(2, "sell", "s", "b", "1", "6", "1", "5")}
	r := evaluateFixture(t, p, c)
	assertFraction(t, r.PeriodNet, "-1", "3")
	assertFraction(t, r.Episodes[0].GrossBasisRemaining, "20", "3")
	assertFraction(t, r.Episodes[0].DisposedGrossBasis, "10", "3")
	if r.Open != "1" || r.Resolved != "0" || r.Episodes[0].RawRemaining != "2" || r.Episodes[0].NetLamports != "" || criterion(r, "closed_rate") != "unknown" {
		t.Fatalf("unexpected %+v", r)
	}
}

func TestWalletStudyFailedAttemptChangesSign(t *testing.T) {
	p, c := fixture()
	c.Events = []Event{event(1, "buy", "b", "b", "1", "10", "0", "-10"), event(2, "failed", "f", "b", "0", "0", "3", "-3"), event(3, "sell", "s", "b", "1", "12", "0", "12")}
	r := evaluateFixture(t, p, c)
	if r.Losses != "1" || r.FailedAttempts != "1" || r.FailedCostsLamports != "3" || r.Episodes[0].NetLamports != "-1" {
		t.Fatalf("unexpected %+v", r)
	}
	c.Events[1].CostState = "unknown"
	c.Events[1].CostLamports = ""
	c.Events[1].NativeDeltaLamports = ""
	r = evaluateFixture(t, p, c)
	if r.Status != "unknown" || r.Resolved != "0" || r.PeriodNet != (Fraction{}) || r.FailedCostsLamports != "" {
		t.Fatalf("unknown cost not retained %+v", r)
	}
}

func TestWalletStudyTransferDoesNotCompleteWin(t *testing.T) {
	p, c := fixture()
	c.Events = []Event{event(1, "buy", "b", "b", "1", "10", "0", "-10"), event(2, "transfer_out", "x", "", "1", "0", "0", "0"), event(3, "buy", "b2", "b2", "1", "1", "0", "-1"), event(4, "sell", "s2", "b2", "1", "2", "0", "2")}
	r := evaluateFixture(t, p, c)
	if r.Status != "unknown" || r.ExternalDispositions != "1" || r.Resolved != "1" || r.Started != "2" || r.PeriodNet != (Fraction{}) || !hasReason(r, "external_transfer_basis_unsupported") {
		t.Fatalf("transfer hidden %+v", r)
	}
	if r.Episodes[0].Status != "external_disposition" || r.Episodes[0].NetLamports != "" {
		t.Fatalf("external episode %+v", r.Episodes[0])
	}
}

func TestWalletStudyRentCapitalNotProfit(t *testing.T) {
	p, c := fixture()
	c.Closing = []Balance{}
	a := event(1, "rent_lock", "lock", "", "0", "5", "1", "-6")
	a.RentRef = "account1"
	b := event(2, "rent_refund", "refund", "", "0", "5", "1", "4")
	b.RentRef = "account1"
	c.Events = []Event{a, b}
	r := evaluateFixture(t, p, c)
	assertFraction(t, r.PeriodNet, "-2", "1")
	if r.LockedRentLamports != "0" || r.WalletCostsLamports != "2" {
		t.Fatalf("rent principal %+v", r)
	}
	c.Events[1].GrossLamports = "6"
	c.Events[1].NativeDeltaLamports = "5"
	r = evaluateFixture(t, p, c)
	if r.Status != "unknown" || r.PeriodNet != (Fraction{}) || !hasReason(r, "unmatched_rent_refund") {
		t.Fatalf("rent mismatch %+v", r)
	}
}

func roundtrips(n, winners int, winSell, lossSell string) Candidate {
	_, c := fixture()
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("b%d", i)
		s := lossSell
		if i < winners {
			s = winSell
		}
		c.Events = append(c.Events, event(i*2+1, "buy", id, id, "1", "10", "0", "-10"), event(i*2+2, "sell", fmt.Sprintf("s%d", i), id, "1", s, "0", s))
	}
	return c
}

func TestWalletStudyCompleteSyntheticScreen(t *testing.T) {
	p, _ := fixture()
	p.MinimumResolved = "30"
	c := roundtrips(30, 21, "12", "9")
	r := evaluateFixture(t, p, c)
	if r.Status != "qualified" || r.Level != "meets_reconstructed_screen" || !r.Synthetic || r.ActivationEligible || r.LiveChainAuthenticated || r.PaperReviewEligible || !r.CountsComplete {
		t.Fatalf("scope %+v", r)
	}
	assertFraction(t, r.PeriodNet, "33", "1")
	assertFraction(t, r.ClosedRate, "21", "30")
	assertFraction(t, r.WinsToDate, "21", "30")
	if r.Started != "30" || r.Resolved != "30" || r.Wins != "21" || r.Losses != "9" {
		t.Fatalf("count %+v", r)
	}
	c = roundtrips(30, 21, "11", "1")
	for i := 0; i < len(c.Events); i += 2 {
		if i/2 >= 21 {
			c.Events[i].GrossLamports = "11"
			c.Events[i].NativeDeltaLamports = "-11"
		}
	}
	r = evaluateFixture(t, p, c)
	if r.Status != "unqualified" {
		t.Fatalf("net negative %+v", r)
	}
	assertFraction(t, r.PeriodNet, "-69", "1")
}

func TestWalletStudyRatioLiteralOracles(t *testing.T) {
	for _, tc := range []struct {
		w, n int64
		want bool
	}{{7, 10, true}, {69999, 100000, false}, {70000, 100000, true}, {0, 0, false}, {6, 10, false}, {8, 10, true}} {
		if got := ratioPass(tc.w, tc.n, "7", "10"); got != tc.want {
			t.Fatalf("%d/%d=%v", tc.w, tc.n, got)
		}
	}
}

func TestWalletStudyUnknownEvidenceCannotQualify(t *testing.T) {
	p, _ := fixture()
	c := roundtrips(30, 21, "12", "9")
	p.MinimumResolved = "30"
	p, data := admitted(t, p, c)
	tests := []struct {
		name   string
		change func(*Policy, *Candidate)
		reason string
	}{
		{"admission", func(p *Policy, c *Candidate) { p.Admissions = []Admission{} }, "no_independent_policy_admission"},
		{"history", func(p *Policy, c *Candidate) { c.Coverage.History = "unknown" }, "incomplete_reconstruction"},
		{"gap", func(p *Policy, c *Candidate) { c.Coverage.Gaps = []string{"missing-history"} }, "coverage_gaps"},
		{"early-capture", func(p *Policy, c *Candidate) { c.CapturedAt = "2026-11-26T23:59:59Z" }, "capture_time_outside_screen"},
		{"scope", func(p *Policy, c *Candidate) { c.Genesis = "anotherGenesis" }, "scope_mismatch"},
		{"window", func(p *Policy, c *Candidate) { c.Coverage.To = "2026-11-26T23:59:59Z" }, "coverage_window_mismatch"},
		{"carryin", func(p *Policy, c *Candidate) {
			c.Opening = []Balance{{testMint, "0", "1"}}
			c.Closing[0].Quantity = "1"
		}, "carry_in_basis_unsupported"},
		{"cash", func(p *Policy, c *Candidate) { c.Events[0].NativeDeltaLamports = "-9" }, "native_cashflow_mismatch"},
		{"closing", func(p *Policy, c *Candidate) { c.Closing[0].Quantity = "1" }, "closing_inventory_mismatch"},
		{"future-available", func(p *Policy, c *Candidate) { c.Events[0].AvailableAt = "2026-11-28T00:00:00Z" }, "event_time_or_finality_unknown"},
	}
	_ = data
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pp := p
			raw, _ := json.Marshal(c)
			var cc Candidate
			json.Unmarshal(raw, &cc)
			tc.change(&pp, &cc)
			if tc.name != "admission" {
				pp, raw = admitted(t, pp, cc)
			} else {
				raw, _ = json.Marshal(cc)
			}
			r, e := Evaluate(pp, raw, map[string]bool{testCapture: true})
			if e != nil {
				t.Fatal(e)
			}
			if r.Status != "unknown" || !hasReason(r, tc.reason) {
				t.Fatalf("expected unknown %s %+v", tc.reason, r)
			}
		})
	}
}

func TestWalletStudyEmptyIncompleteIsUnknown(t *testing.T) {
	p, c := fixture()
	c.Coverage.History = "unknown"
	c.Coverage.Opening = "unknown"
	c.Coverage.Closing = "unknown"
	c.Closing = []Balance{}
	r := evaluateFixture(t, p, c)
	if r.Status != "unknown" || criterion(r, "minimum_resolved") != "unknown" || criterion(r, "closed_rate") != "unknown" || criterion(r, "active_finalized_swap") != "unknown" {
		t.Fatalf("incomplete incorrectly failed %+v", r)
	}
	if r.WalletCostsLamports != "" || r.FailedCostsLamports != "" || r.CountsScope != "observed_records_only" {
		t.Fatalf("incomplete history manufactured complete zero costs %+v", r)
	}
}

func TestWalletStudyDedupeConflictAndDeterminism(t *testing.T) {
	p, c := fixture()
	c = roundtrips(1, 1, "12", "9")
	r := evaluateFixture(t, p, c)
	c.Events = append(c.Events, c.Events[0])
	dup := evaluateFixture(t, p, c)
	if dup.Wins != r.Wins || dup.Resolved != r.Resolved || dup.DuplicateEvents != "1" || dup.PeriodNet != r.PeriodNet {
		t.Fatalf("duplicate changed economics %+v", dup)
	}
	c.Events[len(c.Events)-1].GrossLamports = "11"
	bad := evaluateFixture(t, p, c)
	if bad.Status != "unknown" || bad.WalletCostsLamports != "" || !hasReason(bad, "conflicting_event_identity") {
		t.Fatalf("conflict %+v", bad)
	}
	p, raw := admitted(t, p, c)
	a, e := Evaluate(p, raw, map[string]bool{testCapture: true})
	if e != nil {
		t.Fatal(e)
	}
	b, e := Evaluate(p, raw, map[string]bool{testCapture: true})
	if e != nil {
		t.Fatal(e)
	}
	aa, _ := json.Marshal(a)
	bb, _ := json.Marshal(b)
	if string(aa) != string(bb) {
		t.Fatal("nondeterministic")
	}
}

func TestWalletStudyStrictDecodingAndBounds(t *testing.T) {
	p, c := fixture()
	raw, _ := json.Marshal(c)
	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"duplicate", bytesReplace(raw, `"schema":`, `"schema":"x","schema":`)},
		{"alias", bytesReplace(raw, `"schema":`, `"Schema":`)},
		{"null", bytesReplace(raw, `"events":[]`, `"events":null`)},
		{"unknown", append([]byte(`{"extra":"x",`), raw[1:]...)},
		{"trailing", append(append([]byte{}, raw...), []byte(` {}`)...)},
		{"number", bytesReplace(raw, `"opening_rent_lamports":"0"`, `"opening_rent_lamports":0`)},
		{"missing", []byte(`{}`)},
		{"invalid-utf8", []byte{'{', '"', 255, '"', ':', '"', 'x', '"', '}'}},
		{"bytes", []byte(strings.Repeat(" ", maxFile+1))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, e := DecodeCandidate(tc.data); e == nil {
				t.Fatal("accepted malformed JSON")
			}
		})
	}
	dups := c
	dups.Closing = append(append([]Balance{}, c.Closing...), c.Closing[0])
	b, _ := json.Marshal(dups)
	if _, e := DecodeCandidate(b); e == nil {
		t.Fatal("duplicate snapshot")
	}
	tooMany := c
	tooMany.Events = make([]Event, 10001)
	b, _ = json.Marshal(tooMany)
	if _, e := DecodeCandidate(b); e == nil {
		t.Fatal("event budget")
	}
	for _, s := range []string{"-0", "+1", "01", "18446744073709551616", strings.Repeat("9", 1000)} {
		if _, ok := uintValue(s); ok {
			t.Fatalf("accepted uint %q", s)
		}
	}
	for _, s := range []string{"-0", "+1", "01", "36893488147419103231", strings.Repeat("9", 1000)} {
		if _, ok := signedValue(s); ok {
			t.Fatalf("accepted signed %q", s)
		}
	}
	for _, s := range []string{"36893488147419103230", "-36893488147419103230", "0"} {
		if _, ok := signedValue(s); !ok {
			t.Fatalf("rejected signed %q", s)
		}
	}
	for _, s := range []string{"0", "1000001", "01"} {
		q := p
		q.MinimumResolved = s
		b, _ = json.Marshal(q)
		if _, e := DecodePolicy(b); e == nil {
			t.Fatalf("policy minimum %s", s)
		}
	}
	manifest := Manifest{Schema: "nerau-wallet-study-manifest-v1", StudyID: p.StudyID, Policy: FileRef{"policy.json", testCapture}, Captures: []FileRef{}, Candidates: []FileRef{}}
	b, _ = json.Marshal(manifest)
	if _, e := DecodeManifest(b); e != nil {
		t.Fatal(e)
	}
	manifest.Candidates = []FileRef{manifest.Policy}
	b, _ = json.Marshal(manifest)
	if _, e := DecodeManifest(b); e == nil {
		t.Fatal("duplicate path")
	}
}

func bytesReplace(data []byte, old, new string) []byte {
	return []byte(strings.Replace(string(data), old, new, 1))
}

func TestWalletStudyRentAllocationChangesClosedRate(t *testing.T) {
	p, _ := fixture()
	p.MinimumResolved = "30"
	makeCandidate := func(ref string) Candidate {
		c := roundtrips(30, 21, "12", "9")
		lock := event(61, "rent_lock", "lock", ref, "0", "5", "1", "-6")
		lock.RentRef = "account1"
		refund := event(62, "rent_refund", "refund", ref, "0", "5", "1", "4")
		refund.RentRef = "account1"
		c.Events = append(c.Events, lock, refund)
		return c
	}
	r := evaluateFixture(t, p, makeCandidate(""))
	if r.Status != "unknown" || r.Wins != "0" || r.Resolved != "0" || !hasReason(r, "unallocated_trading_cost") {
		t.Fatalf("unallocated rent preserved wins %+v", r)
	}
	assertFraction(t, r.PeriodNet, "31", "1")
	for _, ep := range r.Episodes {
		if ep.NetLamports != "" || ep.Status != "unknown" {
			t.Fatalf("unallocated expense produced known episode %+v", ep)
		}
	}
	r = evaluateFixture(t, p, makeCandidate("b0"))
	if r.Status != "unqualified" || r.Wins != "20" || r.Breakevens != "1" || r.Resolved != "30" || criterion(r, "closed_rate") != "fail" || r.Episodes[0].NetLamports != "0" {
		t.Fatalf("linked rent not charged exactly once %+v", r)
	}
	assertFraction(t, r.PeriodNet, "31", "1")
	r = evaluateFixture(t, p, makeCandidate("missing-episode"))
	if r.Status != "unknown" || r.Resolved != "0" || !hasReason(r, "unresolved_episode_cost_reference") {
		t.Fatalf("unknown rent allocation %+v", r)
	}
	assertFraction(t, r.PeriodNet, "31", "1")
}

func TestWalletStudyUnlinkedZeroCostContradictionsSuppressSigns(t *testing.T) {
	for _, kind := range []string{"failed", "rent_lock", "rent_refund"} {
		t.Run(kind, func(t *testing.T) {
			p, _ := fixture()
			c := roundtrips(1, 1, "12", "9")
			if kind == "failed" {
				c.Events = append(c.Events, event(3, "failed", "unlinked-failure", "", "0", "0", "0", "-5"))
			} else {
				lock := event(3, "rent_lock", "unlinked-lock", "", "0", "5", "0", "-5")
				refund := event(4, "rent_refund", "unlinked-refund", "", "0", "5", "0", "5")
				lock.RentRef = "account1"
				refund.RentRef = "account1"
				if kind == "rent_lock" {
					lock.NativeDeltaLamports = "-10"
				} else {
					refund.NativeDeltaLamports = "0"
				}
				c.Events = append(c.Events, lock, refund)
			}
			r := evaluateFixture(t, p, c)
			if r.Status != "unknown" || r.Wins != "0" || r.Resolved != "0" || r.WalletCostsLamports != "" || r.PeriodNet != (Fraction{}) || !hasReason(r, "native_cashflow_mismatch") || !hasReason(r, "unallocated_trading_cost") {
				t.Fatalf("unlinked contradictory expense retained signs %+v", r)
			}
			for _, ep := range r.Episodes {
				if ep.NetLamports != "" || ep.Status != "unknown" {
					t.Fatalf("unlinked contradictory expense retained net %+v", ep)
				}
			}
		})
	}
}

func TestWalletStudyConflictsSuppressEpisodeSigns(t *testing.T) {
	tests := []struct {
		name   string
		edit   func(*Candidate)
		reason string
	}{
		{"buy-cash", func(c *Candidate) { c.Events[0].NativeDeltaLamports = "-9" }, "native_cashflow_mismatch"},
		{"sell-cash", func(c *Candidate) { c.Events[1].NativeDeltaLamports = "11" }, "native_cashflow_mismatch"},
		{"identity", func(c *Candidate) { x := c.Events[0]; x.GrossLamports = "11"; c.Events = append(c.Events, x) }, "conflicting_event_identity"},
		{"signature", func(c *Candidate) { x := c.Events[0]; x.ID = "different-id"; c.Events = append(c.Events, x) }, "multiple_events_one_transaction"},
		{"order", func(c *Candidate) { c.Events[1].Slot = c.Events[0].Slot }, "ambiguous_transaction_order"},
		{"time-order", func(c *Candidate) { c.Events[1].Time = "2026-11-25T00:00:00Z" }, "nonmonotonic_event_time"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, _ := fixture()
			c := roundtrips(1, 1, "12", "9")
			tc.edit(&c)
			r := evaluateFixture(t, p, c)
			if r.Status != "unknown" || r.Wins != "0" || r.Resolved != "0" || !hasReason(r, tc.reason) {
				t.Fatalf("conflicting episode counted %+v", r)
			}
			for _, ep := range r.Episodes {
				if ep.NetLamports != "" || ep.Status != "unknown" {
					t.Fatalf("conflicting net retained %+v", ep)
				}
			}
		})
	}
}

func TestWalletStudySampleAndBreakevenBoundaries(t *testing.T) {
	for _, n := range []int{29, 30, 31} {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			p, _ := fixture()
			p.MinimumResolved = "30"
			r := evaluateFixture(t, p, roundtrips(n, n, "12", "9"))
			want := "pass"
			if n == 29 {
				want = "fail"
			}
			if criterion(r, "minimum_resolved") != want || r.CountsScope != "complete_admitted_window" {
				t.Fatalf("sample boundary %+v", r)
			}
		})
	}
	p, _ := fixture()
	c := roundtrips(10, 7, "12", "9")
	c.Events[19].GrossLamports = "10"
	c.Events[19].NativeDeltaLamports = "10"
	r := evaluateFixture(t, p, c)
	if r.Wins != "7" || r.Losses != "2" || r.Breakevens != "1" || r.Resolved != "10" || criterion(r, "closed_rate") != "pass" {
		t.Fatalf("breakeven denominator %+v", r)
	}
	assertFraction(t, r.ClosedRate, "7", "10")
	c.Events[0].GrossLamports = "12"
	c.Events[0].NativeDeltaLamports = "-12"
	r = evaluateFixture(t, p, c)
	if r.Wins != "6" || r.Breakevens != "2" || criterion(r, "closed_rate") != "fail" {
		t.Fatalf("rounded or breakeven rate %+v", r)
	}
}

func TestWalletStudyCaptureBindingsAndCutoffEdges(t *testing.T) {
	p, _ := fixture()
	c := roundtrips(1, 1, "12", "9")
	pp, raw := admitted(t, p, c)
	for _, captures := range []map[string]bool{nil, {strings.Repeat("b", 64): true}, {testCapture: false}} {
		r, err := Evaluate(pp, raw, captures)
		if err != nil || r.Status != "unknown" || !hasReason(r, "capture_bytes_unavailable") {
			t.Fatalf("capture absence %+v %v", r, err)
		}
	}
	pp.Admissions[0].CaptureSHA256 = strings.Repeat("b", 64)
	r, err := Evaluate(pp, raw, map[string]bool{testCapture: true})
	if err != nil || r.Status != "unknown" || !hasReason(r, "no_independent_policy_admission") {
		t.Fatalf("wrong binding %+v %v", r, err)
	}
	for _, tc := range []struct {
		name   string
		edit   func(*Candidate)
		reason string
	}{
		{"cutoff-close", func(c *Candidate) { c.Events[1].Time = p.Cutoff; c.Events[1].AvailableAt = p.Cutoff }, "event_time_or_finality_unknown"},
		{"unknown-finality", func(c *Candidate) { c.Events[1].Finality = "unknown" }, "event_time_or_finality_unknown"},
		{"unknown-cost", func(c *Candidate) {
			c.Events[1].CostState = "unknown"
			c.Events[1].CostLamports = ""
			c.Events[1].NativeDeltaLamports = ""
		}, "unknown_wallet_cost"},
		{"decimals", func(c *Candidate) { c.Events[1].Decimals = "1" }, "decimal_conflict"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cc := roundtrips(1, 1, "12", "9")
			tc.edit(&cc)
			r := evaluateFixture(t, p, cc)
			if r.Status != "unknown" || r.Resolved != "0" || r.Episodes[0].NetLamports != "" || !hasReason(r, tc.reason) {
				t.Fatalf("boundary %+v", r)
			}
		})
	}
	c.Events[0].Time = p.WindowStart
	c.Events[0].AvailableAt = p.WindowStart
	r = evaluateFixture(t, p, c)
	if r.Status != "qualified" {
		t.Fatalf("inclusive start %+v", r)
	}
	c = roundtrips(1, 1, "12", "9")
	for i := range c.Events {
		c.Events[i].Time = p.ActiveStart
		c.Events[i].AvailableAt = p.ActiveStart
	}
	r = evaluateFixture(t, p, c)
	if criterion(r, "active_finalized_swap") != "pass" {
		t.Fatalf("inclusive active boundary %+v", r)
	}
}

func TestWalletStudyUint64AggregateRemainsExact(t *testing.T) {
	p, _ := fixture()
	c := roundtrips(2, 2, "18446744073709551615", "9")
	for i := 0; i < len(c.Events); i += 2 {
		c.Events[i].GrossLamports = "1"
		c.Events[i].CostLamports = "18446744073709551615"
		c.Events[i].NativeDeltaLamports = "-18446744073709551616"
	}
	r := evaluateFixture(t, p, c)
	if r.Losses != "2" || r.WalletCostsLamports != "36893488147419103230" {
		t.Fatalf("aggregate overflow %+v", r)
	}
	assertFraction(t, r.PeriodNet, "-2", "1")
	c.Events[0].TokenRaw = "18446744073709551616"
	data, _ := json.Marshal(c)
	if _, err := DecodeCandidate(data); err == nil {
		t.Fatal("raw uint64 overflow accepted")
	}
}

func TestWalletStudyReportExplainsUnknownCoverage(t *testing.T) {
	p, c := fixture()
	c.Coverage.History = "unknown"
	c.Coverage.Gaps = []string{"history-not-reconstructed", "basis-not-reviewed"}
	c.Coverage.From = strings.Repeat("sensitive-raw-path/", 100)
	r := evaluateFixture(t, p, c)
	if r.WindowStart != p.WindowStart || r.Cutoff != p.Cutoff || r.ActiveStart != p.ActiveStart || r.FrozenAt != p.FrozenAt || r.CapturedAt != c.CapturedAt || r.DeclaredCoverage.From != "" || r.DeclaredCoverage.To != c.Coverage.To || !reflect.DeepEqual(r.DeclaredCoverage.Gaps, c.Coverage.Gaps) || r.ReviewReference != "synthetic-reviewed-oracle" {
		t.Fatalf("coverage report %+v", r)
	}
	for _, v := range r.Criteria {
		if v.Reasons == nil || v.State != "pass" && len(v.Reasons) == 0 {
			t.Fatalf("unexplained criterion %+v", v)
		}
	}
	data, _ := json.Marshal(r)
	if strings.Contains(string(data), "sensitive-raw-path/") {
		t.Fatal("invalid source text copied into report")
	}
}

func TestWalletStudyParserStructuralBudgets(t *testing.T) {
	for _, depth := range []int{16, 17} {
		typ := reflect.TypeOf("")
		for i := 0; i < depth; i++ {
			typ = reflect.SliceOf(typ)
		}
		data := []byte(strings.Repeat("[", depth) + `"x"` + strings.Repeat("]", depth))
		err := strict(data, reflect.New(typ).Interface())
		if (err == nil) != (depth == 16) {
			t.Fatalf("depth %d: %v", depth, err)
		}
	}
	for _, n := range []int{499999, 500000} {
		data := []byte("[" + strings.Repeat(`"",`, n-1) + `""]`)
		var out []string
		err := strict(data, &out)
		if (err == nil) != (n == 499999) {
			t.Fatalf("nodes %d: %v", n, err)
		}
	}
	p, c := fixture()
	m := Manifest{Schema: "nerau-wallet-study-manifest-v1", StudyID: p.StudyID, Policy: FileRef{"policy.json", testCapture}, Captures: []FileRef{}, Candidates: []FileRef{}}
	for i := 0; i < 101; i++ {
		m.Candidates = append(m.Candidates, FileRef{fmt.Sprintf("c%d.json", i), testCapture})
		if i >= 99 {
			b, _ := json.Marshal(m)
			_, err := DecodeManifest(b)
			if (err == nil) != (i == 99) {
				t.Fatalf("candidate array %d: %v", i+1, err)
			}
		}
	}
	for i := 0; i < 201; i++ {
		m.Captures = append(m.Captures, FileRef{fmt.Sprintf("raw%d.json", i), testCapture})
	}
	m.Candidates = []FileRef{}
	b, _ := json.Marshal(m)
	if _, err := DecodeManifest(b); err == nil {
		t.Fatal("capture array budget")
	}
	for i := 0; i < 1001; i++ {
		c.Closing = append(c.Closing, Balance{Mint: signature(i + 2)[32:], Decimals: "0", Quantity: "0"})
	}
	b, _ = json.Marshal(c)
	if _, err := DecodeCandidate(b); err == nil {
		t.Fatal("snapshot budget")
	}
}
