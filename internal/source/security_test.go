package source

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"nerau/internal/config"
	"nerau/internal/model"
)

func securityFixture(t *testing.T, body string) *model.SecurityReport {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" || r.URL.RawQuery != "" {
			t.Error("public report must not request credentials/paid refresh")
		}
		w.Write([]byte(body))
	}))
	defer srv.Close()
	s := &HTTPSecurity{api: NewAPIClient(time.Second), cfg: &config.Config{APIs: config.APIs{RugCheck: srv.URL}}}
	r, err := s.Check(context.Background(), testMint, model.ChainSolana)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestSecurityMissingValuesRemainUnknown(t *testing.T) {
	r := securityFixture(t, `{"creator":"dev","token":{"mintAuthority":null,"freezeAuthority":null,"supply":100},"risks":[]}`)
	if r.MintRevoked == nil || !*r.MintRevoked || r.FreezeRevoked == nil || !*r.FreezeRevoked {
		t.Fatal("explicit null authority not recognized")
	}
	if r.DevHoldPct != nil || r.BuyTaxPct != nil || r.SellTaxPct != nil || r.Honeypot != nil || r.LPLockedPct != nil {
		t.Fatalf("missing data became a verdict: %+v", r)
	}
	if !errors.Is(r.Validate(), model.ErrUnavailable) {
		t.Fatal("partial report must not pass")
	}
}

func TestSecurityRejectsEmptyAndMalformedAuthority(t *testing.T) {
	for _, raw := range []string{`{}`, `{"mintAuthority":"","freezeAuthority":0}`, `{"mintAuthority":"   ","freezeAuthority":true}`} {
		r := securityFixture(t, `{"token":`+raw+`}`)
		if r.MintRevoked != nil || r.FreezeRevoked != nil {
			t.Fatal("malformed authority considered a measurement")
		}
	}
}

func TestSecurityRejectsConflictingRugCheckMintBeforeProjectingObservations(t *testing.T) {
	const otherMint = "11111111111111111111111111111112"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/tokens/"+testMint+"/report" {
			t.Errorf("unexpected RugCheck path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"mint":"` + otherMint + `","creator":"dev","creatorBalance":5,"token":{"mintAuthority":null,"freezeAuthority":null,"supply":100},"risks":[{"name":"honeypot","description":"fixture"}],"markets":[{"lp":{"lpLockedPct":80}}]}`))
	}))
	defer srv.Close()

	s := &HTTPSecurity{api: NewAPIClient(time.Second), cfg: &config.Config{APIs: config.APIs{RugCheck: srv.URL}}}
	report, err := s.Check(context.Background(), testMint, model.ChainSolana)
	if err == nil || !errors.Is(err, model.ErrUnavailable) {
		t.Fatalf("conflicting RugCheck identity was accepted: report=%+v err=%v", report, err)
	}
	if report != nil {
		t.Fatalf("conflicting report projected runtime observations: %+v", report)
	}
}

func TestSecurityDevHoldAndWorstMarketLock(t *testing.T) {
	r := securityFixture(t, `{"creator":"dev","creatorBalance":5,"token":{"supply":100},"markets":[{"lp":{"lpLockedPct":100}},{"lp":{"lpLockedPct":40}}]}`)
	if r.DevHoldPct == nil || *r.DevHoldPct != 5 || r.LPLockedPct == nil || *r.LPLockedPct != 40 {
		t.Fatalf("wrong report: %+v", r)
	}
	for _, body := range []string{
		`{"creator":"dev","creatorBalance":-1,"token":{"supply":100}}`,
		`{"creator":"dev","creatorBalance":101,"token":{"supply":100}}`,
		`{"creator":"dev","creatorBalance":0,"token":{}}`,
	} {
		if r := securityFixture(t, body); r.DevHoldPct != nil {
			t.Fatal("invalid dev holding accepted")
		}
	}
	for _, markets := range []string{`[{"lp":{"lpLockedPct":100}},{}]`, `[{"lp":{"lpLockedPct":101}}]`, `[{"lp":{"lpLockedPct":-1}}]`} {
		if r := securityFixture(t, `{"markets":`+markets+`}`); r.LPLockedPct != nil {
			t.Fatal("malformed/missing LP coverage accepted")
		}
	}
}
