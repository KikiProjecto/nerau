// Package model holds the shared domain types that flow between modules.
package model

import "time"

// Chain identifies the settlement network a token lives on.
type Chain string

const (
	ChainSolana Chain = "solana"
	ChainEVM    Chain = "evm"
)

// BuyEvent is one detected swap-from-a-tracked-wallet, produced by Module 1.
type BuyEvent struct {
	Wallet    string    `json:"wallet"`
	Token     string    `json:"token"`
	Chain     Chain     `json:"chain"`
	Signature string    `json:"signature"`
	AmountUSD float64   `json:"amount_usd"`
	Slot      uint64    `json:"slot"`
	At        time.Time `json:"at"`
}

// MarketMetrics is Pillar 1 output (keyless markets and local observations).
type MarketMetrics struct {
	Token     string `json:"token"`
	Chain     Chain  `json:"chain"`
	Name      string `json:"name,omitempty"`
	Symbol    string `json:"symbol,omitempty"`
	Source    string `json:"source,omitempty"`
	SourceURL string `json:"source_url,omitempty"`
	// ObservedAt is our retrieval time; upstream observation time is unknown.
	ObservedAt       time.Time `json:"retrieved_at"`
	PairAddress      string    `json:"pair_address,omitempty"`
	PairCreatedAt    time.Time `json:"pair_created_at"`
	AgeBasis         string    `json:"age_basis,omitempty"`
	LiquidityScope   string    `json:"liquidity_scope,omitempty"`
	MarketCapUSD     *float64  `json:"provider_market_cap_usd"`
	FDVUSD           *float64  `json:"fdv_usd"`
	Buys5m           *int      `json:"buys_5m"`
	Sells5m          *int      `json:"sells_5m"`
	PriceChange5mPct *float64  `json:"price_change_5m_pct"`
	MetadataWarnings []string  `json:"metadata_warnings,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	LiquidityUSD     float64   `json:"liquidity_usd"`
	Volume5mUSD      float64   `json:"volume_5m_usd"`
	PrevVolumeUSD    *float64  `json:"prev_volume_usd"`
	PriceUSD         float64   `json:"price_usd"`
}

// Age returns how long the token has existed.
func (m MarketMetrics) Age(now time.Time) time.Duration { return now.Sub(m.CreatedAt) }

// VolumeSurgePct is 5m volume growth against the previous 5m window, in percent.
func (m MarketMetrics) VolumeSurgePct() float64 {
	if m.PrevVolumeUSD == nil || !Finite(*m.PrevVolumeUSD) || *m.PrevVolumeUSD <= 0 || !Finite(m.Volume5mUSD) {
		return 0
	}
	return (m.Volume5mUSD - *m.PrevVolumeUSD) / *m.PrevVolumeUSD * 100
}

// SecurityReport is Pillar 2 output (public reports and Solana RPC).
type SecurityReport struct {
	MintRevoked   *bool    `json:"mint_revoked"`
	FreezeRevoked *bool    `json:"freeze_revoked"`
	Honeypot      *bool    `json:"honeypot"`
	BuyTaxPct     *float64 `json:"buy_tax_pct"`
	SellTaxPct    *float64 `json:"sell_tax_pct"`
	LPLockedPct   *float64 `json:"lp_locked_pct"`
	// DevHoldPct is nil when the provider cannot report the creator's share;
	// nil must fail the gate rather than read as a clean 0%.
	DevHoldPct *float64 `json:"dev_hold_pct,omitempty"`
}

// BubbleReport is Pillar 3 output (holder and linkage observations).
type BubbleReport struct {
	Top10Pct      *float64 `json:"top10_pct"`
	InsiderPct    *float64 `json:"insider_pct"`
	MaxClusterPct *float64 `json:"max_cluster_pct"`
	ClusterCount  int      `json:"cluster_count,omitempty"`
	// HolderCount counts owners, rather than token accounts. RPC reports only
	// set Top10Pct after a full, supply-reconciled account scan.
	HolderCount    *int      `json:"holder_count"`
	ObservedAt     time.Time `json:"observed_at"`
	SupplyRaw      string    `json:"total_supply_raw,omitempty"`
	SupplyDecimals *int      `json:"supply_decimals"`
	SupplySlot     uint64    `json:"supply_slot,omitempty"`
}

// ViralityReport is Pillar 4 output. Boost status never establishes mentions.
type ViralityReport struct {
	Mentions15m *int  `json:"mentions_15m"`
	DexPaid     *bool `json:"dexscreener_paid"`
}

// PillarResult carries one pillar's data plus why it passed or failed.
type PillarResult[T any] struct {
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
	Reason string `json:"reason"`
	Data   T      `json:"data"`
	Millis int64  `json:"millis"`
}

// Signal is the Module 3 verdict for one token.
type Signal struct {
	Token           string          `json:"token"`
	Chain           Chain           `json:"chain"`
	Score           int             `json:"score"`
	Approved        bool            `json:"approved"`
	Reasons         []string        `json:"reasons"`
	KOLCount        int             `json:"kol_count"`
	Market          *MarketMetrics  `json:"market,omitempty"`
	Security        *SecurityReport `json:"security,omitempty"`
	Bubble          *BubbleReport   `json:"bubble,omitempty"`
	Virality        *ViralityReport `json:"virality,omitempty"`
	Advice          *Advice         `json:"advice,omitempty"`
	Checks          []AnalysisCheck `json:"checks"`
	MissingEvidence []string        `json:"missing_evidence"`
	RiskNotes       []string        `json:"risk_notes"`
	DetectedAt      time.Time       `json:"detected_at"`
	DecidedAt       time.Time       `json:"decided_at"`
}

// AnalysisCheck records a deterministic check, never a probability of profit.
type AnalysisCheck struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Reason string `json:"reason"`
}

// Advice is explanation only. It has no fields that can alter the verdict,
// deterministic score, size, execution, or exit rules.
type Advice struct {
	Summary   string   `json:"summary"`
	RiskNotes []string `json:"risk_notes"`
}

// Side is buy or sell.
type Side string

const (
	SideBuy  Side = "buy"
	SideSell Side = "sell"
)

// TradeRequest is what Module 4 is asked to execute.
type TradeRequest struct {
	Chain       Chain        `json:"chain"`
	Token       string       `json:"token"`
	Side        Side         `json:"side"`
	AmountSOL   float64      `json:"amount_sol"`
	AmountToken float64      `json:"amount_token"`
	PriceUSD    float64      `json:"price_usd"`
	USDQuote    *NativePrice `json:"usd_quote"`
	SlippagePct float64      `json:"slippage_pct"`
	TipSOL      float64      `json:"tip_sol"`
	Score       int          `json:"score"`
	Reason      string       `json:"reason"`
}

// TradeResult is the executor's receipt.
type TradeResult struct {
	Chain       Chain   `json:"chain"`
	Token       string  `json:"token"`
	Side        Side    `json:"side"`
	Signature   string  `json:"signature"`
	AmountSOL   float64 `json:"amount_sol"`
	AmountUSD   float64 `json:"amount_usd"`
	AmountToken float64 `json:"amount_token"`
	PriceUSD    float64 `json:"price_usd"`
	// PriceSOL is effective wallet-net SOL per token, including the lamport
	// effects of fees, tips and account creation/closure. It is not a USD price.
	PriceSOL float64 `json:"price_sol"`
	// A nil quote means USD valuation is unavailable; zero-valued USD fields
	// must not be presented as a measured price in that case.
	USDQuote  *NativePrice `json:"usd_quote"`
	PnLSOL    float64      `json:"pnl_sol"`
	TipSOL    float64      `json:"tip_sol"`
	BundleID  string       `json:"bundle_id,omitempty"`
	Verified  bool         `json:"verified"`
	Simulated bool         `json:"simulated"`
	At        time.Time    `json:"at"`
}

// Position is an open buy managed by the exit engine.
type Position struct {
	ID            int64   `json:"id"`
	ChatID        int64   `json:"chat_id"`
	Chain         Chain   `json:"chain"`
	Token         string  `json:"token"`
	EntryPriceUSD float64 `json:"entry_price_usd"`
	EntryPriceSOL float64 `json:"entry_price_sol"`
	// Legacy rows lack a quote and have ambiguous historical price units.
	// They cannot be used for automatic USD price comparisons.
	EntryUSDQuote *NativePrice `json:"entry_usd_quote"`
	Quantity      float64      `json:"quantity"`
	CostSOL       float64      `json:"cost_sol"`
	PeakPriceUSD  float64      `json:"peak_price_usd"`
	OpenedAt      time.Time    `json:"opened_at"`

	// Entry snapshot for the escape monitor. Rows written before these fields
	// existed carry EntrySecurityKnown=false and are not compared, because a
	// zero value would look like a healthy report.
	EntryHoneypot      bool    `json:"entry_honeypot"`
	EntryMintRevoked   bool    `json:"entry_mint_revoked"`
	EntryFreezeRevoked bool    `json:"entry_freeze_revoked"`
	EntryTop10Pct      float64 `json:"entry_top10_pct"`
	EntrySecurityKnown bool    `json:"entry_security_known"`
}

// PipelineStats describes this process only. A valid entry receipt can precede
// a failed write, so Trades and RecordedBuys are separate milestones.
type PipelineStats struct {
	Wallets          int           `json:"wallets"`
	RedisPing        time.Duration `json:"redis_ping"`
	PostgresPing     time.Duration `json:"postgres_ping"`
	Events           uint64        `json:"events"`
	Signals          uint64        `json:"signals"`
	Approved         uint64        `json:"approved"`
	Trades           uint64        `json:"trades"`
	Uptime           time.Duration `json:"uptime"`
	Simulated        bool          `json:"simulated"`
	RecordedBuys     uint64        `json:"recorded_buys"`
	RecordedExits    uint64        `json:"recorded_exits"`
	PendingExits     int           `json:"pending_exits"`
	UnresolvedTokens int           `json:"unresolved_tokens"`
	AccountingHold   bool          `json:"accounting_hold"`
}

// SimulatedPortfolio is a read-only snapshot of the operator's in-memory
// ledger. RealizedPnLSOL excludes positions that are still open.
type SimulatedPortfolio struct {
	Open                   []Position
	Closed                 int
	RealizedPnLSOL         float64
	ReconciliationRequired bool
}

// Notification is what Module 5 pushes to Telegram.
type Notification struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
	// An uncertain submission can require review even without a receipt.
	ReconciliationRequired bool         `json:"reconciliation_required,omitempty"`
	Signal                 *Signal      `json:"signal,omitempty"`
	Trade                  *TradeResult `json:"trade,omitempty"`
	Position               *Position    `json:"position,omitempty"`
	At                     time.Time    `json:"at"`
}

// Settings are the user-tunable parameters stored in Postgres.
type Settings struct {
	ChatID         int64     `json:"chat_id"`
	EngineRunning  bool      `json:"engine_running"`
	AutoBuyAmount  float64   `json:"auto_buy_amount"`
	SlippagePct    float64   `json:"slippage_pct"`
	JitoTipSOL     float64   `json:"jito_tip_sol"`
	MinScore       int       `json:"min_score"`
	MaxTokenAgeMin int       `json:"max_token_age_min"`
	MinKOLs        int       `json:"min_kols"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// OperatorSettings is a display snapshot. Its thresholds include inherited
// configuration values. It cannot establish admission or a settings revision.
type OperatorSettings struct {
	Effective Settings
	FromStore bool
}

// DefaultSettings mirrors the thresholds in nerau.md Module 5.
func DefaultSettings(chatID int64) Settings {
	return Settings{
		ChatID:         chatID,
		EngineRunning:  true,
		AutoBuyAmount:  0.1,
		SlippagePct:    5,
		JitoTipSOL:     0.005,
		MinScore:       85,
		MaxTokenAgeMin: 1440,
		MinKOLs:        3,
		UpdatedAt:      time.Now().UTC(),
	}
}
