package source

import (
	"context"

	"nerau/internal/model"
)

// FreeVirality exposes keyless boost observations only. A boost is paid
// promotion by the issuer, not a mention or proof of independent demand.
// The unchanged mention gate rejects until a free collector supplies evidence.
type FreeVirality struct{ Market *HTTPMarket }

func (v *FreeVirality) Signal(ctx context.Context, token string, chain model.Chain) (*model.ViralityReport, error) {
	snapshot, err := v.Market.snapshot(ctx, token, chain)
	if err != nil {
		return nil, err
	}
	return &model.ViralityReport{DexPaid: snapshot.paid}, nil
}
