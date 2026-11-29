package walletstudy

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const maxFile = 8 << 20

type FileRef struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type Manifest struct {
	Schema     string    `json:"schema"`
	StudyID    string    `json:"study_id"`
	Policy     FileRef   `json:"policy"`
	Captures   []FileRef `json:"captures"`
	Candidates []FileRef `json:"candidates"`
}

type Admission struct {
	Wallet          string `json:"wallet"`
	EvidenceSHA256  string `json:"evidence_sha256"`
	CaptureSHA256   string `json:"capture_sha256"`
	ReviewReference string `json:"review_reference"`
	ReviewedAt      string `json:"reviewed_at"`
}

type Policy struct {
	Schema          string      `json:"schema"`
	StudyID         string      `json:"study_id"`
	PolicyID        string      `json:"policy_id"`
	Genesis         string      `json:"genesis"`
	WindowStart     string      `json:"window_start"`
	Cutoff          string      `json:"cutoff"`
	ActiveStart     string      `json:"active_start"`
	FrozenAt        string      `json:"frozen_at"`
	MinimumResolved string      `json:"minimum_resolved"`
	WinNumerator    string      `json:"win_numerator"`
	WinDenominator  string      `json:"win_denominator"`
	Synthetic       bool        `json:"synthetic"`
	Admissions      []Admission `json:"admissions"`
}

type Coverage struct {
	From      string   `json:"from"`
	To        string   `json:"to"`
	History   string   `json:"history"`
	Opening   string   `json:"opening"`
	Closing   string   `json:"closing"`
	Costs     string   `json:"costs"`
	Semantics string   `json:"semantics"`
	Universe  string   `json:"universe"`
	Gaps      []string `json:"gaps"`
}

type Balance struct {
	Mint     string `json:"mint"`
	Decimals string `json:"decimals"`
	Quantity string `json:"quantity"`
}

type Event struct {
	ID                  string `json:"id"`
	Signature           string `json:"signature"`
	Slot                string `json:"slot"`
	Index               string `json:"index"`
	Time                string `json:"time"`
	AvailableAt         string `json:"available_at"`
	Finality            string `json:"finality"`
	Kind                string `json:"kind"`
	Mint                string `json:"mint"`
	Decimals            string `json:"decimals"`
	TokenRaw            string `json:"token_raw"`
	GrossLamports       string `json:"gross_lamports"`
	CostLamports        string `json:"cost_lamports"`
	CostState           string `json:"cost_state"`
	NativeDeltaLamports string `json:"native_delta_lamports"`
	EpisodeRef          string `json:"episode_ref"`
	RentRef             string `json:"rent_ref"`
}

type Candidate struct {
	Schema              string    `json:"schema"`
	StudyID             string    `json:"study_id"`
	Wallet              string    `json:"wallet"`
	Genesis             string    `json:"genesis"`
	CapturedAt          string    `json:"captured_at"`
	CaptureSHA256       string    `json:"capture_sha256"`
	Synthetic           bool      `json:"synthetic"`
	Coverage            Coverage  `json:"coverage"`
	Opening             []Balance `json:"opening"`
	Closing             []Balance `json:"closing"`
	OpeningRentLamports string    `json:"opening_rent_lamports"`
	ClosingRentLamports string    `json:"closing_rent_lamports"`
	Events              []Event   `json:"events"`
}

type Fraction struct {
	Numerator   string `json:"numerator"`
	Denominator string `json:"denominator"`
}

type Criterion struct {
	Name    string   `json:"name"`
	State   string   `json:"state"`
	Reasons []string `json:"reasons"`
}

type Episode struct {
	ID                  string   `json:"id"`
	Mint                string   `json:"mint"`
	OpenedAt            string   `json:"opened_at"`
	ClosedAt            string   `json:"closed_at"`
	Primary             bool     `json:"primary"`
	Status              string   `json:"status"`
	RawRemaining        string   `json:"raw_remaining"`
	GrossBasisRemaining Fraction `json:"gross_basis_remaining"`
	DisposedGrossBasis  Fraction `json:"disposed_gross_basis"`
	NetLamports         string   `json:"net_lamports"`
}

