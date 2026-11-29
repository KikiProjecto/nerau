package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func studyTestInputs(t *testing.T) (string, map[string][]byte) {
	t.Helper()
	const wallet = "9s4ji7MRh6xx9PVx7D4by8YjpHMfPVtHfYuMUy8VaTTp"
	const start = "2026-10-28T00:33:55.773903Z"
	const cutoff = "2026-11-27T00:33:55.773903Z"
	const freeze = "2026-11-27T01:10:21.115288Z"
	const genesis = "5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2N9d"
	files := map[string][]byte{"capture.json": []byte(`{"synthetic":true}`)}
	marshal := func(v any) []byte {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	files["policy.json"] = marshal(map[string]any{
		"schema": "nerau-wallet-study-policy-v1", "study_id": "test-v1", "policy_id": "test-policy",
		"genesis": genesis, "window_start": start, "cutoff": cutoff, "active_start": "2026-11-20T00:33:55.773903Z",
		"frozen_at": freeze, "minimum_resolved": "30", "win_numerator": "7", "win_denominator": "10",
		"synthetic": true, "admissions": []any{},
	})
	files["candidate.json"] = marshal(map[string]any{
		"schema": "nerau-wallet-study-candidate-v1", "study_id": "test-v1", "wallet": wallet,
		"genesis": genesis, "captured_at": freeze, "capture_sha256": studySHA(files["capture.json"]),
		"synthetic": true, "coverage": map[string]any{
			"from": start, "to": cutoff, "history": "unknown", "opening": "unknown", "closing": "unknown",
			"costs": "unknown", "semantics": "unknown", "universe": "unknown", "gaps": []string{"missing_history"},
		}, "opening": []any{}, "closing": []any{}, "opening_rent_lamports": "", "closing_rent_lamports": "", "events": []any{},
	})
	ref := func(name string) map[string]string {
		return map[string]string{"path": name, "sha256": studySHA(files[name])}
	}
	files["manifest.json"] = marshal(map[string]any{
		"schema": "nerau-wallet-study-manifest-v1", "study_id": "test-v1", "policy": ref("policy.json"),
		"captures": []any{ref("capture.json")}, "candidates": []any{ref("candidate.json")},
	})
	root := t.TempDir()
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(root, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(root, "manifest.json"), files
}

func TestWalletStudyCommandUnknownAndDeterministic(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("descriptor reader is Linux-only")
	}
	path, _ := studyTestInputs(t)
	var first, second bytes.Buffer
	if err := walletStudy([]string{"--manifest", path}, &first); err != nil {
		t.Fatal(err)
	}
	if err := walletStudy([]string{"--manifest", path}, &second); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Fatal("nondeterministic report")
	}
	var report struct {
		WalletCount            string `json:"wallet_count"`
		Unknown                string `json:"unknown"`
		Qualified              string `json:"qualified"`
		Synthetic              bool   `json:"synthetic"`
		ActivationEligible     bool   `json:"activation_eligible"`
		LiveChainAuthenticated bool   `json:"live_chain_authenticated"`
		PaperReviewEligible    bool   `json:"paper_review_eligible"`
	}
	if err := json.Unmarshal(first.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.WalletCount != "1" || report.Unknown != "1" || report.Qualified != "0" || !report.Synthetic || report.ActivationEligible || report.LiveChainAuthenticated || report.PaperReviewEligible {
		t.Fatalf("wrong report scope: %+v", report)
	}
	if strings.Contains(first.String(), filepath.Dir(path)) {
		t.Fatal("local path leaked")
	}
}

func studyTestSignature(n int) string {
	const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	v := big.NewInt(int64(n))
	zeros := 64 - len(v.Bytes())
	var encoded string
	for v.Sign() > 0 {
		q, r := new(big.Int), new(big.Int)
		q.QuoRem(v, big.NewInt(58), r)
		encoded = string(alphabet[r.Int64()]) + encoded
		v = q
	}
	return strings.Repeat("1", zeros) + encoded
}

func TestWalletStudyCommandConsumesQualifiedAndUnqualifiedEconomics(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux reader")
	}
	for _, negative := range []bool{false, true} {
		t.Run(strconv.FormatBool(negative), func(t *testing.T) {
			path, files := studyTestInputs(t)
			var c, p, m map[string]any
			for _, item := range []struct {
				name   string
				target *map[string]any
			}{{"candidate.json", &c}, {"policy.json", &p}, {"manifest.json", &m}} {
				if err := json.Unmarshal(files[item.name], item.target); err != nil {
					t.Fatal(err)
				}
			}
			coverage := c["coverage"].(map[string]any)
			for _, name := range []string{"history", "opening", "closing", "costs", "semantics"} {
				coverage[name] = "complete"
			}
			coverage["universe"] = "memecoin"
			coverage["gaps"] = []string{}
			c["opening_rent_lamports"] = "0"
			c["closing_rent_lamports"] = "0"
			const mint = "AXwCFSn9B3VGbUQsZN32ULCzxEUc481Lz52zojJfKZKE"
			c["closing"] = []any{map[string]string{"mint": mint, "decimals": "0", "quantity": "0"}}
			events := []any{}
			for i := 0; i < 30; i++ {
				buy, sell := 10, 12
				if i >= 21 {
					sell = 9
				}
				if negative {
					buy = 11
					sell = 12
					if i >= 21 {
						sell = 1
					}
				}
				ref := "b-" + strconv.Itoa(i)
				for j, kind := range []string{"buy", "sell"} {
					gross, net, id := buy, -buy, ref
					if j == 1 {
						gross, net, id = sell, sell, "s-"+strconv.Itoa(i)
					}
					events = append(events, map[string]string{
						"id": id, "signature": studyTestSignature(i*2 + j + 1), "slot": strconv.Itoa(i*2 + j + 1), "index": "0",
						"time": "2026-11-26T00:00:00Z", "available_at": "2026-11-26T00:00:01Z", "finality": "finalized", "kind": kind,
						"mint": mint, "decimals": "0", "token_raw": "1", "gross_lamports": strconv.Itoa(gross), "cost_lamports": "0",
						"cost_state": "known", "native_delta_lamports": strconv.Itoa(net), "episode_ref": ref, "rent_ref": "",
					})
				}
			}
			c["events"] = events
			candidate, err := json.Marshal(c)
			if err != nil {
				t.Fatal(err)
			}
			p["admissions"] = []any{map[string]any{"wallet": c["wallet"], "evidence_sha256": studySHA(candidate), "capture_sha256": c["capture_sha256"], "review_reference": "synthetic-golden", "reviewed_at": p["frozen_at"]}}
			policy, err := json.Marshal(p)
			if err != nil {
				t.Fatal(err)
			}
			m["policy"] = map[string]string{"path": "policy.json", "sha256": studySHA(policy)}
			m["candidates"] = []any{map[string]string{"path": "candidate.json", "sha256": studySHA(candidate)}}
			manifest, err := json.Marshal(m)
			if err != nil {
				t.Fatal(err)
			}
			for name, body := range map[string][]byte{"candidate.json": candidate, "policy.json": policy, "manifest.json": manifest} {
				if err := os.WriteFile(filepath.Join(filepath.Dir(path), name), body, 0600); err != nil {
					t.Fatal(err)
				}
			}
			var out bytes.Buffer
			if err := walletStudy([]string{"--manifest", path}, &out); err != nil {
				t.Fatal(err)
			}
			var report struct {
				Qualified, Unqualified, Unknown string
				Synthetic                       bool
			}
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatal(err)
			}
			if !report.Synthetic || report.Unknown != "0" {
				t.Fatalf("unexpected report %+v", report)
			}
			if negative && report.Unqualified != "1" || !negative && report.Qualified != "1" {
				t.Fatalf("consumer lost economic result %+v", report)
			}
		})
	}
}

