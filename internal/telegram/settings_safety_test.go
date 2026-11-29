package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/PaulSonOfLars/gotgbot/v2"
	"github.com/PaulSonOfLars/gotgbot/v2/ext"

	"nerau/internal/model"
	"nerau/internal/store"
)

type callbackSettingStore struct {
	mu             sync.Mutex
	value          model.Settings
	updateErr      error
	afterCommitErr error
	updates        []model.SettingUpdate
	versions       []model.Settings
	events         *[]string
	beforeUpdate   func(model.SettingUpdate)
}

func (s *callbackSettingStore) UpdateSetting(_ context.Context, chatID int64, update model.SettingUpdate) (model.Settings, error) {
	if s.beforeUpdate != nil {
		s.beforeUpdate(update)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.updates = append(s.updates, update)
	if s.events != nil {
		*s.events = append(*s.events, "update")
	}
	if chatID != s.value.ChatID {
		return model.Settings{}, fmt.Errorf("unexpected synthetic chat %d", chatID)
	}
	if s.updateErr != nil {
		return model.Settings{}, s.updateErr
	}
	value, err := update.Apply(s.value)
	if err != nil {
		return model.Settings{}, err
	}
	s.value = value
	s.versions = append(s.versions, value)
	if s.afterCommitErr != nil {
		return model.Settings{}, s.afterCommitErr
	}
	return value, nil
}

func (s *callbackSettingStore) snapshot() (model.Settings, []model.SettingUpdate, []model.Settings) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.value, append([]model.SettingUpdate(nil), s.updates...), append([]model.Settings(nil), s.versions...)
}

type settingCallbackRequest struct {
	method string
	params map[string]any
}

type settingCallbackClient struct {
	requests  []settingCallbackRequest
	answerErr error
	editErr   error
	sendErr   error
	events    *[]string
}

func (*settingCallbackClient) GetAPIURL(*gotgbot.RequestOpts) string {
	panic("settings callback fixture must not resolve an API URL")
}

func (*settingCallbackClient) FileURL(string, string, *gotgbot.RequestOpts) string {
	panic("settings callback fixture must not resolve a file URL")
}

func (c *settingCallbackClient) RequestWithContext(_ context.Context, _ string, method string, params map[string]any, _ *gotgbot.RequestOpts) (json.RawMessage, error) {
	c.requests = append(c.requests, settingCallbackRequest{method: method, params: params})
	switch method {
	case "answerCallbackQuery":
		*c.events = append(*c.events, "answer")
		return json.RawMessage(`true`), c.answerErr
	case "editMessageText":
		*c.events = append(*c.events, "edit")
		return json.RawMessage(`{"message_id":7,"date":1,"chat":{"id":42,"type":"private"},"text":"updated"}`), c.editErr
	case "sendMessage":
		*c.events = append(*c.events, "send")
		return json.RawMessage(`{"message_id":8,"date":1,"chat":{"id":42,"type":"private"},"text":"reply"}`), c.sendErr
	default:
		return nil, fmt.Errorf("unexpected inert Telegram method %q", method)
	}
}

func callbackSettingsFixture() model.Settings {
	return model.Settings{ChatID: 42, EngineRunning: false, AutoBuyAmount: 0.02, SlippagePct: 2,
		JitoTipSOL: 0.0002, MinScore: 99, MaxTokenAgeMin: 7, MinKOLs: 8, UpdatedAt: time.Unix(123, 0)}
}

func settingCallbackContext(bot *gotgbot.Bot, data string, chatID int64, chatType string) *ext.Context {
	return ext.NewContext(bot, &gotgbot.Update{CallbackQuery: &gotgbot.CallbackQuery{
		Id: "synthetic-callback", From: gotgbot.User{Id: chatID}, Data: data,
		Message: gotgbot.Message{MessageId: 7, Date: 1, Chat: gotgbot.Chat{Id: chatID, Type: chatType}},
	}}, nil)
}