type Report struct {
	Wallet                 string      `json:"wallet"`
	StudyID                string      `json:"study_id"`
	PolicyID               string      `json:"policy_id"`
	EvidenceSHA256         string      `json:"evidence_sha256"`
	CaptureSHA256          string      `json:"capture_sha256"`
	Status                 string      `json:"status"`
	Level                  string      `json:"level"`
	Synthetic              bool        `json:"synthetic"`
	LiveChainAuthenticated bool        `json:"live_chain_authenticated"`
	ActivationEligible     bool        `json:"activation_eligible"`
	PaperReviewEligible    bool        `json:"paper_review_eligible"`
	CountsComplete         bool        `json:"counts_complete"`
	CountsScope            string      `json:"counts_scope"`
	WindowStart            string      `json:"window_start"`
	Cutoff                 string      `json:"cutoff"`
	ActiveStart            string      `json:"active_start"`
	FrozenAt               string      `json:"frozen_at"`
	CapturedAt             string      `json:"captured_at"`
	DeclaredCoverage       Coverage    `json:"declared_coverage"`
	ReviewReference        string      `json:"review_reference"`
	Started                string      `json:"started"`
	Resolved               string      `json:"resolved"`
	Open                   string      `json:"open"`
	ExternalDispositions   string      `json:"external_dispositions"`
	Wins                   string      `json:"wins"`
	Losses                 string      `json:"losses"`
	Breakevens             string      `json:"breakevens"`
	ClosedRate             Fraction    `json:"closed_rate"`
	WinsToDate             Fraction    `json:"wins_to_date"`
	PeriodNet              Fraction    `json:"period_net_realized_gross_basis_minus_current_expenses"`
	WalletCostsLamports    string      `json:"wallet_costs_lamports"`
	FailedAttempts         string      `json:"failed_attempts"`
	FailedCostsLamports    string      `json:"failed_costs_lamports"`
	LockedRentLamports     string      `json:"locked_rent_lamports"`
	LiquidationValue       string      `json:"liquidation_value_lamports"`
	DuplicateEvents        string      `json:"duplicate_events"`
	Criteria               []Criterion `json:"criteria"`
	Reasons                []string    `json:"reasons"`
	Episodes               []Episode   `json:"episodes"`
}

func bad() error { return errors.New("wallet study: invalid bounded normalized evidence") }

func folded(s string) string {
	return strings.Map(func(r rune) rune {
		for {
			n := unicode.SimpleFold(r)
			if n <= r {
				return n
			}
			r = n
		}
	}, s)
}

func strict(data []byte, out any) error {
	if len(data) == 0 || len(data) > maxFile || !utf8.Valid(data) {
		return bad()
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	nodes := 0
	var parse func(int) (any, error)
	parse = func(depth int) (any, error) {
		nodes++
		if depth > 16 || nodes > 500000 {
			return nil, bad()
		}
		t, err := d.Token()
		if err != nil {
			return nil, bad()
		}
		switch x := t.(type) {
		case json.Delim:
			if x == '{' {
				m, seen := map[string]any{}, map[string]bool{}
				for d.More() {
					nodes++
					t, err := d.Token()
					k, ok := t.(string)
					if err != nil || !ok || seen[folded(k)] || nodes > 500000 {
						return nil, bad()
					}
					seen[folded(k)] = true
					v, err := parse(depth + 1)
					if err != nil {
						return nil, err
					}
					m[k] = v
				}
				end, err := d.Token()
				if err != nil || end != json.Delim('}') {
					return nil, bad()
				}
				return m, nil
			}
			if x == '[' {
				a := []any{}
				for d.More() {
					v, err := parse(depth + 1)
					if err != nil {
						return nil, err
					}
					a = append(a, v)
				}
				end, err := d.Token()
				if err != nil || end != json.Delim(']') {
					return nil, bad()
				}
				return a, nil
			}
			return nil, bad()
		case string, bool:
			return t, nil
		default:
			return nil, bad()
		}
	}
	v, err := parse(0)
	if err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return bad()
	}
	var shape func(any, reflect.Type) bool
	shape = func(v any, typ reflect.Type) bool {
		switch typ.Kind() {
		case reflect.Struct:
			m, ok := v.(map[string]any)
			if !ok || len(m) != typ.NumField() {
				return false
			}
			for i := 0; i < typ.NumField(); i++ {
				f := typ.Field(i)
				n := f.Tag.Get("json")
				x, ok := m[n]
				if !ok || !shape(x, f.Type) {
					return false
				}
			}
			return true
		case reflect.Slice:
			a, ok := v.([]any)
			if !ok {
				return false
			}
			for _, x := range a {
				if !shape(x, typ.Elem()) {
					return false
				}
			}
			return true
		case reflect.String:
			_, ok := v.(string)
			return ok
		case reflect.Bool:
			_, ok := v.(bool)
			return ok
		}
		return false
	}
	if !shape(v, reflect.TypeOf(out).Elem()) {
		return bad()
	}
	if json.Unmarshal(data, out) != nil {
		return bad()
	}
	return nil
}

func ident(s string) bool {
	if len(s) < 1 || len(s) > 96 {
		return false
	}
	for _, c := range []byte(s) {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.' || c == ':') {
			return false
		}
	}
	return true
}

func hashOK(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func base58(s string, size int) bool {
	if len(s) < 1 || len(s) > 96 {
		return false
	}
	n := new(big.Int)
	alphabet := "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	for _, c := range s {
		v := strings.IndexRune(alphabet, c)
		if v < 0 {
			return false
		}
		n.Mul(n, big.NewInt(58))
		n.Add(n, big.NewInt(int64(v)))
	}
	if n.Sign() == 0 {
		return false
	}
	zeros := 0
	for zeros < len(s) && s[zeros] == '1' {
		zeros++
	}
	return zeros+len(n.Bytes()) == size
}