type studyMemoryReader struct {
	files  map[string][]byte
	closed bool
	fail   string
}

func (r *studyMemoryReader) Read(name string) ([]byte, error) {
	if name == r.fail {
		return nil, errors.New("PRIVATE_PAYLOAD")
	}
	b, ok := r.files[name]
	if !ok {
		return nil, io.EOF
	}
	return b, nil
}
func (r *studyMemoryReader) Close() error { r.closed = true; return nil }

type studyBrokenWriter struct{ short bool }

func (w studyBrokenWriter) Write(b []byte) (int, error) {
	if w.short {
		return len(b) - 1, nil
	}
	return 0, errors.New("PRIVATE_PAYLOAD")
}

func TestWalletStudyCommandInputAndOutputFailures(t *testing.T) {
	_, files := studyTestInputs(t)
	for _, tc := range []struct {
		name, fail string
		mutate     func(map[string][]byte)
		writer     io.Writer
	}{
		{name: "read", fail: "candidate.json", writer: io.Discard},
		{name: "changed", mutate: func(m map[string][]byte) { m["candidate.json"] = append(m["candidate.json"], ' ') }, writer: io.Discard},
		{name: "malformed", mutate: func(m map[string][]byte) { m["manifest.json"] = []byte(`{"PRIVATE_PAYLOAD":true}`) }, writer: io.Discard},
		{name: "writer", writer: studyBrokenWriter{}}, {name: "short_writer", writer: studyBrokenWriter{short: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			copyFiles := map[string][]byte{}
			for k, v := range files {
				copyFiles[k] = append([]byte(nil), v...)
			}
			if tc.mutate != nil {
				tc.mutate(copyFiles)
			}
			r := &studyMemoryReader{files: copyFiles, fail: tc.fail}
			err := walletStudyWithOpener([]string{"--manifest", "explicit"}, tc.writer, func(string) (studyFileReader, string, error) { return r, "manifest.json", nil })
			if err == nil || strings.Contains(err.Error(), "PRIVATE_PAYLOAD") || !r.closed {
				t.Fatalf("boundary failed: %v closed=%v", err, r.closed)
			}
		})
	}
	for _, args := range [][]string{nil, {"--manifest"}, {"--unknown"}, {"--manifest", "x", "extra"}} {
		called := false
		err := walletStudyWithOpener(args, io.Discard, func(string) (studyFileReader, string, error) { called = true; return nil, "", io.EOF })
		if err == nil || called {
			t.Fatalf("invalid args reached opener: %q", args)
		}
	}
}