func assertSettingFailureAnswer(t *testing.T, client *settingCallbackClient, text string) {
	t.Helper()
	if len(client.requests) != 1 || client.requests[0].method != "answerCallbackQuery" {
		t.Fatalf("rejection must answer once without an edit: %+v", client.requests)
	}
	params := client.requests[0].params
	if params["callback_query_id"] != "synthetic-callback" || params["text"] != text {
		t.Fatalf("wrong failure response: %+v", params)
	}
}

func TestSettingCallbackPersistenceFailureNeverAcknowledgesSuccessOrEdits(t *testing.T) {
	for _, tc := range []struct {
		payload string
		update  model.SettingUpdate
	}{
		{"set:buy:0.05", model.SettingUpdate{Field: model.SettingBuy, Value: 0.05}},
		{"set:slip:5", model.SettingUpdate{Field: model.SettingSlippage, Value: 5}},
		{"set:tip:0.001", model.SettingUpdate{Field: model.SettingTip, Value: 0.001}},
		{"set:score:90", model.SettingUpdate{Field: model.SettingMinScore, Value: 90}},
		{"set:toggle", model.SettingUpdate{Field: model.SettingEngineToggle}},
	} {
		for _, failure := range []string{"read", "save", "update"} {
			for _, answerFails := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/answer-fails-%t", tc.payload, failure, answerFails), func(t *testing.T) {
					events := []string{}
					initial := callbackSettingsFixture()
					storeErr := fmt.Errorf("synthetic private %s failure", failure)
					answerErr := errors.New("synthetic Telegram answer failure")
					pg := &callbackSettingStore{value: initial, updateErr: storeErr, events: &events}
					client := &settingCallbackClient{events: &events}
					if answerFails {
						client.answerErr = answerErr
					}
					api := &gotgbot.Bot{BotClient: client}
					b := New("", 42, nil, nil, nil)
					b.settingsStore = pg
					err := b.onSettingButton(api, settingCallbackContext(api, tc.payload, 42, "private"))
					if !errors.Is(err, storeErr) || (answerFails && !errors.Is(err, answerErr)) {
						t.Fatalf("persistence/answer failure was lost: %v", err)
					}
					got, updates, versions := pg.snapshot()
					if got != initial || !reflect.DeepEqual(updates, []model.SettingUpdate{tc.update}) || len(versions) != 0 || !reflect.DeepEqual(events, []string{"update", "answer"}) {
						t.Fatalf("failed atomic mutation: updates=%+v versions=%+v value=%+v events=%v", updates, versions, got, events)
					}
					assertSettingFailureAnswer(t, client, "Cannot update settings")
				})
			}
		}
	}
}

func TestSettingUncertainCommitNeverRetriesOrReportsSuccess(t *testing.T) {
	for _, action := range []string{"toggle", "pause", "resume"} {
		t.Run(action, func(t *testing.T) {
			initial := callbackSettingsFixture()
			initial.EngineRunning = action == "pause"
			failure := errors.New("synthetic response lost after commit")
			pg := &callbackSettingStore{value: initial, afterCommitErr: failure}
			client := &settingCallbackClient{events: new([]string)}
			api := &gotgbot.Bot{BotClient: client}
			b := New("", 42, nil, nil, nil)
			b.settingsStore = pg
			var err error
			want := initial
			if action == "toggle" {
				want.EngineRunning = !initial.EngineRunning
				err = b.onSettingButton(api, settingCallbackContext(api, "set:toggle", 42, "private"))
				assertSettingFailureAnswer(t, client, "Cannot update settings")
			} else {
				want.EngineRunning = action == "resume"
				err = runSettingCommand(b, api, action, 42, "private")
				if len(client.requests) != 1 || client.requests[0].method != "sendMessage" || client.requests[0].params["text"] != "Cannot change the engine" {
					t.Fatalf("uncertain command reported success: %+v", client.requests)
				}
			}
			got, updates, versions := pg.snapshot()
			if !errors.Is(err, failure) || got != want || len(updates) != 1 || !reflect.DeepEqual(versions, []model.Settings{want}) {
				t.Fatalf("uncertain commit retried or was treated as rollback: err=%v got=%+v updates=%+v versions=%+v", err, got, updates, versions)
			}
		})
	}
}

