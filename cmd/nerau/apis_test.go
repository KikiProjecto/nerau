package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nerau/internal/apicatalog"
)

func TestAPIsListAndRequestDoNotNeedRuntimeConfiguration(t *testing.T) {
	const mint = "So11111111111111111111111111111111111111112"
	const marker = "must-not-be-read-or-printed"
	for _, key := range []string{"BIRDEYE_API_KEY", "GMGN_API_KEY", "BUBBLEMAPS_API_KEY", "NANSEN_API_KEY", "DEXTOOLS_API_KEY"} {
		t.Setenv(key, marker)
	}
	for _, args := range [][]string{
		{"list"},
		{"request", "--provider", "dexscreener", "--mint", mint},
		{"request", "--provider", "birdeye", "--mint", mint},
		{"request", "--provider", "bubblemaps-metrics", "--mint", mint},
		{"request", "--provider", "nansen", "--mint", mint},
		{"request", "--provider", "dextools", "--mint", mint, "--chain-id", "fixture-chain"},
		{"request", "--provider", "gmgn", "--mint", mint, "--client-id", "00000000-0000-4000-8000-000000000001"},
	} {
		var out bytes.Buffer
		if err := apis(args, &out); err != nil {
			t.Fatalf("args=%v err=%v", args, err)
		}
		if strings.Contains(out.String(), marker) || !strings.Contains(out.String(), `"network_used": false`) {
			t.Fatalf("unsafe output for %v", args)
		}
	}
}

func TestAPIsRequestRejectsInvalidMintBeforeOutput(t *testing.T) {
	for _, provider := range []string{"bubblemaps-metrics", "nansen"} {
		var out bytes.Buffer
		err := apis([]string{"request", "--provider", provider, "--mint", "not-a-mint"}, &out)
		if err == nil || out.Len() != 0 {
			t.Fatalf("%s invalid mint: output=%s err=%v", provider, &out, err)
		}
	}
}

func TestAPIsCheckUsesOnlyBoundedSavedFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "response.json")
	body := `{"code":0,"data":{"address":"So11111111111111111111111111111111111111112","price":{"price":"1.25"}}}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := apis([]string{"check", "--provider", "gmgn", "--mint", "So11111111111111111111111111111111111111112", "--file", path}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"accepted": true`) || !strings.Contains(out.String(), `"identity": "verified"`) {
		t.Fatalf("unexpected check output: %s", out.String())
	}
}

func TestAPIsCheckRejectsWrongIdentityAndBounds(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "response.json")
	if err := os.WriteFile(path, []byte(`{"code":0,"data":{"address":"other","price":{"price":"1.25"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	err := apis([]string{"check", "--provider", "gmgn", "--mint", "So11111111111111111111111111111111111111112", "--file", path}, &out)
	if err == nil || !strings.Contains(out.String(), `"identity": "mismatch"`) {
		t.Fatalf("wrong identity not rejected: output=%s err=%v", out.String(), err)
	}
	if err := os.WriteFile(path, make([]byte, apicatalog.MaxResponseBytes+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := apis([]string{"check", "--provider", "gmgn", "--mint", "So11111111111111111111111111111111111111112", "--file", path}, &out); err == nil {
		t.Fatal("oversized file was accepted")
	}
}

func TestAPIsDEXToolsRequestRequiresChainID(t *testing.T) {
	args := []string{"request", "--provider", "dextools", "--mint", "So11111111111111111111111111111111111111112"}
	var out bytes.Buffer
	if err := apis(args, &out); err == nil || out.Len() != 0 {
		t.Fatalf("request without chain ID: output=%s err=%v", &out, err)
	}
	if err := apis(append(args, "--chain-id", "fixture-chain"), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "/v3/tokens/fixture-chain/") {
		t.Fatalf("request did not use the caller's chain ID: %s", &out)
	}
}

func TestAPIsDEXToolsCheckReportsAddressMatchOnly(t *testing.T) {
	const mint = "So11111111111111111111111111111111111111112"
	path := filepath.Join(t.TempDir(), "response.json")
	if err := os.WriteFile(path, []byte(`{"address":"`+mint+`"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"check", "--provider", "dextools", "--mint", mint, "--file", path}
	var out bytes.Buffer
	if err := apis(args, &out); err == nil || out.Len() != 0 {
		t.Fatalf("check without chain ID: output=%s err=%v", &out, err)
	}
	if err := apis(append(args, "--chain-id", "fixture-chain"), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"accepted": true`) || !strings.Contains(out.String(), `"identity": "address_match"`) {
		t.Fatalf("unexpected check output: %s", &out)
	}
}
