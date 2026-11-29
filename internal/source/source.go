// Package source defines the external data providers and their adapters.
// Every provider sits behind an interface. Mocks require explicit selection;
// live data never falls back to synthetic observations on a provider error.
package source

import (
	"context"

	"nerau/internal/config"
	"nerau/internal/model"
)

// MarketSource supplies keyless market observations.
type MarketSource interface {
	Metrics(ctx context.Context, token string, chain model.Chain) (*model.MarketMetrics, error)
}

// NativePriceSource supplies a timestamped SOL/USD observation for accounting.
type NativePriceSource interface {
	SOLUSD(ctx context.Context) (*model.NativePrice, error)
}

// SecuritySource supplies public security observations.
type SecuritySource interface {
	Check(ctx context.Context, token string, chain model.Chain) (*model.SecurityReport, error)
}

// BubbleSource supplies holder observations. Unknown linkage stays unavailable.
type BubbleSource interface {
	Analyze(ctx context.Context, token string, chain model.Chain) (*model.BubbleReport, error)
}

// ViralitySource supplies independently observed attention data.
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
	Market      MarketSource
	NativePrice NativePriceSource
	Security    SecuritySource
	Bubble      BubbleSource
	Virality    ViralitySource
	Listener    Listener
}

// New builds the provider set. When cfg.APIs.UseMocks is true every provider
// is a deterministic mock, so the whole pipeline is runnable and testable
// without a single API key.
func New(cfg *config.Config, api *APIClient) Set {
	if cfg.APIs.UseMocks {
		return Set{
			Market:      MockMarket{},
			NativePrice: MockNativePrice{},
			Security:    MockSecurity{},
			Bubble:      MockBubble{},
			Virality:    MockVirality{},
			Listener:    NewMockListener(),
		}
	}
	market := &HTTPMarket{api: api, cfg: cfg}
	mint := &RPCMintSecurity{api: api, endpoint: cfg.Solana.RPCURL}
	return Set{
		Market:      market,
		NativePrice: market,
		Security: &CompositeSecurity{
			Report:      &HTTPSecurity{api: api, cfg: cfg},
			Authorities: mint,
		},
		Bubble:   &RPCBubble{Mint: mint},
		Virality: &FreeVirality{Market: market},
		Listener: NewSolanaListener(cfg),
	}
}
