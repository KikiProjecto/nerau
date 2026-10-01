// Package telegram implements Module 5: the bot is a remote control and an
// alerting surface, never a place where trading logic lives.
package telegram

import (
	"context"
	"fmt"
	"html"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/PaulSonOfLars/gotgbot/v2"
	"github.com/PaulSonOfLars/gotgbot/v2/ext"
	"github.com/PaulSonOfLars/gotgbot/v2/ext/handlers"
	"github.com/PaulSonOfLars/gotgbot/v2/ext/handlers/filters/callbackquery"

	"nerau/internal/model"
	"nerau/internal/store"
)

// StatsProvider is satisfied by the pipeline.
type StatsProvider interface {
	Stats(ctx context.Context) Stats
}

// Stats mirrors the pipeline's telemetry shape.
type Stats struct {
	Wallets      int           `json:"wallets"`
	RedisPing    time.Duration `json:"redis_ping"`
	PostgresPing time.Duration `json:"postgres_ping"`
	Events       uint64        `json:"events"`
	Signals      uint64        `json:"signals"`
	Approved     uint64        `json:"approved"`
	Trades       uint64        `json:"trades"`
	Uptime       time.Duration `json:"uptime"`
}

// Bot is the Telegram controller.
type Bot struct {
	token    string
	chatID   int64
	state    *store.Redis
	pg       *store.Postgres
	pipeline StatsProvider
	bot      *gotgbot.Bot
	updater  *ext.Updater
}

// New builds the controller. A StatsProvider adapter is passed in so this
// package does not depend on the pipeline package's concrete type.
func New(token string, chatID int64, state *store.Redis, pg *store.Postgres, stats StatsProvider) *Bot {
	return &Bot{token: token, chatID: chatID, state: state, pg: pg, pipeline: stats}
}

// Enabled reports whether credentials were supplied.
func (b *Bot) Enabled() bool { return b.token != "" }

// Run starts long polling and blocks until the context is cancelled.
func (b *Bot) Run(ctx context.Context) error {
	if !b.Enabled() {
		slog.Info("telegram disabled: TELEGRAM_BOT_TOKEN not set")
		<-ctx.Done()
		return ctx.Err()
	}
	bot, err := gotgbot.NewBot(b.token, nil)
	if err != nil {
		return fmt.Errorf("telegram new bot: %w", err)
	}
	b.bot = bot

	b.updater = ext.NewUpdater(&ext.UpdaterOpts{
		Dispatcher: ext.NewDispatcher(&ext.DispatcherOpts{
			Error: func(_ *gotgbot.Bot, _ *ext.Context, err error) ext.DispatcherAction {
				slog.Error("telegram handler", "err", err)
				return ext.DispatcherActionNoop
			},
			MaxRoutines: ext.DefaultMaxRoutines,
		}),
	})

	for _, h := range []struct {
		cmd string
		fn  func(*gotgbot.Bot, *ext.Context) error
	}{
		{"start", b.onStart},
		{"settings", b.onSettings},
		{"status", b.onStatus},
		{"kol_manage", b.onKOLManage},
	} {
		if err := b.updater.Dispatcher.AddHandler(handlers.NewCommand(h.cmd, h.fn)); err != nil {
			return fmt.Errorf("register /%s: %w", h.cmd, err)
		}
	}
	if err := b.updater.Dispatcher.AddHandler(handlers.NewCallback(callbackquery.Prefix("set:"), b.onSettingButton)); err != nil {
		return fmt.Errorf("register callback: %w", err)
	}

	go func() {
		<-ctx.Done()
		_ = b.updater.Stop()
	}()

	slog.Info("telegram bot polling", "username", bot.Username)
	err = b.updater.StartPolling(bot, &ext.PollingOpts{
		DropPendingUpdates: true,
		GetUpdatesOpts:     &gotgbot.GetUpdatesOpts{Timeout: 30},
	})
	if err != nil && ctx.Err() == nil {
		return fmt.Errorf("telegram polling: %w", err)
	}
	b.updater.Idle()
	return ctx.Err()
}

// Notify implements the pipeline's notifier.
func (b *Bot) Notify(ctx context.Context, n model.Notification) error {
	if !b.Enabled() || b.bot == nil {
		slog.Info("notification", "kind", n.Kind, "text", n.Text)
		return nil
	}
	chatID := b.chatID
	if chatID == 0 {
		return fmt.Errorf("TELEGRAM_ADMIN_CHAT_ID not set")
	}
	_, err := b.bot.SendMessage(chatID, render(n), &gotgbot.SendMessageOpts{
		ParseMode:             "HTML",
		DisableWebPagePreview: true,
	})
	return err
}

func render(n model.Notification) string {
	if n.Trade != nil && n.Signal != nil {
		t, s := n.Trade, n.Signal
		link := explorer(string(t.Chain), t.Token)
		return fmt.Sprintf(
			"<b>%s %s</b>\nScore <b>%d</b>/100 — %d KOLs\nAmount <b>%.3f SOL</b> (tip %.4f)\nSignature <code>%s</code>\n%s\n\n<b>Why:</b> %s",
			strings.ToUpper(string(t.Side)), html.EscapeString(short(t.Token)), s.Score, s.KOLCount,
			t.AmountSOL, t.TipSOL, html.EscapeString(t.Signature), link,
			html.EscapeString(strings.Join(s.Reasons, " • ")),
		)
	}
	return html.EscapeString(n.Text)
}

