package source

import "testing"

func bal(owner, mint, raw string) tokenBalance {
	var b tokenBalance
	b.Owner = owner
	b.Mint = mint
	b.UI.Amount = raw
	return b
}

func TestDiffBalancesPicksLargestIncrease(t *testing.T) {
	wallets := map[string]struct{}{"KOL1": {}, "KOL2": {}}
	pre := []tokenBalance{bal("KOL1", "MINT", "0"), bal("KOL2", "MINT", "500")}
	post := []tokenBalance{bal("KOL1", "MINT", "1000"), bal("KOL2", "MINT", "700"), bal("STRANGER", "MINT", "99999")}

	mint, owner, delta, err := diffBalances(pre, post, wallets)
	if err != nil {
		t.Fatalf("diffBalances: %v", err)
	}
	if mint != "MINT" || owner != "KOL1" || delta != 1000 {
		t.Fatalf("got (%s, %s, %d), want (MINT, KOL1, 1000)", mint, owner, delta)
	}
}

func TestDiffBalancesIgnoresSellsAndUntrackedWallets(t *testing.T) {
	wallets := map[string]struct{}{"KOL1": {}}
	pre := []tokenBalance{bal("KOL1", "MINT", "1000")}
	post := []tokenBalance{bal("KOL1", "MINT", "400"), bal("RANDOM", "MINT", "1000")}

	if _, _, _, err := diffBalances(pre, post, wallets); err == nil {
		t.Fatal("a sell and an untracked wallet were reported as a buy")
	}
}

func TestDiffBalancesIgnoresQuoteMints(t *testing.T) {
	wallets := map[string]struct{}{"KOL1": {}}
	pre := []tokenBalance{bal("KOL1", usdcMint, "100")}
	post := []tokenBalance{bal("KOL1", usdcMint, "500")}

	if _, _, _, err := diffBalances(pre, post, wallets); err == nil {
		t.Fatal("stablecoin balance increase reported as a token buy")
	}
}

func TestSpentQuoteRequiresPayment(t *testing.T) {
	keys := []accountKey{{PubKey: "KOL"}}
	solSpend := &txMeta{Fee: 5000, PreBalances: []uint64{1_000_000}, PostBalances: []uint64{900_000}}
	if !spentQuote(solSpend, keys, "KOL") {
		t.Fatal("SOL spend above the fee was not detected")
	}
	feeOnly := &txMeta{Fee: 5000, PreBalances: []uint64{1_000_000}, PostBalances: []uint64{995_000}}
	if spentQuote(feeOnly, keys, "KOL") {
		t.Fatal("fee-only balance decrease counted as a buy")
	}
	stablecoin := &txMeta{
		PreTokenBalances:  []tokenBalance{bal("KOL", usdcMint, "100")},
		PostTokenBalances: []tokenBalance{bal("KOL", usdcMint, "40")},
	}
	if !spentQuote(stablecoin, nil, "KOL") {
		t.Fatal("stablecoin spend not detected")
	}
	receiveOnly := &txMeta{
		PreTokenBalances:  []tokenBalance{bal("KOL", usdcMint, "40")},
		PostTokenBalances: []tokenBalance{bal("KOL", usdcMint, "100")},
	}
	if spentQuote(receiveOnly, nil, "KOL") {
		t.Fatal("stablecoin received counted as a buy")
	}
}
