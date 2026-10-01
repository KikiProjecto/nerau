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
