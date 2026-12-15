package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"nerau/internal/source"
)

const fixtureMint = "CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3"
const fixtureGenesis = "5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2N9d"

func privateTempDir(t *testing.T) string {
	t.Helper()
	name := t.TempDir()
	if err := os.Chmod(name, 0700); err != nil {
		t.Fatal(err)
	}
	return name
}

func inputFile(t *testing.T, raw []byte) string {
	t.Helper()
	name := filepath.Join(privateTempDir(t), "input.json")
	if err := os.WriteFile(name, raw, 0600); err != nil {
		t.Fatal(err)
	}
	return name
}

func paperInput(t *testing.T) []byte {
	t.Helper()
	raw := []byte(`[1,"PAPER_ONLY","paper-contract-001",["SYNTHETIC_FIXED_PRICE_V1","10000","1200","200","0","100","50","0"],[["ob-entry","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000010",[true,"1000000"],[false],[true,["10","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCIxMCIsIjEiLCIxMDAwMDAwIl0=","0071318f39657d993c419a15e0867a979a4717ed09c63bc8a2da6ebf8c99fc78","source-profile-digest","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"],["ob-exit","SYNTHETIC","solana","SYNTHETIC_NO_NETWORK",[false],"fixture:paper-v1","1000110",[true,"1000100"],[false],[true,["6","1"]],"WyJTWU5USEVUSUNfUFJJQ0VfVjEiLCI2IiwiMSIsIjEwMDAxMDAiXQ==","f0407bb1e449696fbc43ecf4a90cafc07441b76b3b52d05bae283b5606471157","source-profile-digest","SYNTHETIC_FIXTURE","COMPLETE_FIXTURE"]],[["entry-001","BUY","ob-entry","1000020","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","1000","100",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]],["exit-001","SELL","ob-exit","1000120","generation-001","CiDwVBFgWV9E5MvXWoLgnEgn2hK7rJikbvfWavzAQz3","0","100","600",["PAPER_ASSUMPTION",[true,"100"],[true,"20"],[true,"0"],[true,"0"],[true,"0"],[true,"0"]]]]]`)
	var input []any
	if err := json.Unmarshal(raw, &input); err != nil {
		t.Fatal(err)
	}
	descriptor := []byte(`[1,"SYNTHETIC_PRICE_V1","solana","SYNTHETIC_NO_NETWORK","fixture:paper-v1"]`)
	hash := sha256.Sum256(append([]byte("nerau/paper-synthetic-source/v1\n"), descriptor...))
	for _, observation := range input[4].([]any) {
		observation.([]any)[12] = hex.EncodeToString(hash[:])
	}
	encoded, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	return append(encoded, '\n')
}

func observationInput(t *testing.T) ([]byte, source.ObservationCapture) {
	t.Helper()
	raw, fixture := v2CLIFixture(t, "valid")
	var input []any
	if err := json.Unmarshal(raw, &input); err != nil {
		t.Fatal(err)
	}
	input[2], input[5] = "paper-observation-fixture-001", fixtureMint
	fixture.RequestSlots[3].([]any)[3] = "https://api.dexscreener.com/tokens/v1/solana/" + fixtureMint
	encoded, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	return append(encoded, '\n'), fixture
}

