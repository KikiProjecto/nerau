package store

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"nerau/internal/model"
)

// Exercise the actual pgx JSONB codec used by quote columns without a database
// or network. In particular, a legacy SQL NULL must stay a nil observation.
func TestNativeQuoteJSONBRoundTripAndLegacyNull(t *testing.T) {
	codec := pgtype.NewMap()
	quote := &model.NativePrice{USDPerSOL: 150, ObservedAt: time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)}
	for _, format := range []int16{pgtype.TextFormatCode, pgtype.BinaryFormatCode} {
		for _, original := range []*model.NativePrice{nil, quote} {
			encoded, err := codec.Encode(pgtype.JSONBOID, format, original, nil)
			if err != nil {
				t.Fatal(err)
			}
			var loaded *model.NativePrice
			if err := codec.Scan(pgtype.JSONBOID, format, encoded, &loaded); err != nil {
				t.Fatal(err)
			}
			if original == nil {
				if loaded != nil || encoded != nil {
					t.Fatal("legacy NULL acquired a fabricated conversion")
				}
			} else if loaded == nil || loaded.USDPerSOL != 150 || !loaded.ObservedAt.Equal(original.ObservedAt) {
				t.Fatalf("lost persisted conversion: %+v", loaded)
			}
		}
	}
}

func TestLedgerRefusesAmbiguousUnitsBeforeDatabaseAccess(t *testing.T) {
	p := &Postgres{} // Any attempted database access would fail this test.
	if _, err := p.OpenPosition(context.Background(), model.Position{EntryPriceUSD: 0.001, Quantity: 100, CostSOL: 0.1}); err == nil {
		t.Fatal("new ledger row accepted legacy ambiguous units")
	}
	res := model.TradeResult{Chain: model.ChainSolana, Token: "mint-a", Side: model.SideSell, Signature: "fixture",
		Verified: true, AmountSOL: 0.1, AmountToken: 100, PriceSOL: 0.001, PriceUSD: 0.001, At: time.Now().UTC()}
	req := model.TradeRequest{Chain: res.Chain, Token: res.Token, Side: res.Side}
	if err := p.SaveTrade(context.Background(), 7, req, res); err == nil {
		t.Fatal("USD price without conversion accepted")
	}
	res.PriceUSD, res.Verified = 0, false
	if err := p.SaveTrade(context.Background(), 7, req, res); err == nil {
		t.Fatal("unverified real receipt accepted")
	}
}
