package source

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"strings"

	"nerau/internal/model"
)

const (
	splTokenProgramID     = "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"
	splToken2022ProgramID = "TokenzQdBNbLqP5VEhdkAS6EPFLC1PHnBqCXEpPxuEb"
)

// MintAuthoritySource reads mint and freeze authority state from the chain.
// These values are safety-critical and must not be inferred from token metadata.
type MintAuthoritySource interface {
	Authorities(ctx context.Context, mint string) (mintRevoked, freezeRevoked bool, err error)
}

// RPCMintSecurity reads a mint account through Solana's public JSON-RPC API.
// It requires no provider API key and accepts only parsed SPL Token mint
// accounts owned by the legacy Token or Token-2022 programs.
type RPCMintSecurity struct {
	api      *APIClient
	endpoint string
}

type accountInfoRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	Params  []any  `json:"params"`
}

type accountInfoResponse struct {
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
	Result struct {
		Value *struct {
			Owner string `json:"owner"`
			Data  struct {
				Program string `json:"program"`
				Parsed  struct {
					Type string `json:"type"`
					Info struct {
						MintAuthority   json.RawMessage `json:"mintAuthority"`
						FreezeAuthority json.RawMessage `json:"freezeAuthority"`
					} `json:"info"`
				} `json:"parsed"`
			} `json:"data"`
		} `json:"value"`
	} `json:"result"`
}

// Authorities implements MintAuthoritySource.
func (s *RPCMintSecurity) Authorities(ctx context.Context, mint string) (bool, bool, error) {
	if s == nil || s.api == nil || s.api.HTTP == nil || strings.TrimSpace(s.endpoint) == "" {
		return false, false, fmt.Errorf("solana RPC security source is not configured")
	}
	u, err := url.Parse(s.endpoint)
	if err != nil || u.Hostname() == "" || !secureRPCURL(u) {
		return false, false, fmt.Errorf("solana RPC security endpoint must use HTTPS (or loopback HTTP for local testing)")
	}
	if strings.TrimSpace(mint) == "" {
		return false, false, fmt.Errorf("mint address is empty")
	}

	request := accountInfoRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "getAccountInfo",
		Params: []any{mint, map[string]string{
			"encoding":   "jsonParsed",
			"commitment": "confirmed",
		}},
	}
	var response accountInfoResponse
	if err := s.api.postJSON(ctx, s.endpoint, nil, request, &response); err != nil {
		return false, false, fmt.Errorf("solana RPC mint lookup: %w", err)
	}
	if response.Error != nil {
		return false, false, fmt.Errorf("solana RPC getAccountInfo failed (code %d)", response.Error.Code)
	}
	if response.Result.Value == nil {
		return false, false, fmt.Errorf("solana RPC returned no mint account")
	}
	account := response.Result.Value
	switch account.Owner {
	case splTokenProgramID, splToken2022ProgramID:
	default:
		return false, false, fmt.Errorf("account is not owned by a supported SPL Token program")
	}
	if account.Data.Parsed.Type != "mint" {
		return false, false, fmt.Errorf("account is not a parsed SPL Token mint")
	}
	if len(account.Data.Parsed.Info.MintAuthority) == 0 || len(account.Data.Parsed.Info.FreezeAuthority) == 0 {
		return false, false, fmt.Errorf("solana RPC omitted a required mint authority field")
	}

	mintRevoked, err := rpcAuthorityRevoked(account.Data.Parsed.Info.MintAuthority)
	if err != nil {
		return false, false, fmt.Errorf("solana RPC returned malformed mint authority")
	}
	freezeRevoked, err := rpcAuthorityRevoked(account.Data.Parsed.Info.FreezeAuthority)
	if err != nil {
		return false, false, fmt.Errorf("solana RPC returned malformed freeze authority")
	}
	return mintRevoked, freezeRevoked, nil
}

func rpcAuthorityRevoked(raw json.RawMessage) (bool, error) {
	if len(raw) == 0 {
		return false, fmt.Errorf("authority field is missing")
	}
	if strings.TrimSpace(string(raw)) == "null" {
		return true, nil
	}
	var authority string
	if err := json.Unmarshal(raw, &authority); err != nil {
		return false, err
	}
	if authority == "" {
		return false, fmt.Errorf("authority string is empty")
	}
	return false, nil
}

func secureRPCURL(u *url.URL) bool {
	if u.Scheme == "https" {
		return true
	}
	if u.Scheme != "http" {
		return false
	}
	if strings.EqualFold(u.Hostname(), "localhost") {
		return true
	}
	ip := net.ParseIP(u.Hostname())
	return ip != nil && ip.IsLoopback()
}

// CompositeSecurity combines contract-risk enrichment with direct on-chain
// authority reads. The chain is authoritative for mint and freeze authority;
// all remaining RugCheck fields retain their existing fail-closed behavior.
type CompositeSecurity struct {
	Report      SecuritySource
	Authorities MintAuthoritySource
}

// Check implements SecuritySource.
func (s *CompositeSecurity) Check(ctx context.Context, token string, chain model.Chain) (*model.SecurityReport, error) {
	if s == nil || s.Report == nil || s.Authorities == nil {
		return nil, fmt.Errorf("composite security source is not configured")
	}
	report, err := s.Report.Check(ctx, token, chain)
	if err != nil {
		return nil, err
	}
	if report == nil {
		return nil, fmt.Errorf("contract-risk source returned no report")
	}
	mintRevoked, freezeRevoked, err := s.Authorities.Authorities(ctx, token)
	if err != nil {
		return nil, err
	}
	report.MintRevoked = mintRevoked
	report.FreezeRevoked = freezeRevoked
	return report, nil
}