func runReport(t *testing.T, args []string, collect observationCollector) (int, map[string]any) {
	t.Helper()
	var out bytes.Buffer
	code := runWith(args, &out, observationRuntime{collect, func() (string, bool, error) { return v2CLIKey, true, nil }})
	var report map[string]any
	decoder := json.NewDecoder(&out)
	if err := decoder.Decode(&report); err != nil {
		t.Fatalf("output is not one JSON report: %v", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		t.Fatalf("extra CLI output: %v", err)
	}
	if report["action_allowed"] != false {
		t.Fatalf("CLI permitted action: %#v", report)
	}
	times, ok := report["elapsed_us"].(map[string]any)
	if !ok || times["input_parse"] == nil || times["total_before_output"] == nil {
		t.Fatalf("missing measured timing metadata: %#v", report)
	}
	for stage, value := range times {
		if micros, ok := value.(float64); !ok || micros < 0 {
			t.Fatalf("invalid elapsed_us %s=%#v", stage, value)
		}
	}
	return code, report
}

func TestPaperCLISeparateRoundtripAndRecovery(t *testing.T) {
	path := inputFile(t, paperInput(t))
	dir := filepath.Join(privateTempDir(t), "paper-contract-001")
	calls := 0
	collect := func(context.Context, string, string) (source.ObservationCapture, error) {
		calls++
		return source.ObservationCapture{}, errors.New("forbidden collector")
	}
	code, initial := runReport(t, []string{"run", "--new", "--input", path, "--journal-dir", dir}, collect)
	if code != 0 || initial["cash_lamports"] != "9400" || initial["realized_paper_pnl_lamports"] != "-600" || initial["durable_ack"] != true {
		t.Fatalf("synthetic roundtrip: exit=%d report=%#v", code, initial)
	}
	if initial["measurement_mode"] != "LOCAL_OFFLINE" {
		t.Fatal("synthetic timing mislabeled")
	}
	before, err := os.ReadFile(filepath.Join(dir, "journal.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	code, reconciled := runReport(t, []string{"reconcile", "--input", path, "--journal-dir", dir}, collect)
	if code != 0 || reconciled["durable_ack"] != false || reconciled["receipt_scope"] != "MODEL_VALIDATION_ONLY" || reconciled["cash_lamports"] != "9400" {
		t.Fatalf("read-only reconciliation: exit=%d report=%#v", code, reconciled)
	}
	code, resumed := runReport(t, []string{"run", "--resume", "--input", path, "--journal-dir", dir}, collect)
	if code != 0 || resumed["durable_ack"] != true || resumed["journal_head_digest"] != initial["journal_head_digest"] {
		t.Fatalf("barrier-protected no-op resume: exit=%d report=%#v", code, resumed)
	}
	after, err := os.ReadFile(filepath.Join(dir, "journal.jsonl"))
	if err != nil || !bytes.Equal(before, after) || calls != 0 {
		t.Fatalf("paper/recovery changed bytes or acquired data: calls=%d err=%v", calls, err)
	}
}

func TestPaperCLIObservationFixtureHoldOnly(t *testing.T) {
	raw, fixture := observationInput(t)
	path := inputFile(t, raw)
	dir := filepath.Join(privateTempDir(t), "paper-observation-fixture-001")
	calls := 0
	collect := func(_ context.Context, mint, credential string) (source.ObservationCapture, error) {
		calls++
		if mint == "" {
			t.Fatal("empty mint reached collector")
		}
		return fixture, nil
	}
	code, observed := runReport(t, []string{"capture-hold", "--new", "--input", path, "--journal-dir", dir}, collect)
	if code != 20 || calls != 1 || observed["measurement_mode"] != "SYNTHETIC_CAPTURE_FIXTURE" || observed["durable_ack"] != true {
		t.Fatalf("fixture observation: calls=%d exit=%d report=%#v", calls, code, observed)
	}
	before, err := os.ReadFile(filepath.Join(dir, "journal.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"run", "--resume", "--input", path, "--journal-dir", dir},
		{"reconcile", "--input", path, "--journal-dir", dir},
	} {
		code, report := runReport(t, args, collect)
		if code != 20 || calls != 1 || report["measurement_mode"] != "LOCAL_OFFLINE" {
			t.Fatalf("recovery acquired data or weakened HOLD: exit=%d calls=%d report=%#v", code, calls, report)
		}
	}
	after, err := os.ReadFile(filepath.Join(dir, "journal.jsonl"))
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("observation no-op recovery changed journal")
	}
}

func TestPaperCLIForbiddenPathsNeverCollect(t *testing.T) {
	path := inputFile(t, paperInput(t))
	observation, _ := observationInput(t)
	observationPath := inputFile(t, observation)
	dir := filepath.Join(privateTempDir(t), "paper-contract-001")
	cases := [][]string{
		nil,
		{"unknown"},
		{"run", "--input", path, "--journal-dir", dir},
		{"run", "--new", "--resume", "--input", path, "--journal-dir", dir},
		{"reconcile", "--new", "--input", path, "--journal-dir", dir},
		{"capture-hold", "--input", observationPath, "--journal-dir", dir},
		{"capture-hold", "--resume", "--input", observationPath, "--journal-dir", dir},
		{"capture-hold", "--new", "--input", path, "--journal-dir", dir},
		{"run", "--new", "--input", observationPath, "--journal-dir", dir},
		{"run", "--new", "--input", path, "--journal-dir", dir, "--endpoint", "https://example.invalid"},
		{"run", "--new", "--input", path, "--input", path, "--journal-dir", dir},
		{"run", "--new", "--input", path, "--journal-dir", dir, "extra"},
	}
	calls := 0
	collect := func(context.Context, string, string) (source.ObservationCapture, error) {
		calls++
		return source.ObservationCapture{}, errors.New("forbidden")
	}
	for i, args := range cases {
		code, _ := runReport(t, args, collect)
		if code != 30 || calls != 0 {
			t.Fatalf("case%d exit=%d collector=%d", i, code, calls)
		}
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("invalid invocation created namespace: %v", err)
	}
}

func TestPaperCLIPartialCaptureErrorWithholdsState(t *testing.T) {
	raw, fixture := observationInput(t)
	path := inputFile(t, raw)
	dir := filepath.Join(privateTempDir(t), "paper-observation-fixture-001")
	collector := func(context.Context, string, string) (source.ObservationCapture, error) {
		return fixture, errors.New(v2CLIKey)
	}
	code, report := runReport(t, []string{"capture-hold", "--new", "--input", path, "--journal-dir", dir}, collector)
	if code != 30 || report["durable_ack"] != false || report["state_available"] != false || report["cash_lamports"] != nil {
		t.Fatal("partial errored capture accepted", report)
	}
	rawJournal, err := os.ReadFile(filepath.Join(dir, "journal.jsonl"))
	if err != nil || bytes.Count(rawJournal, []byte("\n")) != 1 {
		t.Fatal("errored capture persisted observation", err)
	}
}

func TestPaperCLIUnsetTargetNeverCollects(t *testing.T) {
	raw, _ := observationInput(t)
	var input []any
	if err := json.Unmarshal(raw, &input); err != nil {
		t.Fatal(err)
	}
	input[5] = ""
	invalid, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	path := inputFile(t, append(invalid, '\n'))
	dir := filepath.Join(privateTempDir(t), "paper-observation-fixture-001")
	calls := 0
	collector := func(context.Context, string, string) (source.ObservationCapture, error) {
		calls++
		return source.ObservationCapture{}, errors.New("forbidden")
	}
	code, _ := runReport(t, []string{"capture-hold", "--new", "--input", path, "--journal-dir", dir}, collector)
	if code != 30 || calls != 0 {
		t.Fatalf("unset target reached acquisition: exit=%d calls=%d", code, calls)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("unset target created namespace: %v", err)
	}
}

func TestPaperCLIRejectsUnsafeInputFiles(t *testing.T) {
	good := inputFile(t, paperInput(t))
	root := privateTempDir(t)
	link := filepath.Join(root, "link.json")
	if err := os.Symlink(good, link); err != nil {
		t.Fatal(err)
	}
	hard := filepath.Join(root, "hard.json")
	if err := os.Link(good, hard); err != nil {
		t.Fatal(err)
	}
	fifo := filepath.Join(root, "fifo")
	if err := syscall.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}
	large := filepath.Join(root, "large.json")
	if err := os.WriteFile(large, bytes.Repeat([]byte("x"), (1<<20)+1), 0600); err != nil {
		t.Fatal(err)
	}
	unsafe := filepath.Join(root, "unsafe.json")
	if err := os.WriteFile(unsafe, paperInput(t), 0666); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(unsafe, 0666); err != nil {
		t.Fatal(err)
	}
	parentLink := filepath.Join(root, "parent-link")
	plain := inputFile(t, paperInput(t))
	if err := os.Symlink(filepath.Dir(plain), parentLink); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{link, hard, fifo, large, unsafe, filepath.Join(parentLink, filepath.Base(plain)), root} {
		if _, err := readInput(name); err == nil {
			t.Fatalf("accepted unsafe input %s", filepath.Base(name))
		}
	}
}

func TestPaperCLIChild(t *testing.T) {
	if os.Getenv("NERAU_PAPER_TEST_HELPER") != "1" {
		return
	}
	index := 0
	for index < len(os.Args) && os.Args[index] != "--" {
		index++
	}
	if index == len(os.Args) {
		os.Exit(30)
	}
	args := os.Args[index+1:]
	collector := func(context.Context, string, string) (source.ObservationCapture, error) {
		if os.Getenv("NERAU_PAPER_TEST_CAPTURE_FIXTURE") == "1" {
			_, fixture := observationInput(t)
			return fixture, nil
		}
		return source.ObservationCapture{}, errors.New("network forbidden in test child")
	}
	os.Exit(runWith(args, os.Stdout, observationRuntime{collector, func() (string, bool, error) { return v2CLIKey, true, nil }}))
}

func childCLI(t *testing.T, want int, args ...string) map[string]any {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	argv := append([]string{"-test.run=^TestPaperCLIChild$", "--"}, args...)
	cmd := exec.CommandContext(ctx, exe, argv...)
	cmd.Env = []string{"NERAU_PAPER_TEST_HELPER=1"}
	out, err := cmd.Output()
	got := 0
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatalf("child process failed: %v", err)
		}
		got = exit.ExitCode()
	}
	if got != want {
		t.Fatalf("child exit=%d want=%d output=%s", got, want, out)
	}
	var report map[string]any
	if json.Unmarshal(out, &report) != nil || report["action_allowed"] != false {
		t.Fatalf("invalid child receipt: %s", out)
	}
	return report
}