func explorer(chain model.Chain, token string) string {
	if chain == model.ChainSolana {
		return fmt.Sprintf(`<a href="https://solscan.io/token/%s">Solscan</a>`, token)
	}
	return fmt.Sprintf(`<a href="https://etherscan.io/token/%s">Etherscan</a>`, token)
}

func short(s string) string {
	if len(s) <= 10 {
		return s
	}
	return s[:4] + "…" + s[len(s)-4:]
}

// ---------------------------------------------------------------------------
// Commands
// ---------------------------------------------------------------------------

func (b *Bot) onStart(bot *gotgbot.Bot, ctx *ext.Context) error {
	st := b.pipeline.Stats(context.Background())
	s := b.settings(context.Background(), ctx.EffectiveChat.Id)
	text := fmt.Sprintf(
		"<b>nerau</b> — meme coin sniper\n\nEngine: <b>%s</b>\nWallet: %d KOLs tracked\nAuto-buy: <b>%.3f SOL</b> @ %.1f%% slippage (tip %.4f)\nMin score: <b>%d</b>\n\n/status /settings /kol_manage",
		onOff(s.EngineRunning), st.Wallets, s.AutoBuyAmount, s.SlippagePct, s.JitoTipSOL, s.MinScore,
	)
	_, err := ctx.EffectiveMessage.Reply(bot, text, &gotgbot.SendMessageOpts{ParseMode: "HTML"})
	return err
}

func (b *Bot) onStatus(bot *gotgbot.Bot, ctx *ext.Context) error {
	st := b.pipeline.Stats(context.Background())
	text := fmt.Sprintf(
		"<b>live status</b>\nUptime: %s\nKOL wallets: <b>%d</b>\nRedis ping: %s\nPostgres ping: %s\n\nEvents in: %d\nSignals scored: %d\nApproved: %d\nTrades: %d",
		st.Uptime, st.Wallets, ping(st.RedisPing), ping(st.PostgresPing),
		st.Events, st.Signals, st.Approved, st.Trades,
	)
	_, err := ctx.EffectiveMessage.Reply(bot, text, &gotgbot.SendMessageOpts{ParseMode: "HTML"})
	return err
}

func ping(d time.Duration) string {
	if d == 0 {
		return "unavailable"
	}
	return d.Round(time.Microsecond).String()
}

func (b *Bot) onSettings(bot *gotgbot.Bot, ctx *ext.Context) error {
	s := b.settings(context.Background(), ctx.EffectiveChat.Id)
	_, err := ctx.EffectiveMessage.Reply(bot, settingsText(s), &gotgbot.SendMessageOpts{
		ParseMode:   "HTML",
		ReplyMarkup: settingsKeyboard(s),
	})
	return err
}

func settingsText(s model.Settings) string {
	return fmt.Sprintf(
		"<b>settings</b>\nEngine: <b>%s</b>\nAuto-buy: <b>%.3f SOL</b>\nSlippage: <b>%.0f%%</b>\nJito tip: <b>%.4f SOL</b>\nMin score: <b>%d</b>\n\nTap a value to apply it.",
		onOff(s.EngineRunning), s.AutoBuyAmount, s.SlippagePct, s.JitoTipSOL, s.MinScore,
	)
}

func settingsKeyboard(s model.Settings) gotgbot.InlineKeyboardMarkup {
	row := func(label string, pairs ...string) []gotgbot.InlineKeyboardButton {
		btns := make([]gotgbot.InlineKeyboardButton, 0, len(pairs)/2)
		for i := 0; i+1 < len(pairs); i += 2 {
			btns = append(btns, gotgbot.InlineKeyboardButton{Text: pairs[i], CallbackData: label + pairs[i+1]})
		}
		return btns
	}
	toggle := "Start engine"
	if s.EngineRunning {
		toggle = "Stop engine"
	}
	return gotgbot.InlineKeyboardMarkup{InlineKeyboard: [][]gotgbot.InlineKeyboardButton{
		row("buy:", "0.05 SOL", "0.05", "0.1 SOL", "0.1", "0.5 SOL", "0.5"),
		row("slip:", "5%", "5", "10%", "10", "15%", "15"),
		row("tip:", "0.001", "0.001", "0.005", "0.005", "0.01", "0.01"),
		row("score:", "80", "80", "85", "85", "90", "90"),
		{{Text: toggle, CallbackData: "set:toggle"}},
	}}
}

