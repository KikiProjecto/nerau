// Package source defines the external data providers and their adapters.
// Every provider sits behind an interface so the engine can run against a
// deterministic mock when API keys are absent.
package source

import (
	"context"

	"nerau/internal/config"
	"nerau/internal/model"
)

// MarketSource supplies Pillar 1 data (Birdeye, DexScreener).
type MarketSource interface {
	Metrics(ctx context.Context, token string, chain model.Chain) (*model.MarketMetrics, error)
}

// SecuritySource supplies Pillar 2 data (RugCheck, GoPlus).
type SecuritySource interface {
	Check(ctx context.Context, token string, chain model.Chain) (*model.SecurityReport, error)
}

// BubbleSource supplies Pillar 3 data (Bubblemaps).
type BubbleSource interface {
	Analyze(ctx context.Context, token string, chain model.Chain) (*model.BubbleReport, error)
}

// ViralitySource supplies Pillar 4 data (X API v2, DexScreener boost).
type ViralitySource interface {
	Signal(ctx context.Context, token string, chain model.Chain) (*model.ViralityReport, error)
}

// Listener streams buy events for the tracked KOL wallets. Solana
// implementations use WebSocket/gRPC, never REST polling.
type Listener interface {
	Run(ctx context.Context, wallets []string, out chan<- model.BuyEvent) error
}

// Set is the resolved provider bundle handed to the engine.
type Set struct {
	Market   MarketSource
	Security SecuritySource
	Bubble   BubbleSource
	Virality ViralitySource
	Listener Listener
}

// New builds the provider set. When cfg.APIs.UseMocks is true every provider
// is a deterministic mock, so the whole pipeline is runnable and testable
// without a single API key.
func New(cfg *config.Config, api *APIClient) Set {
	if cfg.APIs.UseMocks {
		return Set{
			Market:   MockMarket{},
			Security: MockSecurity{},
			Bubble:   MockBubble{},
			Virality: MockVirality{},
			Listener: NewMockListener(),
		}
	}
	return Set{
		Market: &HTTPMarket{api: api, cfg: cfg},
		Security: &CompositeSecurity{
			Report:      &HTTPSecurity{api: api, cfg: cfg},
			Authorities: &RPCMintSecurity{api: api, endpoint: cfg.Solana.RPCURL},
		},
		Bubble:   &HTTPBubble{api: api, cfg: cfg},
		Virality: &HTTPVirality{api: api, cfg: cfg},
		Listener: NewSolanaListener(cfg),
	}
}