func TestPaperCLIFreshProcessesAndLiteralExits(t *testing.T) {
	raw := paperInput(t)
	path := inputFile(t, raw)
	dir := filepath.Join(privateTempDir(t), "paper-contract-001")
	first := childCLI(t, 0, "run", "--new", "--input", path, "--journal-dir", dir)
	second := childCLI(t, 0, "reconcile", "--input", path, "--journal-dir", dir)
	third := childCLI(t, 0, "run", "--resume", "--input", path, "--journal-dir", dir)
	if first["journal_bytes_sha256"] != second["journal_bytes_sha256"] || first["journal_bytes_sha256"] != third["journal_bytes_sha256"] || second["durable_ack"] != false || third["durable_ack"] != true {
		t.Fatalf("fresh process reconciliation/resume mismatch")
	}
	childCLI(t, 30, "run", "--new", "--resume", "--input", path, "--journal-dir", dir)
	var input []any
	if err := json.Unmarshal(raw, &input); err != nil {
		t.Fatal(err)
	}
	steps := input[5].([]any)
	steps[1].([]any)[9].([]any)[1] = []any{false}
	unknown, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	unknownPath := inputFile(t, append(unknown, '\n'))
	unknownDir := filepath.Join(privateTempDir(t), "paper-contract-001")
	held := childCLI(t, 20, "run", "--new", "--input", unknownPath, "--journal-dir", unknownDir)
	if held["cash_lamports"] != "8900" || held["result"] != "HOLD" {
		t.Fatalf("unknown exit cost lost open exposure: %#v", held)
	}
}

func TestPaperCLIOutputErrorReturnsFailure(t *testing.T) {
	if code := run([]string{"bad"}, failingWriter{}, nil); code != 30 {
		t.Fatalf("output failure exit=%d", code)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("injected output failure")
}

func TestPaperCLIBoundarySyntax(t *testing.T) {
	for _, file := range []struct {
		name    string
		imports map[string]bool
		calls   map[string]bool
	}{
		{"main_linux.go", map[string]bool{"nerau/internal/paperjournal": true, "nerau/internal/source": true}, map[string]bool{"paperjournal.ParseInput": true, "paperjournal.Reconcile": true, "paperjournal.Resume": true, "paperjournal.New": true, "paperjournal.ErrorReport": true, "paperjournal.ExitCode": true, "source.CaptureObservation": true, "source.ValidObservationCredential": true, "source.ObservationSecretCollision": true, "paperjournal.LegacyCaptureError": true, "paperjournal.CredentialMissingError": true, "paperjournal.CredentialInvalidError": true}},
		{"../../internal/paperjournal/journal_linux.go", map[string]bool{"github.com/gagliardetto/solana-go": true, "nerau/internal/model": true}, map[string]bool{"solana.PublicKeyFromBase58": true}},
	} {
		syntax, e := parser.ParseFile(token.NewFileSet(), file.name, nil, 0)
		if e != nil {
			t.Fatal(e)
		}
		for _, imp := range syntax.Imports {
			path, e := strconv.Unquote(imp.Path.Value)
			if e != nil {
				t.Fatal(e)
			}
			if strings.Contains(path, ".") || strings.HasPrefix(path, "nerau/") {
				if !file.imports[path] {
					t.Fatal("unapproved import", file.name, path)
				}
			} else if path == "net" || path == "net/http" || path == "os/exec" || path == "crypto/ed25519" {
				t.Fatal("forbidden runtime import", file.name, path)
			}
		}
		ast.Inspect(syntax, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			ident, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			if ident.Name == "paperjournal" || ident.Name == "source" || ident.Name == "solana" {
				if !file.calls[ident.Name+"."+sel.Sel.Name] {
					t.Fatal("unapproved call", file.name, ident.Name, sel.Sel.Name)
				}
			}
			return true
		})
	}
}

const v2CLIKey = "FAKE_V2_TEST_ONLY_SENTINEL_A"