func TestSettingCallbackPersistsOnlySelectedField(t *testing.T) {
	for _, tc := range []struct {
		payload string
		update  model.SettingUpdate
		change  func(*model.Settings)
		text    string
	}{
		{"set:buy:0.05", model.SettingUpdate{Field: model.SettingBuy, Value: 0.05}, func(s *model.Settings) { s.AutoBuyAmount = 0.05 }, "Auto-buy: <b>0.050 SOL</b>"},
		{"set:buy:10", model.SettingUpdate{Field: model.SettingBuy, Value: 10}, func(s *model.Settings) { s.AutoBuyAmount = 10 }, "Auto-buy: <b>10.000 SOL</b>"},
		{"set:slip:5", model.SettingUpdate{Field: model.SettingSlippage, Value: 5}, func(s *model.Settings) { s.SlippagePct = 5 }, "Slippage: <b>5%</b>"},
		{"set:slip:50", model.SettingUpdate{Field: model.SettingSlippage, Value: 50}, func(s *model.Settings) { s.SlippagePct = 50 }, "Slippage: <b>50%</b>"},
		{"set:tip:0", model.SettingUpdate{Field: model.SettingTip}, func(s *model.Settings) { s.JitoTipSOL = 0 }, "Jito tip: <b>0.0000 SOL</b>"},
		{"set:tip:0.1", model.SettingUpdate{Field: model.SettingTip, Value: 0.1}, func(s *model.Settings) { s.JitoTipSOL = 0.1 }, "Jito tip: <b>0.1000 SOL</b>"},
		{"set:score:0", model.SettingUpdate{Field: model.SettingMinScore}, func(s *model.Settings) { s.MinScore = 0 }, "Min score: <b>0</b>"},
		{"set:score:100", model.SettingUpdate{Field: model.SettingMinScore, Value: 100}, func(s *model.Settings) { s.MinScore = 100 }, "Min score: <b>100</b>"},
		{"set:toggle", model.SettingUpdate{Field: model.SettingEngineToggle}, func(s *model.Settings) { s.EngineRunning = true }, "Engine: <b>running</b>"},
	} {
		t.Run(tc.payload, func(t *testing.T) {
			events := []string{}
			initial := callbackSettingsFixture()
			want := initial
			tc.change(&want)
			pg := &callbackSettingStore{value: initial, events: &events}
			client := &settingCallbackClient{events: &events}
			api := &gotgbot.Bot{BotClient: client}
			b := New("", 42, nil, nil, nil)
			b.settingsStore = pg
			if err := b.onSettingButton(api, settingCallbackContext(api, tc.payload, 42, "private")); err != nil {
				t.Fatal(err)
			}
			got, updates, versions := pg.snapshot()
			if got != want || !reflect.DeepEqual(updates, []model.SettingUpdate{tc.update}) || !reflect.DeepEqual(versions, []model.Settings{want}) || !reflect.DeepEqual(events, []string{"update", "answer", "edit"}) {
				t.Fatalf("wrong persisted state/order: value=%+v want=%+v updates=%+v versions=%+v events=%v", got, want, updates, versions, events)
			}
			if len(client.requests) != 2 || client.requests[0].method != "answerCallbackQuery" || client.requests[1].method != "editMessageText" {
				t.Fatalf("wrong success requests: %+v", client.requests)
			}
			if text, _ := client.requests[0].params["text"].(string); text != "" || client.requests[0].params["callback_query_id"] != "synthetic-callback" {
				t.Fatalf("wrong success answer: %+v", client.requests[0].params)
			}
			edit := client.requests[1].params
			text, _ := edit["text"].(string)
			if edit["chat_id"] != int64(42) || edit["message_id"] != int64(7) || edit["parse_mode"] != "HTML" || !strings.Contains(text, tc.text) {
				t.Fatalf("wrong edited settings message: %+v", edit)
			}
			if tc.payload != "set:toggle" && !strings.Contains(text, "Engine: <b>stopped</b>") {
				t.Fatalf("edit rendered a resumed engine: %q", text)
			}
			keyboard, ok := edit["reply_markup"].(gotgbot.InlineKeyboardMarkup)
			if !ok || len(keyboard.InlineKeyboard) != 5 || len(keyboard.InlineKeyboard[4]) != 1 || keyboard.InlineKeyboard[4][0].CallbackData != "set:toggle" {
				t.Fatalf("missing controls on successful edit: %+v", edit["reply_markup"])
			}
		})
	}
}

