package telegram

import (
	"math"
	"testing"
	"time"

	"nerau/internal/model"
)

func TestPnLCardUsesSOLReturnWhenConversionUnavailable(t *testing.T) {
	at := time.Now().UTC()
	pos := &model.Position{Token: "mint-a", CostSOL: 0.1, EntryPriceUSD: 999, OpenedAt: at.Add(-time.Minute)}
	trade := &model.TradeResult{Token: pos.Token, PriceUSD: 999, PnLSOL: -0.100005, At: at}
	data := pnlCardData(model.Notification{Trade: trade, Position: pos})
	if data.EntryUSD != nil || data.ExitUSD != nil {
		t.Fatalf("legacy or absent conversion displayed as known USD: %+v", data)
	}
	if data.PnLPct == nil || math.Abs(*data.PnLPct-(-100.005)) > 1e-9 {
		t.Fatalf("return did not use realized net SOL: %+v", data)
	}
	pos.CostSOL = 0
	if pnlCardData(model.Notification{Trade: trade, Position: pos}).PnLPct != nil {
		t.Fatal("unknown cost became a fabricated percentage")
	}
}

func TestPnLCardPreservesKnownZeroNetExitAndSimulatedLabel(t *testing.T) {
	at := time.Now().UTC()
	pos := &model.Position{Token: "mint-a", CostSOL: 0.1, EntryPriceUSD: 0.01,
		EntryPriceSOL: 0.1 / 1500, EntryUSDQuote: &model.NativePrice{USDPerSOL: 150, ObservedAt: at}, OpenedAt: at}
	trade := &model.TradeResult{Chain: model.ChainSolana, Token: pos.Token, Side: model.SideSell,
		AmountToken: 1500, At: at, Simulated: true, PnLSOL: -0.1}
	if err := trade.ValueUSD(pos.EntryUSDQuote); err != nil {
		t.Fatal(err)
	}
	data := pnlCardData(model.Notification{Trade: trade, Position: pos})
	if data.EntryUSD == nil || *data.EntryUSD != 0.01 || data.ExitUSD == nil || *data.ExitUSD != 0 || !data.Simulated || data.PnLPct == nil || *data.PnLPct != -100 {
		t.Fatalf("known zero or simulation label lost: %+v", data)
	}
}
