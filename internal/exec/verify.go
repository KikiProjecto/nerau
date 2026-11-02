package exec

import (
	"context"
	"fmt"
	"math"
	"strconv"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"

	"nerau/internal/model"
)

// RPCVerifier reads a landed transaction from a Solana RPC node and reports the
// wallet's balance deltas. A confirmed status is not a fill; the deltas are.
type RPCVerifier struct {
	rpc    *rpc.Client
	wallet solana.PublicKey
}

// NewRPCVerifier prepares a verifier for one wallet.
func NewRPCVerifier(rpcURL, wallet string) (*RPCVerifier, error) {
	key, err := solana.PublicKeyFromBase58(wallet)
	if err != nil {
		return nil, fmt.Errorf("TRADE_WALLET is not a Solana address: %w", err)
	}
	return &RPCVerifier{rpc: rpc.New(rpcURL), wallet: key}, nil
}

// VerifyFill checks that the transaction failed cleanly, was paid for by this
// wallet with a single signer, and moved the requested mint in the expected
// direction. It returns the token and lamport deltas for the caller to compare
// against the quote.
func (v *RPCVerifier) VerifyFill(ctx context.Context, signature, mint string, side model.Side) (Fill, error) {
	sig, err := solana.SignatureFromBase58(signature)
	if err != nil {
		return Fill{}, fmt.Errorf("signature %q: %w", signature, err)
	}
	mintKey, err := solana.PublicKeyFromBase58(mint)
	if err != nil {
		return Fill{}, fmt.Errorf("mint %q: %w", mint, err)
	}
	version := uint64(0)
	res, err := v.rpc.GetTransaction(ctx, sig, &rpc.GetTransactionOpts{
		Encoding:                       solana.EncodingJSON,
		Commitment:                     rpc.CommitmentConfirmed,
		MaxSupportedTransactionVersion: &version,
	})
	if err != nil {
		return Fill{}, fmt.Errorf("getTransaction %s: %w", signature, err)
	}
	if res == nil || res.Transaction == nil || res.Meta == nil {
		return Fill{}, fmt.Errorf("getTransaction %s returned no transaction or meta", signature)
	}
	parsed, err := res.Transaction.GetTransaction()
	if err != nil {
		return Fill{}, fmt.Errorf("decode transaction %s: %w", signature, err)
	}
	if len(parsed.Message.AccountKeys) == 0 || !parsed.Message.AccountKeys[0].Equals(v.wallet) {
		return Fill{}, fmt.Errorf("transaction %s fee payer is not TRADE_WALLET", signature)
	}
	if n := parsed.Message.Header.NumRequiredSignatures; n != 1 {
		return Fill{}, fmt.Errorf("transaction %s requires %d signers, want exactly 1", signature, n)
	}
	if res.Meta.Err != nil {
		return Fill{}, fmt.Errorf("transaction %s failed on chain: %v", signature, res.Meta.Err)
	}
	if len(res.Meta.PreBalances) == 0 || len(res.Meta.PostBalances) == 0 {
		return Fill{}, fmt.Errorf("transaction %s has no fee payer balance history", signature)
	}
	if res.Meta.PreBalances[0] > math.MaxInt64 || res.Meta.PostBalances[0] > math.MaxInt64 {
		return Fill{}, fmt.Errorf("transaction %s reports an out-of-range lamport balance", signature)
	}

	pre, preDecimals, hasPre, err := tokenTotal(res.Meta.PreTokenBalances, v.wallet, mintKey)
	if err != nil {
		return Fill{}, err
	}
	post, postDecimals, hasPost, err := tokenTotal(res.Meta.PostTokenBalances, v.wallet, mintKey)
	if err != nil {
		return Fill{}, err
	}
	if !hasPre && !hasPost {
		return Fill{}, fmt.Errorf("transaction %s has no %s balance for TRADE_WALLET", signature, mint)
	}
	decimals := postDecimals
	if !hasPost {
		decimals = preDecimals
	}

	var delta uint64
	switch side {
	case model.SideBuy:
		if post < pre {
			return Fill{}, fmt.Errorf("transaction %s decreased the %s balance: %d -> %d", signature, mint, pre, post)
		}
		delta = post - pre
	case model.SideSell:
		if pre < post {
			return Fill{}, fmt.Errorf("transaction %s increased the %s balance: %d -> %d", signature, mint, pre, post)
		}
		delta = pre - post
	default:
		return Fill{}, fmt.Errorf("unknown side %q", side)
	}
	if delta == 0 {
		return Fill{}, fmt.Errorf("transaction %s moved no %s", signature, mint)
	}

	return Fill{
		TokenRaw: delta,
		Decimals: decimals,
		SOLDelta: int64(res.Meta.PostBalances[0]) - int64(res.Meta.PreBalances[0]),
		Slot:     res.Slot,
	}, nil
}

// tokenTotal sums the raw base units of one mint held by one wallet across all
// token accounts the transaction touched. Entries without an owner cannot be
// attributed and are ignored.
func tokenTotal(balances []rpc.TokenBalance, wallet, mint solana.PublicKey) (uint64, uint8, bool, error) {
	var total uint64
	var decimals uint8
	found := false
	for _, b := range balances {
		if b.Owner == nil || !b.Owner.Equals(wallet) || !b.Mint.Equals(mint) {
			continue
		}
		if b.UiTokenAmount == nil {
			return 0, 0, false, fmt.Errorf("token balance for mint %s has no amount", mint)
		}
		raw, err := strconv.ParseUint(b.UiTokenAmount.Amount, 10, 64)
		if err != nil {
			return 0, 0, false, fmt.Errorf("token balance %q for mint %s: %w", b.UiTokenAmount.Amount, mint, err)
		}
		if total > math.MaxUint64-raw {
			return 0, 0, false, fmt.Errorf("token balance for mint %s overflows uint64", mint)
		}
		total += raw
		decimals = b.UiTokenAmount.Decimals
		found = true
	}
	return total, decimals, found, nil
}