func genesisOK(s string) bool {
	if len(s) < 1 || len(s) > 64 {
		return false
	}
	for _, c := range s {
		if !strings.ContainsRune("123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz", c) {
			return false
		}
	}
	return true
}

func uintValue(s string) (*big.Int, bool) {
	if len(s) == 0 || len(s) > 20 || len(s) > 1 && s[0] == '0' {
		return nil, false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return nil, false
		}
	}
	n, ok := new(big.Int).SetString(s, 10)
	return n, ok && n.BitLen() <= 64
}

func signedValue(s string) (*big.Int, bool) {
	m := s
	if strings.HasPrefix(m, "-") {
		m = m[1:]
	}
	if len(m) == 0 || len(m) > 20 || len(m) > 1 && m[0] == '0' || s == "-0" {
		return nil, false
	}
	for _, c := range m {
		if c < '0' || c > '9' {
			return nil, false
		}
	}
	n, ok := new(big.Int).SetString(s, 10)
	if !ok {
		return nil, false
	}
	limit := new(big.Int).Lsh(big.NewInt(1), 65)
	limit.Sub(limit, big.NewInt(2))
	return n, new(big.Int).Abs(new(big.Int).Set(n)).Cmp(limit) <= 0
}

func instant(s string) (time.Time, bool) {
	if len(s) > 40 || !(strings.HasSuffix(s, "Z") || strings.HasSuffix(s, "+00:00")) {
		return time.Time{}, false
	}
	t, e := time.Parse(time.RFC3339Nano, s)
	return t, e == nil && !t.IsZero()
}

func positivePolicy(s string) bool {
	n, ok := uintValue(s)
	return ok && n.Sign() > 0 && n.Cmp(big.NewInt(1000000)) <= 0
}

func validPolicy(p Policy) bool {
	if p.Schema != "nerau-wallet-study-policy-v1" || !ident(p.StudyID) || !ident(p.PolicyID) || !genesisOK(p.Genesis) || len(p.Admissions) > 100 || p.Admissions == nil {
		return false
	}
	start, a := instant(p.WindowStart)
	cutoff, b := instant(p.Cutoff)
	active, c := instant(p.ActiveStart)
	frozen, d := instant(p.FrozenAt)
	if !a || !b || !c || !d || !start.Equal(cutoff.Add(-30*24*time.Hour)) || !active.Equal(cutoff.Add(-7*24*time.Hour)) || frozen.Before(cutoff) {
		return false
	}
	if !positivePolicy(p.MinimumResolved) || !positivePolicy(p.WinNumerator) || !positivePolicy(p.WinDenominator) {
		return false
	}
	n, _ := uintValue(p.WinNumerator)
	den, _ := uintValue(p.WinDenominator)
	if n.Cmp(den) > 0 {
		return false
	}
	seenWallet, seenHash := map[string]bool{}, map[string]bool{}
	for _, a := range p.Admissions {
		t, ok := instant(a.ReviewedAt)
		if !base58(a.Wallet, 32) || !hashOK(a.EvidenceSHA256) || !hashOK(a.CaptureSHA256) || !ident(a.ReviewReference) || !ok || t.After(frozen) || seenWallet[a.Wallet] || seenHash[a.EvidenceSHA256] {
			return false
		}
		seenWallet[a.Wallet] = true
		seenHash[a.EvidenceSHA256] = true
	}
	return true
}

func DecodeManifest(data []byte) (Manifest, error) {
	var m Manifest
	if strict(data, &m) != nil {
		return m, bad()
	}
	if m.Schema != "nerau-wallet-study-manifest-v1" || !ident(m.StudyID) || len(m.Candidates) > 100 || len(m.Captures) > 200 {
		return m, bad()
	}
	refs := append([]FileRef{m.Policy}, m.Captures...)
	refs = append(refs, m.Candidates...)
	seen := map[string]bool{}
	for _, r := range refs {
		if !ident(r.Path) || !hashOK(r.SHA256) || seen[r.Path] {
			return m, bad()
		}
		seen[r.Path] = true
	}
	return m, nil
}

func DecodePolicy(data []byte) (Policy, error) {
	var p Policy
	if strict(data, &p) != nil || !validPolicy(p) {
		return p, bad()
	}
	return p, nil
}

