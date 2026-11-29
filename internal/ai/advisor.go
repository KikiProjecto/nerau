// Package ai provides explanations after deterministic approval. It cannot
// access wallets, settings, transaction builders or the position monitor.
package ai

import (
	"context"
	"fmt"
	"time"

	"nerau/internal/model"
)

type Advisor interface {
	Explain(context.Context, Candidate) (*model.Advice, error)
}

// Candidate owns copies of numeric evidence, not pointers into a live signal.
// Provider descriptions, token metadata and arbitrary reason strings stay out.
type Candidate struct {
	Token   string             `json:"token"`
	Chain   model.Chain        `json:"chain"`
	Score   int                `json:"deterministic_score"`
	Metrics map[string]float64 `json:"metrics"`
	Flags   map[string]bool    `json:"flags"`
}

func FromApproved(s *model.Signal) (Candidate, error) {
	if s == nil || !s.Approved || s.Chain != model.ChainSolana || s.Score < 0 || s.Score > 100 {
		return Candidate{}, fmt.Errorf("advisor requires an approved Solana candidate")
	}
	if s.Market.Validate(time.Now()) != nil || s.Security.Validate() != nil || s.Bubble.Validate() != nil || s.Virality.Validate() != nil {
		return Candidate{}, fmt.Errorf("advisor requires complete validated evidence")
	}
	return Candidate{Token: s.Token, Chain: s.Chain, Score: s.Score, Metrics: map[string]float64{
		"price_usd": s.Market.PriceUSD, "liquidity_usd": s.Market.LiquidityUSD, "volume_5m_usd": s.Market.Volume5mUSD,
		"buy_tax_pct": *s.Security.BuyTaxPct, "sell_tax_pct": *s.Security.SellTaxPct, "lp_locked_pct": *s.Security.LPLockedPct,
		"dev_hold_pct": *s.Security.DevHoldPct, "top10_pct": *s.Bubble.Top10Pct, "insider_pct": *s.Bubble.InsiderPct, "max_cluster_pct": *s.Bubble.MaxClusterPct,
		"mentions_15m": float64(*s.Virality.Mentions15m), "kol_count": float64(s.KOLCount),
	}, Flags: map[string]bool{"mint_revoked": *s.Security.MintRevoked, "freeze_revoked": *s.Security.FreezeRevoked, "honeypot": *s.Security.Honeypot}}, nil
}
