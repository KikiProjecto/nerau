package telegram

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/PaulSonOfLars/gotgbot/v2"
	"github.com/PaulSonOfLars/gotgbot/v2/ext"

	"nerau/internal/config"
	"nerau/internal/model"
	"nerau/internal/pipeline"
	"nerau/internal/source"
)

func operatorReply(t *testing.T, b *Bot, command string, chatID int64, chatType string) (string, bool) {
	t.Helper()
	client := &settingCallbackClient{events: new([]string)}
	api := &gotgbot.Bot{BotClient: client}
	handlers := map[string]func(*gotgbot.Bot, *ext.Context) error{
		"start": b.onStart, "settings": b.onSettings, "status": b.onStatus,
	}
	if err := b.guarded(handlers[command])(api, settingCommandContext(api, command, chatID, chatType)); err != nil {
		t.Fatal(err)
	}
	if len(client.requests) != 1 || client.requests[0].method != "sendMessage" {
		t.Fatalf("expected one response to /%s, got %+v", command, client.requests)
	}
	params := client.requests[0].params
	text, _ := params["text"].(string)
	return text, params["reply_markup"] != nil
}

type operatorViewFixture struct {
	fixedProcessStats
	view          model.OperatorSettings
	err           error
	reads, probes int
}

func (f *operatorViewFixture) OperatorSettings(_ context.Context, chatID int64) (model.OperatorSettings, error) {
	if chatID != 42 {
		panic("unexpected operator")
	}
	f.reads++
	return f.view, f.err
}

func (f *operatorViewFixture) Stats(context.Context) Stats {
	f.probes++
	return f.value
}

func TestOperatorDisplaysPreserveHoldAcrossReadFailureAndRecovery(t *testing.T) {
	for _, command := range []string{"start", "settings", "status"} {
		t.Run(command, func(t *testing.T) {
			row := callbackSettingsFixture()
			row.EngineRunning = true
			f := &operatorViewFixture{view: model.OperatorSettings{Effective: row, FromStore: true}, err: errors.New("private fixture detail")}
			f.value = Stats{AccountingHold: true, UnresolvedTokens: 1, Simulated: true}
			b := New("", 42, nil, nil, f)
			store := &callbackSettingStore{value: row}
			b.settingsStore = store
			check := func() (string, bool) {
				t.Helper()
				text, keyboard := operatorReply(t, b, command, 42, "private")
				for _, want := range []string{"Accounting hold: yes", "Unresolved tokens: 1", "New buys blocked pending reconciliation", "SIMULATED"} {
					if !strings.Contains(text, want) {
						t.Fatalf("missing %q in %q", want, text)
					}
				}
				return text, keyboard
			}
			for _, failure := range []string{"error", "wrong row"} {
				if failure == "wrong row" {
					f.err = nil
					f.view.Effective.ChatID++
				}
				text, keyboard := check()
				if keyboard || !strings.Contains(text, "Engine setting: <b>unavailable</b>") {
					t.Fatalf("%s: stale state or controls: %q", failure, text)
				}
				for _, unwanted := range []string{"private fixture detail", "running", "stopped", "Auto-buy", "Min score", "Tap a value", "/pause", "/resume"} {
					if strings.Contains(text, unwanted) {
						t.Fatalf("%s: exposed %q in %q", failure, unwanted, text)
					}
				}
			}
			f.view.Effective = callbackSettingsFixture()
			text, keyboard := check()
			if !strings.Contains(text, "PostgreSQL") || !strings.Contains(text, "New buys paused") || (command == "settings") != keyboard || (command == "start") != strings.Contains(text, "/resume") {
				t.Fatalf("missing pause or incorrect controls: %q", text)
			}
			if command != "status" && !strings.Contains(text, "Min score: <b>99</b>") {
				t.Fatalf("stored value missing: %q", text)
			}
			f.view.Effective = row
			b.settingsStore = nil
			text, keyboard = check()
			if keyboard || !strings.Contains(text, "PostgreSQL (read-only)") || !strings.Contains(text, "Engine setting: <b>running</b>") || strings.Contains(text, "/resume") || strings.Contains(text, "Tap a value") {
				t.Fatalf("incorrect read-only state: %q", text)
			}
			wantProbes := 0
			if command == "status" {
				wantProbes = 4
			}
			if _, updates, _ := store.snapshot(); len(updates) != 0 || f.reads != 4 || f.probes != wantProbes {
				t.Fatalf("unexpected effects: reads=%d pings=%d writes=%d", f.reads, f.probes, len(updates))
			}
		})
	}
}

func TestOperatorDisplayGuardsAndCancellation(t *testing.T) {
	f := &operatorViewFixture{view: model.OperatorSettings{Effective: callbackSettingsFixture(), FromStore: true}}
	b := New("", 42, nil, nil, f)
	for _, command := range []string{"start", "settings", "status"} {
		for _, tc := range []struct {
			id             int64
			chatType, want string
		}{{43, "private", "not authorized"}, {42, "group", "only accepted in a private chat"}} {
			text, keyboard := operatorReply(t, b, command, tc.id, tc.chatType)
			if keyboard || !strings.Contains(text, tc.want) || strings.Contains(text, "Engine setting") {
				t.Fatalf("bad authorization response: %q", text)
			}
		}
	}
	_, cancel := b.startRunContext(t.Context())
	cancel()
	client := &settingCallbackClient{events: new([]string)}
	api := &gotgbot.Bot{BotClient: client}
	if err := b.guarded(b.onStatus)(api, settingCommandContext(api, "status", 42, "private")); !errors.Is(err, context.Canceled) || len(client.requests) != 0 || f.reads != 0 || f.probes != 0 {
		t.Fatalf("unexpected effects: err=%v sends=%d reads=%d probes=%d", err, len(client.requests), f.reads, f.probes)
	}
}

func TestOperatorDisplaysConfiguredSettings(t *testing.T) {
	cfg := &config.Config{
		TelegramChatID: 42,
		Trade:          config.Trade{DryRun: true, AmountSOL: 0.01234, SlippagePct: 1.75, TipSOL: 0.00001},
		Limits:         config.Limits{MinScore: 94, MinKOLs: 5, MaxTokenAgeMin: 17},
	}
	p := pipeline.New(cfg, source.Set{}, nil, nil, nil, nil, nil, nil)
	b := New("", 42, nil, nil, p)
	for _, command := range []string{"start", "settings", "status"} {
		t.Run(command, func(t *testing.T) {
			text, keyboard := operatorReply(t, b, command, 42, "private")
			want := []string{"configuration (read-only)", "Engine setting: <b>running</b>"}
			if command != "status" {
				want = append(want, "0.01234 SOL", "1.75%", "0.00001 SOL", "Min score: <b>94</b>", "Min KOLs: <b>5</b>", "Max token age: <b>17 min</b>")
			}
			for _, s := range want {
				if !strings.Contains(text, s) {
					t.Errorf("/%s missing %q in %q", command, s, text)
				}
			}
			if keyboard || strings.Contains(text, "Tap a value") || strings.Contains(text, "/resume") {
				t.Errorf("/%s offered a settings change in read-only mode", command)
			}
		})
	}
}