var v2CLICases = map[string]struct{ input, record, journal, head, state string }{
	"valid":       {"[1,\"OBSERVATION_ONLY\",\"paper-v2-valid-001\",\"solana-helius-mint-observation-v2\",\"1577a069db9c6be557524c52d59f466d14dc8aec6f42a77e132780c935fcc462\",\"So11111111111111111111111111111111111111112\"]\n", "[\"SYNTHETIC_CAPTURE_FIXTURE\",\"OBSERVED_HOLD\",[\"SOURCE_TIMESTAMP_UNKNOWN\",\"COSTS_UNKNOWN\",\"COVERAGE_UNKNOWN\",\"SLOT_POLICY_UNSET\"],[[\"1\",[true,\"1\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824000000000\"],[true,\"1795824000000100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"2\",[true,\"2\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824000500000\"],[true,\"1795824000500100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"3\",[true,\"3\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824001000000\"],[true,\"1795824001000100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"4\",[false],\"GET\",\"https://api.dexscreener.com/tokens/v1/solana/So11111111111111111111111111111111111111112\",\"COMPLETED\",[true,\"1795824001500000\"],[true,\"1795824001500100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]]],[[true,\"5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2N9d\"],[true,\"1000\"],[true,\"1002\"],[true,\"2\"],[true,\"TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA\"],[true,true],[true,\"1000000000\"],[true,\"9\"],[\"REVOKED_KNOWN\"],[\"PRESENT\"],[true,[\"0.5\",\"1000\",\"20\",[true,\"3\"],[true,\"2\"],[true,\"1795823000000\"],[false],[true,\"500\"]]],[false],[false],[false],\"RETURNED_SUBSET_UNKNOWN_COMPLETENESS\",false],\"d9efcca9f239daa97340013a5dd916d48694d3c21c8d4440e10d2e1e1c003d0d\"]", "[1,\"OBSERVATION_ONLY\",\"paper-v2-valid-001\",\"0\",\"open\",[false],\"OBSERVATION_OPEN\",[\"46f3671279a2a6aa1bad298e692a23ea6ebd1f71f3acbd323ce3d264c3a91c20\",\"1577a069db9c6be557524c52d59f466d14dc8aec6f42a77e132780c935fcc462\",\"NO_PAPER_INVENTORY\"],\"aefc2ba68855ccdd31886e75aa63d2e1d33b97f853cca4765fc4e08f7de80368\",\"6cd0981c79b4b82618dad18cc63bf404bed922d13dcc4910c116a748668b1f9b\"]\n[1,\"OBSERVATION_ONLY\",\"paper-v2-valid-001\",\"1\",\"observe\",[true,\"6cd0981c79b4b82618dad18cc63bf404bed922d13dcc4910c116a748668b1f9b\"],\"OBSERVATION_HOLD\",[\"SYNTHETIC_CAPTURE_FIXTURE\",\"OBSERVED_HOLD\",[\"SOURCE_TIMESTAMP_UNKNOWN\",\"COSTS_UNKNOWN\",\"COVERAGE_UNKNOWN\",\"SLOT_POLICY_UNSET\"],[[\"1\",[true,\"1\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824000000000\"],[true,\"1795824000000100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"2\",[true,\"2\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824000500000\"],[true,\"1795824000500100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"3\",[true,\"3\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"COMPLETED\",[true,\"1795824001000000\"],[true,\"1795824001000100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]],[\"4\",[false],\"GET\",\"https://api.dexscreener.com/tokens/v1/solana/So11111111111111111111111111111111111111112\",\"COMPLETED\",[true,\"1795824001500000\"],[true,\"1795824001500100\"],[true,\"100\"],[true,\"200\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[false]]],[[true,\"5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2N9d\"],[true,\"1000\"],[true,\"1002\"],[true,\"2\"],[true,\"TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA\"],[true,true],[true,\"1000000000\"],[true,\"9\"],[\"REVOKED_KNOWN\"],[\"PRESENT\"],[true,[\"0.5\",\"1000\",\"20\",[true,\"3\"],[true,\"2\"],[true,\"1795823000000\"],[false],[true,\"500\"]]],[false],[false],[false],\"RETURNED_SUBSET_UNKNOWN_COMPLETENESS\",false],\"d9efcca9f239daa97340013a5dd916d48694d3c21c8d4440e10d2e1e1c003d0d\"],\"234ec9b553b400a6cbd7b827bcc99c9c0212436d1be19444ff38d635945354f5\",\"e1b8c83c2d5f78a471e03f0130a955c80ec2588fa2b8e975d56454228a38526a\"]\n[1,\"OBSERVATION_ONLY\",\"paper-v2-valid-001\",\"2\",\"close\",[true,\"e1b8c83c2d5f78a471e03f0130a955c80ec2588fa2b8e975d56454228a38526a\"],\"OBSERVATION_CLOSE\",[\"OBSERVED_HOLD\",\"712f6b43a5d4bc4c7862b8319307cb0a779d0aaa7b8aa8a25c21fbebb90b03bf\",\"NO_PAPER_FILL\"],\"646b93800e8f1b35d1602b3291be6da7cc34b10ded95f2d2c0c03b4183a716e4\",\"fdbe5ee2e5d513125c8588ec090cf64345d21882b88ea003aa7cbd5626ef10f3\"]\n", "fdbe5ee2e5d513125c8588ec090cf64345d21882b88ea003aa7cbd5626ef10f3", "646b93800e8f1b35d1602b3291be6da7cc34b10ded95f2d2c0c03b4183a716e4"},
	"refusal":     {"[1,\"OBSERVATION_ONLY\",\"paper-v2-refusal-001\",\"solana-helius-mint-observation-v2\",\"1577a069db9c6be557524c52d59f466d14dc8aec6f42a77e132780c935fcc462\",\"So11111111111111111111111111111111111111112\"]\n", "[\"SYNTHETIC_CAPTURE_FIXTURE\",\"UNKNOWN_HOLD\",[\"HTTP_ERROR\",\"SOURCE_TIMESTAMP_UNKNOWN\",\"COSTS_UNKNOWN\",\"COVERAGE_UNKNOWN\",\"SLOT_POLICY_UNSET\"],[[\"1\",[true,\"1\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"HTTP_ERROR\",[true,\"1795824000000000\"],[true,\"1795824000000100\"],[true,\"100\"],[true,\"403\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[true,\"HTTP_ERROR\"]],[\"2\",[true,\"2\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"NOT_ATTEMPTED\",[false],[false],[false],[false],\"NO_RESPONSE\",\"NORMALIZED_ONLY\",[false]],[\"3\",[true,\"3\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"NOT_ATTEMPTED\",[false],[false],[false],[false],\"NO_RESPONSE\",\"NORMALIZED_ONLY\",[false]],[\"4\",[false],\"GET\",\"https://api.dexscreener.com/tokens/v1/solana/So11111111111111111111111111111111111111112\",\"NOT_ATTEMPTED\",[false],[false],[false],[false],\"NO_RESPONSE\",\"NORMALIZED_ONLY\",[false]]],[[false],[false],[false],[false],[false],[false],[false],[false],[\"UNKNOWN\"],[\"UNKNOWN\"],[false],[false],[false],[false],\"RETURNED_SUBSET_UNKNOWN_COMPLETENESS\",false],\"9ac800c847bc850c4be6465e7b5e2fff904926248f72bf55207011eb58d63a96\"]", "[1,\"OBSERVATION_ONLY\",\"paper-v2-refusal-001\",\"0\",\"open\",[false],\"OBSERVATION_OPEN\",[\"2f454b0685212894a8625b7900b2dac49560d048873af25606c5f5876225eef7\",\"1577a069db9c6be557524c52d59f466d14dc8aec6f42a77e132780c935fcc462\",\"NO_PAPER_INVENTORY\"],\"c63ad2e154395ff27d495396306cd43ca36397ec1e16c51822e7ef43a873d9ce\",\"c312817285ea083af7b62a3f9d2804f39d5af8fc8a4709a2afd5da40d4f48d0e\"]\n[1,\"OBSERVATION_ONLY\",\"paper-v2-refusal-001\",\"1\",\"observe\",[true,\"c312817285ea083af7b62a3f9d2804f39d5af8fc8a4709a2afd5da40d4f48d0e\"],\"OBSERVATION_HOLD\",[\"SYNTHETIC_CAPTURE_FIXTURE\",\"UNKNOWN_HOLD\",[\"HTTP_ERROR\",\"SOURCE_TIMESTAMP_UNKNOWN\",\"COSTS_UNKNOWN\",\"COVERAGE_UNKNOWN\",\"SLOT_POLICY_UNSET\"],[[\"1\",[true,\"1\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"HTTP_ERROR\",[true,\"1795824000000000\"],[true,\"1795824000000100\"],[true,\"100\"],[true,\"403\"],\"COMPLETE_DISCARDED\",\"NORMALIZED_ONLY\",[true,\"HTTP_ERROR\"]],[\"2\",[true,\"2\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"NOT_ATTEMPTED\",[false],[false],[false],[false],\"NO_RESPONSE\",\"NORMALIZED_ONLY\",[false]],[\"3\",[true,\"3\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"NOT_ATTEMPTED\",[false],[false],[false],[false],\"NO_RESPONSE\",\"NORMALIZED_ONLY\",[false]],[\"4\",[false],\"GET\",\"https://api.dexscreener.com/tokens/v1/solana/So11111111111111111111111111111111111111112\",\"NOT_ATTEMPTED\",[false],[false],[false],[false],\"NO_RESPONSE\",\"NORMALIZED_ONLY\",[false]]],[[false],[false],[false],[false],[false],[false],[false],[false],[\"UNKNOWN\"],[\"UNKNOWN\"],[false],[false],[false],[false],\"RETURNED_SUBSET_UNKNOWN_COMPLETENESS\",false],\"9ac800c847bc850c4be6465e7b5e2fff904926248f72bf55207011eb58d63a96\"],\"41bf50d21f6c5dfc73b95e668ac9e8a4227694d18a5eb0f068046b86988c6f4a\",\"256d6c0a475248476ff4fbb5ffb876f541ec7df798cac6cc7acdb92fc651bb7b\"]\n[1,\"OBSERVATION_ONLY\",\"paper-v2-refusal-001\",\"2\",\"close\",[true,\"256d6c0a475248476ff4fbb5ffb876f541ec7df798cac6cc7acdb92fc651bb7b\"],\"OBSERVATION_CLOSE\",[\"UNKNOWN_HOLD\",\"dca93ef29e28c303f86c69853923f4f484046c0d7200251fbd9ff68b5df6c71a\",\"NO_PAPER_FILL\"],\"2258af1ca32a85c34905f338dba301c9ae350aebdae19c2ad6c7b34658087987\",\"41a44f3e18812adce3a50f5919295f33dae4fcce7245b7ad285558a29e1a06a2\"]\n", "41a44f3e18812adce3a50f5919295f33dae4fcce7245b7ad285558a29e1a06a2", "2258af1ca32a85c34905f338dba301c9ae350aebdae19c2ad6c7b34658087987"},
	"interrupted": {"[1,\"OBSERVATION_ONLY\",\"paper-v2-interrupted-001\",\"solana-helius-mint-observation-v2\",\"1577a069db9c6be557524c52d59f466d14dc8aec6f42a77e132780c935fcc462\",\"So11111111111111111111111111111111111111112\"]\n", "[\"RECORDED_CAPTURE\",\"UNKNOWN_HOLD\",[\"CAPTURE_INTERRUPTED\",\"SOURCE_TIMESTAMP_UNKNOWN\",\"COSTS_UNKNOWN\",\"COVERAGE_UNKNOWN\",\"SLOT_POLICY_UNSET\"],[[\"1\",[true,\"1\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"UNKNOWN_AFTER_CRASH\",[false],[false],[false],[false],\"UNKNOWN_AFTER_CRASH\",\"NORMALIZED_ONLY\",[true,\"CAPTURE_INTERRUPTED\"]],[\"2\",[true,\"2\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"UNKNOWN_AFTER_CRASH\",[false],[false],[false],[false],\"UNKNOWN_AFTER_CRASH\",\"NORMALIZED_ONLY\",[true,\"CAPTURE_INTERRUPTED\"]],[\"3\",[true,\"3\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"UNKNOWN_AFTER_CRASH\",[false],[false],[false],[false],\"UNKNOWN_AFTER_CRASH\",\"NORMALIZED_ONLY\",[true,\"CAPTURE_INTERRUPTED\"]],[\"4\",[false],\"GET\",\"https://api.dexscreener.com/tokens/v1/solana/So11111111111111111111111111111111111111112\",\"UNKNOWN_AFTER_CRASH\",[false],[false],[false],[false],\"UNKNOWN_AFTER_CRASH\",\"NORMALIZED_ONLY\",[true,\"CAPTURE_INTERRUPTED\"]]],[[false],[false],[false],[false],[false],[false],[false],[false],[\"UNKNOWN\"],[\"UNKNOWN\"],[false],[false],[false],[false],\"RETURNED_SUBSET_UNKNOWN_COMPLETENESS\",false],\"9ac800c847bc850c4be6465e7b5e2fff904926248f72bf55207011eb58d63a96\"]", "[1,\"OBSERVATION_ONLY\",\"paper-v2-interrupted-001\",\"0\",\"open\",[false],\"OBSERVATION_OPEN\",[\"69a8243bce444ce2a8ad7f1e7b7aa078c69786718bce782bbd92b582df19f8f3\",\"1577a069db9c6be557524c52d59f466d14dc8aec6f42a77e132780c935fcc462\",\"NO_PAPER_INVENTORY\"],\"2e60310264f64941db17564caf9b146c99f8537b3ea45cd6bf9401a0c3a95839\",\"177324436f6623e2ecb5a052af7e6ac17916067cfa223dfa686d7f23aa615202\"]\n[1,\"OBSERVATION_ONLY\",\"paper-v2-interrupted-001\",\"1\",\"observe\",[true,\"177324436f6623e2ecb5a052af7e6ac17916067cfa223dfa686d7f23aa615202\"],\"OBSERVATION_HOLD\",[\"RECORDED_CAPTURE\",\"UNKNOWN_HOLD\",[\"CAPTURE_INTERRUPTED\",\"SOURCE_TIMESTAMP_UNKNOWN\",\"COSTS_UNKNOWN\",\"COVERAGE_UNKNOWN\",\"SLOT_POLICY_UNSET\"],[[\"1\",[true,\"1\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"UNKNOWN_AFTER_CRASH\",[false],[false],[false],[false],\"UNKNOWN_AFTER_CRASH\",\"NORMALIZED_ONLY\",[true,\"CAPTURE_INTERRUPTED\"]],[\"2\",[true,\"2\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"UNKNOWN_AFTER_CRASH\",[false],[false],[false],[false],\"UNKNOWN_AFTER_CRASH\",\"NORMALIZED_ONLY\",[true,\"CAPTURE_INTERRUPTED\"]],[\"3\",[true,\"3\"],\"POST\",\"https://mainnet.helius-rpc.com/\",\"UNKNOWN_AFTER_CRASH\",[false],[false],[false],[false],\"UNKNOWN_AFTER_CRASH\",\"NORMALIZED_ONLY\",[true,\"CAPTURE_INTERRUPTED\"]],[\"4\",[false],\"GET\",\"https://api.dexscreener.com/tokens/v1/solana/So11111111111111111111111111111111111111112\",\"UNKNOWN_AFTER_CRASH\",[false],[false],[false],[false],\"UNKNOWN_AFTER_CRASH\",\"NORMALIZED_ONLY\",[true,\"CAPTURE_INTERRUPTED\"]]],[[false],[false],[false],[false],[false],[false],[false],[false],[\"UNKNOWN\"],[\"UNKNOWN\"],[false],[false],[false],[false],\"RETURNED_SUBSET_UNKNOWN_COMPLETENESS\",false],\"9ac800c847bc850c4be6465e7b5e2fff904926248f72bf55207011eb58d63a96\"],\"cd5e5d225732ab7e426f106b99a26b3463d0aa792f4fc6251482e876d66f11fd\",\"6d16b95ff83d012a391d55235903ad900653cba7e5a2a940f9f1d54dabba5f65\"]\n[1,\"OBSERVATION_ONLY\",\"paper-v2-interrupted-001\",\"2\",\"close\",[true,\"6d16b95ff83d012a391d55235903ad900653cba7e5a2a940f9f1d54dabba5f65\"],\"OBSERVATION_CLOSE\",[\"UNKNOWN_HOLD\",\"4b9123cb70a4ccde0a1454cfa192fceeedb281f890340d99de1fe808e3072372\",\"NO_PAPER_FILL\"],\"1095c535c4f8904bc4c4444d79801b23c03c3796e7d8f4fc33bb17164e2270c0\",\"f317a1f6add11bb9d228e91363c5ccab4a989ad0fc57bb6fbc1c2219b9e78117\"]\n", "f317a1f6add11bb9d228e91363c5ccab4a989ad0fc57bb6fbc1c2219b9e78117", "1095c535c4f8904bc4c4444d79801b23c03c3796e7d8f4fc33bb17164e2270c0"},
}
var v2CLIPreflightStable = map[string]string{
	"CREDENTIAL_MISSING": "{\"action_allowed\":false,\"cash_lamports\":null,\"contract_version\":2,\"durability_status\":\"DURABILITY_UNKNOWN\",\"durable_ack\":false,\"evidence_policy\":\"NORMALIZED_ONLY\",\"network_fees_lamports\":null,\"position\":null,\"realized_paper_pnl_lamports\":null,\"reason_codes\":[\"CREDENTIAL_MISSING\"],\"receipt_scope\":\"NO_DURABLE_RECEIPT\",\"result\":\"HOLD\",\"source_bytes_retained\":false,\"source_bytes_verified\":false,\"state_available\":false,\"state_digest\":null}",
	"CREDENTIAL_INVALID": "{\"action_allowed\":false,\"cash_lamports\":null,\"contract_version\":2,\"durability_status\":\"DURABILITY_UNKNOWN\",\"durable_ack\":false,\"evidence_policy\":\"NORMALIZED_ONLY\",\"network_fees_lamports\":null,\"position\":null,\"realized_paper_pnl_lamports\":null,\"reason_codes\":[\"CREDENTIAL_INVALID\"],\"receipt_scope\":\"NO_DURABLE_RECEIPT\",\"result\":\"HOLD\",\"source_bytes_retained\":false,\"source_bytes_verified\":false,\"state_available\":false,\"state_digest\":null}",
}