func DecodeCandidate(data []byte) (Candidate, error) {
	var c Candidate
	if strict(data, &c) != nil {
		return c, bad()
	}
	if c.Schema != "nerau-wallet-study-candidate-v1" || !ident(c.StudyID) || !base58(c.Wallet, 32) || !genesisOK(c.Genesis) || !hashOK(c.CaptureSHA256) || len(c.Events) > 10000 || len(c.Opening) > 1000 || len(c.Closing) > 1000 || len(c.Coverage.Gaps) > 1000 {
		return c, bad()
	}
	if _, ok := instant(c.CapturedAt); !ok {
		return c, bad()
	}
	for _, s := range []string{c.Coverage.History, c.Coverage.Opening, c.Coverage.Closing, c.Coverage.Costs, c.Coverage.Semantics} {
		if s != "complete" && s != "unknown" {
			return c, bad()
		}
	}
	if c.Coverage.Universe != "memecoin" && c.Coverage.Universe != "unknown" {
		return c, bad()
	}
	for _, s := range c.Coverage.Gaps {
		if !ident(s) {
			return c, bad()
		}
	}
	for _, list := range [][]Balance{c.Opening, c.Closing} {
		seen := map[string]bool{}
		for _, b := range list {
			dec, ok := uintValue(b.Decimals)
			_, q := uintValue(b.Quantity)
			if !base58(b.Mint, 32) || !ok || dec.Cmp(big.NewInt(255)) > 0 || !q || seen[b.Mint] {
				return c, bad()
			}
			seen[b.Mint] = true
		}
	}
	for _, s := range []string{c.OpeningRentLamports, c.ClosingRentLamports} {
		if s != "" {
			if _, ok := uintValue(s); !ok {
				return c, bad()
			}
		}
	}
	for _, e := range c.Events {
		if !ident(e.ID) || !base58(e.Signature, 64) || e.EpisodeRef != "" && !ident(e.EpisodeRef) || e.RentRef != "" && !ident(e.RentRef) {
			return c, bad()
		}
		if _, ok := uintValue(e.Slot); !ok {
			return c, bad()
		}
		if _, ok := uintValue(e.Index); !ok {
			return c, bad()
		}
		if e.Time != "" {
			if _, ok := instant(e.Time); !ok {
				return c, bad()
			}
		}
		if e.AvailableAt != "" {
			if _, ok := instant(e.AvailableAt); !ok {
				return c, bad()
			}
		}
		if e.Finality != "finalized" && e.Finality != "unknown" {
			return c, bad()
		}
		switch e.Kind {
		case "buy", "sell", "failed", "transfer_in", "transfer_out", "rent_lock", "rent_refund", "unsupported":
		default:
			return c, bad()
		}
		if e.CostState != "known" && e.CostState != "unknown" {
			return c, bad()
		}
		if e.CostState == "known" {
			if _, ok := uintValue(e.CostLamports); !ok {
				return c, bad()
			}
		} else if e.CostLamports != "" {
			return c, bad()
		}
		if e.NativeDeltaLamports != "" {
			if _, ok := signedValue(e.NativeDeltaLamports); !ok {
				return c, bad()
			}
		}
		if e.Mint != "" && !base58(e.Mint, 32) {
			return c, bad()
		}
		if e.Decimals != "" {
			d, ok := uintValue(e.Decimals)
			if !ok || d.Cmp(big.NewInt(255)) > 0 {
				return c, bad()
			}
		}
		for _, s := range []string{e.TokenRaw, e.GrossLamports} {
			if s == "" && e.Kind == "unsupported" {
				continue
			}
			if _, ok := uintValue(s); !ok {
				return c, bad()
			}
		}
	}
	return c, nil
}

type lot struct {
	quantity *big.Int
	basis    *big.Rat
}
type campaign struct {
	report   Episode
	quantity *big.Int
	lots     []lot
	net      *big.Int
	disposed *big.Rat
	bad      bool
	closed   bool
}

func fraction(r *big.Rat) Fraction {
	if r == nil {
		return Fraction{}
	}
	return Fraction{r.Num().String(), r.Denom().String()}
}

func digest(data []byte) string { h := sha256.Sum256(data); return hex.EncodeToString(h[:]) }
func intval(s string) *big.Int {
	n, _ := uintValue(s)
	if n == nil {
		return new(big.Int)
	}
	return n
}
func inc(n int) string { return strconv.Itoa(n) }

func ratioPass(wins, resolved int64, numerator, denominator string) bool {
	n, _ := uintValue(numerator)
	d, _ := uintValue(denominator)
	if resolved <= 0 || wins < 0 || wins > resolved || n == nil || d == nil {
		return false
	}
	return new(big.Int).Mul(d, big.NewInt(wins)).Cmp(new(big.Int).Mul(n, big.NewInt(resolved))) >= 0
}

func quoteMint(s string) bool {
	return s == "So11111111111111111111111111111111111111112" || s == "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v" || s == "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB"
}

