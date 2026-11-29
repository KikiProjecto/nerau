package source

import (
	"context"
	"fmt"
	"hash/fnv"
	"math/rand"
	"time"

	"nerau/internal/model"
)

// seed turns a token address into a stable number so mock responses are
// identical across runs and across pillars.
func seed(token string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(token))
	return h.Sum64()
}

// fraction returns a deterministic value in [0,1) for a token and salt.
func fraction(token string, salt uint64) float64 {
	r := rand.New(rand.NewSource(int64(seed(token) ^ (salt * 0x9E3779B97F4A7C15))))
	return r.Float64()
}

// MockMarket returns a token that is young, liquid and surging, so the
// default gates pass.
type MockMarket struct{}

// MockNativePrice is synthetic, just like every explicitly selected mock.
type MockNativePrice struct{}

func (MockNativePrice) SOLUSD(context.Context) (*model.NativePrice, error) {
	return &model.NativePrice{USDPerSOL: 150, ObservedAt: time.Now().UTC().Truncate(time.Microsecond)}, nil
}

// Metrics implements MarketSource.
func (MockMarket) Metrics(_ context.Context, token string, chain model.Chain) (*model.MarketMetrics, error) {
	age := time.Duration(fraction(token, 1)*90+5) * time.Minute
	return &model.MarketMetrics{
		Token: token,
		Chain: chain,
		Name:  "Synthetic fixture", Symbol: "MOCK", Source: "synthetic_mock", ObservedAt: time.Now().UTC(),
		AgeBasis: "synthetic", LiquidityScope: "synthetic_pool",
		CreatedAt:     time.Now().Add(-age),
		LiquidityUSD:  45_000 + fraction(token, 2)*180_000,
		Volume5mUSD:   90_000 + fraction(token, 3)*400_000,
		PrevVolumeUSD: model.Ptr(20_000 + fraction(token, 4)*30_000),
		PriceUSD:      0.00012 + fraction(token, 6)*0.001,
	}, nil
}

// MockSecurity returns a clean contract.
type MockSecurity struct{}

// Check implements SecuritySource.
func (MockSecurity) Check(_ context.Context, token string, _ model.Chain) (*model.SecurityReport, error) {
	devHold := 1 + fraction(token, 10)*4
	return &model.SecurityReport{
		MintRevoked:   model.Ptr(true),
		FreezeRevoked: model.Ptr(true),
		Honeypot:      model.Ptr(false),
		BuyTaxPct:     model.Ptr(1.0),
		SellTaxPct:    model.Ptr(1.0),
		LPLockedPct:   model.Ptr(95.0),
		DevHoldPct:    &devHold,
	}, nil
}

// MockBubble returns a healthy distribution.
type MockBubble struct{}

// Analyze implements BubbleSource.
func (MockBubble) Analyze(_ context.Context, token string, _ model.Chain) (*model.BubbleReport, error) {
	return &model.BubbleReport{
		Top10Pct:      model.Ptr(8 + fraction(token, 7)*8),
		InsiderPct:    model.Ptr(1 + fraction(token, 8)*3),
		MaxClusterPct: model.Ptr(4 + fraction(token, 9)*7),
		ClusterCount:  3,
		HolderCount:   model.Ptr(1000),
		ObservedAt:    time.Now().UTC(),
		SupplyRaw:     "1000000000000", SupplyDecimals: model.Ptr(6),
	}, nil
}

// MockVirality returns a token that is already trending.
type MockVirality struct{}

// Signal implements ViralitySource.
func (MockVirality) Signal(_ context.Context, token string, _ model.Chain) (*model.ViralityReport, error) {
	return &model.ViralityReport{
		Mentions15m: model.Ptr(25 + int(fraction(token, 10)*60)),
		DexPaid:     model.Ptr(fraction(token, 11) > 0.5),
	}, nil
}

// MockListener fabricates a KOL buy stream so the pipeline can be exercised
// end to end without a node. It rotates a small token set so that several
// wallets converge on the same mint and trip the trigger.
type MockListener struct {
	Interval time.Duration
	Tokens   []string
}

// NewMockListener returns a listener that emits an event every 400ms.
func NewMockListener() *MockListener {
	return &MockListener{
		Interval: 400 * time.Millisecond,
		Tokens:   []string{"MOCKmintAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", "MOCKmintBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"},
	}
}

// Run implements Listener.
func (m *MockListener) Run(ctx context.Context, wallets []string, out chan<- model.BuyEvent) error {
	if len(wallets) == 0 {
		return fmt.Errorf("mock listener: no wallets configured, add KOLs with /kol_manage")
	}
	ticker := time.NewTicker(m.Interval)
	defer ticker.Stop()

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; ; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			ev := model.BuyEvent{
				Wallet:    wallets[r.Intn(len(wallets))],
				Token:     m.Tokens[i%len(m.Tokens)],
				Chain:     model.ChainSolana,
				Signature: fmt.Sprintf("mocksig-%d", i),
				AmountUSD: 500 + r.Float64()*9500,
				Slot:      uint64(i),
				At:        time.Now().UTC(),
			}
			select {
			case out <- ev:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
}
