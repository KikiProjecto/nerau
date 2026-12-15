package telegram

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/PaulSonOfLars/gotgbot/v2"

	"nerau/internal/model"
	"nerau/internal/store"
)

func TestErrorNotificationNeverLooksLikeSuccessfulPnL(t *testing.T) {
	text := render(model.Notification{
		Kind: "error", Text: "ledger <offline>",
		Trade: &model.TradeResult{Side: model.SideSell, Simulated: true, PnLSOL: 12.5},
	})
	if !strings.Contains(text, "RECONCILIATION REQUIRED") || !strings.Contains(text, "SIMULATED") || !strings.Contains(text, "ledger &lt;offline&gt;") {
		t.Fatalf("error status, mode, or HTML escaping missing: %q", text)
	}
	for _, misleading := range []string{"P&amp;L", "12.5000", "<b>SELL", "Why:"} {
		if strings.Contains(text, misleading) {
			t.Fatalf("error notification rendered a success-looking trade field %q: %s", misleading, text)
		}
	}
}

func TestUnfilledWarningDoesNotClaimAccountingFailure(t *testing.T) {
	text := render(model.Notification{Kind: "error", Text: "mark <unavailable>, no fill, reconcile feed"})
	if !strings.HasPrefix(text, "<b>WARNING</b>") || strings.Contains(text, "RECONCILIATION REQUIRED") || !strings.Contains(text, "mark &lt;unavailable&gt;, no fill") {
		t.Fatalf("misleading unfilled warning: %s", text)
	}
}

func TestReconciliationCanBeRequiredWithoutAReceipt(t *testing.T) {
	text := render(model.Notification{Kind: "error", ReconciliationRequired: true, Text: "outcome <unknown>"})
	if text != "<b>RECONCILIATION REQUIRED</b>\noutcome &lt;unknown&gt;" {
		t.Fatalf("unverified submission lost its status: %s", text)
	}
}

type fixedProcessStats struct{ value Stats }

func (s fixedProcessStats) Stats(context.Context) Stats { return s.value }
func (s fixedProcessStats) ProcessStats() Stats         { return s.value }
func (fixedProcessStats) OperatorSettings(context.Context, int64) (model.OperatorSettings, error) {
	return model.OperatorSettings{}, model.ErrUnavailable
}

func (fixedProcessStats) SimulatedPortfolio(context.Context, int64) (*model.SimulatedPortfolio, error) {
	return nil, model.ErrUnavailable
}

type portfolioFixture struct {
	fixedProcessStats
	view *model.SimulatedPortfolio
	err  error
}

func (f portfolioFixture) SimulatedPortfolio(_ context.Context, chatID int64) (*model.SimulatedPortfolio, error) {
	if chatID != 42 {
		return nil, model.ErrUnavailable
	}
	return f.view, f.err
}

func TestSimulationCommandsUseOnlyMemoryLedger(t *testing.T) {
	for _, tc := range []struct {
		name           string
		view           *model.SimulatedPortfolio
		err            error
		positions, pnl string
	}{
		{"open", &model.SimulatedPortfolio{Open: []model.Position{{Token: "<held>", CostSOL: 0.1, Quantity: 15, OpenedAt: time.Unix(123, 0)}}, Closed: 1, RealizedPnLSOL: -0.05, ReconciliationRequired: true}, nil, "&lt;held&gt;", "-0.0500 SOL"},
		{"empty", &model.SimulatedPortfolio{}, nil, "No open positions recorded", "+0.0000 SOL"},
		{"unavailable", nil, model.ErrUnavailable, "Position ledger unavailable", "PnL unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			events := []string{}
			client := &settingCallbackClient{events: &events}
			api := &gotgbot.Bot{BotClient: client}
			// A query against this uninitialized store would fail the test.
			b := New("", 42, nil, &store.Postgres{}, portfolioFixture{view: tc.view, err: tc.err})
			if err := b.guarded(b.onPositions)(api, settingCommandContext(api, "positions", 42, "private")); err != nil {
				t.Fatal(err)
			}
			if err := b.guarded(b.onPnL)(api, settingCommandContext(api, "pnl", 42, "private")); err != nil {
				t.Fatal(err)
			}
			if len(client.requests) != 2 {
				t.Fatalf("expected two replies, got %d", len(client.requests))
			}
			for i, want := range []string{tc.positions, tc.pnl} {
				text, _ := client.requests[i].params["text"].(string)
				if !strings.Contains(text, want) || strings.Contains(text, "Persisted") || strings.Contains(text, "<held>") {
					t.Fatalf("wrong ledger, escaping or value: %q", text)
				}
				if tc.err != nil {
					if strings.Contains(text, "SOL") || strings.Contains(text, "No open") {
						t.Fatalf("unavailable ledger presented as empty: %q", text)
					}
				} else if !strings.Contains(text, "SIMULATED") || !strings.Contains(text, "This process only") || tc.view.ReconciliationRequired != strings.Contains(text, "Reconciliation required") {
					t.Fatalf("mode or hold missing: %q", text)
				}
			}
		})
	}
}

func TestOperatorUnknownAndHoldRemainVisible(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stats Stats
		want  string
	}{
		{"unknown", Stats{UnresolvedTokens: 1, PendingExits: 1}, "Unresolved tokens: 1"},
		{"failed write", Stats{AccountingHold: true}, "Accounting hold: yes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			events := []string{}
			client := &settingCallbackClient{events: &events}
			api := &gotgbot.Bot{BotClient: client}
			st := tc.stats
			st.Trades, st.Simulated = 1, true
			b := New("", 42, nil, nil, fixedProcessStats{st})
			b.settingsStore = &callbackSettingStore{value: callbackSettingsFixture()}
			if err := runSettingCommand(b, api, "resume", 42, "private"); err != nil {
				t.Fatal(err)
			}
			if err := b.onStatus(api, settingCommandContext(api, "status", 42, "private")); err != nil {
				t.Fatal(err)
			}
			if len(client.requests) != 2 {
				t.Fatalf("got %d replies", len(client.requests))
			}
			resume, _ := client.requests[0].params["text"].(string)
			status, _ := client.requests[1].params["text"].(string)
			if !strings.Contains(resume, "holds still apply") || strings.Contains(resume, "New buys are enabled") {
				t.Fatalf("misleading resume: %q", resume)
			}
			for _, want := range []string{tc.want, "New buys blocked", "SIMULATED", "Valid buy receipts: 1", "Entries recorded: 0", "Position exits recorded: 0"} {
				if !strings.Contains(status, want) {
					t.Fatalf("status missing %q: %s", want, status)
				}
			}
		})
	}
}
