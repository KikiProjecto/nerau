package exec

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"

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
	bal, err := b.rpc.GetTokenAccountBalance(ctx, ata, rpc.CommitmentConfirmed)
	if errors.Is(err, rpc.ErrNotFound) {
		return TokenBalance{}, nil
	}
	if err != nil {
		return TokenBalance{}, fmt.Errorf("rpc getTokenAccountBalance %s: %w", ata, err)
	}
	if bal == nil || bal.Value == nil {
		return TokenBalance{}, fmt.Errorf("token account %s returned no balance", ata)
	}
	raw, err := strconv.ParseUint(bal.Value.Amount, 10, 64)
	if err != nil {
		return TokenBalance{}, fmt.Errorf("token balance %q: %w", bal.Value.Amount, err)
	}
	ui, err := strconv.ParseFloat(bal.Value.UiAmountString, 64)
	if err != nil {
		return TokenBalance{}, fmt.Errorf("token ui amount %q: %w", bal.Value.UiAmountString, err)
	}
	if math.IsNaN(ui) || math.IsInf(ui, 0) || ui < 0 {
		return TokenBalance{}, fmt.Errorf("token ui amount %q is out of range", bal.Value.UiAmountString)
	}
	return TokenBalance{Raw: raw, Decimals: bal.Value.Decimals, UIAmount: ui}, nil
}