func v2CLIFixture(t *testing.T, name string) ([]byte, source.ObservationCapture) {
	t.Helper()
	fixture, ok := v2CLICases[name]
	if !ok {
		t.Fatal("unknown frozen fixture")
	}
	var record []any
	if err := json.Unmarshal([]byte(fixture.record), &record); err != nil {
		t.Fatal(err)
	}
	var reasons []string
	for _, reason := range record[2].([]any) {
		reasons = append(reasons, reason.(string))
	}
	return []byte(fixture.input), source.ObservationCapture{DataMode: record[0].(string), Status: record[1].(string), ReasonCodes: reasons, RequestSlots: record[3].([]any), NormalizedFacts: record[4].([]any)}
}
func TestPaperCLIV2Preflight(t *testing.T) {
	cases := []struct {
		name, key            string
		present, loaderError bool
	}{
		{"missing", "", false, false}, {"empty", "", true, false}, {"space", "x y", true, false}, {"newline", "x\n", true, false}, {"nonascii", "é", true, false}, {"oversized", strings.Repeat("x", 257), true, false}, {"loader-error", "", true, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			raw, _ := v2CLIFixture(t, "refusal")
			path := inputFile(t, raw)
			dir := filepath.Join(privateTempDir(t), "paper-v2-refusal-001")
			loads, calls := 0, 0
			runtime := observationRuntime{collect: func(context.Context, string, string) (source.ObservationCapture, error) {
				calls++
				return source.ObservationCapture{}, errors.New("forbidden")
			}, load: func() (string, bool, error) {
				loads++
				if c.loaderError {
					return "", true, errors.New(v2CLIKey)
				}
				return c.key, c.present, nil
			}}
			var stdout bytes.Buffer
			code := runWith([]string{"capture-hold", "--new", "--input", path, "--journal-dir", dir}, &stdout, runtime)
			var report map[string]any
			if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
				t.Fatal(err)
			}
			reason := "CREDENTIAL_INVALID"
			if c.name == "missing" {
				reason = "CREDENTIAL_MISSING"
			}
			times, ok := report["elapsed_us"].(map[string]any)
			if !ok || len(times) != 3 {
				t.Fatal("preflight timing key drift", report)
			}
			for _, name := range []string{"input_parse", "credential_preflight", "total_before_output"} {
				value, ok := times[name].(float64)
				if !ok || value < 0 {
					t.Fatal("invalid monotonic preflight duration")
				}
			}
			if report["measurement_mode"] != "LOCAL_OFFLINE" {
				t.Fatal("preflight mislabeled")
			}
			delete(report, "elapsed_us")
			delete(report, "measurement_mode")
			stable, err := json.Marshal(report)
			if err != nil || string(stable) != v2CLIPreflightStable[reason] || code != 20 || loads != 1 || calls != 0 {
				t.Fatalf("preflight mismatch exit%d load%d collect%d %s %v", code, loads, calls, stable, err)
			}
			if _, err = os.Stat(dir); !os.IsNotExist(err) {
				t.Fatal("credential refusal mutated namespace")
			}
			if bytes.Contains(stdout.Bytes(), []byte(v2CLIKey)) {
				t.Fatal("loader error escaped")
			}
		})
	}
}