// onSettingButton applies a value chosen from the inline keyboard, so no
// conversation state has to be tracked between messages.
func (b *Bot) onSettingButton(bot *gotgbot.Bot, ctx *ext.Context) error {
	cq := ctx.CallbackQuery
	if cq == nil {
		return nil
	}
	_, _ = cq.Answer(bot, nil)

	chatID := ctx.EffectiveChat.Id
	if err := b.authorize(chatID); err != nil {
		_, err2 := cq.Answer(bot, &gotgbot.AnswerCallbackQueryOpts{Text: err.Error()})
		return err2
	}

	key, value, _ := strings.Cut(strings.TrimPrefix(cq.Data, "set:"), ":")
	s := b.settings(context.Background(), chatID)

	switch key {
	case "buy":
		s.AutoBuyAmount, _ = strconv.ParseFloat(value, 64)
	case "slip":
		s.SlippagePct, _ = strconv.ParseFloat(value, 64)
	case "tip":
		s.JitoTipSOL, _ = strconv.ParseFloat(value, 64)
	case "score":
		s.MinScore, _ = strconv.Atoi(value)
	case "toggle":
		s.EngineRunning = !s.EngineRunning
	default:
		return nil
	}

	if err := b.saveSettings(context.Background(), s); err != nil {
		slog.Error("save settings", "err", err)
	}
	_, _, err := cq.Message.EditText(bot, settingsText(s), &gotgbot.EditMessageTextOpts{
		ParseMode:   "HTML",
		ReplyMarkup: settingsKeyboard(s),
	})
	return err
}

func (b *Bot) onKOLManage(bot *gotgbot.Bot, ctx *ext.Context) error {
	args := ctx.Args()
	chatID := ctx.EffectiveChat.Id
	state := context.Background()

	if err := b.authorize(chatID); err != nil {
		_, err2 := ctx.EffectiveMessage.Reply(bot, err.Error(), nil)
		return err2
	}

	if len(args) == 0 || args[0] == "list" {
		wallets, err := b.state.Wallets(state)
		if err != nil {
			return err
		}
		if len(wallets) == 0 {
			_, err = ctx.EffectiveMessage.Reply(bot, "No KOL wallets tracked.\nAdd one: <code>/kol_manage add &lt;wallet&gt;</code>", &gotgbot.SendMessageOpts{ParseMode: "HTML"})
			return err
		}
		var sb strings.Builder
		fmt.Fprintf(&sb, "<b>%d tracked wallets</b>\n", len(wallets))
		for _, w := range wallets {
			fmt.Fprintf(&sb, "<code>%s</code>\n", html.EscapeString(w))
		}
		sb.WriteString("\nRemove: <code>/kol_manage remove &lt;wallet&gt;</code>")
		_, err = ctx.EffectiveMessage.Reply(bot, sb.String(), &gotgbot.SendMessageOpts{ParseMode: "HTML"})
		return err
	}

	if len(args) < 2 {
		_, err := ctx.EffectiveMessage.Reply(bot, "Usage: <code>/kol_manage add|remove|list &lt;wallet&gt;</code>", &gotgbot.SendMessageOpts{ParseMode: "HTML"})
		return err
	}
	wallet := strings.TrimSpace(args[1])
	if !validWallet(wallet) {
		_, err := ctx.EffectiveMessage.Reply(bot, "That does not look like a Solana address.", nil)
		return err
	}

	switch args[0] {
	case "add":
		if err := b.state.AddWallet(state, wallet); err != nil {
			return err
		}
		_, err := ctx.EffectiveMessage.Reply(bot, "Tracking <code>"+html.EscapeString(wallet)+"</code>. Restart the engine to subscribe.", &gotgbot.SendMessageOpts{ParseMode: "HTML"})
		return err
	case "remove":
		if err := b.state.RemoveWallet(state, wallet); err != nil {
			return err
		}
		_, err := ctx.EffectiveMessage.Reply(bot, "Removed <code>"+html.EscapeString(wallet)+"</code>.", &gotgbot.SendMessageOpts{ParseMode: "HTML"})
		return err
	default:
		_, err := ctx.EffectiveMessage.Reply(bot, "Unknown subcommand.", nil)
		return err
	}
}

// validWallet performs a shape check only. Base58 alphabet, 32-44 chars.
// It is a guard against typos, not a validity proof; the node rejects
// anything malformed at subscribe time.
func validWallet(w string) bool {
	if len(w) < 32 || len(w) > 44 {
		return false
	}
	const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	for _, r := range w {
		if !strings.ContainsRune(alphabet, r) {
			return false
		}
	}
	return true
}

// authorize restricts control commands to the configured operator chat.
func (b *Bot) authorize(chatID int64) error {
	if b.chatID == 0 || chatID == b.chatID {
		return nil
	}
	return fmt.Errorf("not authorized")
}

func (b *Bot) settings(ctx context.Context, chatID int64) model.Settings {
	if b.pg == nil {
		return model.DefaultSettings(chatID)
	}
	s, err := b.pg.Settings(ctx, chatID)
	if err != nil {
		slog.Warn("telegram load settings", "err", err)
		return model.DefaultSettings(chatID)
	}
	return s
}

func (b *Bot) saveSettings(ctx context.Context, s model.Settings) error {
	if b.pg == nil {
		return fmt.Errorf("POSTGRES_ENABLED=false: settings are read-only")
	}
	return b.pg.SaveSettings(ctx, s)
}

func onOff(v bool) string {
	if v {
		return "running"
	}
	return "stopped"
}
