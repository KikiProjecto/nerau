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
		Encoding:                       solana.EncodingBase64,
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
	binding, err := bindTransaction(parsed)
	if err != nil || binding.signature != signature {
		return Fill{}, fmt.Errorf("returned transaction signature does not authenticate the requested transaction")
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

	pre, err := tokenTotal(res.Meta.PreTokenBalances, v.wallet, mintKey)
	if err != nil {
		return Fill{}, err
	}
	post, err := tokenTotal(res.Meta.PostTokenBalances, v.wallet, mintKey)
	if err != nil {
		return Fill{}, err
	}
	if !pre.walletKnown && !post.walletKnown {
		return Fill{}, fmt.Errorf("transaction %s has no %s balance for TRADE_WALLET", signature, mint)
	}
	if pre.mintKnown && post.mintKnown && pre.decimals != post.decimals {
		return Fill{}, fmt.Errorf("transaction %s has conflicting token decimals", signature)
	}
	decimals := post.decimals
	if !post.mintKnown {
		decimals = pre.decimals
	}

	var delta uint64
	switch side {
	case model.SideBuy:
		if post.total < pre.total {
			return Fill{}, fmt.Errorf("transaction %s decreased the %s balance: %d -> %d", signature, mint, pre.total, post.total)
		}
		delta = post.total - pre.total
	case model.SideSell:
		if pre.total < post.total {
			return Fill{}, fmt.Errorf("transaction %s increased the %s balance: %d -> %d", signature, mint, pre.total, post.total)
		}
		delta = pre.total - post.total
	default:
		return Fill{}, fmt.Errorf("unknown side %q", side)
	}
	if delta == 0 {
		return Fill{}, fmt.Errorf("transaction %s moved no %s", signature, mint)
	}

	return Fill{
		TokenRaw:      delta,
		Decimals:      decimals,
		SOLDelta:      int64(res.Meta.PostBalances[0]) - int64(res.Meta.PreBalances[0]),
		Slot:          res.Slot,
		MessageDigest: binding.messageDigest,
	}, nil
}

type tokenBalanceObservation struct {
	total       uint64
	decimals    uint8
	mintKnown   bool
	walletKnown bool
}

// tokenTotal sums the raw base units of one mint held by one wallet across all
// token accounts the transaction touched. A requested-mint entry without an
// owner cannot be attributed safely and makes the observation unavailable.
func tokenTotal(balances []rpc.TokenBalance, wallet, mint solana.PublicKey) (tokenBalanceObservation, error) {
	var observation tokenBalanceObservation
	accounts := make(map[uint16]struct{}, len(balances))
	for _, b := range balances {
		if !b.Mint.Equals(mint) {
			continue
		}
		if _, duplicate := accounts[b.AccountIndex]; duplicate {
			return tokenBalanceObservation{}, fmt.Errorf("token balance for mint %s repeats an account", mint)
		}
		accounts[b.AccountIndex] = struct{}{}
		if b.Owner == nil {
			return tokenBalanceObservation{}, fmt.Errorf("token balance for mint %s has no owner", mint)
		}
		if b.UiTokenAmount == nil {
			return tokenBalanceObservation{}, fmt.Errorf("token balance for mint %s has no amount", mint)
		}
		raw, err := strconv.ParseUint(b.UiTokenAmount.Amount, 10, 64)
		if err != nil || strconv.FormatUint(raw, 10) != b.UiTokenAmount.Amount {
			return tokenBalanceObservation{}, fmt.Errorf("token balance for mint %s has a noncanonical raw amount", mint)
		}
		if observation.mintKnown && observation.decimals != b.UiTokenAmount.Decimals {
			return tokenBalanceObservation{}, fmt.Errorf("token balance for mint %s has conflicting decimals", mint)
		}
		observation.mintKnown, observation.decimals = true, b.UiTokenAmount.Decimals
		if !b.Owner.Equals(wallet) {
			continue
		}
		if observation.total > math.MaxUint64-raw {
			return tokenBalanceObservation{}, fmt.Errorf("token balance for mint %s overflows uint64", mint)
		}
		observation.total += raw
		observation.walletKnown = true
	}
	return observation, nil
}