// Count attempts even when the caller ignores the transport failure. Custom
// transports are outside this probe. These tests inject a record-only collector.
type paperHTTPProbe struct{ attempts atomic.Int32 }

func (p *paperHTTPProbe) RoundTrip(*http.Request) (*http.Response, error) {
	p.attempts.Add(1)
	return nil, errors.New("unexpected HTTP in offline paper fixture")
}

func TestPaperCLIV2Child(t *testing.T) {
	if os.Getenv("NERAU_PAPER_V2_TEST_CHILD") != "1" {
		return
	}
	index := 0
	for index < len(os.Args) && os.Args[index] != "--" {
		index++
	}
	if index == len(os.Args) {
		os.Exit(30)
	}
	mode := os.Getenv("NERAU_PAPER_V2_FIXTURE")
	probe := &paperHTTPProbe{}
	http.DefaultTransport = probe // This helper exits its own process below.
	loads, calls := 0, 0
	runtime := observationRuntime{
		load: func() (string, bool, error) {
			loads++
			switch mode {
			case "missing":
				return "", false, nil
			case "invalid":
				return " ", true, nil
			case "refusal", "valid":
				return v2CLIKey, true, nil
			default:
				return "", false, errors.New("offline credential loader forbidden")
			}
		},
		collect: func(_ context.Context, mint, key string) (source.ObservationCapture, error) {
			calls++
			if key != v2CLIKey || mint != "So11111111111111111111111111111111111111112" {
				return source.ObservationCapture{}, errors.New("bad fixture boundary")
			}
			if mode != "valid" && mode != "refusal" {
				return source.ObservationCapture{}, errors.New("offline collector forbidden")
			}
			_, fixture := v2CLIFixture(t, mode)
			return fixture, nil
		},
	}
	code := runWith(os.Args[index+1:], os.Stdout, runtime)
	counters := map[string]any{"loader": loads, "collector": calls, "HTTP": probe.attempts.Load(), "collector_kind": "INJECTED_RECORD_ONLY", "pid": os.Getpid()}
	encoded, err := json.Marshal(counters)
	if err != nil {
		os.Exit(30)
	}
	if err = os.WriteFile(os.Getenv("NERAU_PAPER_V2_COUNTS"), encoded, 0600); err != nil {
		os.Exit(30)
	}
	os.Exit(code)
}
func v2CLIChild(t *testing.T, mode string, args []string) (int, map[string]any, map[string]any, []byte) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	counts := filepath.Join(privateTempDir(t), "counts.json")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, append([]string{"-test.run=^TestPaperCLIV2Child$", "--"}, args...)...)
	cmd.Env = []string{"NERAU_PAPER_V2_TEST_CHILD=1", "NERAU_PAPER_V2_FIXTURE=" + mode, "NERAU_PAPER_V2_COUNTS=" + counts}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	code := 0
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatal(err)
		}
		code = exit.ExitCode()
	}
	if stderr.Len() != 0 {
		t.Fatalf("unexpected diagnostic bytes: %q", stderr.String())
	}
	var report, counters map[string]any
	if err = json.Unmarshal(stdout, &report); err != nil {
		t.Fatalf("bad actual child stdout %q: %v", stdout, err)
	}
	raw, err := os.ReadFile(counts)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &counters); err != nil {
		t.Fatal(err)
	}
	if report["action_allowed"] != false || counters["HTTP"] != float64(0) {
		t.Fatal("paper fixture permitted action or attempted HTTP")
	}
	t.Logf("fixture=%s exit=%d stdout=%s stderr_hex= counters=%s", mode, code, stdout, raw)
	return code, report, counters, stdout
}
func v2FreshRoundtrip(t *testing.T, name string) {
	t.Helper()
	raw, _ := v2CLIFixture(t, name)
	path := inputFile(t, raw)
	fixture := v2CLICases[name]
	var input []any
	if err := json.Unmarshal(raw, &input); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(privateTempDir(t), input[2].(string))
	code, first, counts, _ := v2CLIChild(t, name, []string{"capture-hold", "--new", "--input", path, "--journal-dir", dir})
	if code != 20 || counts["loader"] != float64(1) || counts["collector"] != float64(1) || counts["HTTP"] != float64(0) || first["durable_ack"] != true || first["journal_head_digest"] != fixture.head || first["state_digest"] != fixture.state || first["measurement_mode"] != "SYNTHETIC_CAPTURE_FIXTURE" {
		t.Fatal("initial fixture receipt", first, counts, code)
	}
	actual, err := os.ReadFile(filepath.Join(dir, "journal.jsonl"))
	if err != nil || string(actual) != fixture.journal {
		t.Fatal("literal journal mismatch", err)
	}
	priorPID := counts["pid"]
	for _, command := range [][]string{{"reconcile"}, {"run", "--resume"}} {
		args := append(append([]string(nil), command...), "--input", path, "--journal-dir", dir)
		code, report, counters, _ := v2CLIChild(t, "forbidden", args)
		if code != 20 || counters["loader"] != float64(0) || counters["collector"] != float64(0) || counters["HTTP"] != float64(0) || counters["pid"] == priorPID || report["journal_head_digest"] != fixture.head || report["state_digest"] != fixture.state || report["cash_lamports"] != nil || report["source_bytes_verified"] != false || report["measurement_mode"] != "LOCAL_OFFLINE" {
			t.Fatal("fresh recovery boundary", report, counters, code)
		}
		priorPID = counters["pid"]
		if command[0] == "reconcile" {
			if report["durable_ack"] != false || report["receipt_scope"] != "MODEL_VALIDATION_ONLY" {
				t.Fatal("readonly acknowledged durability")
			}
		} else if report["durable_ack"] != true || report["durability_status"] != "SYNC_CONFIRMED_CURRENT_PROCESS" {
			t.Fatal("no-op lacked barrier acknowledgement")
		}
		after, err := os.ReadFile(filepath.Join(dir, "journal.jsonl"))
		if err != nil || !bytes.Equal(actual, after) {
			t.Fatal("recovery changed bytes")
		}
	}
}
func TestPaperCLIV2FirstRefusalFreshProcess(t *testing.T) { v2FreshRoundtrip(t, "refusal") }
func TestPaperCLIV2OrderedFixture(t *testing.T)           { v2FreshRoundtrip(t, "valid") }

