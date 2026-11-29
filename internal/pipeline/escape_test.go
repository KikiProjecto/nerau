package pipeline

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"nerau/internal/config"
	"nerau/internal/exec"
	"nerau/internal/model"
	"nerau/internal/source"
)

func TestEscapeSeverityScoresPostEntryChanges(t *testing.T) {
	pos := model.Position{EntrySecurityKnown: true, EntryMintRevoked: true, EntryTop10Pct: 10}
	cases := []struct {
		name string
		sec  *model.SecurityReport
		bub  *model.BubbleReport
		want int
	}{
		{"honeypot enabled", &model.SecurityReport{Honeypot: model.Ptr(true), MintRevoked: model.Ptr(true)}, nil, 70},
		{"mint authority back", &model.SecurityReport{MintRevoked: model.Ptr(false)}, nil, 55},
		{"honeypot and mint", &model.SecurityReport{Honeypot: model.Ptr(true), MintRevoked: model.Ptr(false)}, nil, 125},
		{"top10 rose 20pp", nil, &model.BubbleReport{Top10Pct: model.Ptr(float64(30))}, 22},
		{"top10 rose 10pp", nil, &model.BubbleReport{Top10Pct: model.Ptr(float64(20))}, 0},
		{"no change", &model.SecurityReport{MintRevoked: model.Ptr(true)}, &model.BubbleReport{Top10Pct: model.Ptr(float64(10))}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			severity, detail := escapeSeverity(pos, tc.sec, tc.bub)
			if severity != tc.want {
				t.Fatalf("severity = %d (%s), want %d", severity, detail, tc.want)
			}
			if severity > 0 && detail == "" {
				t.Fatal("positive severity without a reason")
			}
		})
	}
}

func TestHoneypotAloneCrossesEscapeThreshold(t *testing.T) {
	pos := model.Position{EntrySecurityKnown: true, EntryMintRevoked: true}
	severity, _ := escapeSeverity(pos, &model.SecurityReport{Honeypot: model.Ptr(true), MintRevoked: model.Ptr(true)}, nil)
	if severity < escapeSeverityThreshold {
		t.Fatalf("severity = %d, want at least %d for a new honeypot", severity, escapeSeverityThreshold)
	}
}

func TestEscapeSeveritySkipsPositionsWithoutSnapshot(t *testing.T) {
	pos := model.Position{EntryMintRevoked: true}
	if severity, _ := escapeSeverity(pos, &model.SecurityReport{Honeypot: model.Ptr(true)}, nil); severity != 0 {
		t.Fatalf("legacy position scored %d, want 0", severity)
	}
}

type failingMarket struct{ err error }

func (f failingMarket) Metrics(context.Context, string, model.Chain) (*model.MarketMetrics, error) {
	return nil, f.err
}

type staticSecurity struct{ report *model.SecurityReport }

func (s staticSecurity) Check(context.Context, string, model.Chain) (*model.SecurityReport, error) {
	return s.report, nil
}

type staticBubble struct{ report *model.BubbleReport }

func (s staticBubble) Analyze(context.Context, string, model.Chain) (*model.BubbleReport, error) {
	return s.report, nil
}

type recordingExecutor struct {
	sells []model.TradeRequest
	fill  *model.TradeResult
}

func (r *recordingExecutor) Buy(context.Context, model.TradeRequest) (*model.TradeResult, error) {
	return nil, errors.New("unexpected buy")
}

func (r *recordingExecutor) Sell(_ context.Context, req model.TradeRequest) (*model.TradeResult, error) {
	r.sells = append(r.sells, req)
	if r.fill != nil {
		copy := *r.fill
		return &copy, nil
	}
	if req.USDQuote != nil && req.PriceUSD > 0 {
		return (exec.MockExecutor{}).Sell(context.Background(), req)
	}
	return &model.TradeResult{
		Chain: req.Chain, Token: req.Token, Side: req.Side,
		Signature: "local-confirmed-sell", Verified: true,
		// A deterministic verified dust fill, independent of the request's
		// estimate. This exercises exits with no market/conversion available.
		AmountSOL: -0.000005, AmountToken: req.AmountToken,
		PriceSOL: -0.000005 / req.AmountToken, At: time.Now().UTC(),
	}, nil
}

type recordingNotifier struct{ notes []model.Notification }

