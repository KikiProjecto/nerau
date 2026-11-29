package paperjournal

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"

	"github.com/gagliardetto/solana-go"
	"nerau/internal/model"
)

const ObservationProfileID = "solana-rpc-mint-observation-v1"
const ObservationProfileV2ID = "solana-helius-mint-observation-v2"

var idPattern = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,64}$`)
var runPattern = regexp.MustCompile(`^paper-[a-z0-9][a-z0-9-]{0,47}$`)

type Input struct {
	Mode, RunID, Mint string
	v                 []any
	raw               []byte
	digest, profile   string
}

type Observation struct {
	DataMode, Status              string
	ReasonCodes                   []string
	RequestSlots, NormalizedFacts []any
}

type Report map[string]any

type refusal struct {
	code string
	hold bool
}

func (e *refusal) Error() string { return e.code }
func fail(code string) error     { return &refusal{code: code} }
func hold(code string) error     { return &refusal{code: code, hold: true} }

func LegacyCaptureError() error     { return fail("LEGACY_CAPTURE_DISABLED") }
func CredentialMissingError() error { return hold("CREDENTIAL_MISSING") }
func CredentialInvalidError() error { return hold("CREDENTIAL_INVALID") }

func ErrorReport(err error) Report {
	code, result := "INVALID_INPUT_OR_LOG", "FAIL"
	var e *refusal
	if errors.As(err, &e) {
		code = e.code
		if e.hold {
			result = "HOLD"
		}
	}
	return Report{"contract_version": 1, "result": result, "reason_codes": []string{code}, "action_allowed": false,
		"durable_ack": false, "receipt_scope": "NO_DURABLE_RECEIPT", "durability_status": "DURABILITY_UNKNOWN",
		"state_available": false, "state_digest": nil, "cash_lamports": nil, "position": nil,
		"network_fees_lamports": nil, "realized_paper_pnl_lamports": nil}
}

func (in *Input) ObservationV2() bool {
	return in != nil && in.Mode == "OBSERVATION_ONLY" && in.v[3] == ObservationProfileV2ID
}

func (in *Input) ErrorReport(err error) Report {
	report := ErrorReport(err)
	if in.ObservationV2() {
		report["contract_version"] = 2
		report["evidence_policy"] = "NORMALIZED_ONLY"
		report["source_bytes_retained"], report["source_bytes_verified"] = false, false
	}
	return report
}

func (in *Input) observationDigest(kind string, value any) string {
	version := "v1"
	if in.ObservationV2() {
		version = "v2"
	}
	return digest("nerau/observation-"+kind+"/"+version, value)
}

func ExitCode(r Report, err error) int {
	if err != nil {
		r = ErrorReport(err)
	}
	switch r["result"] {
	case "PASS":
		return 0
	case "HOLD":
		return 20
	default:
		return 30
	}
}

func canonical(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func digest(domain string, v any) string {
	b := append([]byte(domain+"\n"), canonical(v)...)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func rawHash(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func arr(v any, n int) ([]any, bool) {
	a, ok := v.([]any)
	return a, ok && (n < 0 || len(a) == n)
}
func text(v any) string { s, _ := v.(string); return s }
func known(v any) (any, bool) {
	a, ok := arr(v, -1)
	if !ok || len(a) == 0 || a[0] != true || len(a) != 2 {
		return nil, false
	}
	return a[1], true
}
func option(v any) bool {
	a, ok := arr(v, -1)
	return ok && ((len(a) == 1 && a[0] == false) || (len(a) == 2 && a[0] == true))
}
func u(v any) (uint64, bool) {
	var n model.OrderAmount
	if n.UnmarshalJSON(canonical(v)) != nil {
		return 0, false
	}
	return uint64(n), true
}
func dec(n uint64) string { return strconv.FormatUint(n, 10) }
func hashString(v any) bool {
	s, ok := v.(string)
	if !ok || len(s) != 64 || strings.ToLower(s) != s {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}
func publicKey(v any) bool {
	s, ok := v.(string)
	if !ok {
		return false
	}
	p, err := solana.PublicKeyFromBase58(s)
	return err == nil && !p.IsZero() && p.String() == s
}

func boundedJSON(b []byte, max int, arraysOnly bool) (any, error) {
	if len(b) == 0 || len(b) > max {
		return nil, fail("RESOURCE_LIMIT")
	}
	depth, quoted, escaped := 0, false, false
	for _, c := range b {
		if c > 127 {
			return nil, fail("SCHEMA_INVALID")
		}
		if quoted {
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				quoted = false
			}
			continue
		}
		switch c {
		case '"':
			quoted = true
		case '[', '{':
			depth++
			if depth > 8 || (arraysOnly && c == '{') {
				return nil, fail("SCHEMA_INVALID")
			}
		case ']', '}':
			depth--
		}
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var v any
	if d.Decode(&v) != nil {
		return nil, fail("SCHEMA_INVALID")
	}
	var extra any
	if d.Decode(&extra) != io.EOF || !bytes.Equal(canonical(v), b) {
		return nil, fail("SCHEMA_INVALID")
	}
	var closedValue func(any) bool
	closedValue = func(x any) bool {
		switch z := x.(type) {
		case []any:
			for _, item := range z {
				if !closedValue(item) {
					return false
				}
			}
			return true
		case bool, string:
			return true
		case json.Number:
			return z == "1"
		default:
			return false
		}
	}
	if arraysOnly && !closedValue(v) {
		return nil, fail("SCHEMA_INVALID")
	}
	return v, nil
}

func ObservationProfile() []any {
	return []any{1, ObservationProfileID, "solana", "mainnet-beta", "5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2N9d", "https://api.mainnet-beta.solana.com", "https://api.dexscreener.com/tokens/v1/solana/{mint}", "confirmed", "jsonParsed", "20", "4", "1048576", "500", "4", "HOLD_ONLY"}
}
func ObservationProfileDigest() string {
	return digest("nerau/observation-policy/v1", ObservationProfile())
}

func ObservationProfileV2() []any {
	return []any{1, ObservationProfileV2ID, "solana", "mainnet-beta", "5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2N9d", "https://mainnet.helius-rpc.com/", "https://api.dexscreener.com/tokens/v1/solana/{mint}", "confirmed", "jsonParsed", "20", "4", "1048576", "500", "4", "HOLD_ONLY", "api-key-query", "api-key", true, "NORMALIZED_ONLY", "NORMALIZED_ONLY_V2", "VISIBLE_ASCII_1_256_NO_TRIM", "DECIMAL_PLAIN_MINIMAL_512", "NO_RAW_SOURCE_REPLAY", "NO_RETRY_NO_FALLBACK", "64", "TLS_NO_PROXY_COOKIE_REDIRECT_KEEPALIVE", "IDENTITY_CONTENT_ENCODING_ONLY"}
}

func ObservationProfileV2Digest() string {
	return digest("nerau/observation-policy/v2", ObservationProfileV2())
}

func ParseInput(b []byte) (*Input, error) {
	if len(b) > 1<<20 {
		return nil, fail("RESOURCE_LIMIT")
	}
	if len(b) < 2 || b[len(b)-1] != '\n' {
		return nil, fail("SCHEMA_INVALID")
	}
	v, err := boundedJSON(b[:len(b)-1], 1<<20, true)
	if err != nil {
		return nil, err
	}
	a, ok := arr(v, 6)
	if !ok || a[0] != json.Number("1") || !runPattern.MatchString(text(a[2])) {
		return nil, fail("SCHEMA_INVALID")
	}
	i := &Input{Mode: text(a[1]), RunID: text(a[2]), v: a, raw: bytes.Clone(b)}
	if i.Mode == "OBSERVATION_ONLY" {
		legacy := a[3] == ObservationProfileID && a[4] == ObservationProfileDigest()
		active := a[3] == ObservationProfileV2ID && a[4] == ObservationProfileV2Digest()
		if (!legacy && !active) || !publicKey(a[5]) {
			return nil, fail("SCHEMA_INVALID")
		}
		i.Mint, i.profile = text(a[5]), text(a[4])
		i.digest = i.observationDigest("input", a)
		return i, nil
	}
	if i.Mode != "PAPER_ONLY" {
		return nil, fail("SCHEMA_INVALID")
	}
	p, ok := arr(a[3], 8)
	if !ok || p[0] != "SYNTHETIC_FIXED_PRICE_V1" || p[7] != "0" {
		return nil, fail("SCHEMA_INVALID")
	}
	for _, z := range p[1:] {
		if _, ok := u(z); !ok {
			return nil, fail("SCHEMA_INVALID")
		}
	}
	obs, ok := arr(a[4], -1)
	if !ok || len(obs) == 0 || len(obs) > 16 {
		return nil, fail("RESOURCE_LIMIT")
	}
	ids := map[string]bool{}
	for _, z := range obs {
		o, ok := arr(z, 15)
		if !ok || !idPattern.MatchString(text(o[0])) || ids[text(o[0])] {
			return nil, fail("DUPLICATE_OBSERVATION_ID")
		}
		ids[text(o[0])] = true
		if err := validatePaperObservation(o); err != nil {
			return nil, err
		}
	}
	steps, ok := arr(a[5], 2)
	if !ok {
		return nil, fail("STEP_ORDER")
	}
	seen := map[string]bool{"open": true, "close": true}
	var previous uint64
	for n, z := range steps {
		s, ok := arr(z, 10)
		if !ok || !idPattern.MatchString(text(s[0])) || seen[text(s[0])] {
			return nil, fail("DUPLICATE_STEP_ID")
		}
		seen[text(s[0])] = true
		if !ids[text(s[2])] {
			return nil, fail("OBSERVATION_REFERENCE")
		}
		tm, good := u(s[3])
		if !good || tm < previous || s[1] != []string{"BUY", "SELL"}[n] || !idPattern.MatchString(text(s[4])) || !publicKey(s[5]) {
			return nil, fail("STEP_ORDER")
		}
		previous = tm
		for _, j := range []int{6, 7, 8} {
			v, good := u(s[j])
			if !good || (j == 6 && v > 9) {
				return nil, fail("SCHEMA_INVALID")
			}
		}
		cost, good := arr(s[9], 7)
		if !good || cost[0] != "PAPER_ASSUMPTION" {
			return nil, fail("SCHEMA_INVALID")
		}
		for j, z := range cost[1:] {
			if !option(z) {
				return nil, fail("SCHEMA_INVALID")
			}
			if x, yes := known(z); yes {
				n, yes := u(x)
				if !yes || (j == 5 && n > 10000) {
					return nil, fail("COST_CONTRADICTION")
				}
			}
		}
		f, fk := known(cost[1])
		pr, pk := known(cost[2])
		if fk && pk {
			fn, _ := u(f)
			pn, _ := u(pr)
			if pn > fn {
				return nil, fail("COST_CONTRADICTION")
			}
		}
	}
	i.digest, i.profile = digest("nerau/paper-input/v1", a), digest("nerau/paper-policy/v1", p)
	return i, nil
}

func validatePaperObservation(o []any) error {
	if o[2] != "solana" || !idPattern.MatchString(text(o[3])) || !idPattern.MatchString(text(o[5])) || !idPattern.MatchString(text(o[13])) || !idPattern.MatchString(text(o[14])) || !hashString(o[11]) || !hashString(o[12]) {
		return fail("SCHEMA_INVALID")
	}
	if o[1] != "SYNTHETIC" && o[1] != "LIVE_CAPTURE" && o[1] != "RECORDED_CAPTURE" {
		return fail("SCHEMA_INVALID")
	}
	if _, ok := u(o[6]); !ok {
		return fail("SCHEMA_INVALID")
	}
	for _, j := range []int{4, 7, 8, 9} {
		if !option(o[j]) {
			return fail("SCHEMA_INVALID")
		}
	}
	for _, j := range []int{7, 8} {
		if z, yes := known(o[j]); yes {
			if _, ok := u(z); !ok {
				return fail("SCHEMA_INVALID")
			}
		}
	}
	if z, yes := known(o[4]); yes && !publicKey(z) {
		return fail("SCHEMA_INVALID")
	}
	if z, yes := known(o[9]); yes {
		p, good := arr(z, 2)
		if !good {
			return fail("SCHEMA_INVALID")
		}
		for _, n := range p {
			q, good := u(n)
			if !good || q == 0 {
				return fail("SCHEMA_INVALID")
			}
		}
	}
	b, err := base64.StdEncoding.Strict().DecodeString(text(o[10]))
	if err != nil || len(b) > 65536 || base64.StdEncoding.EncodeToString(b) != o[10] || rawHash(b) != o[11] {
		return fail("SCHEMA_INVALID")
	}
	if o[1] == "SYNTHETIC" {
		v, err := boundedJSON(b, 65536, true)
		if err != nil {
			return err
		}
		a, good := arr(v, 4)
		if !good || a[0] != "SYNTHETIC_PRICE_V1" {
			return fail("SCHEMA_INVALID")
		}
		for j, z := range a[1:] {
			n, good := u(z)
			if !good || (j < 2 && n == 0) {
				return fail("SCHEMA_INVALID")
			}
		}
		if z, yes := known(o[7]); yes && z != a[3] {
			return fail("SCHEMA_INVALID")
		}
		if z, yes := known(o[9]); yes && !bytes.Equal(canonical(z), canonical(a[1:3])) {
			return fail("SCHEMA_INVALID")
		}
		if o[12] != digest("nerau/paper-synthetic-source/v1", []any{1, "SYNTHETIC_PRICE_V1", "solana", "SYNTHETIC_NO_NETWORK", "fixture:paper-v1"}) {
			return fail("SCHEMA_INVALID")
		}
	}
	return nil
}

type paperState struct {
	cash, fees     uint64
	pnl            *big.Int
	position       []any
	phase, verdict string
}

func (s paperState) array(run string) []any {
	pos := []any{false}
	if s.position != nil {
		pos = []any{true, s.position}
	}
	return []any{1, run, dec(s.cash), dec(s.fees), s.pnl.String(), pos, s.phase, s.verdict}
}

type planned struct {
	frame, state []any
	reasons      []string
}

func paperPlan(i *Input) []planned {
	p := i.v[3].([]any)
	cash, _ := u(p[1])
	s := paperState{cash: cash, pnl: new(big.Int), phase: "OPEN", verdict: "NONE"}
	result := []planned{}
	reasons := []string{}
	add := func(kind, event string, payload []any) {
		previous := []any{false}
		if len(result) > 0 {
			previous = []any{true, result[len(result)-1].frame[9]}
		}
		state := s.array(i.RunID)
		f := []any{1, i.Mode, i.RunID, strconv.Itoa(len(result)), event, previous, kind, payload, digest("nerau/paper-state/v1", state)}
		f = append(f, digest("nerau/paper-journal-frame/v1", f))
		result = append(result, planned{f, state, append([]string{}, reasons...)})
	}
	add("PAPER_OPEN", "open", []any{i.digest, i.profile, "EMPTY_SYNTHETIC_INVENTORY"})
	entries, exits := 0, 0
	for _, rawStep := range i.v[5].([]any) {
		step := rawStep.([]any)
		var obs []any
		for _, x := range i.v[4].([]any) {
			if x.([]any)[0] == step[2] {
				obs = x.([]any)
			}
		}
		kind, payload, reason := reducePaper(&s, p, step, obs)
		if reason != "" {
			s.verdict = "HOLD"
			reasons = append(reasons, reason)
			kind = "PAPER_HOLD"
			payload = []any{step[0], step[2], reason}
		} else if kind == "PAPER_BUY" {
			entries++
		} else {
			exits++
		}
		add(kind, text(step[0]), payload)
	}
	s.phase = "CLOSED"
	s.verdict = "HOLD"
	if len(reasons) == 0 && entries == 1 && exits == 1 && s.position == nil {
		s.verdict = "PASS"
	}
	add("PAPER_CLOSE", "close", []any{s.verdict, strconv.Itoa(entries), strconv.Itoa(exits), strconv.Itoa(len(reasons))})
	return result
}

func reducePaper(s *paperState, p, st, o []any) (string, []any, string) {
	no := func(reason string) (string, []any, string) { return "", nil, reason }
	if o[1] != "SYNTHETIC" || o[3] != "SYNTHETIC_NO_NETWORK" || o[5] != "fixture:paper-v1" {
		return no("EXTERNAL_PROFILE_NOT_ACCEPTED")
	}
	if o[13] != "SYNTHETIC_FIXTURE" || o[14] != "COMPLETE_FIXTURE" {
		return no("TRUST_OR_COVERAGE_UNKNOWN")
	}
	tsRaw, hasTime := known(o[7])
	if !hasTime {
		return no("TIME_UNKNOWN")
	}
	ts, _ := u(tsRaw)
	tr, _ := u(o[6])
	te, _ := u(st[3])
	if ts == 0 || tr < ts || te < tr {
		return no("CLOCK_ORDER")
	}
	age, _ := u(p[5])
	lag, _ := u(p[6])
	if te-ts > age {
		return no("STALE_SOURCE")
	}
	if tr-ts > lag {
		return no("ACQUISITION_LAG")
	}
	price, hasPrice := known(o[9])
	if !hasPrice {
		return no("PRICE_UNKNOWN")
	}
	cost := st[9].([]any)
	values := make([]uint64, 6)
	for j, c := range cost[1:] {
		z, yes := known(c)
		if !yes {
			return no("COST_UNKNOWN")
		}
		values[j], _ = u(z)
	}
	f, priority, tip, lock, release, bps := values[0], values[1], values[2], values[3], values[4], values[5]
	if lock != 0 || release != 0 {
		return no("UNSUPPORTED_RENT")
	}
	if st[1] == "SELL" {
		if s.position == nil {
			return no("POSITION_MISSING")
		}
		if s.position[0] != st[4] || s.position[1] != st[5] || s.position[2] != st[6] || s.position[3] != st[7] {
			return no("POSITION_MISMATCH")
		}
	} else if s.position != nil {
		return no("POSITION_MISMATCH")
	}
	amount, _ := u(st[7])
	minOut, _ := u(st[8])
	ratio := price.([]any)
	num, _ := u(ratio[0])
	den, _ := u(ratio[1])
	product := new(big.Int).SetUint64(amount)
	divisor := new(big.Int)
	if st[1] == "BUY" {
		product.Mul(product, new(big.Int).SetUint64(den))
		divisor.SetUint64(num)
	} else {
		product.Mul(product, new(big.Int).SetUint64(num))
		divisor.SetUint64(den)
	}
	product.Mul(product, new(big.Int).SetUint64(10000-bps))
	divisor.Mul(divisor, big.NewInt(10000))
	product.Quo(product, divisor)
	if !product.IsUint64() || f > math.MaxUint64-tip || s.fees > math.MaxUint64-f {
		return no("AMOUNT_OVERFLOW")
	}
	out := product.Uint64()
	costs := f + tip
	maxGross, _ := u(p[2])
	maxFee, _ := u(p[3])
	maxTip, _ := u(p[4])
	if st[1] == "BUY" {
		if amount > math.MaxUint64-costs {
			return no("AMOUNT_OVERFLOW")
		}
		debit := amount + costs
		if debit > maxGross || debit > s.cash || f > maxFee || tip > maxTip {
			return no("CAP_OR_CASH")
		}
		if out == 0 || out < minOut {
			return no("MIN_OUTPUT_OR_NO_FILL")
		}
		s.cash -= debit
		s.fees += f
		s.position = []any{st[4], st[5], st[6], dec(out), dec(debit)}
		return "PAPER_BUY", []any{st[0], st[2], st[4], dec(out), dec(debit), dec(debit), dec(f), dec(priority), dec(tip)}, ""
	}
	basis, _ := u(s.position[4])
	nextCash := new(big.Int).SetUint64(s.cash)
	nextCash.Add(nextCash, product)
	nextCash.Sub(nextCash, new(big.Int).SetUint64(costs))
	profit := new(big.Int).Set(product)
	profit.Sub(profit, new(big.Int).SetUint64(costs))
	profit.Sub(profit, new(big.Int).SetUint64(basis))
	nextPnL := new(big.Int).Add(s.pnl, profit)
	magnitude := new(big.Int).Abs(new(big.Int).Set(nextPnL))
	if nextCash.Sign() >= 0 && !nextCash.IsUint64() || !magnitude.IsUint64() {
		return no("AMOUNT_OVERFLOW")
	}
	if nextCash.Sign() < 0 || f > maxFee || tip > maxTip {
		return no("CAP_OR_CASH")
	}
	if out == 0 || out < minOut {
		return no("MIN_OUTPUT_OR_NO_FILL")
	}
	s.cash, s.fees, s.pnl, s.position = nextCash.Uint64(), s.fees+f, nextPnL, nil
	return "PAPER_SELL", []any{st[0], st[2], st[4], dec(amount), dec(out), dec(f), dec(priority), dec(tip), profit.String()}, ""
}

type Journal struct {
	in                            *Input
	file, dir, parent             *os.File
	frames, states                [][]any
	bytes                         []byte
	poison, closed                bool
	recoveryPending               bool
	writeFn                       func([]byte) (int, error)
	syncFile, syncDir, syncParent func() error
}

func directory(path string) (*os.File, error) {
	if !filepath.IsAbs(path) || strings.Contains(path, "/../") || strings.HasSuffix(path, "/..") {
		return nil, fail("UNSAFE_PATH")
	}
	fd, err := syscall.Open("/", syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, fail("UNSAFE_PATH")
	}
	for _, part := range strings.Split(filepath.Clean(path), "/") {
		if part == "" {
			continue
		}
		next, e := syscall.Openat(fd, part, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
		syscall.Close(fd)
		if e != nil {
			return nil, fail("UNSAFE_PATH")
		}
		fd = next
	}
	return os.NewFile(uintptr(fd), "paper-directory"), nil
}

func checkOwned(f *os.File, isDir bool) error {
	info, err := f.Stat()
	if err != nil {
		return fail("UNSAFE_PATH")
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Uid != uint32(os.Geteuid()) || info.Mode().Perm()&0077 != 0 {
		return fail("UNSAFE_PATH")
	}
	if isDir {
		if !info.IsDir() {
			return fail("UNSAFE_PATH")
		}
	} else if !info.Mode().IsRegular() || st.Nlink != 1 || info.Mode().Perm() != 0600 {
		return fail("UNSAFE_PATH")
	}
	return nil
}

func New(raw []byte, path string) (*Journal, error)    { return openJournal(raw, path, true, false) }
func Resume(raw []byte, path string) (*Journal, error) { return openJournal(raw, path, false, false) }

func openJournal(raw []byte, path string, create, readonly bool) (_ *Journal, resultErr error) {
	in, err := ParseInput(raw)
	if err != nil {
		return nil, err
	}
	if create && in.Mode == "OBSERVATION_ONLY" && !in.ObservationV2() {
		return nil, LegacyCaptureError()
	}
	if !filepath.IsAbs(path) || filepath.Base(path) != in.RunID {
		return nil, fail("RUN_ID_PATH_MISMATCH")
	}
	parent, err := directory(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	defer func() {
		if resultErr != nil {
			parent.Close()
		}
	}()
	if err = checkOwned(parent, true); err != nil {
		return nil, err
	}
	if create {
		if err = syscall.Mkdirat(int(parent.Fd()), in.RunID, 0700); err != nil {
			return nil, fail("NAMESPACE_EXISTS_OR_UNSAFE")
		}
	}
	fd, err := syscall.Openat(int(parent.Fd()), in.RunID, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, fail("UNSAFE_PATH")
	}
	dir := os.NewFile(uintptr(fd), "paper-namespace")
	defer func() {
		if resultErr != nil {
			dir.Close()
		}
	}()
	if err = checkOwned(dir, true); err != nil {
		return nil, err
	}
	entries, err := dir.ReadDir(-1)
	if err != nil {
		return nil, fail("UNSAFE_PATH")
	}
	if create && len(entries) != 0 || !create && (len(entries) != 1 || entries[0].Name() != "journal.jsonl") {
		return nil, hold("INITIALIZATION_UNKNOWN")
	}
	flags := syscall.O_RDWR
	if readonly {
		flags = syscall.O_RDONLY
	}
	if create {
		flags |= syscall.O_CREAT | syscall.O_EXCL
	}
	fd, err = syscall.Openat(int(dir.Fd()), "journal.jsonl", flags|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0600)
	if err != nil {
		return nil, fail("UNSAFE_PATH")
	}
	f := os.NewFile(uintptr(fd), "paper-journal")
	defer func() {
		if resultErr != nil {
			f.Close()
		}
	}()
	if err = checkOwned(f, false); err != nil {
		return nil, err
	}
	lock := syscall.LOCK_EX
	if readonly {
		lock = syscall.LOCK_SH
	}
	if err = syscall.Flock(fd, lock|syscall.LOCK_NB); err != nil {
		return nil, hold("BUSY")
	}
	j := &Journal{in: in, file: f, dir: dir, parent: parent, frames: [][]any{}, states: [][]any{}, recoveryPending: !create && !readonly}
	j.writeFn = f.Write
	j.syncFile = f.Sync
	j.syncDir = dir.Sync
	j.syncParent = parent.Sync
	if create {
		if err = j.barrier(); err != nil {
			return nil, err
		}
		if in.Mode == "PAPER_ONLY" {
			p := paperPlan(in)[0]
			err = j.append(p.frame, p.state)
		} else {
			state := j.observationState("OPEN", "NONE", nil)
			err = j.append(j.observationFrame("OBSERVATION_OPEN", "open", []any{in.digest, in.profile, "NO_PAPER_INVENTORY"}, state), state)
		}
		if err != nil {
			return nil, err
		}
	} else if err = j.readAndValidate(); err != nil {
		return nil, err
	}
	return j, nil
}

func (j *Journal) stable() error {
	for _, f := range []*os.File{j.dir, j.parent} {
		if err := checkOwned(f, true); err != nil {
			return err
		}
	}
	if j.closed {
		return hold("WRITER_CLOSED")
	}
	if err := checkOwned(j.file, false); err != nil {
		return err
	}
	ns, err := syscall.Openat(int(j.parent.Fd()), j.in.RunID, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return fail("PATH_CHANGED")
	}
	var oldDir, currentDir syscall.Stat_t
	err = syscall.Fstat(ns, &currentDir)
	syscall.Close(ns)
	if err != nil || syscall.Fstat(int(j.dir.Fd()), &oldDir) != nil || oldDir.Dev != currentDir.Dev || oldDir.Ino != currentDir.Ino {
		return fail("PATH_CHANGED")
	}
	fd, err := syscall.Openat(int(j.dir.Fd()), "journal.jsonl", syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return fail("PATH_CHANGED")
	}
	defer syscall.Close(fd)
	var a, b syscall.Stat_t
	if syscall.Fstat(int(j.file.Fd()), &a) != nil || syscall.Fstat(fd, &b) != nil || a.Dev != b.Dev || a.Ino != b.Ino {
		return fail("PATH_CHANGED")
	}
	return nil
}

func (j *Journal) barrier() error {
	if j.poison || j.closed {
		return hold("DURABILITY_UNKNOWN")
	}
	if err := j.stable(); err != nil {
		j.poison = true
		return err
	}
	for _, sync := range []func() error{j.syncFile, j.syncDir, j.syncParent} {
		if err := sync(); err != nil {
			j.poison = true
			return hold("DURABILITY_UNKNOWN")
		}
	}
	j.recoveryPending = false
	return nil
}

func (j *Journal) append(f, state []any) error {
	if j.recoveryPending {
		if err := j.barrier(); err != nil {
			return err
		}
	}
	if j.poison || j.closed {
		return hold("DURABILITY_UNKNOWN")
	}
	if err := j.stable(); err != nil {
		j.poison = true
		return err
	}
	b := append(canonical(f), '\n')
	maxFrame, maxLog := 65536, 4<<20
	if j.in.Mode == "OBSERVATION_ONLY" {
		maxFrame, maxLog = 6<<20, 8<<20
	}
	if len(b) > maxFrame || len(j.bytes)+len(b) > maxLog || len(j.frames) >= 64 {
		return fail("RESOURCE_LIMIT")
	}
	if _, err := j.file.Seek(0, io.SeekEnd); err != nil {
		j.poison = true
		return hold("DURABILITY_UNKNOWN")
	}
	left := b
	for len(left) > 0 {
		n, err := j.writeFn(left)
		if n < 0 || n > len(left) || err != nil || n == 0 {
			j.poison = true
			return hold("DURABILITY_UNKNOWN")
		}
		left = left[n:]
	}
	if err := j.barrier(); err != nil {
		return err
	}
	j.bytes = append(j.bytes, b...)
	j.frames = append(j.frames, f)
	j.states = append(j.states, state)
	return nil
}

func (j *Journal) readAndValidate() error {
	info, err := j.file.Stat()
	if err != nil {
		return fail("LOG_INVALID")
	}
	limit := int64(4 << 20)
	if j.in.Mode == "OBSERVATION_ONLY" {
		limit = 8 << 20
	}
	if info.Size() > limit {
		return fail("RESOURCE_LIMIT")
	}
	b, err := io.ReadAll(io.LimitReader(j.file, limit+1))
	if err != nil {
		return hold("DURABILITY_UNKNOWN")
	}
	after, e := j.file.Stat()
	if e != nil || after.Size() != info.Size() || len(b) != int(info.Size()) {
		return fail("LOG_CHANGED")
	}
	if len(b) == 0 {
		return hold("INITIALIZATION_UNKNOWN")
	}
	if b[len(b)-1] != '\n' {
		return hold("TORN_TAIL")
	}
	lines := bytes.Split(b[:len(b)-1], []byte{'\n'})
	if len(lines) > 64 {
		return fail("RESOURCE_LIMIT")
	}
	var plan []planned
	if j.in.Mode == "PAPER_ONLY" {
		plan = paperPlan(j.in)
	}
	for n, line := range lines {
		max := 65535
		if j.in.Mode == "OBSERVATION_ONLY" {
			max = (6 << 20) - 1
		}
		v, err := boundedJSON(line, max, true)
		if err != nil {
			return err
		}
		f, ok := arr(v, 10)
		if !ok || f[0] != json.Number("1") || f[1] != j.in.Mode || f[2] != j.in.RunID || f[3] != strconv.Itoa(n) || !hashString(f[8]) || !hashString(f[9]) {
			return fail("LOG_INVALID")
		}
		previous := []any{false}
		if n > 0 {
			previous = []any{true, j.frames[n-1][9]}
		}
		if !bytes.Equal(canonical(previous), canonical(f[5])) {
			return fail("LOG_IDENTITY_OR_SEQUENCE")
		}
		var state []any
		if j.in.Mode == "PAPER_ONLY" {
			if n >= len(plan) || !bytes.Equal(line, canonical(plan[n].frame)) {
				return fail("LOG_SEMANTIC_MISMATCH")
			}
			state = plan[n].state
		} else {
			state, err = j.validateObservationFrame(n, f)
			if err != nil {
				return err
			}
		}
		j.frames = append(j.frames, f)
		j.states = append(j.states, state)
	}
	j.bytes = bytes.Clone(b)
	return j.stable()
}

func (j *Journal) observationState(phase, status string, observationDigest any) []any {
	o := []any{false}
	if observationDigest != nil {
		o = []any{true, observationDigest}
	}
	return []any{1, "OBSERVATION_ONLY", j.in.RunID, j.in.profile, j.in.Mint, phase, status, o}
}
func (j *Journal) observationFrame(kind, event string, payload, state []any) []any {
	previous := []any{false}
	if len(j.frames) > 0 {
		previous = []any{true, j.frames[len(j.frames)-1][9]}
	}
	f := []any{1, "OBSERVATION_ONLY", j.in.RunID, strconv.Itoa(len(j.frames)), event, previous, kind, payload, j.in.observationDigest("state", state)}
	return append(f, j.in.observationDigest("journal-frame", f))
}

func (j *Journal) validateObservationFrame(n int, f []any) ([]any, error) {
	var payload, state []any
	switch n {
	case 0:
		payload = []any{j.in.digest, j.in.profile, "NO_PAPER_INVENTORY"}
		state = j.observationState("OPEN", "NONE", nil)
		if f[4] != "open" || f[6] != "OBSERVATION_OPEN" {
			return nil, fail("LOG_INVALID")
		}
	case 1:
		p, ok := arr(f[7], 6)
		if !ok {
			return nil, fail("LOG_INVALID")
		}
		if err := validateObservationPayload(j.in, p); err != nil {
			return nil, err
		}
		payload = p
		if f[4] != "observe" || f[6] != "OBSERVATION_HOLD" {
			return nil, fail("LOG_INVALID")
		}
		state = j.observationState("OPEN", text(p[1]), j.in.observationDigest("record", p))
	case 2:
		if len(j.frames) != 2 || f[4] != "close" || f[6] != "OBSERVATION_CLOSE" {
			return nil, fail("LOG_INVALID")
		}
		p := j.frames[1][7].([]any)
		d := j.in.observationDigest("record", p)
		payload = []any{p[1], d, "NO_PAPER_FILL"}
		state = j.observationState("CLOSED", text(p[1]), d)
	default:
		return nil, fail("LOG_INVALID")
	}
	if !bytes.Equal(canonical(payload), canonical(f[7])) || j.in.observationDigest("state", state) != f[8] || j.in.observationDigest("journal-frame", f[:9]) != f[9] {
		return nil, fail("LOG_SEMANTIC_MISMATCH")
	}
	return state, nil
}

func validateObservationPayload(in *Input, p []any) error {
	if _, err := boundedJSON(canonical(p), 6<<20, true); err != nil {
		return err
	}
	if in.ObservationV2() {
		return validateObservationV2(in, p)
	}
	if len(p) != 6 || (p[0] != "LIVE_CAPTURE" && p[0] != "RECORDED_CAPTURE" && p[0] != "SYNTHETIC_CAPTURE_FIXTURE") || (p[1] != "OBSERVED_HOLD" && p[1] != "UNKNOWN_HOLD") {
		return fail("OBSERVATION_INVALID")
	}
	reasons, ok := arr(p[2], -1)
	if !ok || len(reasons) == 0 || len(reasons) > 32 {
		return fail("OBSERVATION_INVALID")
	}
	for _, reason := range reasons {
		if !idPattern.MatchString(text(reason)) {
			return fail("OBSERVATION_INVALID")
		}
	}
	slots, ok := arr(p[3], 4)
	if !ok {
		return fail("OBSERVATION_INVALID")
	}
	facts, ok := arr(p[4], 16)
	if !ok || p[5] != digest("nerau/observation-facts/v1", facts) {
		return fail("OBSERVATION_INVALID")
	}
	if !bytes.Equal(canonical(facts[11:14]), canonical([]any{[]any{false}, []any{false}, []any{false}})) || facts[14] != "RETURNED_SUBSET_UNKNOWN_COMPLETENESS" || facts[15] != false {
		return fail("OBSERVATION_INVALID")
	}
	for _, idx := range []int{0, 1, 2, 3, 4, 5, 6, 7, 10} {
		if !option(facts[idx]) {
			return fail("OBSERVATION_INVALID")
		}
		if z, yes := known(facts[idx]); yes {
			switch idx {
			case 0, 4:
				if text(z) == "" || len(text(z)) > 128 {
					return fail("OBSERVATION_INVALID")
				}
			case 5:
				if _, ok := z.(bool); !ok {
					return fail("OBSERVATION_INVALID")
				}
			case 10:
				pair, ok := arr(z, 9)
				if !ok || text(pair[0]) == "" || len(text(pair[0])) > 128 {
					return fail("OBSERVATION_INVALID")
				}
				for index, n := range pair[1:4] {
					if !decimalLexeme(n, index == 0) {
						return fail("OBSERVATION_INVALID")
					}
				}
				for index, opt := range pair[4:] {
					if !option(opt) {
						return fail("OBSERVATION_INVALID")
					}
					if value, present := known(opt); present {
						if index < 3 {
							if _, good := u(value); !good {
								return fail("OBSERVATION_INVALID")
							}
						} else if !decimalLexeme(value, false) {
							return fail("OBSERVATION_INVALID")
						}
					}
				}
			default:
				n, ok := u(z)
				if !ok || idx == 7 && n > 255 {
					return fail("OBSERVATION_INVALID")
				}
			}
		}
	}
	for _, idx := range []int{8, 9} {
		a, ok := arr(facts[idx], -1)
		if !ok || len(a) == 0 {
			return fail("OBSERVATION_INVALID")
		}
		if !(len(a) == 1 && (a[0] == "UNKNOWN" || a[0] == "REVOKED_KNOWN") || len(a) == 2 && a[0] == "PRESENT" && publicKey(a[1])) {
			return fail("OBSERVATION_INVALID")
		}
	}
	total := 0
	for n, z := range slots {
		s, ok := arr(z, 15)
		if !ok || s[0] != strconv.Itoa(n+1) {
			return fail("OBSERVATION_INVALID")
		}
		method, url := "POST", "https://api.mainnet-beta.solana.com"
		if n == 3 {
			method = "GET"
			url = "https://api.dexscreener.com/tokens/v1/solana/" + in.Mint
		}
		if s[2] != method || s[3] != url {
			return fail("OBSERVATION_IDENTITY")
		}
		request, good := s[4].(string)
		if !good || !validObservationRequest(request, n, in.Mint, text(s[5])) {
			return fail("OBSERVATION_IDENTITY")
		}
		switch s[5] {
		case "NOT_ATTEMPTED", "UNKNOWN_AFTER_CRASH", "COMPLETED", "HTTP_ERROR", "TRANSPORT_ERROR", "REJECTED_BODY":
		default:
			return fail("OBSERVATION_INVALID")
		}
		for _, idx := range []int{1, 6, 7, 8, 9, 10, 12, 13, 14} {
			if !option(s[idx]) {
				return fail("OBSERVATION_INVALID")
			}
		}
		if n < 3 {
			id, yes := known(s[1])
			if !yes || id != strconv.Itoa(n+1) {
				return fail("OBSERVATION_IDENTITY")
			}
		} else if _, yes := known(s[1]); yes {
			return fail("OBSERVATION_IDENTITY")
		}
		for _, idx := range []int{6, 7, 8, 9} {
			if z, yes := known(s[idx]); yes {
				if _, ok := u(z); !ok {
					return fail("OBSERVATION_INVALID")
				}
			}
		}
		if errorCode, present := known(s[14]); present {
			if text(errorCode) == "" || len(text(errorCode)) > 128 {
				return fail("OBSERVATION_INVALID")
			}
		}
		complete, ok := s[11].(bool)
		if !ok {
			return fail("OBSERVATION_INVALID")
		}
		body, present := known(s[10])
		if present {
			raw, e := base64.StdEncoding.Strict().DecodeString(text(body))
			if e != nil || base64.StdEncoding.EncodeToString(raw) != body || len(raw) > 1<<20 {
				return fail("RESOURCE_LIMIT")
			}
			total += len(raw)
			h := s[13]
			if complete {
				h = s[12]
			}
			expected, yes := known(h)
			if !yes || expected != rawHash(raw) {
				return fail("OBSERVATION_INVALID")
			}
			if !complete {
				if _, yes := known(s[12]); yes {
					return fail("OBSERVATION_INVALID")
				}
			} else if _, yes := known(s[13]); yes {
				return fail("OBSERVATION_INVALID")
			}
		} else {
			_, full := known(s[12])
			_, prefix := known(s[13])
			if complete || full || prefix {
				return fail("OBSERVATION_INVALID")
			}
		}
	}
	if total > 4<<20 {
		return fail("RESOURCE_LIMIT")
	}
	if p[1] == "OBSERVED_HOLD" {
		for _, reason := range []string{"SOURCE_TIMESTAMP_UNKNOWN", "COSTS_UNKNOWN", "COVERAGE_UNKNOWN", "SLOT_POLICY_UNSET"} {
			found := false
			for _, value := range reasons {
				if value == reason {
					found = true
				}
			}
			if !found {
				return fail("OBSERVATION_INVALID")
			}
		}
		for _, z := range slots {
			s := z.([]any)
			start, sk := known(s[6])
			end, ek := known(s[7])
			_, dk := known(s[8])
			status, hk := known(s[9])
			_, bk := known(s[10])
			_, fk := known(s[12])
			_, errorPresent := known(s[14])
			a, _ := u(start)
			b, _ := u(end)
			code, _ := u(status)
			if s[5] != "COMPLETED" || !sk || !ek || !dk || a == 0 || b < a || !hk || code < 200 || code > 299 || !bk || s[11] != true || !fk || errorPresent {
				return fail("OBSERVATION_INVALID")
			}
		}
		genesis, gk := known(facts[0])
		owner, ok := known(facts[4])
		initialized, ik := known(facts[5])
		if !gk || genesis != ObservationProfile()[4] || !ok || (owner != "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA" && owner != "TokenzQdBNbLqP5VEhdkAS6EPFLC1PHnBqCXEpPxuEb") || !ik || initialized != true {
			return fail("OBSERVATION_INVALID")
		}
		for _, idx := range []int{1, 2, 3, 6, 7, 10} {
			if _, yes := known(facts[idx]); !yes {
				return fail("OBSERVATION_INVALID")
			}
		}
		context, _ := known(facts[1])
		tip, _ := known(facts[2])
		gap, _ := known(facts[3])
		c, _ := u(context)
		t, _ := u(tip)
		d, _ := u(gap)
		if t < c || t-c != d || facts[8].([]any)[0] == "UNKNOWN" || facts[9].([]any)[0] == "UNKNOWN" {
			return fail("OBSERVATION_INVALID")
		}
	}
	return nil
}

var observationV2Defaults = []string{"SOURCE_TIMESTAMP_UNKNOWN", "COSTS_UNKNOWN", "COVERAGE_UNKNOWN", "SLOT_POLICY_UNSET"}
var observationV2Primary = map[string]bool{
	"CAPTURE_CANCELLED": true, "REQUEST_INVALID": true, "TRANSPORT_ERROR": true, "HTTP_ERROR": true,
	"CONTENT_ENCODING_UNSUPPORTED": true, "BODY_READ_FAILED": true, "BODY_LIMIT": true, "BODY_SCHEMA": true,
	"RPC_ENVELOPE": true, "RPC_RESULT_UNKNOWN": true, "GENESIS_UNKNOWN": true, "GENESIS_MISMATCH": true,
	"MINT_SCHEMA": true, "CONTEXT_SLOT_UNKNOWN": true, "MINT_ABSENT": true, "MINT_OWNER_UNKNOWN": true,
	"MINT_OWNER_UNSUPPORTED": true, "MINT_TYPE_UNSUPPORTED": true, "INITIALIZED_UNKNOWN": true,
	"MINT_UNINITIALIZED": true, "MINT_UNITS_UNKNOWN": true, "AUTHORITY_UNKNOWN": true, "TIP_SLOT_UNKNOWN": true,
	"SLOT_GAP_UNKNOWN": true, "MARKET_SCHEMA": true, "PAIR_IDENTITY_UNKNOWN": true, "PAIR_CONFLICT": true,
	"MARKET_DATA_UNKNOWN": true, "LOCAL_CLOCK_UNKNOWN": true, "SECRET_COLLISION": true, "CAPTURE_INTERRUPTED": true,
}

func observationV2UnknownFacts() []any {
	return []any{[]any{false}, []any{false}, []any{false}, []any{false}, []any{false}, []any{false}, []any{false}, []any{false}, []any{"UNKNOWN"}, []any{"UNKNOWN"}, []any{false}, []any{false}, []any{false}, []any{false}, "RETURNED_SUBSET_UNKNOWN_COMPLETENESS", false}
}

var observationV2Decimal = regexp.MustCompile(`^(0|[1-9][0-9]*)(\.[0-9]*[1-9])?$`)

func observationV2Number(value any, positive bool) bool {
	plain := text(value)
	if len(plain) > 512 || !observationV2Decimal.MatchString(plain) {
		return false
	}
	ratio, ok := new(big.Rat).SetString(plain)
	return ok && (!positive || ratio.Sign() > 0)
}

func validateObservationV2(in *Input, record []any) error {
	invalid := func() error { return fail("OBSERVATION_INVALID") }
	if len(record) != 6 || (record[0] != "LIVE_CAPTURE" && record[0] != "SYNTHETIC_CAPTURE_FIXTURE" && record[0] != "RECORDED_CAPTURE") || (record[1] != "OBSERVED_HOLD" && record[1] != "UNKNOWN_HOLD") {
		return invalid()
	}
	reasons, reasonsOK := arr(record[2], -1)
	facts, factsOK := arr(record[4], 16)
	slots, slotsOK := arr(record[3], 4)
	if !reasonsOK || !factsOK || !slotsOK || record[5] != in.observationDigest("facts", facts) {
		return invalid()
	}
	primary := ""
	expectedReasons := append([]string(nil), observationV2Defaults...)
	if record[1] == "UNKNOWN_HOLD" {
		if len(reasons) != 5 || !observationV2Primary[text(reasons[0])] {
			return invalid()
		}
		primary = text(reasons[0])
		expectedReasons = append([]string{primary}, expectedReasons...)
		if !bytes.Equal(canonical(facts), canonical(observationV2UnknownFacts())) {
			return invalid()
		}
	}
	if !bytes.Equal(canonical(reasons), canonical(expectedReasons)) {
		return invalid()
	}
	stopped, failed, crashed := false, false, 0
	var previousStart, previousRPC uint64
	for index, value := range slots {
		slot, ok := arr(value, 12)
		if !ok || slot[0] != strconv.Itoa(index+1) || slot[10] != "NORMALIZED_ONLY" {
			return invalid()
		}
		method, endpoint, id := "GET", "https://api.dexscreener.com/tokens/v1/solana/"+in.Mint, []any{false}
		if index < 3 {
			method, endpoint, id = "POST", "https://mainnet.helius-rpc.com/", []any{true, strconv.Itoa(index + 1)}
		}
		if slot[2] != method || slot[3] != endpoint || !bytes.Equal(canonical(slot[1]), canonical(id)) {
			return fail("OBSERVATION_IDENTITY")
		}
		for _, position := range []int{5, 6, 7, 8, 11} {
			if !option(slot[position]) {
				return invalid()
			}
		}
		status := text(slot[4])
		if status == "NOT_ATTEMPTED" || status == "UNKNOWN_AFTER_CRASH" {
			stopped = true
			for _, position := range []int{5, 6, 7, 8} {
				if !bytes.Equal(canonical(slot[position]), []byte("[false]")) {
					return invalid()
				}
			}
			if status == "UNKNOWN_AFTER_CRASH" {
				crashed++
				if slot[9] != "UNKNOWN_AFTER_CRASH" || !bytes.Equal(canonical(slot[11]), canonical([]any{true, "CAPTURE_INTERRUPTED"})) {
					return invalid()
				}
			} else if slot[9] != "NO_RESPONSE" || !bytes.Equal(canonical(slot[11]), []byte("[false]")) {
				return invalid()
			}
			continue
		}
		if stopped {
			return invalid()
		}
		reason, reasonKnown := known(slot[11])
		start, startKnown := known(slot[5])
		end, endKnown := known(slot[6])
		elapsed, elapsedKnown := known(slot[7])
		if reason == "LOCAL_CLOCK_UNKNOWN" {
			if startKnown || endKnown || elapsedKnown {
				return invalid()
			}
		} else {
			a, aOK := u(start)
			b, bOK := u(end)
			_, elapsedOK := u(elapsed)
			if !startKnown || !endKnown || !elapsedKnown || !aOK || !bOK || !elapsedOK || a == 0 || b < a || a < previousStart || index > 0 && index < 3 && a-previousRPC < 500000 {
				return invalid()
			}
			previousStart = a
			if index < 3 {
				previousRPC = a
			}
		}
		httpValue, httpKnown := known(slot[8])
		httpCode, httpOK := u(httpValue)
		if httpKnown && (!httpOK || httpCode < 100 || httpCode > 599) {
			return invalid()
		}
		if status == "COMPLETED" {
			if reasonKnown || slot[9] != "COMPLETE_DISCARDED" || !httpKnown || httpCode < 200 || httpCode > 299 {
				return invalid()
			}
			continue
		}
		if !reasonKnown || reason != primary || failed {
			return invalid()
		}
		failed, stopped = true, true
		switch status {
		case "TRANSPORT_ERROR":
			if primary != "TRANSPORT_ERROR" || httpKnown || slot[9] != "NO_RESPONSE" {
				return invalid()
			}
		case "HTTP_ERROR":
			if primary != "HTTP_ERROR" || !httpKnown || httpCode >= 200 && httpCode <= 299 || slot[9] != "COMPLETE_DISCARDED" {
				return invalid()
			}
		case "REJECTED_BODY":
			readState := "COMPLETE_DISCARDED"
			switch primary {
			case "BODY_READ_FAILED":
				readState = "READ_FAILED_DISCARDED"
			case "BODY_LIMIT":
				readState = "INCOMPLETE_DISCARDED"
			case "CONTENT_ENCODING_UNSUPPORTED":
				readState = "UNSUPPORTED_ENCODING_DISCARDED"
			case "LOCAL_CLOCK_UNKNOWN":
				switch slot[9] {
				case "NO_RESPONSE", "COMPLETE_DISCARDED", "INCOMPLETE_DISCARDED", "READ_FAILED_DISCARDED", "UNSUPPORTED_ENCODING_DISCARDED":
					readState = text(slot[9])
				default:
					return invalid()
				}
			}
			if slot[9] != readState || !httpKnown && primary != "LOCAL_CLOCK_UNKNOWN" {
				return invalid()
			}
		default:
			return invalid()
		}
	}
	if primary == "CAPTURE_INTERRUPTED" {
		if crashed != 4 || record[0] != "RECORDED_CAPTURE" {
			return invalid()
		}
	} else if crashed != 0 || record[1] == "OBSERVED_HOLD" && stopped || record[1] == "UNKNOWN_HOLD" && !failed && (!stopped || primary != "CAPTURE_CANCELLED" && primary != "REQUEST_INVALID") {
		return invalid()
	}
	if record[1] == "UNKNOWN_HOLD" {
		return nil
	}
	if !bytes.Equal(canonical(facts[11:]), canonical([]any{[]any{false}, []any{false}, []any{false}, "RETURNED_SUBSET_UNKNOWN_COMPLETENESS", false})) {
		return invalid()
	}
	for index := 0; index < 8; index++ {
		value, present := known(facts[index])
		if !present {
			return invalid()
		}
		switch index {
		case 0:
			if value != ObservationProfileV2()[4] {
				return invalid()
			}
		case 4:
			if value != "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA" && value != "TokenzQdBNbLqP5VEhdkAS6EPFLC1PHnBqCXEpPxuEb" {
				return invalid()
			}
		case 5:
			if value != true {
				return invalid()
			}
		default:
			number, ok := u(value)
			if !ok || index == 7 && number > 255 {
				return invalid()
			}
		}
	}
	for _, index := range []int{8, 9} {
		authority, ok := arr(facts[index], 1)
		if !ok || authority[0] != "PRESENT" && authority[0] != "REVOKED_KNOWN" {
			return invalid()
		}
	}
	context, _ := known(facts[1])
	tip, _ := known(facts[2])
	gap, _ := known(facts[3])
	contextSlot, _ := u(context)
	tipSlot, _ := u(tip)
	slotGap, _ := u(gap)
	if tipSlot < contextSlot || tipSlot-contextSlot != slotGap {
		return invalid()
	}
	marketValue, present := known(facts[10])
	market, ok := arr(marketValue, 8)
	if !present || !ok {
		return invalid()
	}
	for index := 0; index < 3; index++ {
		if !observationV2Number(market[index], index == 0) {
			return invalid()
		}
	}
	for index := 3; index < 8; index++ {
		if !option(market[index]) {
			return invalid()
		}
		if value, present := known(market[index]); present {
			if index < 6 {
				if _, ok := u(value); !ok {
					return invalid()
				}
			} else if !observationV2Number(value, false) {
				return invalid()
			}
		}
	}
	return nil
}

var decimalPattern = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)

func decimalLexeme(v any, positive bool) bool {
	s, ok := v.(string)
	if !ok || len(s) > 128 || !decimalPattern.MatchString(s) {
		return false
	}
	if at := strings.IndexAny(s, "eE"); at >= 0 {
		exponent, err := strconv.ParseInt(s[at+1:], 10, 16)
		if err != nil || exponent < -255 || exponent > 255 {
			return false
		}
	}
	r, ok := new(big.Rat).SetString(s)
	return ok && (r.Sign() > 0 || !positive && r.Sign() == 0)
}

func validObservationRequest(encoded string, ordinal int, mint, state string) bool {
	if ordinal == 3 || state == "NOT_ATTEMPTED" || state == "UNKNOWN_AFTER_CRASH" {
		return encoded == ""
	}
	if len(encoded) > 2048 {
		return false
	}
	raw, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || base64.StdEncoding.EncodeToString(raw) != encoded {
		return false
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var read func(int) (any, error)
	read = func(depth int) (any, error) {
		if depth > 8 {
			return nil, fail("OBSERVATION_INVALID")
		}
		token, err := d.Token()
		if err != nil {
			return nil, err
		}
		delim, compound := token.(json.Delim)
		if !compound {
			return token, nil
		}
		switch delim {
		case '{':
			object := map[string]any{}
			for d.More() {
				key, err := d.Token()
				if err != nil {
					return nil, err
				}
				name, ok := key.(string)
				if !ok {
					return nil, fail("OBSERVATION_INVALID")
				}
				if _, seen := object[name]; seen {
					return nil, fail("OBSERVATION_INVALID")
				}
				value, err := read(depth + 1)
				if err != nil {
					return nil, err
				}
				object[name] = value
			}
			end, err := d.Token()
			if err != nil || end != json.Delim('}') {
				return nil, fail("OBSERVATION_INVALID")
			}
			return object, nil
		case '[':
			array := []any{}
			for d.More() {
				value, err := read(depth + 1)
				if err != nil {
					return nil, err
				}
				array = append(array, value)
			}
			end, err := d.Token()
			if err != nil || end != json.Delim(']') {
				return nil, fail("OBSERVATION_INVALID")
			}
			return array, nil
		default:
			return nil, fail("OBSERVATION_INVALID")
		}
	}
	value, err := read(0)
	if err != nil {
		return false
	}
	if _, err = d.Token(); err != io.EOF {
		return false
	}
	methods := []string{"getGenesisHash", "getAccountInfo", "getSlot"}
	params := []any{}
	if ordinal == 1 {
		params = []any{mint, map[string]any{"encoding": "jsonParsed", "commitment": "confirmed"}}
	}
	if ordinal == 2 {
		params = []any{map[string]any{"commitment": "confirmed"}}
	}
	expected := map[string]any{"jsonrpc": "2.0", "id": ordinal + 1, "method": methods[ordinal], "params": params}
	return bytes.Equal(canonical(value), canonical(expected))
}

func (j *Journal) RecordObservation(o Observation) error {
	if j.in.Mode != "OBSERVATION_ONLY" || len(j.frames) == 0 {
		return fail("OBSERVATION_ORDER")
	}
	reasons := make([]any, len(o.ReasonCodes))
	for n, s := range o.ReasonCodes {
		reasons[n] = s
	}
	p := []any{o.DataMode, o.Status, reasons, o.RequestSlots, o.NormalizedFacts, j.in.observationDigest("facts", o.NormalizedFacts)}
	value, err := boundedJSON(canonical(p), 6<<20, true)
	if err != nil {
		return err
	}
	p = value.([]any)
	if err := validateObservationPayload(j.in, p); err != nil {
		return err
	}
	if len(j.frames) > 1 {
		if !bytes.Equal(canonical(j.frames[1][7]), canonical(p)) {
			return fail("OBSERVATION_CONFLICT")
		}
		return j.barrier()
	}
	state := j.observationState("OPEN", o.Status, j.in.observationDigest("record", p))
	return j.append(j.observationFrame("OBSERVATION_HOLD", "observe", p, state), state)
}

func (j *Journal) interruptedObservation() Observation {
	if j.in.ObservationV2() {
		slots := []any{}
		for ordinal := 1; ordinal <= 4; ordinal++ {
			method, endpoint, id := "GET", "https://api.dexscreener.com/tokens/v1/solana/"+j.in.Mint, []any{false}
			if ordinal < 4 {
				method, endpoint, id = "POST", "https://mainnet.helius-rpc.com/", []any{true, strconv.Itoa(ordinal)}
			}
			slots = append(slots, []any{strconv.Itoa(ordinal), id, method, endpoint, "UNKNOWN_AFTER_CRASH", []any{false}, []any{false}, []any{false}, []any{false}, "UNKNOWN_AFTER_CRASH", "NORMALIZED_ONLY", []any{true, "CAPTURE_INTERRUPTED"}})
		}
		return Observation{"RECORDED_CAPTURE", "UNKNOWN_HOLD", append([]string{"CAPTURE_INTERRUPTED"}, observationV2Defaults...), slots, observationV2UnknownFacts()}
	}
	slots := []any{}
	for n := 0; n < 4; n++ {
		method, url := "POST", "https://api.mainnet-beta.solana.com"
		id := []any{true, strconv.Itoa(n + 1)}
		if n == 3 {
			method = "GET"
			url = "https://api.dexscreener.com/tokens/v1/solana/" + j.in.Mint
			id = []any{false}
		}
		slots = append(slots, []any{strconv.Itoa(n + 1), id, method, url, "", "UNKNOWN_AFTER_CRASH", []any{false}, []any{false}, []any{false}, []any{false}, []any{false}, false, []any{false}, []any{false}, []any{true, "CAPTURE_INTERRUPTED"}})
	}
	facts := []any{[]any{false}, []any{false}, []any{false}, []any{false}, []any{false}, []any{false}, []any{false}, []any{false}, []any{"UNKNOWN"}, []any{"UNKNOWN"}, []any{false}, []any{false}, []any{false}, []any{false}, "RETURNED_SUBSET_UNKNOWN_COMPLETENESS", false}
	return Observation{"RECORDED_CAPTURE", "UNKNOWN_HOLD", []string{"CAPTURE_INTERRUPTED"}, slots, facts}
}

func (j *Journal) Complete() (Report, error) {
	if err := j.barrier(); err != nil {
		return j.in.ErrorReport(err), err
	}
	if j.in.Mode == "PAPER_ONLY" {
		plan := paperPlan(j.in)
		for len(j.frames) < len(plan) {
			p := plan[len(j.frames)]
			if err := j.append(p.frame, p.state); err != nil {
				return j.in.ErrorReport(err), err
			}
		}
	} else {
		if len(j.frames) == 1 {
			if err := j.RecordObservation(j.interruptedObservation()); err != nil {
				return j.in.ErrorReport(err), err
			}
		}
		if len(j.frames) == 2 {
			p := j.frames[1][7].([]any)
			d := j.in.observationDigest("record", p)
			state := j.observationState("CLOSED", text(p[1]), d)
			if err := j.append(j.observationFrame("OBSERVATION_CLOSE", "close", []any{p[1], d, "NO_PAPER_FILL"}, state), state); err != nil {
				return j.in.ErrorReport(err), err
			}
		}
	}
	return j.report(false), nil
}

func Reconcile(raw []byte, path string) (Report, error) {
	in, parseErr := ParseInput(raw)
	if parseErr != nil {
		return ErrorReport(parseErr), parseErr
	}
	j, err := openJournal(raw, path, false, true)
	if err != nil {
		return in.ErrorReport(err), err
	}
	r := j.report(true)
	if err = j.Close(); err != nil {
		return in.ErrorReport(err), err
	}
	return r, nil
}

func (j *Journal) report(readonly bool) Report {
	f := j.frames[len(j.frames)-1]
	s := j.states[len(j.states)-1]
	r := Report{"contract_version": 1, "mode": j.in.Mode, "run_id": j.in.RunID, "input_digest": j.in.digest, "journal_head_digest": f[9], "journal_bytes_sha256": rawHash(j.bytes), "state_digest": f[8], "reconciled": true, "action_allowed": false, "state_available": true, "receipt_scope": "DURABLE_PAPER_RECEIPT", "durable_ack": true, "durability_status": "SYNC_CONFIRMED_CURRENT_PROCESS", "reason_codes": []string{}, "observations": []any{}}
	if readonly {
		r["receipt_scope"] = "MODEL_VALIDATION_ONLY"
		r["durable_ack"] = false
		r["durability_status"] = "NOT_ESTABLISHED_READ_ONLY"
	}
	if j.in.Mode == "PAPER_ONLY" {
		r["data_mode"] = "SYNTHETIC"
		r["cash_lamports"], r["network_fees_lamports"], r["realized_paper_pnl_lamports"], r["position"] = s[2], s[3], s[4], s[5]
		r["run_closed"] = s[6] == "CLOSED"
		r["result"] = s[7]
		if s[6] != "CLOSED" {
			r["result"] = "HOLD"
			r["reason_codes"] = []string{"RUN_INCOMPLETE"}
		} else {
			r["reason_codes"] = paperPlan(j.in)[3].reasons
		}
		diag := []any{}
		for _, z := range j.in.v[5].([]any) {
			st := z.([]any)
			for _, x := range j.in.v[4].([]any) {
				o := x.([]any)
				if o[0] != st[2] {
					continue
				}
				m := map[string]any{"observation_id": o[0], "data_mode": o[1], "network": o[3], "source_id": o[5], "retrieved_at_micros": o[6], "evaluated_at_micros": st[3], "source_at_micros": nil, "age_micros": nil, "acquisition_lag_micros": nil, "genesis_known": false, "slot_known": false}
				if v, yes := known(o[7]); yes {
					ts, _ := u(v)
					tr, _ := u(o[6])
					te, _ := u(st[3])
					m["source_at_micros"] = v
					if tr >= ts {
						m["acquisition_lag_micros"] = dec(tr - ts)
					}
					if te >= ts {
						m["age_micros"] = dec(te - ts)
					}
				}
				_, m["genesis_known"] = known(o[4])
				_, m["slot_known"] = known(o[8])
				diag = append(diag, m)
			}
		}
		r["observations"] = diag
	} else {
		r["data_mode"] = "RECORDED_CAPTURE"
		r["result"] = "HOLD"
		r["run_closed"] = s[5] == "CLOSED"
		r["observed_status"] = s[6]
		r["target_mint"] = j.in.Mint
		r["cash_lamports"], r["position"], r["network_fees_lamports"], r["realized_paper_pnl_lamports"] = nil, nil, nil, nil
		if j.in.ObservationV2() {
			r["contract_version"], r["evidence_policy"] = 2, "NORMALIZED_ONLY"
			r["source_bytes_retained"], r["source_bytes_verified"] = false, false
		}
		if len(j.frames) > 1 {
			p := j.frames[1][7].([]any)
			r["data_mode"] = p[0]
			r["reason_codes"] = p[2]
			r["observations"] = []any{p}
		} else {
			r["reason_codes"] = []string{"RUN_INCOMPLETE"}
		}
	}
	return copyReport(r)
}

func copyReport(r Report) Report {
	var copyValue func(any) any
	copyValue = func(value any) any {
		switch v := value.(type) {
		case []any:
			out := make([]any, len(v))
			for index, child := range v {
				out[index] = copyValue(child)
			}
			return out
		case []string:
			return append([]string{}, v...)
		case map[string]any:
			out := make(map[string]any, len(v))
			for key, child := range v {
				out[key] = copyValue(child)
			}
			return out
		default:
			return value
		}
	}
	result := make(Report, len(r))
	for key, value := range r {
		result[key] = copyValue(value)
	}
	return result
}

func (j *Journal) Close() error {
	if j.closed {
		return nil
	}
	j.closed = true
	var first error
	for _, f := range []*os.File{j.file, j.dir, j.parent} {
		if f != nil {
			if err := f.Close(); err != nil && first == nil {
				first = hold("DURABILITY_UNKNOWN")
			}
		}
	}
	return first
}