func TestWalletStudyBasenames(t *testing.T) {
	for _, name := range []string{"a.json", "Z9_-x", "a..json"} {
		if !validStudyBasename(name) {
			t.Fatal(name)
		}
	}
	for _, name := range []string{"", ".", "..", "../x", "/etc/passwd", "dir/x", "https:x", "-", "_x", "secret\n.json", strings.Repeat("a", 97)} {
		if validStudyBasename(name) {
			t.Fatal(name)
		}
	}
}

func TestWalletStudyFileSafety(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux reader")
	}
	manifest, _ := studyTestInputs(t)
	r, name, err := openStudyFiles(manifest)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if _, err = r.Read(name); err != nil {
		t.Fatal(err)
	}
	root := filepath.Dir(manifest)
	if err = os.Symlink("manifest.json", filepath.Join(root, "link.json")); err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(filepath.Join(root, "directory"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"link.json", "directory", "../manifest.json", "/etc/passwd"} {
		if _, err = r.Read(name); err == nil {
			t.Fatalf("accepted %q", name)
		}
	}
	large, err := os.Create(filepath.Join(root, "large.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = large.Truncate(studyMaxFileBytes + 1); err != nil {
		t.Fatal(err)
	}
	large.Close()
	if _, err = r.Read("large.json"); err == nil {
		t.Fatal("oversize accepted")
	}
	// Swapping the directory path does not redirect a previously pinned fd.
	oldRoot := root + "-moved"
	if err = os.Rename(root, oldRoot); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(root); os.Rename(oldRoot, root) })
	if err = os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(root, "manifest.json"), []byte("replaced"), 0600); err != nil {
		t.Fatal(err)
	}
	b, err := r.Read("manifest.json")
	if err != nil || string(b) == "replaced" {
		t.Fatal("pinned root redirected", err)
	}
	if err = r.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = r.Read("manifest.json"); err == nil {
		t.Fatal("read after close")
	}
}

func TestWalletStudyProcessHelper(t *testing.T) {
	if os.Getenv("NERAU_WALLET_STUDY_TEST_HELPER") != "1" {
		return
	}
	os.Args = []string{"nerau", "wallet-study", "--manifest", os.Getenv("NERAU_WALLET_STUDY_TEST_MANIFEST")}
	if err := run(); err != nil {
		os.Exit(3)
	}
	os.Exit(0)
}

func studySubprocess(t *testing.T, path string) ([]byte, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestWalletStudyProcessHelper$")
	cmd.Env = []string{"PATH=/usr/bin:/bin", "NERAU_WALLET_STUDY_TEST_HELPER=1", "NERAU_WALLET_STUDY_TEST_MANIFEST=" + path,
		"TRADE_ENABLED=invalid_synthetic_setting", "POSTGRES_ENABLED=invalid_synthetic_setting", "USE_MOCK_SOURCES=invalid_synthetic_setting",
		"REDIS_ADDR=127.0.0.1:1", "SOLANA_RPC_URL=http://127.0.0.1:1"}
	cmd.Dir = filepath.Dir(path)
	b, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatal("wallet-study subprocess hung")
	}
	return b, err
}

func TestWalletStudyDispatchProcessIsolation(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux reader")
	}
	path, _ := studyTestInputs(t)
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), ".env"), []byte("malformed synthetic config =\""), 0600); err != nil {
		t.Fatal(err)
	}
	b, err := studySubprocess(t, path)
	if err != nil || !bytes.Contains(b, []byte(`"unknown": "1"`)) || !bytes.Contains(b, []byte(`"activation_eligible": false`)) {
		t.Fatalf("early dispatch failed: %v %s", err, b)
	}
}

func TestWalletStudyFIFORefusedWithoutHang(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux reader")
	}
	mkfifo, err := exec.LookPath("mkfifo")
	if err != nil {
		t.Skip("mkfifo unavailable")
	}
	path := filepath.Join(t.TempDir(), "fifo.json")
	if err = exec.Command(mkfifo, path).Run(); err != nil {
		t.Fatal(err)
	}
	if _, err = studySubprocess(t, path); err == nil {
		t.Fatal("FIFO manifest accepted")
	}
}
