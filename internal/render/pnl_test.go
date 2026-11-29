package render

import (
	"bytes"
	"image/png"
	"math"
	"testing"
	"time"

	"nerau/internal/model"
)

func TestPnLCardRendersFixedSizePNG(t *testing.T) {
	closed := time.Date(2026, 11, 2, 8, 0, 0, 0, time.UTC)
	data := PnLData{
		Token:    "TEST",
		Mint:     "So11111111111111111111111111111111111111112",
		EntryUSD: model.Ptr(0.000004),
		ExitUSD:  model.Ptr(0.000010),
		PnLPct:   model.Ptr(float64(150)),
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
	losing.PnLPct = model.Ptr(float64(-40))
	losing.NetSOL = -0.04
	losing.ExitUSD = model.Ptr(0.0000024)
	lossCard, err := PnLCard(losing)
	if err != nil {
		t.Fatalf("render loss: %v", err)
	}
	if bytes.Equal(card, lossCard) {
		t.Fatal("profit and loss cards are identical")
	}
}

func TestPriceDisplaysMissingAsUnavailable(t *testing.T) {
	for _, value := range []*float64{nil, model.Ptr(math.NaN()), model.Ptr(math.Inf(1))} {
		if got := price(value); got != "N/A" {
			t.Fatalf("missing USD mark rendered as %s", got)
		}
	}
	if got := price(model.Ptr(float64(0))); got != "$0.000000" {
		t.Fatalf("known zero proceeds rendered as %s", got)
	}
	if _, err := PnLCard(PnLData{Token: "TEST", NetSOL: -0.1}); err != nil {
		t.Fatal(err)
	}
}