func TestSettingCallbackRejectedInputsNeverReachPersistenceOrEdit(t *testing.T) {
	for _, tc := range []struct {
		name, data, chatType, answer string
		admin, chatID                int64
		readOnly, research           bool
	}{
		{name: "wrong-chat", data: "set:toggle", chatType: "private", admin: 42, chatID: 43, answer: "not authorized"},
		{name: "group", data: "set:toggle", chatType: "group", admin: 42, chatID: 42, answer: "control commands are only accepted in a private chat with the bot"},
		{name: "unconfigured", data: "set:toggle", chatType: "private", chatID: 42, answer: "TELEGRAM_ADMIN_CHAT_ID not set: control commands are disabled"},
		{name: "read-only", data: "set:toggle", chatType: "private", admin: 42, chatID: 42, readOnly: true, answer: "settings are read-only"},
		{name: "research", data: "set:toggle", chatType: "private", admin: 42, chatID: 42, research: true, answer: "settings are read-only"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			events := []string{}
			initial := callbackSettingsFixture()
			pg := &callbackSettingStore{value: initial, events: &events}
			client := &settingCallbackClient{events: &events}
			api := &gotgbot.Bot{BotClient: client}
			b := New("", tc.admin, nil, nil, nil)
			b.researchOnly = tc.research
			if !tc.readOnly {
				b.settingsStore = pg
			}
			if err := b.onSettingButton(api, settingCallbackContext(api, tc.data, tc.chatID, tc.chatType)); err != nil {
				t.Fatal(err)
			}
			got, updates, versions := pg.snapshot()
			if len(updates) != 0 || len(versions) != 0 || got != initial || !reflect.DeepEqual(events, []string{"answer"}) {
				t.Fatalf("rejected callback reached persistence: updates=%+v value=%+v events=%v", updates, got, events)
			}
			assertSettingFailureAnswer(t, client, tc.answer)
		})
	}
	for _, data := range []string{
		"buy:0.05", "set:", "set:unknown:1", "set:running:false", "set:running:", "set:toggle:", "set:toggle:true", "set:buy:0", "set:buy:10.01",
		"set:buy:NaN", "set:slip:0", "set:slip:50.1", "set:slip:Inf", "set:tip:-0.001", "set:tip:0.1001",
		"set:score:", "set:score:-1", "set:score:101", "set:score:90.5", "set:score:9e1", "set:score:80:extra",
	} {
		t.Run(data, func(t *testing.T) {
			events := []string{}
			pg := &callbackSettingStore{value: callbackSettingsFixture(), events: &events}
			client := &settingCallbackClient{events: &events}
			api := &gotgbot.Bot{BotClient: client}
			b := New("", 42, nil, nil, nil)
			b.settingsStore = pg
			if err := b.onSettingButton(api, settingCallbackContext(api, data, 42, "private")); err != nil {
				t.Fatal(err)
			}
			_, updates, versions := pg.snapshot()
			if len(updates) != 0 || len(versions) != 0 || !reflect.DeepEqual(events, []string{"answer"}) {
				t.Fatalf("invalid input reached persistence: updates=%+v events=%v", updates, events)
			}
			assertSettingFailureAnswer(t, client, "invalid setting")
		})
	}
}

