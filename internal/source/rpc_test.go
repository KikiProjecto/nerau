package source

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"nerau/internal/config"
	"nerau/internal/model"
)

const testMint = "So11111111111111111111111111111111111111112"

func mintInfo() map[string]any {
	return map[string]any{"mintAuthority": nil, "freezeAuthority": nil, "isInitialized": true, "supply": "1200", "decimals": 6}
}
func mintEnvelope(info map[string]any, program string) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "id": 1, "result": map[string]any{"context": map[string]any{"slot": 100}, "value": map[string]any{"owner": program, "data": map[string]any{"program": "spl-token", "parsed": map[string]any{"type": "mint", "info": info}}}}}
}

func TestRPCAuthoritiesAndRequestContract(t *testing.T) {
	for _, program := range []string{splTokenProgramID, splToken2022ProgramID} {
		t.Run(program, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" {
					t.Error("wrong request headers")
				}
				var req accountInfoRequest
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Error(err)
				}
				if req.Method != "getAccountInfo" || len(req.Params) != 2 || req.Params[0] != testMint {
					t.Errorf("request=%+v", req)
				}
				opts, ok := req.Params[1].(map[string]any)
				if !ok || opts["encoding"] != "jsonParsed" || opts["commitment"] != "confirmed" {
					t.Error("unconfirmed/unparsed request")
				}
				info := mintInfo()
				info["freezeAuthority"] = splTokenProgramID
				json.NewEncoder(w).Encode(mintEnvelope(info, program))
			}))
			defer srv.Close()
			s := &RPCMintSecurity{api: NewAPIClient(time.Second), endpoint: srv.URL}
			mint, freeze, err := s.Authorities(context.Background(), testMint)
			if err != nil || !mint || freeze {
				t.Fatalf("got %v/%v error=%v", mint, freeze, err)
			}
		})
	}
}

func TestRPCMalformedAndMissingDataFailsClosed(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(map[string]any, map[string]any)
	}{
		{"missing freeze", func(i, e map[string]any) { delete(i, "freezeAuthority") }},
		{"empty authority", func(i, e map[string]any) { i["mintAuthority"] = "" }},
		{"whitespace authority", func(i, e map[string]any) { i["mintAuthority"] = "   " }},
		{"invalid address", func(i, e map[string]any) { i["mintAuthority"] = "fake" }},
		{"wrong type", func(i, e map[string]any) { i["mintAuthority"] = 1 }},
		{"uninitialized", func(i, e map[string]any) { i["isInitialized"] = false }},
		{"unknown init", func(i, e map[string]any) { delete(i, "isInitialized") }},
		{"wrong id", func(i, e map[string]any) { e["id"] = 2 }},
		{"missing id", func(i, e map[string]any) { delete(e, "id") }},
		{"wrong version", func(i, e map[string]any) { e["jsonrpc"] = "1.0" }},
		{"missing value", func(i, e map[string]any) { e["result"] = map[string]any{"value": nil} }},
		{"rpc error", func(i, e map[string]any) {
			e["error"] = map[string]any{"code": -32000, "message": "untrusted provider text"}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				i := mintInfo()
				e := mintEnvelope(i, splTokenProgramID)
				tc.mutate(i, e)
				json.NewEncoder(w).Encode(e)
			}))
			defer srv.Close()
			s := &RPCMintSecurity{api: NewAPIClient(time.Second), endpoint: srv.URL}
			if _, _, err := s.Authorities(context.Background(), testMint); err == nil {
				t.Fatal("unsafe response accepted")
			}
		})
	}
	for _, program := range []string{"unknown", "11111111111111111111111111111111"} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(mintEnvelope(mintInfo(), program))
		}))
		s := &RPCMintSecurity{api: NewAPIClient(time.Second), endpoint: srv.URL}
		if _, _, err := s.Authorities(context.Background(), testMint); err == nil {
			t.Fatal("unsupported owner accepted")
		}
		srv.Close()
	}
}

func TestRPCRequiresSecureEndpoint(t *testing.T) {
	for _, endpoint := range []string{"http://rpc.example.invalid", "file:///tmp/rpc", "not a URL"} {
		s := &RPCMintSecurity{api: NewAPIClient(time.Second), endpoint: endpoint}
		if _, _, err := s.Authorities(context.Background(), testMint); err == nil {
			t.Fatal("unsafe URL accepted")
		}
	}
}

type securityReportStub struct {
	report *model.SecurityReport
	err    error
}

func (s securityReportStub) Check(context.Context, string, model.Chain) (*model.SecurityReport, error) {
	if s.report == nil {
		return nil, s.err
	}
	r := *s.report
	return &r, s.err
}

type mintAuthoritiesStub struct {
	mintRevoked, freezeRevoked bool
	err                        error
}

func (s mintAuthoritiesStub) Authorities(context.Context, string) (bool, bool, error) {
	return s.mintRevoked, s.freezeRevoked, s.err
}

func TestCompositeUsesChainAndPreservesOtherFields(t *testing.T) {
	combined := &CompositeSecurity{Report: securityReportStub{report: &model.SecurityReport{MintRevoked: model.Ptr(false), FreezeRevoked: model.Ptr(false), DevHoldPct: model.Ptr(2.0)}}, Authorities: mintAuthoritiesStub{mintRevoked: true, freezeRevoked: true}}
	r, err := combined.Check(context.Background(), testMint, model.ChainSolana)
	if err != nil || r.MintRevoked == nil || !*r.MintRevoked || r.FreezeRevoked == nil || !*r.FreezeRevoked || *r.DevHoldPct != 2 {
		t.Fatalf("report=%+v err=%v", r, err)
	}
	combined.Authorities = mintAuthoritiesStub{err: context.DeadlineExceeded}
	r, err = combined.Check(context.Background(), testMint, model.ChainSolana)
	if !errors.Is(err, context.DeadlineExceeded) || r.MintRevoked != nil || r.FreezeRevoked != nil {
		t.Fatal("RPC failure fell back to third-party authority verdict")
	}
}

func TestLiveSourcesUseOnlyKeylessAdapters(t *testing.T) {
	cfg := &config.Config{Solana: config.Solana{RPCURL: "https://rpc.example.invalid"}}
	set := New(cfg, NewAPIClient(time.Second))
	if _, ok := set.Security.(*CompositeSecurity); !ok {
		t.Fatalf("security=%T", set.Security)
	}
	if _, ok := set.Bubble.(*RPCBubble); !ok {
		t.Fatalf("holders=%T", set.Bubble)
	}
	if _, ok := set.Virality.(*FreeVirality); !ok {
		t.Fatalf("virality=%T", set.Virality)
	}
}
