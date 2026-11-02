package render

import (
	"bytes"
	"image/png"
	"testing"
	"time"
)

func TestPnLCardRendersFixedSizePNG(t *testing.T) {
	closed := time.Date(2026, 11, 2, 8, 0, 0, 0, time.UTC)
	data := PnLData{
		Token:    "TEST",
		Mint:     "So11111111111111111111111111111111111111112",
		EntryUSD: 0.000004,
		ExitUSD:  0.000010,
		PnLPct:   150,
		NetSOL:   0.15,
		Hold:     90 * time.Minute,
		ClosedAt: closed,
	}
	card, err := PnLCard(data)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(card))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got := img.Bounds().Size(); got.X != cardWidth || got.Y != cardHeight {
		t.Fatalf("size = %dx%d, want %dx%d", got.X, got.Y, cardWidth, cardHeight)
	}

	again, err := PnLCard(data)
	if err != nil {
		t.Fatalf("render again: %v", err)
	}
	if !bytes.Equal(card, again) {
		t.Fatal("same data produced different PNG bytes")
	}

	losing := data
	losing.PnLPct = -40
	losing.NetSOL = -0.04
	losing.ExitUSD = 0.0000024
	lossCard, err := PnLCard(losing)
	if err != nil {
		t.Fatalf("render loss: %v", err)
	}
	if bytes.Equal(card, lossCard) {
		t.Fatal("profit and loss cards are identical")
	}
}
