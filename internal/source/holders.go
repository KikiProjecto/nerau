package source

import (
	"context"
	"fmt"
	"math/big"
	"sort"
	"time"

	"github.com/gagliardetto/solana-go"

	"nerau/internal/model"
)

// RPCBubble computes holder concentration ourselves using public RPC. A
// largest-20-account sample cannot prove owner concentration: an owner may
// split holdings across many accounts. Only a complete scan is accepted here.
type RPCBubble struct{ Mint *RPCMintSecurity }

func (s *RPCBubble) Analyze(ctx context.Context, mint string, chain model.Chain) (*model.BubbleReport, error) {
	if chain != model.ChainSolana {
		return nil, fmt.Errorf("Solana is the only supported chain")
	}
	if s == nil || s.Mint == nil {
		return nil, fmt.Errorf("%w: holder RPC not configured", model.ErrUnavailable)
	}
	state, err := s.Mint.readMint(ctx, mint)
	if err != nil {
		return nil, err
	}
	info := state.Result.Value.Data.Parsed.Info
	if state.Result.Context.Slot == 0 || info.Supply == nil || info.Decimals == nil || *info.Decimals < 0 || *info.Decimals > 255 {
		return nil, fmt.Errorf("%w: mint supply/context missing", model.ErrUnavailable)
	}
	supply, err := rawAmount(*info.Supply)
	if err != nil || supply.Sign() == 0 {
		return nil, fmt.Errorf("%w: mint supply invalid", model.ErrUnavailable)
	}
	report := &model.BubbleReport{SupplyRaw: *info.Supply, SupplyDecimals: model.Ptr(*info.Decimals), SupplySlot: state.Result.Context.Slot, ObservedAt: time.Now().UTC()}
	filters := []any{map[string]any{"memcmp": map[string]any{"offset": 0, "bytes": mint}}}
	program := state.Result.Value.Owner
	if program == splTokenProgramID {
		filters = append(filters, map[string]any{"dataSize": 165})
	}
	request := accountInfoRequest{JSONRPC: "2.0", ID: 1, Method: "getProgramAccounts", Params: []any{program, map[string]any{
		"encoding": "jsonParsed", "commitment": "confirmed", "withContext": true, "minContextSlot": state.Result.Context.Slot, "filters": filters,
	}}}
	var response struct {
		JSONRPC string `json:"jsonrpc"`
		ID      *int   `json:"id"`
		Error   *struct {
			Code int `json:"code"`
		} `json:"error"`
		Result *struct {
			Context struct {
				Slot uint64 `json:"slot"`
			} `json:"context"`
			Value []struct {
				Pubkey  string `json:"pubkey"`
				Account struct {
					Owner string `json:"owner"`
					Data  struct {
						Parsed struct {
							Type string `json:"type"`
							Info struct {
								Mint        string `json:"mint"`
								Owner       string `json:"owner"`
								TokenAmount struct {
									Amount   *string `json:"amount"`
									Decimals *int    `json:"decimals"`
								} `json:"tokenAmount"`
							} `json:"info"`
						} `json:"parsed"`
					} `json:"data"`
				} `json:"account"`
			} `json:"value"`
		} `json:"result"`
	}
	if err := s.Mint.api.postJSON(ctx, s.Mint.endpoint, nil, request, &response); err != nil {
		return report, fmt.Errorf("holder scan: %w", err)
	}
	if response.JSONRPC != "2.0" || response.ID == nil || *response.ID != 1 || response.Error != nil || response.Result == nil || response.Result.Context.Slot < state.Result.Context.Slot || len(response.Result.Value) == 0 {
		return report, fmt.Errorf("%w: holder scan incomplete or invalid", model.ErrUnavailable)
	}
	owners := make(map[string]*big.Int)
	seen := make(map[string]bool)
	total := new(big.Int)
	for _, entry := range response.Result.Value {
		a := entry.Account
		i := a.Data.Parsed.Info
		if _, err := solana.PublicKeyFromBase58(entry.Pubkey); err != nil || seen[entry.Pubkey] {
			return report, fmt.Errorf("%w: duplicate or invalid token account", model.ErrUnavailable)
		}
		seen[entry.Pubkey] = true
		if _, err := solana.PublicKeyFromBase58(i.Owner); err != nil || a.Owner != program || a.Data.Parsed.Type != "account" || i.Mint != mint || i.TokenAmount.Amount == nil || i.TokenAmount.Decimals == nil || *i.TokenAmount.Decimals != *info.Decimals {
			return report, fmt.Errorf("%w: malformed holder account", model.ErrUnavailable)
		}
		amount, err := rawAmount(*i.TokenAmount.Amount)
		if err != nil {
			return report, err
		}
		total.Add(total, amount)
		if total.Cmp(supply) > 0 {
			return report, fmt.Errorf("%w: holder balances exceed supply", model.ErrUnavailable)
		}
		if amount.Sign() == 0 {
			continue
		}
		if owners[i.Owner] == nil {
			owners[i.Owner] = new(big.Int)
		}
		owners[i.Owner].Add(owners[i.Owner], amount)
	}
	if total.Cmp(supply) != 0 {
		return report, fmt.Errorf("%w: holder balances do not reconcile with supply", model.ErrUnavailable)
	}
	balances := make([]*big.Int, 0, len(owners))
	for _, balance := range owners {
		balances = append(balances, balance)
	}
	sort.Slice(balances, func(i, j int) bool { return balances[i].Cmp(balances[j]) > 0 })
	top := new(big.Int)
	for _, balance := range balances[:min(10, len(balances))] {
		top.Add(top, balance)
	}
	pct, _ := new(big.Rat).SetFrac(new(big.Int).Mul(top, big.NewInt(100)), supply).Float64()
	// No exclusion of pool, burn, or vault accounts without proof. No cluster
	// inference from a mere ownership scan; required linkage fields stay nil.
	report.Top10Pct, report.HolderCount = model.Ptr(pct), model.Ptr(len(owners))
	return report, nil
}

func rawAmount(raw string) (*big.Int, error) {
	if raw == "" || len(raw) > 20 {
		return nil, fmt.Errorf("%w: invalid raw token amount", model.ErrUnavailable)
	}
	for _, c := range raw {
		if c < '0' || c > '9' {
			return nil, fmt.Errorf("%w: malformed raw token amount", model.ErrUnavailable)
		}
	}
	n, ok := new(big.Int).SetString(raw, 10)
	if !ok || n.BitLen() > 64 {
		return nil, fmt.Errorf("%w: raw token amount overflow", model.ErrUnavailable)
	}
	return n, nil
}
