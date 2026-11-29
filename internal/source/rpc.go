package source

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/gagliardetto/solana-go"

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
	JSONRPC string `json:"jsonrpc"`
	ID      *int   `json:"id"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
	Result struct {
		Context struct {
			Slot uint64 `json:"slot"`
		} `json:"context"`
		Value *struct {
			Owner string `json:"owner"`
			Data  struct {
				Program string `json:"program"`
				Parsed  struct {
					Type string `json:"type"`
					Info struct {
						MintAuthority   json.RawMessage `json:"mintAuthority"`
						FreezeAuthority json.RawMessage `json:"freezeAuthority"`
						Supply          *string         `json:"supply"`
						Decimals        *int            `json:"decimals"`
						Initialized     *bool           `json:"isInitialized"`
					} `json:"info"`
				} `json:"parsed"`
			} `json:"data"`
		} `json:"value"`
	} `json:"result"`
}

// Authorities implements MintAuthoritySource.
func (s *RPCMintSecurity) Authorities(ctx context.Context, mint string) (bool, bool, error) {
	response, err := s.readMint(ctx, mint)
	if err != nil {
		return false, false, err
	}
	account := response.Result.Value
	mintRevoked, err := rpcAuthorityRevoked(account.Data.Parsed.Info.MintAuthority)
	if err != nil {
		return false, false, fmt.Errorf("%w: malformed mint authority", model.ErrUnavailable)
	}
	freezeRevoked, err := rpcAuthorityRevoked(account.Data.Parsed.Info.FreezeAuthority)
	if err != nil {
		return false, false, fmt.Errorf("%w: malformed freeze authority", model.ErrUnavailable)
	}
	return mintRevoked, freezeRevoked, nil
}

func (s *RPCMintSecurity) readMint(ctx context.Context, mint string) (*accountInfoResponse, error) {
	if s == nil || s.api == nil || s.api.HTTP == nil || strings.TrimSpace(s.endpoint) == "" {
		return nil, fmt.Errorf("%w: solana RPC security source is not configured", model.ErrUnavailable)
	}
	u, err := url.Parse(s.endpoint)
	if err != nil || u.Hostname() == "" || !secureRPCURL(u) {
		return nil, fmt.Errorf("%w: solana RPC endpoint must use HTTPS (or loopback HTTP)", model.ErrUnavailable)
	}
	if _, err := solana.PublicKeyFromBase58(mint); err != nil {
		return nil, fmt.Errorf("%w: mint address is invalid", model.ErrUnavailable)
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
		return nil, fmt.Errorf("solana RPC mint lookup: %w", err)
	}
	if response.JSONRPC != "2.0" || response.ID == nil || *response.ID != 1 {
		return nil, fmt.Errorf("%w: malformed RPC envelope", model.ErrUnavailable)
	}
	if response.Error != nil {
		return nil, fmt.Errorf("%w: solana RPC getAccountInfo failed (code %d)", model.ErrUnavailable, response.Error.Code)
	}
	if response.Result.Value == nil {
		return nil, fmt.Errorf("%w: solana RPC returned no mint account", model.ErrUnavailable)
	}
	account := response.Result.Value
	switch account.Owner {
	case splTokenProgramID, splToken2022ProgramID:
	default:
		return nil, fmt.Errorf("%w: unsupported SPL Token owner", model.ErrUnavailable)
	}
	if account.Data.Parsed.Type != "mint" {
		return nil, fmt.Errorf("%w: account is not a parsed SPL Token mint", model.ErrUnavailable)
	}
	if account.Data.Parsed.Info.Initialized == nil || !*account.Data.Parsed.Info.Initialized {
		return nil, fmt.Errorf("%w: mint initialization unavailable", model.ErrUnavailable)
	}
	return &response, nil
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
	if _, err := solana.PublicKeyFromBase58(authority); err != nil {
		return false, fmt.Errorf("authority address is invalid")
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
	if chain != model.ChainSolana {
		return nil, fmt.Errorf("Solana is the only supported chain")
	}
	if s == nil || s.Report == nil || s.Authorities == nil {
		return nil, fmt.Errorf("composite security source is not configured")
	}
	report, reportErr := s.Report.Check(ctx, token, chain)
	if report == nil {
		report = &model.SecurityReport{}
		reportErr = errors.Join(reportErr, fmt.Errorf("%w: contract-risk source returned no report", model.ErrUnavailable))
	}
	mintRevoked, freezeRevoked, err := s.Authorities.Authorities(ctx, token)
	if err != nil {
		report.MintRevoked = nil
		report.FreezeRevoked = nil
		return report, errors.Join(reportErr, err)
	}
	report.MintRevoked = model.Ptr(mintRevoked)
	report.FreezeRevoked = model.Ptr(freezeRevoked)
	return report, reportErr
}
