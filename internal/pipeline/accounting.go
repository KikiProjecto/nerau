package pipeline

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"nerau/internal/config"
	"nerau/internal/exec"
	"nerau/internal/model"
)

func tradeKey(chain model.Chain, token string) string { return string(chain) + ":" + token }

func (p *Pipeline) noteUncertain(req model.TradeRequest, err error) bool {
	var uncertain *exec.UncertainOutcome
	if !errors.As(err, &uncertain) {
		return false
	}
	p.unresolved.Store(tradeKey(req.Chain, req.Token), true)
	return true
}

func (p *Pipeline) hasUnresolved() bool {
	found := false
	p.unresolved.Range(func(_, _ any) bool { found = true; return false })
	return found
}

func (p *Pipeline) nativeQuote(ctx context.Context) (*model.NativePrice, error) {
	if p.sources.NativePrice == nil {
		return nil, fmt.Errorf("%w: no SOL/USD source", model.ErrUnavailable)
	}
	quote, err := p.sources.NativePrice.SOLUSD(ctx)
	if err != nil {
		return nil, err
	}
	if err := quote.Validate(time.Now().UTC(), config.NativePriceMaxAge); err != nil {
		return nil, err
	}
	copy := *quote
	return &copy, nil
}

// positionFromBuy accepts only accounted fills. A request's price or quantity
// is never a substitute for missing receipt data.
func positionFromBuy(chatID int64, req model.TradeRequest, res *model.TradeResult) (model.Position, error) {
	var pos model.Position
	if err := receiptMatches(req, res); err != nil {
		return pos, err
	}
	if req.Side != model.SideBuy || !res.USDValuationKnown() {
		return pos, fmt.Errorf("%w: buy USD cost basis unavailable", model.ErrUnavailable)
	}
	quote := *res.USDQuote
	pos = model.Position{
		ChatID: chatID, Chain: res.Chain, Token: res.Token,
		EntryPriceUSD: res.PriceUSD, EntryPriceSOL: res.PriceSOL,
		EntryUSDQuote: &quote, Quantity: res.AmountToken, CostSOL: res.AmountSOL,
		PeakPriceUSD: res.PriceUSD, OpenedAt: res.At,
	}
	if !pos.PriceBasisKnown() {
		return model.Position{}, fmt.Errorf("%w: inconsistent buy cost basis", model.ErrUnavailable)
	}
	return pos, nil
}

func receiptMatches(req model.TradeRequest, res *model.TradeResult) error {
	if err := res.ValidateNative(); err != nil {
		return err
	}
	if res.Chain != req.Chain || res.Token != req.Token || res.Side != req.Side || res.Signature == "" || (!res.Simulated && !res.Verified) || (res.Simulated && res.Verified) {
		return fmt.Errorf("%w: receipt does not establish the requested fill", model.ErrUnavailable)
	}
	if req.Side == model.SideSell {
		if !model.Finite(req.AmountToken) || req.AmountToken <= 0 || math.Abs(res.AmountToken-req.AmountToken) > req.AmountToken*1e-6 {
			return fmt.Errorf("%w: sell receipt quantity differs from the requested position", model.ErrUnavailable)
		}
	}
	return nil
}

func (p *Pipeline) validateReceipt(req model.TradeRequest, res *model.TradeResult) error {
	if err := receiptMatches(req, res); err != nil {
		return err
	}
	if p.liveExecution && (!res.Verified || res.Simulated) {
		return fmt.Errorf("%w: live ledger requires a verified non-simulated receipt", model.ErrUnavailable)
	}
	if !p.liveExecution && (!res.Simulated || res.Verified) {
		return fmt.Errorf("%w: simulated mode requires an explicitly simulated receipt", model.ErrUnavailable)
	}
	return nil
}
