package pipeline

import (
	"context"
	"testing"

	"nerau/internal/config"
	"nerau/internal/model"
)

func TestFlattenUnrecordedSellsTheFill(t *testing.T) {
	exec := &recordingExecutor{}
	notes := &recordingNotifier{}
	p := &Pipeline{
		cfg:      &config.Config{TelegramChatID: 7},
		executor: exec,
		notifier: notes,
	}
	sig := &model.Signal{Chain: model.ChainSolana, Token: "mint-a"}
	fill := &model.TradeResult{AmountSOL: 0.1, AmountToken: 100, PriceUSD: 0.001}

	p.flattenUnrecorded(context.Background(), model.Settings{ChatID: 7, SlippagePct: 5, JitoTipSOL: 0.001}, sig, fill)

	if len(exec.sells) != 1 {
		t.Fatalf("sells = %d, want one flatten", len(exec.sells))
	}
	sell := exec.sells[0]
	if sell.Side != model.SideSell || sell.AmountToken != fill.AmountToken {
		t.Fatalf("sell = %+v, want the full bought quantity", sell)
	}
	if sell.Reason != "unrecorded position" {
		t.Fatalf("reason = %q, want unrecorded position", sell.Reason)
	}
	if len(notes.notes) != 1 || notes.notes[0].Kind != "trade" {
		t.Fatalf("notifications = %+v, want one trade", notes.notes)
	}
}
