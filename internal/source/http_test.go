package source

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"nerau/internal/config"
	"nerau/internal/model"
)

func TestHTTPSecurityMapsDevHoldShare(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{
			"creator":"DevWallet",
			"creatorBalance":2500000,
			"token":{"mintAuthority":null,"freezeAuthority":null,"supply":50000000},
			"markets":[{"lp":{"lpLockedPct":100}}]
		}`))
	}))
	defer srv.Close()

	sec := &HTTPSecurity{
		api: NewAPIClient(time.Second),
		cfg: &config.Config{APIs: config.APIs{RugCheck: srv.URL}},
	}
	report, err := sec.Check(context.Background(), "mint", model.ChainSolana)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if report.DevHoldPct == nil || *report.DevHoldPct != 5 {
		t.Fatalf("DevHoldPct = %v, want 5", report.DevHoldPct)
	}
}

func TestHTTPSecurityMissingAuthorityFieldsFailClosed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"token":{"supply":100}}`))
	}))
	defer srv.Close()

	sec := &HTTPSecurity{
		api: NewAPIClient(time.Second),
		cfg: &config.Config{APIs: config.APIs{RugCheck: srv.URL}},
	}
	report, err := sec.Check(context.Background(), "mint", model.ChainSolana)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if report.MintRevoked || report.FreezeRevoked {
		t.Fatalf("revoked = %v/%v, want false when the provider omitted the fields", report.MintRevoked, report.FreezeRevoked)
	}
}

func TestHTTPBubbleRejectsEmptyHolderData(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"nodes":[],"clusters":[]}`))
	}))
	defer srv.Close()

	bubble := &HTTPBubble{api: NewAPIClient(time.Second), cfg: &config.Config{}}
	if _, err := bubble.Analyze(context.Background(), "mint", model.ChainSolana); err == nil {
		t.Fatal("Analyze accepted an empty holder map; concentration gates would pass blind")
	}
}

func TestHTTPSecurityLeavesDevHoldUnknownWithoutSupply(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"creator":"DevWallet","creatorBalance":25,"token":{"supply":0}}`))
	}))
	defer srv.Close()

	sec := &HTTPSecurity{
		api: NewAPIClient(time.Second),
		cfg: &config.Config{APIs: config.APIs{RugCheck: srv.URL}},
	}
	report, err := sec.Check(context.Background(), "mint", model.ChainSolana)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if report.DevHoldPct != nil {
		t.Fatalf("DevHoldPct = %v, want nil so the gate fails closed", *report.DevHoldPct)
	}
}