func (r *recordingNotifier) Notify(_ context.Context, n model.Notification) error {
	r.notes = append(r.notes, n)
	return nil
}

func TestManagePositionEscapesWhenPriceFeedIsDown(t *testing.T) {
	ctx := context.Background()
	store := newMemPositions()
	opened := model.Position{
		ChatID: 7, Chain: model.ChainSolana, Token: "mint-a",
		EntryPriceUSD: 0.001, Quantity: 100, CostSOL: 0.1, PeakPriceUSD: 0.001,
		OpenedAt: time.Now().UTC(), EntrySecurityKnown: true,
		EntryMintRevoked: true, EntryTop10Pct: 10,
	}
	opened.EntryPriceSOL = opened.EntryPriceUSD / 150
	opened.EntryUSDQuote = &model.NativePrice{USDPerSOL: 150, ObservedAt: opened.OpenedAt}
	if ok, err := store.OpenPosition(ctx, opened); err != nil || !ok {
		t.Fatalf("open position: ok=%v err=%v", ok, err)
	}
	positions, _ := store.Positions(ctx, 7)
	pos := positions[0]

	exec := &recordingExecutor{}
	notes := &recordingNotifier{}
	pipe := &Pipeline{
		cfg: &config.Config{TelegramChatID: 7, Risk: testRisk()},
		sources: source.Set{
			Market:   failingMarket{err: errors.New("rpc down")},
			Security: staticSecurity{report: &model.SecurityReport{Honeypot: model.Ptr(true), MintRevoked: model.Ptr(false)}},
			Bubble:   staticBubble{report: &model.BubbleReport{Top10Pct: model.Ptr(float64(10))}},
		},
		executor:  exec,
		notifier:  notes,
		positions: store,
	}
	settings := model.Settings{ChatID: 7, SlippagePct: 5, JitoTipSOL: 0.001}
	pipe.managePosition(ctx, settings, pos, time.Now().UTC(), map[int64]*stalePosition{}, map[int64]bool{})

	if len(exec.sells) != 1 {
		t.Fatalf("sells = %d, want one emergency sell", len(exec.sells))
	}
	if !strings.HasPrefix(exec.sells[0].Reason, "security escape:") {
		t.Fatalf("reason = %q, want security escape", exec.sells[0].Reason)
	}
	if exec.sells[0].AmountToken != pos.Quantity {
		t.Fatalf("sell quantity = %v, want %v", exec.sells[0].AmountToken, pos.Quantity)
	}
	remaining, _ := store.Positions(ctx, 7)
	if len(remaining) != 0 {
		t.Fatalf("positions = %+v, want ledger closed", remaining)
	}
	if len(notes.notes) != 2 || notes.notes[0].Kind != "error" || notes.notes[1].Kind != "exit" {
		t.Fatalf("notifications = %+v, want an unavailable-data alert and an exit from known unsafe evidence", notes.notes)
	}
}

type closeFailureStore struct{ positionStore }

func (s closeFailureStore) ClosePosition(context.Context, int64, float64, time.Time) error {
	return errors.New("ledger offline")
}

func TestFilledSellIsNotRepeatedAfterLedgerFailure(t *testing.T) {
	ctx := context.Background()
	store := newMemPositions()
	store.OpenPosition(ctx, model.Position{ChatID: 7, Token: "mint-a", Chain: model.ChainSolana, Quantity: 100, CostSOL: 0.1, EntryPriceUSD: 1})
	positions, _ := store.Positions(ctx, 7)
	ex := &recordingExecutor{}
	p := &Pipeline{positions: closeFailureStore{store}, executor: ex, notifier: &recordingNotifier{}}
	for range 2 {
		p.exitPosition(ctx, model.Settings{ChatID: 7}, positions[0], time.Now(), 1, "test exit")
	}
	if len(ex.sells) != 1 {
		t.Fatalf("sold %d times after ledger failure", len(ex.sells))
	}
}

func TestUnknownAuthorityDoesNotInventSecurityChange(t *testing.T) {
	p := model.Position{EntrySecurityKnown: true, EntryMintRevoked: true}
	if severity, _ := escapeSeverity(p, &model.SecurityReport{}, &model.BubbleReport{}); severity != 0 {
		t.Fatalf("unknown fields invented severity=%d", severity)
	}
}
