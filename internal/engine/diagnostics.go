package engine

import "nerau/internal/model"

// Diagnostics preserve every missing field even when a pillar stops at its
// first error. They cannot change the deterministic verdict or award points.
func selectionDiagnostics(sig *model.Signal) {
	sig.MissingEvidence = []string{}
	sig.RiskNotes = []string{"The deterministic score is not a win probability or a forecast of returns."}
	missing := func(name string, absent bool) {
		if absent {
			sig.MissingEvidence = append(sig.MissingEvidence, name)
		}
	}
	if m := sig.Market; m == nil {
		missing("market report", true)
	} else {
		missing("market retrieval time", m.ObservedAt.IsZero())
		missing("previous five-minute volume (optional scoring input)", m.PrevVolumeUSD == nil)
		missing("provider-reported market cap (optional context)", m.MarketCapUSD == nil)
		missing("FDV (optional context)", m.FDVUSD == nil)
		if m.LiquidityScope == "selected_pool" {
			sig.RiskNotes = append(sig.RiskNotes, "Liquidity is for the selected pool; it is neither aggregate token liquidity nor executable order depth.")
		}
		if m.Source == "dexscreener" {
			sig.RiskNotes = append(sig.RiskNotes, "The market timestamp is local retrieval time; upstream observation time and freshness are unverified.")
		}
		if m.AgeBasis == "oldest_returned_pool_lower_bound" {
			sig.RiskNotes = append(sig.RiskNotes, "Pool creation provides only a lower bound on token age; mint creation and exhaustive pool history are unverified.")
		}
		if m.MarketCapUSD != nil {
			sig.RiskNotes = append(sig.RiskNotes, "Market cap is provider-reported; circulating supply has not been independently reconciled. FDV remains separate.")
		}
		sig.RiskNotes = append(sig.RiskNotes, m.MetadataWarnings...)
	}
	if s := sig.Security; s == nil {
		missing("security report", true)
	} else {
		missing("mint authority status", s.MintRevoked == nil)
		missing("freeze authority status", s.FreezeRevoked == nil)
		missing("verified sellability / honeypot status", s.Honeypot == nil)
		missing("buy tax", s.BuyTaxPct == nil)
		missing("sell tax", s.SellTaxPct == nil)
		missing("LP lock share", s.LPLockedPct == nil)
		missing("creator holding share", s.DevHoldPct == nil)
	}
	if b := sig.Bubble; b == nil {
		missing("holder report", true)
	} else {
		missing("top-ten holder concentration", b.Top10Pct == nil)
		missing("insider share", b.InsiderPct == nil)
		missing("largest linked-cluster share", b.MaxClusterPct == nil)
		missing("holder owner population", b.HolderCount == nil)
		if b.HolderCount != nil {
			sig.RiskNotes = append(sig.RiskNotes, "Holder count measures token-account owners, including pool/vault owners, not beneficial people.")
		}
	}
	if v := sig.Virality; v == nil {
		missing("independent attention report", true)
	} else {
		missing("independent mentions in fifteen minutes", v.Mentions15m == nil)
		if v.DexPaid != nil && *v.DexPaid {
			sig.RiskNotes = append(sig.RiskNotes, "A paid boost is advertising, not independent demand, wallet quality, or a buy signal.")
		}
	}
	if sig.KOLCount == 0 {
		sig.RiskNotes = append(sig.RiskNotes, "No tracked-wallet confluence was supplied; a manual inspection cannot authorize a trade.")
	}
}
