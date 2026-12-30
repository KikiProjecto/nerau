package source

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"nerau/internal/config"
	"nerau/internal/model"
)

// HTTPSecurity reads RugCheck's public report without a key or paid refresh.
// Absence of a risk label is not evidence of zero tax or sellability.
type HTTPSecurity struct {
	api *APIClient
	cfg *config.Config
}

func (h *HTTPSecurity) Check(ctx context.Context, token string, chain model.Chain) (*model.SecurityReport, error) {
	if chain != model.ChainSolana {
		return nil, fmt.Errorf("Solana is the only supported chain")
	}
	var body struct {
		Mint  json.RawMessage `json:"mint"`
		Token struct {
			MintAuthority   json.RawMessage `json:"mintAuthority"`
			FreezeAuthority json.RawMessage `json:"freezeAuthority"`
			Supply          *float64        `json:"supply"`
		} `json:"token"`
		Creator        string   `json:"creator"`
		CreatorBalance *float64 `json:"creatorBalance"`
		Risks          []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"risks"`
		Markets []struct {
			LP *struct {
				Locked *float64 `json:"lpLockedPct"`
			} `json:"lp"`
		} `json:"markets"`
	}
	endpoint := strings.TrimRight(h.cfg.APIs.RugCheck, "/") + "/v1/tokens/" + url.PathEscape(token) + "/report"
	if err := h.api.getJSON(ctx, endpoint, nil, &body); err != nil {
		return nil, fmt.Errorf("rugcheck: %w", err)
	}
	// RugCheck does not always echo the requested mint, so an absent echo
	// leaves identity unproven. If it does provide one, never apply report
	// fields to a different token.
	if body.Mint != nil {
		var responseMint string
		if err := json.Unmarshal(body.Mint, &responseMint); err != nil || responseMint == "" {
			return nil, fmt.Errorf("%w: RugCheck report mint is invalid", model.ErrUnavailable)
		}
		if responseMint != token {
			return nil, fmt.Errorf("%w: RugCheck report mint does not match requested mint", model.ErrUnavailable)
		}
	}
	r := &model.SecurityReport{}
	// Preserve adverse findings for the escape monitor. Missing warnings never
	// turn into honeypot=false; free-form text can only add a risk here.
	for _, risk := range body.Risks {
		if strings.Contains(strings.ToLower(risk.Name+" "+risk.Description), "honeypot") {
			r.Honeypot = model.Ptr(true)
		}
	}
	if revoked, err := rpcAuthorityRevoked(body.Token.MintAuthority); err == nil {
		r.MintRevoked = model.Ptr(revoked)
	}
	if revoked, err := rpcAuthorityRevoked(body.Token.FreezeAuthority); err == nil {
		r.FreezeRevoked = model.Ptr(revoked)
	}
	if body.Creator != "" && body.Token.Supply != nil && model.Finite(*body.Token.Supply) && *body.Token.Supply > 0 && body.CreatorBalance != nil && model.Finite(*body.CreatorBalance) && *body.CreatorBalance >= 0 && *body.CreatorBalance <= *body.Token.Supply {
		r.DevHoldPct = model.Ptr(*body.CreatorBalance / *body.Token.Supply * 100)
	}
	// Retain the worst observed market, never the best LP lock as a token-wide
	// guarantee. Missing lock information in any reported market is unknown.
	for _, m := range body.Markets {
		if m.LP == nil || model.Percent("LP locked", m.LP.Locked) != nil {
			r.LPLockedPct = nil
			break
		}
		if r.LPLockedPct == nil || *m.LP.Locked < *r.LPLockedPct {
			r.LPLockedPct = model.Ptr(*m.LP.Locked)
		}
	}
	// RugCheck's public report schema does not provide explicit buy/sell tax or
	// a verified honeypot=false. Those required fields remain unavailable.
	return r, nil
}