func TestSettingCallbackWithoutMessageOrChatIsInert(t *testing.T) {
	for _, callback := range []*gotgbot.CallbackQuery{
		nil,
		{Id: "synthetic-callback", From: gotgbot.User{Id: 42}, Data: "set:toggle", InlineMessageId: "synthetic-inline"},
	} {
		events := []string{}
		pg := &callbackSettingStore{value: callbackSettingsFixture(), events: &events}
		client := &settingCallbackClient{events: &events}
		api := &gotgbot.Bot{BotClient: client}
		b := New("", 42, nil, nil, nil)
		b.settingsStore = pg
		ctx := ext.NewContext(api, &gotgbot.Update{CallbackQuery: callback}, nil)
		err := b.onSettingButton(api, ctx)
		_, updates, versions := pg.snapshot()
		if err != nil || len(updates) != 0 || len(versions) != 0 || len(client.requests) != 0 {
			t.Fatalf("non-chat callback had effects: err=%v updates=%+v requests=%+v", err, updates, client.requests)
		}
	}
	events := []string{}
	pg := &callbackSettingStore{value: callbackSettingsFixture(), events: &events}
	client := &settingCallbackClient{events: &events}
	api := &gotgbot.Bot{BotClient: client}
	b := New("", 42, nil, nil, nil)
	b.settingsStore = pg
	ctx := settingCallbackContext(api, "set:toggle", 42, "private")
	ctx.EffectiveChat = nil
	err := b.onSettingButton(api, ctx)
	_, updates, versions := pg.snapshot()
	if err != nil || len(updates) != 0 || len(versions) != 0 || len(client.requests) != 0 {
		t.Fatalf("missing effective chat had effects: err=%v updates=%+v requests=%+v", err, updates, client.requests)
	}
}

func TestSettingCallbackUsesConfiguredPostgresOnlyWhenEnabled(t *testing.T) {
	pg := new(store.Postgres)
	b := New("", 42, nil, pg, nil)
	if b.settingsStore != pg {
		t.Fatal("callback persistence was not wired to the configured Postgres")
	}
	if New("", 42, nil, nil, nil).settingsStore != nil {
		t.Fatal("disabled persistence must not become a typed-nil writable store")
	}
}

func TestSettingCallbackSequentialEditsPreservePauseAndPriorChanges(t *testing.T) {
	events := []string{}
	initial := callbackSettingsFixture()
	initial.EngineRunning = true
	pg := &callbackSettingStore{value: initial, events: &events}
	client := &settingCallbackClient{events: &events}
	api := &gotgbot.Bot{BotClient: client}
	b := New("", 42, nil, nil, nil)
	b.settingsStore = pg
	for _, data := range []string{"set:toggle", "set:buy:0.05", "set:slip:5", "set:score:90"} {
		if err := b.onSettingButton(api, settingCallbackContext(api, data, 42, "private")); err != nil {
			t.Fatal(err)
		}
		if value, _, _ := pg.snapshot(); value.EngineRunning {
			t.Fatalf("sequential edit resumed a paused engine: %s", data)
		}
	}
	want := initial
	want.EngineRunning, want.AutoBuyAmount, want.SlippagePct, want.MinScore = false, 0.05, 5, 90
	got, updates, versions := pg.snapshot()
	if got != want || len(updates) != 4 || len(versions) != 4 || len(client.requests) != 8 {
		t.Fatalf("sequential edits lost state: value=%+v want=%+v updates=%+v requests=%d", got, want, updates, len(client.requests))
	}
}

