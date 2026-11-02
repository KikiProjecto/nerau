package pipeline

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"time"

	"nerau/internal/exec"
	"nerau/internal/model"
)

// TokenBalanceReader is the on-chain view reconciliation compares the ledger
// against.
type TokenBalanceReader interface {
	Balance(ctx context.Context, mint string) (exec.TokenBalance, error)
}

// ReconcileResult reports what startup reconciliation changed.
type ReconcileResult struct {
	Checked  int
	Closed   int
	Adjusted int
}

const reconcileTimeout = 30 * time.Second

// Reconcile aligns the persisted position ledger with the wallet's on-chain
// balances. A zero balance removes the ledger row without inventing a sell or
// PnL; a transient RPC failure leaves the row untouched.
func (p *Pipeline) Reconcile(ctx context.Context) (ReconcileResult, error) {
	var result ReconcileResult
	if p.balances == nil {
		return result, nil
	}
	ctx, cancel := context.WithTimeout(ctx, reconcileTimeout)
	defer cancel()

	positions, err := p.positions.Positions(ctx, p.cfg.TelegramChatID)
	if err != nil {
		return result, fmt.Errorf("reconcile load positions: %w", err)
	}
	var errs []error
	for _, pos := range positions {
		result.Checked++
		balance, err := p.balances.Balance(ctx, pos.Token)
		if err != nil {
			errs = append(errs, fmt.Errorf("reconcile %s: %w", pos.Token, err))
			continue
		}
		switch {
		case balance.Raw == 0:
			if err := p.positions.ClosePosition(ctx, pos.ID, 0, time.Now().UTC()); err != nil {
				errs = append(errs, fmt.Errorf("reconcile close %s: %w", pos.Token, err))
				continue
			}
			result.Closed++
			slog.Warn("reconcile: no on-chain balance; ledger entry removed without a sell", "token", pos.Token)
			p.notify(ctx, model.Notification{Kind: "error", Text: "reconcile: wallet holds no " + pos.Token + "; ledger entry removed without a sell"})
		case !quantityMatches(pos.Quantity, balance.UIAmount):
			if err := p.positions.UpdatePositionQuantity(ctx, pos.ID, balance.UIAmount); err != nil {
				errs = append(errs, fmt.Errorf("reconcile quantity %s: %w", pos.Token, err))
				continue
			}
			result.Adjusted++
			slog.Warn("reconcile: ledger quantity replaced by on-chain balance", "token", pos.Token, "ledger", pos.Quantity, "onchain", balance.UIAmount)
			p.notify(ctx, model.Notification{Kind: "error", Text: fmt.Sprintf("reconcile: ledger quantity for %s adjusted %.9g -> %.9g", pos.Token, pos.Quantity, balance.UIAmount)})
		}
	}
	return result, errors.Join(errs...)
}

// quantityMatches tolerates float rounding between the fill-derived ledger
// quantity and the RPC UI amount, but not a real transfer.
func quantityMatches(ledger, onchain float64) bool {
	if onchain <= 0 {
		return ledger <= 0
	}
	return math.Abs(ledger-onchain) <= onchain*1e-6
}