func Evaluate(p Policy, data []byte, captures map[string]bool) (Report, error) {
	r := Report{StudyID: p.StudyID, PolicyID: p.PolicyID, Status: "unknown", Level: "offline_dataset_reconstruction", CountsScope: "observed_records_only", Reasons: []string{}, Criteria: []Criterion{}, Episodes: []Episode{}}
	if !validPolicy(p) {
		return r, bad()
	}
	c, err := DecodeCandidate(data)
	if err != nil {
		return r, err
	}
	r.Wallet = c.Wallet
	r.Synthetic = c.Synthetic
	r.EvidenceSHA256 = digest(data)
	r.CaptureSHA256 = c.CaptureSHA256
	r.WindowStart = p.WindowStart
	r.Cutoff = p.Cutoff
	r.ActiveStart = p.ActiveStart
	r.FrozenAt = p.FrozenAt
	r.CapturedAt = c.CapturedAt
	r.DeclaredCoverage = c.Coverage
	r.DeclaredCoverage.Gaps = append([]string{}, c.Coverage.Gaps...)
	if _, ok := instant(r.DeclaredCoverage.From); !ok {
		r.DeclaredCoverage.From = ""
	}
	if _, ok := instant(r.DeclaredCoverage.To); !ok {
		r.DeclaredCoverage.To = ""
	}
	start, _ := instant(p.WindowStart)
	cutoff, _ := instant(p.Cutoff)
	active, _ := instant(p.ActiveStart)
	frozen, _ := instant(p.FrozenAt)
	captured, _ := instant(c.CapturedAt)
	reasons := map[string]bool{}
	incomplete := false
	mark := func(s string) { reasons[s] = true; incomplete = true }
	if c.StudyID != p.StudyID || c.Genesis != p.Genesis || c.Synthetic != p.Synthetic {
		mark("scope_mismatch")
	}
	if captured.Before(cutoff) || captured.After(frozen) {
		mark("capture_time_outside_screen")
	}
	from, a := instant(c.Coverage.From)
	to, b := instant(c.Coverage.To)
	if !a || !b || !from.Equal(start) || !to.Equal(cutoff) {
		mark("coverage_window_mismatch")
	}
	admitted := false
	for _, v := range p.Admissions {
		if v.Wallet == c.Wallet && v.EvidenceSHA256 == r.EvidenceSHA256 && v.CaptureSHA256 == c.CaptureSHA256 {
			reviewed, _ := instant(v.ReviewedAt)
			if !reviewed.Before(captured) {
				admitted = true
				r.ReviewReference = v.ReviewReference
			}
		}
	}
	if !admitted {
		mark("no_independent_policy_admission")
	}
	if !captures[c.CaptureSHA256] {
		mark("capture_bytes_unavailable")
	}
	for _, s := range []string{c.Coverage.History, c.Coverage.Opening, c.Coverage.Closing, c.Coverage.Costs, c.Coverage.Semantics} {
		if s != "complete" {
			mark("incomplete_reconstruction")
		}
	}
	if c.Coverage.Universe != "memecoin" {
		mark("universe_unknown")
	}
	if len(c.Coverage.Gaps) > 0 {
		mark("coverage_gaps")
	}
	quantities := map[string]*big.Int{}
	decimals := map[string]string{}
	for _, v := range c.Opening {
		quantities[v.Mint] = intval(v.Quantity)
		decimals[v.Mint] = v.Decimals
		if quantities[v.Mint].Sign() != 0 {
			mark("carry_in_basis_unsupported")
		}
	}
	for _, v := range c.Closing {
		if d, ok := decimals[v.Mint]; ok && d != v.Decimals {
			mark("decimal_conflict")
		}
		decimals[v.Mint] = v.Decimals
	}
	events := make([]Event, 0, len(c.Events))
	ids := map[string]Event{}
	sigs := map[string]Event{}
	duplicates := 0
	identityConflict := false
	for _, e := range c.Events {
		if old, ok := ids[e.ID]; ok {
			if old == e {
				duplicates++
				continue
			}
			mark("conflicting_event_identity")
			identityConflict = true
			continue
		}
		if old, ok := sigs[e.Signature]; ok {
			if old == e {
				duplicates++
				continue
			}
			mark("multiple_events_one_transaction")
			identityConflict = true
			continue
		}
		ids[e.ID] = e
		sigs[e.Signature] = e
		events = append(events, e)
	}
	sort.Slice(events, func(i, j int) bool {
		a, b := events[i], events[j]
		n := intval(a.Slot).Cmp(intval(b.Slot))
		if n != 0 {
			return n < 0
		}
		n = intval(a.Index).Cmp(intval(b.Index))
		if n != 0 {
			return n < 0
		}
		return a.ID < b.ID
	})
	open := map[string]*campaign{}
	all := []*campaign{}
	byID := map[string]*campaign{}
	fees := new(big.Int)
	failedFees := new(big.Int)
	failedCount := 0
	feesKnown := !identityConflict && c.Coverage.History == "complete" && c.Coverage.Costs == "complete" && len(c.Coverage.Gaps) == 0
	period := new(big.Rat)
	economicKnown := !incomplete
	lastTime := time.Time{}
	activity := false
	rent := map[string]*big.Int{}
	rentTotal := new(big.Int)
	rentKnown := true
	if c.OpeningRentLamports == "" || c.ClosingRentLamports == "" {
		mark("rent_snapshot_unknown")
		rentKnown = false
	} else if c.OpeningRentLamports != "0" {
		mark("opening_rent_attribution_unsupported")
		rentKnown = false
	}
	pendingFees := map[string]*big.Int{}
	pendingUnknown := map[string]bool{}
	unallocated := false
	suppressSigns := identityConflict
	for i, e := range events {
		if i > 0 && e.Slot == events[i-1].Slot && e.Index == events[i-1].Index {
			mark("ambiguous_transaction_order")
			economicKnown = false
			suppressSigns = true
		}
		t, tOK := instant(e.Time)
		available, avOK := instant(e.AvailableAt)
		timing := tOK && avOK && !t.Before(start) && t.Before(cutoff) && !available.Before(t) && !available.After(frozen) && !available.After(captured) && e.Finality == "finalized"
		if !timing {
			mark("event_time_or_finality_unknown")
			economicKnown = false
			feesKnown = false
		}
		if tOK && !lastTime.IsZero() && t.Before(lastTime) {
			mark("nonmonotonic_event_time")
			economicKnown = false
			suppressSigns = true
		}
		if tOK {
			lastTime = t
		}
		cost := new(big.Int)
		known := e.CostState == "known"
		eventBad := !timing || !known
		if known {
			cost = intval(e.CostLamports)
			fees.Add(fees, cost)
		} else {
			mark("unknown_wallet_cost")
			feesKnown = false
			economicKnown = false
		}
		if e.Kind == "failed" {
			failedCount++
			if known {
				failedFees.Add(failedFees, cost)
			}
		}
		gross := intval(e.GrossLamports)
		qty := intval(e.TokenRaw)
		if e.Kind == "unsupported" {
			mark("unsupported_economic_event")
			economicKnown = false
			continue
		}
		if known {
			expected := new(big.Int).Neg(new(big.Int).Set(cost))
			switch e.Kind {
			case "buy", "rent_lock":
				expected.Sub(expected, gross)
			case "sell", "rent_refund":
				expected.Add(expected, gross)
			}
			observed, ok := signedValue(e.NativeDeltaLamports)
			if !ok || observed.Cmp(expected) != 0 {
				mark("native_cashflow_mismatch")
				economicKnown = false
				feesKnown = false
				eventBad = true
			}
		}
		if e.Kind == "rent_lock" || e.Kind == "rent_refund" {
			if e.Mint != "" || e.Decimals != "" || qty.Sign() != 0 || !ident(e.RentRef) || gross.Sign() <= 0 {
				mark("invalid_rent_event")
				rentKnown = false
				economicKnown = false
				suppressSigns = true
				continue
			}
			if rent[e.RentRef] == nil {
				rent[e.RentRef] = new(big.Int)
			}
			if e.Kind == "rent_lock" {
				rent[e.RentRef].Add(rent[e.RentRef], gross)
				rentTotal.Add(rentTotal, gross)
			} else {
				rent[e.RentRef].Sub(rent[e.RentRef], gross)
				rentTotal.Sub(rentTotal, gross)
				if rent[e.RentRef].Sign() < 0 {
					mark("unmatched_rent_refund")
					rentKnown = false
					economicKnown = false
					eventBad = true
				}
			}
			if e.EpisodeRef != "" {
				if pendingFees[e.EpisodeRef] == nil {
					pendingFees[e.EpisodeRef] = new(big.Int)
				}
				pendingFees[e.EpisodeRef].Add(pendingFees[e.EpisodeRef], cost)
				if eventBad {
					pendingUnknown[e.EpisodeRef] = true
				}
			} else if cost.Sign() > 0 || !known || eventBad {
				unallocated = true
			}
			continue
		}
		if e.RentRef != "" {
			mark("unexpected_rent_reference")
			economicKnown = false
			eventBad = true
		}
		if e.Kind == "failed" {
			if qty.Sign() != 0 || gross.Sign() != 0 || e.Mint != "" || e.Decimals != "" {
				mark("failed_transaction_has_fill")
				economicKnown = false
				eventBad = true
			}
			if e.EpisodeRef != "" {
				if pendingFees[e.EpisodeRef] == nil {
					pendingFees[e.EpisodeRef] = new(big.Int)
				}
				pendingFees[e.EpisodeRef].Add(pendingFees[e.EpisodeRef], cost)
				if eventBad {
					pendingUnknown[e.EpisodeRef] = true
				}
			} else if cost.Sign() > 0 || !known || eventBad {
				unallocated = true
			}
			continue
		}
		if !base58(e.Mint, 32) || e.Decimals == "" || quoteMint(e.Mint) || qty.Sign() <= 0 {
			mark("unsupported_asset_or_quantity")
			economicKnown = false
			continue
		}
		if d, ok := decimals[e.Mint]; ok && d != e.Decimals {
			mark("decimal_conflict")
			economicKnown = false
			eventBad = true
		}
		decimals[e.Mint] = e.Decimals
		if quantities[e.Mint] == nil {
			quantities[e.Mint] = new(big.Int)
		}
		inventory := quantities[e.Mint]
		ep := open[e.Mint]
		if e.Kind == "transfer_in" || e.Kind == "transfer_out" {
			mark("external_transfer_basis_unsupported")
			economicKnown = false
			if gross.Sign() != 0 || e.EpisodeRef != "" {
				mark("invalid_transfer_event")
			}
			if ep != nil {
				ep.bad = true
				if e.Kind == "transfer_out" {
					ep.report.Status = "external_disposition"
				} else if ep.report.Status != "external_disposition" {
					ep.report.Status = "unknown"
				}
			}
			if e.Kind == "transfer_in" {
				inventory.Add(inventory, qty)
			} else {
				inventory.Sub(inventory, qty)
				if inventory.Sign() < 0 {
					mark("negative_inventory")
				}
			}
			if ep != nil {
				ep.quantity.Set(inventory)
				if inventory.Sign() == 0 {
					ep.closed = true
					ep.report.ClosedAt = e.Time
					delete(open, e.Mint)
				}
			}
			continue
		}
		if gross.Sign() <= 0 {
			mark("invalid_swap_gross")
			economicKnown = false
			continue
		}
		if e.Kind == "buy" {
			if inventory.Sign() == 0 {
				ep = &campaign{report: Episode{ID: e.ID, Mint: e.Mint, OpenedAt: e.Time, Primary: tOK && !t.Before(start) && t.Before(cutoff), Status: "open"}, quantity: new(big.Int), net: new(big.Int), disposed: new(big.Rat)}
				all = append(all, ep)
				byID[e.ID] = ep
				open[e.Mint] = ep
			}
			if ep == nil {
				mark("acquisition_with_unknown_opening_basis")
				economicKnown = false
				inventory.Add(inventory, qty)
				continue
			}
			if e.EpisodeRef != ep.report.ID {
				mark("episode_reference_mismatch")
				ep.bad = true
				economicKnown = false
			}
			ep.lots = append(ep.lots, lot{new(big.Int).Set(qty), new(big.Rat).SetInt(gross)})
			inventory.Add(inventory, qty)
			ep.quantity.Set(inventory)
			ep.net.Sub(ep.net, gross)
			ep.net.Sub(ep.net, cost)
			ep.bad = ep.bad || eventBad
		} else if e.Kind == "sell" {
			if ep == nil || qty.Cmp(inventory) > 0 {
				mark("disposal_basis_or_inventory_unknown")
				economicKnown = false
				inventory.Sub(inventory, qty)
				continue
			}
			if e.EpisodeRef != ep.report.ID {
				mark("episode_reference_mismatch")
				ep.bad = true
				economicKnown = false
			}
			remaining := new(big.Int).Set(qty)
			disposed := new(big.Rat)
			for remaining.Sign() > 0 && len(ep.lots) > 0 {
				l := &ep.lots[0]
				take := new(big.Int).Set(remaining)
				if take.Cmp(l.quantity) > 0 {
					take.Set(l.quantity)
				}
				portion := new(big.Rat).Mul(new(big.Rat).Set(l.basis), new(big.Rat).SetFrac(take, l.quantity))
				disposed.Add(disposed, portion)
				l.basis.Sub(l.basis, portion)
				l.quantity.Sub(l.quantity, take)
				remaining.Sub(remaining, take)
				if l.quantity.Sign() == 0 {
					ep.lots = ep.lots[1:]
				}
			}
			if remaining.Sign() > 0 {
				mark("disposal_basis_or_inventory_unknown")
				ep.bad = true
				economicKnown = false
			}
			period.Add(period, new(big.Rat).Sub(new(big.Rat).SetInt(gross), disposed))
			ep.disposed.Add(ep.disposed, disposed)
			inventory.Sub(inventory, qty)
			ep.quantity.Set(inventory)
			ep.net.Add(ep.net, gross)
			ep.net.Sub(ep.net, cost)
			ep.bad = ep.bad || eventBad
			if inventory.Sign() == 0 {
				ep.closed = true
				ep.report.ClosedAt = e.Time
				if ep.report.Status != "external_disposition" {
					ep.report.Status = "closed"
				}
				delete(open, e.Mint)
			}
		}
		if timing && economicKnown && ep != nil && !ep.bad && !t.Before(active) {
			activity = true
		}
	}
	for id, cost := range pendingFees {
		ep := byID[id]
		if ep == nil {
			mark("unresolved_episode_cost_reference")
			suppressSigns = true
		} else {
			ep.net.Sub(ep.net, cost)
			ep.bad = ep.bad || pendingUnknown[id]
		}
	}
	if unallocated {
		mark("unallocated_trading_cost")
		suppressSigns = true
	}
	closing := map[string]string{}
	for _, v := range c.Closing {
		closing[v.Mint] = v.Quantity
	}
	for mint, q := range quantities {
		want, ok := closing[mint]
		if !ok || q.Cmp(intval(want)) != 0 {
			mark("closing_inventory_mismatch")
			economicKnown = false
			suppressSigns = true
		}
	}
	for mint, want := range closing {
		if q := quantities[mint]; q == nil && want != "0" {
			mark("closing_inventory_mismatch")
			economicKnown = false
			suppressSigns = true
		}
	}
	if rentKnown && rentTotal.Cmp(intval(c.ClosingRentLamports)) != 0 {
		mark("closing_rent_mismatch")
		rentKnown = false
		economicKnown = false
		suppressSigns = true
	}
	if !rentKnown {
		economicKnown = false
	}
	period.Sub(period, new(big.Rat).SetInt(fees))
	wins, losses, breakevens, started, resolved, openCount, external := 0, 0, 0, 0, 0, 0, 0
	for _, ep := range all {
		ep.bad = ep.bad || suppressSigns
		if ep.report.Primary {
			started++
		}
		if ep.report.Status == "external_disposition" {
			external++
		} else if !ep.closed {
			openCount++
		}
		basis := new(big.Rat)
		for _, l := range ep.lots {
			basis.Add(basis, l.basis)
		}
		ep.report.RawRemaining = ep.quantity.String()
		ep.report.GrossBasisRemaining = fraction(basis)
		ep.report.DisposedGrossBasis = fraction(ep.disposed)
		if ep.bad {
			ep.report.NetLamports = ""
			if ep.report.Status != "external_disposition" {
				ep.report.Status = "unknown"
			}
		} else if ep.closed {
			ep.report.NetLamports = ep.net.String()
		}
		if ep.report.Primary && ep.closed && !ep.bad && ep.report.Status == "closed" {
			resolved++
			switch ep.net.Sign() {
			case 1:
				wins++
			case -1:
				losses++
			default:
				breakevens++
			}
		}
		r.Episodes = append(r.Episodes, ep.report)
	}
	r.Started = inc(started)
	r.Resolved = inc(resolved)
	r.Open = inc(openCount)
	r.ExternalDispositions = inc(external)
	r.Wins = inc(wins)
	r.Losses = inc(losses)
	r.Breakevens = inc(breakevens)
	r.FailedAttempts = inc(failedCount)
	r.DuplicateEvents = inc(duplicates)
	if feesKnown {
		r.WalletCostsLamports = fees.String()
		r.FailedCostsLamports = failedFees.String()
	}
	if rentKnown {
		r.LockedRentLamports = rentTotal.String()
	}
	complete := !incomplete && economicKnown && feesKnown
	r.CountsComplete = complete
	if complete {
		r.CountsScope = "complete_admitted_window"
	}
	if economicKnown && feesKnown {
		r.PeriodNet = fraction(period)
	}
	sampleState, rateState, periodState, activityState := "unknown", "unknown", "unknown", "unknown"
	if complete {
		minimum, _ := uintValue(p.MinimumResolved)
		sampleState = "fail"
		if big.NewInt(int64(resolved)).Cmp(minimum) >= 0 {
			sampleState = "pass"
		}
		if resolved > 0 {
			r.ClosedRate = Fraction{inc(wins), inc(resolved)}
			rateState = "fail"
			if ratioPass(int64(wins), int64(resolved), p.WinNumerator, p.WinDenominator) {
				rateState = "pass"
			}
		}
		if started > 0 {
			r.WinsToDate = Fraction{inc(wins), inc(started)}
		}
		activityState = "fail"
	}
	if economicKnown && feesKnown {
		periodState = "fail"
		if period.Sign() > 0 {
			periodState = "pass"
		}
	}
	if activity {
		activityState = "pass"
	}
	reconstruction := "unknown"
	if complete {
		reconstruction = "pass"
	}
	for s := range reasons {
		r.Reasons = append(r.Reasons, s)
	}
	sort.Strings(r.Reasons)
	makeCriterion := func(name, state, failReason, unknownReason string) Criterion {
		v := Criterion{Name: name, State: state, Reasons: []string{}}
		if state == "fail" {
			v.Reasons = append(v.Reasons, failReason)
		} else if state == "unknown" {
			v.Reasons = append(v.Reasons, unknownReason)
		}
		return v
	}
	rateUnknown := "closed_outcome_signs_or_coverage_unknown"
	if complete && resolved == 0 {
		rateUnknown = "zero_resolved_denominator"
	}
	r.Criteria = []Criterion{
		makeCriterion("admitted_complete_reconstruction", reconstruction, "", "reconstruction_unknown"),
		makeCriterion("minimum_resolved", sampleState, "below_minimum_resolved", "reconstruction_or_count_unknown"),
		makeCriterion("closed_rate", rateState, "below_required_closed_rate", rateUnknown),
		makeCriterion("positive_period_net", periodState, "nonpositive_period_net", "period_economics_unknown"),
		makeCriterion("active_finalized_swap", activityState, "no_active_finalized_swap", "activity_coverage_unknown"),
	}
	if reconstruction == "unknown" && len(r.Reasons) > 0 {
		r.Criteria[0].Reasons = append([]string{}, r.Reasons...)
	}
	allPass := true
	anyFail := false
	for _, v := range r.Criteria {
		if v.State != "pass" {
			allPass = false
		}
		if v.State == "fail" {
			anyFail = true
		}
	}
	if anyFail {
		r.Status = "unqualified"
	} else if allPass {
		r.Status = "qualified"
		r.Level = "meets_reconstructed_screen"
	}
	return r, nil
}