func TestSettingCallbackEditFailureDoesNotRepeatPersistence(t *testing.T) {
	events := []string{}
	pg := &callbackSettingStore{value: callbackSettingsFixture(), events: &events}
	editErr := errors.New("synthetic edit delivery failure")
	client := &settingCallbackClient{events: &events, editErr: editErr}
	api := &gotgbot.Bot{BotClient: client}
	b := New("", 42, nil, nil, nil)
	b.settingsStore = pg
	err := b.onSettingButton(api, settingCallbackContext(api, "set:buy:0.05", 42, "private"))
	want := callbackSettingsFixture()
	want.AutoBuyAmount = 0.05
	got, updates, versions := pg.snapshot()
	if !errors.Is(err, editErr) || got != want || len(updates) != 1 || len(versions) != 1 || !reflect.DeepEqual(events, []string{"update", "answer", "edit"}) {
		t.Fatalf("edit failure lost error or repeated mutation: err=%v value=%+v updates=%+v events=%v", err, got, updates, events)
	}
}

func settingCommandContext(bot *gotgbot.Bot, command string, chatID int64, chatType string) *ext.Context {
	return ext.NewContext(bot, &gotgbot.Update{Message: &gotgbot.Message{
		MessageId: 7, Date: 1, Text: "/" + command,
		Chat: gotgbot.Chat{Id: chatID, Type: chatType}, From: &gotgbot.User{Id: chatID},
	}}, nil)
}

func runSettingCommand(b *Bot, api *gotgbot.Bot, command string, chatID int64, chatType string) error {
	handler := b.onPause
	if command == "resume" {
		handler = b.onResume
	}
	return b.guarded(handler)(api, settingCommandContext(api, command, chatID, chatType))
}

func TestSettingCommandsSetExplicitStateWithoutToggling(t *testing.T) {
	for _, running := range []bool{false, true} {
		t.Run(fmt.Sprintf("initial-running-%t", running), func(t *testing.T) {
			events := []string{}
			initial := callbackSettingsFixture()
			initial.EngineRunning = running
			pg := &callbackSettingStore{value: initial, events: &events}
			client := &settingCallbackClient{events: &events}
			api := &gotgbot.Bot{BotClient: client}
			b := New("", 42, nil, nil, nil)
			b.settingsStore = pg
			for _, command := range []string{"pause", "pause", "resume", "resume"} {
				if err := runSettingCommand(b, api, command, 42, "private"); err != nil {
					t.Fatal(err)
				}
				want := initial
				want.EngineRunning = command == "resume"
				got, updates, versions := pg.snapshot()
				last := len(updates) - 1
				if got != want || last < 0 || updates[last] != (model.SettingUpdate{Field: model.SettingEngineRunning, Running: command == "resume"}) || len(versions) != len(updates) {
					t.Fatalf("command did not set explicit state: value=%+v want=%+v updates=%+v", got, want, updates)
				}
				request := client.requests[len(client.requests)-1]
				text, _ := request.params["text"].(string)
				if request.method != "sendMessage" || request.params["chat_id"] != int64(42) || (command == "pause" && !strings.HasPrefix(text, "Engine paused.")) || (command == "resume" && !strings.HasPrefix(text, "Engine resumed.")) {
					t.Fatalf("wrong command success response: %+v", request)
				}
			}
			_, updates, _ := pg.snapshot()
			if len(updates) != 4 || len(client.requests) != 4 || !reflect.DeepEqual(events, []string{"update", "send", "update", "send", "update", "send", "update", "send"}) {
				t.Fatalf("commands retried or skipped an atomic update: updates=%+v requests=%+v events=%v", updates, client.requests, events)
			}
		})
	}
}

