package exec

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

// TokenBalance is a wallet's balance for one mint, in base units and whole
// tokens. A missing mint or token account reports a zero balance.
type TokenBalance struct {
	Raw      uint64
	Decimals uint8
	UIAmount float64
}

// BalanceReader reads token balances through Solana RPC for one wallet.
type BalanceReader struct {
	rpc    *rpc.Client
	wallet solana.PublicKey
}

// NewBalanceReader validates the wallet address before any RPC call.
func NewBalanceReader(rpcURL, wallet string) (*BalanceReader, error) {
	pub, err := solana.PublicKeyFromBase58(wallet)
	if err != nil {
		return nil, fmt.Errorf("wallet is not a Solana address: %w", err)
	}
	return &BalanceReader{rpc: rpc.New(rpcURL), wallet: pub}, nil
}

// Balance returns the associated token account balance for mint.
func (b *BalanceReader) Balance(ctx context.Context, mint string) (TokenBalance, error) {
	pub, err := solana.PublicKeyFromBase58(mint)
	if err != nil {
		return TokenBalance{}, fmt.Errorf("token %q is not a Solana mint: %w", mint, err)
	}
	info, err := b.rpc.GetAccountInfo(ctx, pub)
	if errors.Is(err, rpc.ErrNotFound) {
		return TokenBalance{}, nil
	}
	if err != nil {
		return TokenBalance{}, fmt.Errorf("rpc getAccountInfo %s: %w", mint, err)
	}
	if info == nil || info.Value == nil {
		// A malformed response is not proof the token account is empty; treating
		// it as zero would let reconciliation drop a live ledger row.
		return TokenBalance{}, fmt.Errorf("rpc getAccountInfo %s returned no account", mint)
	}
	ata, _, err := solana.FindAssociatedTokenAddressWithProgram(b.wallet, pub, info.Value.Owner)
	if err != nil {
		return TokenBalance{}, fmt.Errorf("derive token account for %s: %w", mint, err)
	}
	// Preserve presence: the SDK's uint8 field turns missing/null decimals
	// into zero, which would make incomplete evidence look like a real balance.
	var bal *struct {
		Value *struct {
			Amount         string `json:"amount"`
			Decimals       *uint8 `json:"decimals"`
			UIAmountString string `json:"uiAmountString"`
		} `json:"value"`
	}
	err = b.rpc.RPCCallForInto(ctx, &bal, "getTokenAccountBalance", []any{
		ata, rpc.M{"commitment": rpc.CommitmentConfirmed},
	})
	if errors.Is(err, rpc.ErrNotFound) {
		return TokenBalance{}, nil
	}
	if err != nil {
		return TokenBalance{}, fmt.Errorf("rpc getTokenAccountBalance %s: %w", ata, err)
	}
	if bal == nil || bal.Value == nil {
		return TokenBalance{}, fmt.Errorf("token account %s returned no balance", ata)
	}
	if bal.Value.Decimals == nil {
		return TokenBalance{}, fmt.Errorf("token balance: missing decimals")
	}
	raw, ui, err := balanceAmount(bal.Value.Amount, *bal.Value.Decimals, bal.Value.UIAmountString)
	if err != nil {
		return TokenBalance{}, fmt.Errorf("token balance: %w", err)
	}
	return TokenBalance{Raw: raw, Decimals: *bal.Value.Decimals, UIAmount: ui}, nil
}

func balanceAmount(amount string, decimals uint8, display string) (uint64, float64, error) {
	if len(amount) == 0 || len(amount) > 20 || strings.Trim(amount, "0123456789") != "" {
		return 0, 0, fmt.Errorf("invalid raw amount")
	}
	raw, err := strconv.ParseUint(amount, 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("raw amount outside uint64 range")
	}
	if len(display) == 0 || len(display) > 277 || strings.Trim(display, "0123456789.") != "" || strings.Count(display, ".") > 1 || display[0] == '.' || display[len(display)-1] == '.' {
		return 0, 0, fmt.Errorf("invalid display amount")
	}
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	exact := new(big.Rat).SetFrac(new(big.Int).SetUint64(raw), scale)
	shown, ok := new(big.Rat).SetString(display)
	if !ok || shown.Cmp(exact) != 0 {
		return 0, 0, fmt.Errorf("display amount disagrees with raw amount and decimals")
	}
	ui, _ := exact.Float64()
	if math.IsNaN(ui) || math.IsInf(ui, 0) || (raw > 0 && ui <= 0) {
		return 0, 0, fmt.Errorf("canonical amount cannot be represented")
	}
	return raw, ui, nil
}