func TestPaperCLIV2LostOutputRecoversWithoutCollecting(t *testing.T) {
	probe := &paperHTTPProbe{}
	previous := http.DefaultTransport
	http.DefaultTransport = probe
	t.Cleanup(func() { http.DefaultTransport = previous })
	for _, name := range []string{"valid", "refusal"} {
		t.Run(name, func(t *testing.T) {
			raw, observation := v2CLIFixture(t, name)
			fixture := v2CLICases[name]
			var input []any
			if err := json.Unmarshal(raw, &input); err != nil {
				t.Fatal(err)
			}
			path := inputFile(t, raw)
			dir := filepath.Join(privateTempDir(t), input[2].(string))
			loads, calls := 0, 0
			runtime := observationRuntime{
				load: func() (string, bool, error) {
					loads++
					return v2CLIKey, true, nil
				},
				collect: func(_ context.Context, mint, key string) (source.ObservationCapture, error) {
					calls++
					if mint != input[5] || key != v2CLIKey {
						t.Fatal("unexpected capture input")
					}
					return observation, nil
				},
			}
			args := []string{"--input", path, "--journal-dir", dir}
			out := &v2PrefixWriter{limit: 17}
			code := runWith(append([]string{"capture-hold", "--new"}, args...), out, runtime)
			if code != 30 || out.buffer.Len() != 17 || json.Valid(out.buffer.Bytes()) || loads != 1 || calls != 1 || probe.attempts.Load() != 0 {
				t.Fatalf("wrong failure boundary: code=%d output=%d loads=%d calls=%d", code, out.buffer.Len(), loads, calls)
			}
			assertJournal := func() {
				t.Helper()
				got, err := os.ReadFile(filepath.Join(dir, "journal.jsonl"))
				if err != nil || string(got) != fixture.journal {
					t.Fatalf("expected the exact completed journal after output loss: %v", err)
				}
			}
			assertJournal()
			priorPID := float64(os.Getpid())
			for _, command := range [][]string{{"reconcile"}, {"run", "--resume"}} {
				code, report, counts, _ := v2CLIChild(t, "forbidden", append(command, args...))
				pid, ok := counts["pid"].(float64)
				if !ok || pid == priorPID || counts["loader"] != float64(0) || counts["collector"] != float64(0) {
					t.Fatal("recovery reused the process or acquired new evidence")
				}
				priorPID = pid
				if code != 20 || report["result"] != "HOLD" || report["cash_lamports"] != nil || report["journal_head_digest"] != fixture.head || report["state_digest"] != fixture.state || report["durable_ack"] != (command[0] == "run") || report["measurement_mode"] != "LOCAL_OFFLINE" {
					t.Fatalf("wrong recovered state for %s, exit=%d", command[0], code)
				}
				assertJournal()
			}
		})
	}
}