func TestSettingCommandsAtomicFailureNeverReportsSuccess(t *testing.T) {
	for _, command := range []string{"pause", "resume"} {
		for _, failure := range []string{"read", "save", "update"} {
			for _, replyFails := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/reply-fails-%t", command, failure, replyFails), func(t *testing.T) {
					events := []string{}
					initial := callbackSettingsFixture()
					initial.EngineRunning = command == "pause"
					updateErr := fmt.Errorf("synthetic private %s failure", failure)
					pg := &callbackSettingStore{value: initial, updateErr: updateErr, events: &events}
					replyErr := errors.New("synthetic reply failure")
					client := &settingCallbackClient{events: &events}
					if replyFails {
						client.sendErr = replyErr
					}
					api := &gotgbot.Bot{BotClient: client}
					b := New("", 42, nil, nil, nil)
					b.settingsStore = pg
					err := runSettingCommand(b, api, command, 42, "private")
					got, updates, versions := pg.snapshot()
					if !errors.Is(err, updateErr) || (replyFails && !errors.Is(err, replyErr)) || got != initial || len(updates) != 1 || len(versions) != 0 || !reflect.DeepEqual(events, []string{"update", "send"}) {
						t.Fatalf("failed command mutation/error: err=%v value=%+v updates=%+v events=%v", err, got, updates, events)
					}
					if len(client.requests) != 1 || client.requests[0].method != "sendMessage" || client.requests[0].params["text"] != "Cannot change the engine" {
						t.Fatalf("failed command reported success/private error: %+v", client.requests)
					}
				})
			}
		}
	}
}

func TestSettingCommandsUnauthorizedOrReadOnlyNeverUpdate(t *testing.T) {
	for _, command := range []string{"pause", "resume"} {
		for _, tc := range []struct {
			name, chatType     string
			admin, chatID      int64
			readOnly, research bool
		}{
			{name: "wrong-chat", chatType: "private", admin: 42, chatID: 43},
			{name: "group", chatType: "group", admin: 42, chatID: 42},
			{name: "unconfigured", chatType: "private", chatID: 42},
			{name: "read-only", chatType: "private", admin: 42, chatID: 42, readOnly: true},
			{name: "research", chatType: "private", admin: 42, chatID: 42, research: true},
		} {
			t.Run(command+"/"+tc.name, func(t *testing.T) {
				events := []string{}
				initial := callbackSettingsFixture()
				pg := &callbackSettingStore{value: initial, events: &events}
				client := &settingCallbackClient{events: &events}
				api := &gotgbot.Bot{BotClient: client}
				b := New("", tc.admin, nil, nil, nil)
				b.researchOnly = tc.research
				if !tc.readOnly {
					b.settingsStore = pg
				}
				if err := runSettingCommand(b, api, command, tc.chatID, tc.chatType); err != nil {
					t.Fatal(err)
				}
				got, updates, versions := pg.snapshot()
				if got != initial || len(updates) != 0 || len(versions) != 0 || !reflect.DeepEqual(events, []string{"send"}) || len(client.requests) != 1 || client.requests[0].method != "sendMessage" {
					t.Fatalf("rejected command mutated state: value=%+v updates=%+v events=%v requests=%+v", got, updates, events, client.requests)
				}
			})
		}
	}
}

func waitSettingSignal(t *testing.T, signal <-chan struct{}) {
	t.Helper()
	select {
	case <-signal:
	case <-time.After(5 * time.Second):
		t.Fatal("settings fixture did not reach deterministic channel gate")
	}
}

func waitSettingResult(t *testing.T, result <-chan error) {
	t.Helper()
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("settings fixture did not finish")
	}
}

