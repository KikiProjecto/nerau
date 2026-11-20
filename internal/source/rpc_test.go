package source

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"nerau/internal/config"
	"nerau/internal/model"
)

func TestRPCMintSecurityReadsAuthoritiesFromLegacyTokenProgram(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want POST", r.Method)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", got)
		}
		var request accountInfoRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if request.Method != "getAccountInfo" || len(request.Params) != 2 {
			t.Errorf("request = %+v, want getAccountInfo with params", request)
		}
		options, ok := request.Params[1].(map[string]any)
		if !ok || options["encoding"] != "jsonParsed" || options["commitment"] != "confirmed" {
			t.Errorf("options = %#v, want jsonParsed/confirmed", request.Params[1])
		}
		_, _ = w.Write([]byte(`{
			"jsonrpc":"2.0","id":1,
			"result":{"value":{"owner":"` + splTokenProgramID + `","data":{"program":"spl-token","parsed":{"type":"mint","info":{"mintAuthority":null,"freezeAuthority":"FreezeAuthority111111111111111111111111111"}}}}}
		}`))
	}))
	defer server.Close()

	source := &RPCMintSecurity{api: NewAPIClient(time.Second), endpoint: server.URL}
	mintRevoked, freezeRevoked, err := source.Authorities(context.Background(), "Mint111111111111111111111111111111111111111")
	if err != nil {
		t.Fatalf("Authorities: %v", err)
	}
	if !mintRevoked || freezeRevoked {
		t.Fatalf("authorities revoked = %v/%v, want true/false", mintRevoked, freezeRevoked)
	}
}

func TestRPCMintSecurityAcceptsToken2022AndRejectsMissingFields(t *testing.T) {
	cases := []struct {
		name       string
		owner      string
		info       string
		wantMint   bool
		wantFreeze bool
		wantErr    bool
	}{
		{
			name:       "token 2022 revoked authorities",
			owner:      splToken2022ProgramID,
			info:       `"mintAuthority":"Authority111111111111111111111111111111111","freezeAuthority":null`,
			wantMint:   false,
			wantFreeze: true,
		},
		{
			name:    "missing freeze authority field",
			owner:   splTokenProgramID,
			info:    `"mintAuthority":null`,
			wantErr: true,
		},
		{
			name:    "unsupported owner",
			owner:   "UnknownProgram111111111111111111111111111111",
			info:    `"mintAuthority":null,"freezeAuthority":null`,
			wantErr: true,
		},
		{
			name:    "empty authority string",
			owner:   splTokenProgramID,
			info:    `"mintAuthority":"","freezeAuthority":null`,
			wantErr: true,
		},
		{
			name:    "malformed authority type",
			owner:   splTokenProgramID,
			info:    `"mintAuthority":0,"freezeAuthority":null`,
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"result":{"value":{"owner":"` + tc.owner + `","data":{"program":"spl-token-2022","parsed":{"type":"mint","info":{` + tc.info + `}}}}}}`))
			}))
			defer server.Close()

			source := &RPCMintSecurity{api: NewAPIClient(time.Second), endpoint: server.URL}
			mintRevoked, freezeRevoked, err := source.Authorities(context.Background(), "Mint111111111111111111111111111111111111111")
			if (err != nil) != tc.wantErr {
				t.Fatalf("Authorities error = %v, wantErr %v", err, tc.wantErr)
			}
			if err == nil && (mintRevoked != tc.wantMint || freezeRevoked != tc.wantFreeze) {
				t.Fatalf("authorities revoked = %v/%v, want %v/%v", mintRevoked, freezeRevoked, tc.wantMint, tc.wantFreeze)
			}
		})
	}
}

func TestRPCMintSecurityRejectsTrailingResponseData(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"result":{"value":{"owner":"` + splTokenProgramID + `","data":{"program":"spl-token","parsed":{"type":"mint","info":{"mintAuthority":null,"freezeAuthority":null}}}}}} trailing`))
	}))
	defer server.Close()

	source := &RPCMintSecurity{api: NewAPIClient(time.Second), endpoint: server.URL}
	if _, _, err := source.Authorities(context.Background(), "mint"); err == nil {
		t.Fatal("Authorities accepted trailing response data")
	}
}

func TestRPCMintSecurityRequiresSecureEndpoint(t *testing.T) {
	for _, endpoint := range []string{
		"http://rpc.example.invalid",
		"file:///tmp/rpc",
		"not a URL",
	} {
		t.Run(endpoint, func(t *testing.T) {
			source := &RPCMintSecurity{api: NewAPIClient(time.Second), endpoint: endpoint}
			if _, _, err := source.Authorities(context.Background(), "mint"); err == nil {
				t.Fatal("Authorities accepted a non-HTTPS RPC endpoint")
			}
		})
	}
}

type securityReportStub struct{ report *model.SecurityReport }

func (s securityReportStub) Check(context.Context, string, model.Chain) (*model.SecurityReport, error) {
	copy := *s.report
	return &copy, nil
}

type mintAuthoritiesStub struct {
	mintRevoked   bool
	freezeRevoked bool
	err           error
}

func (s mintAuthoritiesStub) Authorities(context.Context, string) (bool, bool, error) {
	return s.mintRevoked, s.freezeRevoked, s.err
}

func TestCompositeSecurityUsesChainAuthorities(t *testing.T) {
	devHold := 2.0
	report := &model.SecurityReport{
		MintRevoked:   false, // deliberately conflicts with the chain result
		FreezeRevoked: false,
		BuyTaxPct:     1,
		SellTaxPct:    1,
		LPLockedPct:   95,
		DevHoldPct:    &devHold,
	}
	combined := &CompositeSecurity{
		Report:      securityReportStub{report: report},
		Authorities: mintAuthoritiesStub{mintRevoked: true, freezeRevoked: true},
	}
	got, err := combined.Check(context.Background(), "mint", model.ChainSolana)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !got.MintRevoked || !got.FreezeRevoked {
		t.Fatalf("chain authority state = %v/%v, want true/true", got.MintRevoked, got.FreezeRevoked)
	}
	if got.BuyTaxPct != 1 || got.SellTaxPct != 1 || got.LPLockedPct != 95 || got.DevHoldPct == nil || *got.DevHoldPct != 2 {
		t.Fatalf("non-authority report fields changed: %+v", got)
	}
}

func TestCompositeSecurityFailsClosedWhenRPCUnavailable(t *testing.T) {
	combined := &CompositeSecurity{
		Report:      securityReportStub{report: &model.SecurityReport{MintRevoked: true, FreezeRevoked: true}},
		Authorities: mintAuthoritiesStub{err: context.DeadlineExceeded},
	}
	if _, err := combined.Check(context.Background(), "mint", model.ChainSolana); err == nil {
		t.Fatal("Check succeeded without the required chain authority read")
	}
}

func TestNewUsesRPCMintAuthorityForLiveSources(t *testing.T) {
	cfg := &config.Config{
		Solana: config.Solana{RPCURL: "https://rpc.example.invalid"},
		APIs:   config.APIs{UseMocks: false},
	}
	set := New(cfg, NewAPIClient(time.Second))
	if _, ok := set.Security.(*CompositeSecurity); !ok {
		t.Fatalf("live security source type = %T, want *CompositeSecurity", set.Security)
	}
}
