package pipeline

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"nerau/internal/config"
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
		{"honeypot enabled", &model.SecurityReport{Honeypot: true, MintRevoked: true}, nil, 70},
		{"mint authority back", &model.SecurityReport{MintRevoked: false}, nil, 55},
		{"honeypot and mint", &model.SecurityReport{Honeypot: true, MintRevoked: false}, nil, 125},
		{"top10 rose 20pp", nil, &model.BubbleReport{Top10Pct: 30}, 22},
		{"top10 rose 10pp", nil, &model.BubbleReport{Top10Pct: 20}, 0},
		{"no change", &model.SecurityReport{MintRevoked: true}, &model.BubbleReport{Top10Pct: 10}, 0},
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
	severity, _ := escapeSeverity(pos, &model.SecurityReport{Honeypot: true, MintRevoked: true}, nil)
	if severity < escapeSeverityThreshold {
		t.Fatalf("severity = %d, want at least %d for a new honeypot", severity, escapeSeverityThreshold)
	}
}

func TestEscapeSeveritySkipsPositionsWithoutSnapshot(t *testing.T) {
	pos := model.Position{EntryMintRevoked: true}
	if severity, _ := escapeSeverity(pos, &model.SecurityReport{Honeypot: true}, nil); severity != 0 {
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

type recordingExecutor struct{ sells []model.TradeRequest }

func (r *recordingExecutor) Buy(context.Context, model.TradeRequest) (*model.TradeResult, error) {
	return nil, errors.New("unexpected buy")
}

func (r *recordingExecutor) Sell(_ context.Context, req model.TradeRequest) (*model.TradeResult, error) {
	r.sells = append(r.sells, req)
	return &model.TradeResult{
		Chain: req.Chain, Token: req.Token, Side: req.Side,
		AmountSOL: req.AmountSOL, AmountToken: req.AmountToken, At: time.Now().UTC(),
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
			Security: staticSecurity{report: &model.SecurityReport{Honeypot: true, MintRevoked: false}},
			Bubble:   staticBubble{report: &model.BubbleReport{Top10Pct: 10}},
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
	if len(notes.notes) != 1 || notes.notes[0].Kind != "exit" {
		t.Fatalf("notifications = %+v, want one exit", notes.notes)
	}
}