func TestSettingCallbackConcurrentPauseScoreAndBuyPreserveCommittedFields(t *testing.T) {
	initial := callbackSettingsFixture()
	initial.EngineRunning = true
	entered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	defer releaseOnce.Do(func() { close(release) })
	pg := &callbackSettingStore{value: initial, beforeUpdate: func(update model.SettingUpdate) {
		if update.Field == model.SettingBuy {
			close(entered)
			<-release
		}
	}}
	controller := func() (*Bot, *gotgbot.Bot) {
		b := New("", 42, nil, nil, nil)
		b.settingsStore = pg
		return b, &gotgbot.Bot{BotClient: &settingCallbackClient{events: new([]string)}}
	}
	buyBot, buyAPI := controller()
	done := make(chan error, 1)
	go func() {
		done <- buyBot.onSettingButton(buyAPI, settingCallbackContext(buyAPI, "set:buy:0.05", 42, "private"))
	}()
	waitSettingSignal(t, entered)
	pauseBot, pauseAPI := controller()
	if err := runSettingCommand(pauseBot, pauseAPI, "pause", 42, "private"); err != nil {
		t.Fatal(err)
	}
	scoreBot, scoreAPI := controller()
	if err := scoreBot.onSettingButton(scoreAPI, settingCallbackContext(scoreAPI, "set:score:55", 42, "private")); err != nil {
		t.Fatal(err)
	}
	wantPause, wantScore := initial, initial
	wantPause.EngineRunning = false
	wantScore.EngineRunning, wantScore.MinScore = false, 55
	got, updates, versions := pg.snapshot()
	if got != wantScore || !reflect.DeepEqual(versions, []model.Settings{wantPause, wantScore}) || !reflect.DeepEqual(updates, []model.SettingUpdate{{Field: model.SettingEngineRunning}, {Field: model.SettingMinScore, Value: 55}}) {
		t.Fatalf("pause/score not committed before buy: value=%+v updates=%+v versions=%+v", got, updates, versions)
	}
	releaseOnce.Do(func() { close(release) })
	waitSettingResult(t, done)
	wantBuy := wantScore
	wantBuy.AutoBuyAmount = 0.05
	got, updates, versions = pg.snapshot()
	if got != wantBuy || !reflect.DeepEqual(versions, []model.Settings{wantPause, wantScore, wantBuy}) || !reflect.DeepEqual(updates, []model.SettingUpdate{{Field: model.SettingEngineRunning}, {Field: model.SettingMinScore, Value: 55}, {Field: model.SettingBuy, Value: 0.05}}) {
		t.Fatalf("buy overwrote committed pause/score/custom fields: value=%+v want=%+v updates=%+v versions=%+v", got, wantBuy, updates, versions)
	}
}

func TestSettingCallbackConcurrentTogglesUseCurrentRow(t *testing.T) {
	for _, count := range []int{16, 17} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			initial := callbackSettingsFixture()
			entered, release := make(chan struct{}, count), make(chan struct{})
			var releaseOnce sync.Once
			defer releaseOnce.Do(func() { close(release) })
			pg := &callbackSettingStore{value: initial, beforeUpdate: func(update model.SettingUpdate) {
				if update != (model.SettingUpdate{Field: model.SettingEngineToggle}) {
					return
				}
				entered <- struct{}{}
				<-release
			}}
			results := make(chan error, count)
			for i := 0; i < count; i++ {
				b := New("", 42, nil, nil, nil)
				b.settingsStore = pg
				api := &gotgbot.Bot{BotClient: &settingCallbackClient{events: new([]string)}}
				go func() { results <- b.onSettingButton(api, settingCallbackContext(api, "set:toggle", 42, "private")) }()
			}
			for i := 0; i < count; i++ {
				waitSettingSignal(t, entered)
			}
			releaseOnce.Do(func() { close(release) })
			for i := 0; i < count; i++ {
				waitSettingResult(t, results)
			}
			want := initial
			want.EngineRunning = count%2 == 1
			got, updates, versions := pg.snapshot()
			if got != want || len(updates) != count || len(versions) != count {
				t.Fatalf("concurrent toggles lost operations: value=%+v want=%+v updates=%d versions=%d", got, want, len(updates), len(versions))
			}
			for i, version := range versions {
				wantVersion := initial
				wantVersion.EngineRunning = i%2 == 0
				if version != wantVersion || updates[i] != (model.SettingUpdate{Field: model.SettingEngineToggle}) {
					t.Fatalf("toggle %d did not apply exactly once to latest row: version=%+v want=%+v update=%+v", i, version, wantVersion, updates[i])
				}
			}
		})
	}
}