func TestPaperCLIV2BoundaryIsolation(t *testing.T) {
	raw, _ := v2CLIFixture(t, "valid")
	valid := inputFile(t, raw)
	var original []any
	if err := json.Unmarshal(raw, &original); err != nil {
		t.Fatal(err)
	}
	variants := map[string][]byte{}
	for _, name := range []string{"profile", "digest", "mint", "legacy"} {
		var value []any
		if err := json.Unmarshal(raw, &value); err != nil {
			t.Fatal(err)
		}
		switch name {
		case "profile":
			value[3] = "unknown"
		case "digest":
			value[4] = strings.Repeat("0", 64)
		case "mint":
			value[5] = ""
		case "legacy":
			value[3] = "solana-rpc-mint-observation-v1"
			value[4] = "84ec1de04e550ea02b1fe7b2fa181023cb678dd55a8db32efd744954f839a0cd"
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		variants[name] = append(encoded, '\n')
	}
	for name, raw := range variants {
		t.Run(name, func(t *testing.T) {
			path := inputFile(t, raw)
			dir := filepath.Join(privateTempDir(t), original[2].(string))
			loads, calls := 0, 0
			var output bytes.Buffer
			code := runWith([]string{"capture-hold", "--new", "--input", path, "--journal-dir", dir}, &output, observationRuntime{func(context.Context, string, string) (source.ObservationCapture, error) {
				calls++
				return source.ObservationCapture{}, errors.New("forbidden")
			}, func() (string, bool, error) { loads++; return v2CLIKey, true, nil }})
			if code != 30 || loads != 0 || calls != 0 {
				t.Fatal("invalid identity reached dependency", name, code, loads, calls)
			}
			if _, err := os.Stat(dir); !os.IsNotExist(err) {
				t.Fatal("invalid identity mutated namespace")
			}
		})
	}
	for _, mode := range []string{"missing", "invalid"} {
		dir := filepath.Join(privateTempDir(t), original[2].(string))
		code, report, counts, stdout := v2CLIChild(t, mode, []string{"capture-hold", "--new", "--input", valid, "--journal-dir", dir})
		if code != 20 || counts["loader"] != float64(1) || counts["collector"] != float64(0) || counts["HTTP"] != float64(0) || report["durable_ack"] != false || bytes.Contains(stdout, []byte(v2CLIKey)) {
			t.Fatal("child preflight boundary")
		}
	}
	if code := runWith([]string{"bad"}, failingWriter{}, observationRuntime{}); code != 30 {
		t.Fatal("serializer failure exit")
	}
	partial := &v2PrefixWriter{limit: 17}
	if code := runWith([]string{"bad"}, partial, observationRuntime{}); code != 30 || partial.buffer.Len() != 17 || !strings.HasPrefix(partial.buffer.String(), "{\"action_allowed\"") {
		t.Fatal("prefix serializer drift", code, partial.buffer.String())
	}
	TestPaperCLIBoundarySyntax(t)
	syntax, err := parser.ParseFile(token.NewFileSet(), "main_linux.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	lookups := 0
	ast.Inspect(syntax, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		ident, ok := selector.X.(*ast.Ident)
		if ok && ident.Name == "os" && selector.Sel.Name == "LookupEnv" {
			lookups++
			if len(call.Args) != 1 || call.Args[0].(*ast.BasicLit).Value != "\"HELIUS_API_KEY\"" {
				t.Fatal("credential or endpoint environment override")
			}
		}
		return true
	})
	if lookups != 1 {
		t.Fatal("unexpected production credential wiring", lookups)
	}
}

type v2PrefixWriter struct {
	buffer bytes.Buffer
	limit  int
}

func (writer *v2PrefixWriter) Write(value []byte) (int, error) {
	count := writer.limit
	if count > len(value) {
		count = len(value)
	}
	_, err := writer.buffer.Write(value[:count])
	if err != nil {
		return 0, err
	}
	return count, errors.New("injected write failure")
}
