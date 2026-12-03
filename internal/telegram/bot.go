// Package telegram implements Module 5: the bot is a remote control and an
// alerting surface, never a place where trading logic lives.
package telegram

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/PaulSonOfLars/gotgbot/v2"
	"github.com/PaulSonOfLars/gotgbot/v2/ext"
	"github.com/PaulSonOfLars/gotgbot/v2/ext/handlers"
	"github.com/PaulSonOfLars/gotgbot/v2/ext/handlers/filters/callbackquery"
	"github.com/gagliardetto/solana-go"

	"nerau/internal/model"
	pnlrender "nerau/internal/render"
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

type settingsStore interface {
	UpdateSetting(context.Context, int64, model.SettingUpdate) (model.Settings, error)
}

// Bot is the Telegram controller.
type Bot struct {
	token         string
	chatID        int64
	state         *store.Redis
	pg            *store.Postgres
	settingsStore settingsStore
	pipeline      StatsProvider
	researchOnly  bool
	analyzerMu    sync.RWMutex
	analyzer      Analyzer
	analysisSlots chan struct{}
	runCtxMu      sync.RWMutex
	runCtx        context.Context
	runStartedAt  time.Time
	delivery      *researchDelivery
	bot           *gotgbot.Bot
	updater       *ext.Updater
}

// New builds the controller. A StatsProvider adapter is passed in so this
// package does not depend on the pipeline package's concrete type.
func New(token string, chatID int64, state *store.Redis, pg *store.Postgres, stats StatsProvider) *Bot {
	b := &Bot{token: token, chatID: chatID, state: state, pg: pg, pipeline: stats, delivery: newResearchDelivery(time.Now, waitResearchContext)}
	if pg != nil {
		b.settingsStore = pg
	}
	return b
}

// NewResearch builds a Telegram surface with read-only analysis commands and
// no Redis or Postgres dependency. The configured admin chat must be private.
func NewResearch(token string, chatID int64, analyzer Analyzer) *Bot {
	b := &Bot{token: token, chatID: chatID, researchOnly: true, analysisSlots: make(chan struct{}, maxConcurrentAnalyses), delivery: newResearchDelivery(time.Now, waitResearchContext)}
	b.SetAnalyzer(analyzer)
	return b
}

// SetAnalyzer installs the read-only signal analyzer.
func (b *Bot) SetAnalyzer(analyzer Analyzer) {
	b.analyzerMu.Lock()
	defer b.analyzerMu.Unlock()
	b.analyzer = analyzer
	if b.analysisSlots == nil {
		b.analysisSlots = make(chan struct{}, maxConcurrentAnalyses)
	}
}

// Enabled reports whether credentials were supplied.
func (b *Bot) Enabled() bool { return b.token != "" }

func (b *Bot) logger() *slog.Logger {
	return newTokenRedactingLogger(b.token)
}

func pollingGetUpdatesOpts() *gotgbot.GetUpdatesOpts {
	return &gotgbot.GetUpdatesOpts{
		Timeout: 30,
		RequestOpts: &gotgbot.RequestOpts{
			Timeout: 35 * time.Second,
		},
	}
}

// Run starts long polling and blocks until the context is cancelled.
func (b *Bot) Run(ctx context.Context) error {
	if b.researchOnly && b.chatID <= 0 {
		return fmt.Errorf("TELEGRAM_ADMIN_CHAT_ID not set: research bot is disabled")
	}
	if !b.Enabled() {
		b.logger().Info("telegram disabled: TELEGRAM_BOT_TOKEN not set")
		<-ctx.Done()
		return ctx.Err()
	}
	bot, err := gotgbot.NewBot(b.token, nil)
	if err != nil {
		if b.researchOnly {
			return fmt.Errorf("telegram research bot initialization failed")
		}
		return fmt.Errorf("telegram new bot: %w", err)
	}
	b.bot = bot
	logger := b.logger()
	runCtx, cancelRun := b.startRunContext(ctx)
	defer cancelRun()

	dispatcher := ext.NewDispatcher(&ext.DispatcherOpts{
		Logger: logger,
		Error: func(_ *gotgbot.Bot, _ *ext.Context, err error) ext.DispatcherAction {
			if b.researchOnly {
				var deliveryErr *researchDeliveryFailure
				if errors.As(err, &deliveryErr) {
					logger.Error("telegram research delivery failed", "delivered_parts", deliveryErr.sent, "total_parts", deliveryErr.total)
				} else {
					logger.Error("telegram research handler failed")
				}
			} else {
				logger.Error("telegram handler", "err", err)
			}
			return ext.DispatcherActionNoop
		},
		MaxRoutines: ext.DefaultMaxRoutines,
	})
	b.updater = ext.NewUpdater(dispatcher, &ext.UpdaterOpts{Logger: logger})

	type command struct {
		cmd string
		fn  func(*gotgbot.Bot, *ext.Context) error
	}
	commands := []command{}
	if b.researchOnly {
		commands = append(commands,
			command{"start", b.onResearchStart},
			command{"help", b.onResearchHelp},
			command{"status", b.onResearchStatus},
			command{"analyze", b.onAnalyze},
		)
	} else {
		commands = append(commands,
			command{"start", b.onStart},
			command{"settings", b.onSettings},
			command{"status", b.onStatus},
			command{"positions", b.onPositions},
			command{"pnl", b.onPnL},
			command{"pause", b.onPause},
			command{"resume", b.onResume},
			command{"kol_manage", b.onKOLManage},
			command{"analyze", b.onAnalyze},
		)
		dispatcher.AddHandler(handlers.NewCallback(callbackquery.Prefix("set:"), b.onSettingButton))
	}
	for _, h := range commands {
		guard := b.guarded
		if b.researchOnly || h.cmd == "analyze" {
			guard = b.guardedResearch
		}
		dispatcher.AddHandler(handlers.NewCommand(h.cmd, guard(h.fn)))
	}

	logger.Info("telegram bot polling", "username", bot.Username)
	err = runPollingLifecycle(runCtx,
		func() error {
			return b.updater.StartPolling(bot, &ext.PollingOpts{
				DropPendingUpdates: !b.researchOnly,
				GetUpdatesOpts:     pollingGetUpdatesOpts(),
			})
		},
		b.updater.Stop,
	)
	if err != nil && err != ctx.Err() {
		if b.researchOnly {
			return fmt.Errorf("telegram research polling failed")
		}
		return fmt.Errorf("telegram polling: %w", err)
	}
	return ctx.Err()
}

// runPollingLifecycle starts polling, waits for cancellation, then stops the
// updater synchronously. Keeping Stop in this goroutine avoids a Stop-before-
// Idle lost wakeup; Updater.Stop waits for its currently registered handlers.
func runPollingLifecycle(ctx context.Context, start, stop func() error) error {
	if ctx == nil {
		return fmt.Errorf("telegram polling context is nil")
	}
	if start == nil || stop == nil {
		return fmt.Errorf("telegram polling lifecycle is incomplete")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := start(); err != nil {
		return err
	}
	<-ctx.Done()
	if err := stop(); err != nil {
		return errors.New("telegram updater shutdown failed")
	}
	return ctx.Err()
}

// Notify implements the pipeline's notifier.
func (b *Bot) Notify(ctx context.Context, n model.Notification) error {
	if !b.Enabled() || b.bot == nil {
		b.logger().Info("notification", "kind", n.Kind, "text", n.Text)
		return nil
	}
	chatID := b.chatID
	if chatID == 0 {
		return fmt.Errorf("TELEGRAM_ADMIN_CHAT_ID not set")
	}
	// A closed position gets a card; if rendering or upload fails the text
	// notification below still reaches the operator.
	if n.Kind == "exit" && n.Trade != nil && n.Position != nil {
		if err := b.sendPnLCard(chatID, n); err == nil {
			return nil
		} else {
			b.logger().Warn("send pnl card", "err", err)
		}
	}
	_, err := b.bot.SendMessage(chatID, render(n), &gotgbot.SendMessageOpts{
		ParseMode:          "HTML",
		LinkPreviewOptions: &gotgbot.LinkPreviewOptions{IsDisabled: true},
	})
	return err
}

func (b *Bot) sendPnLCard(chatID int64, n model.Notification) error {
	card, err := pnlrender.PnLCard(pnlCardData(n))
	if err != nil {
		return err
	}
	_, err = b.bot.SendPhoto(chatID, &gotgbot.FileReader{Name: "pnl.png", Data: bytes.NewReader(card)}, &gotgbot.SendPhotoOpts{
		Caption:   render(n),
		ParseMode: "HTML",
	})
	return err
}

func pnlCardData(n model.Notification) pnlrender.PnLData {
	trade, pos := n.Trade, n.Position
	closedAt := trade.At
	if closedAt.IsZero() {
		closedAt = time.Now().UTC()
	}
	data := pnlrender.PnLData{
		Token:     short(trade.Token),
		Mint:      trade.Token,
		NetSOL:    trade.PnLSOL,
		Hold:      closedAt.Sub(pos.OpenedAt),
		ClosedAt:  closedAt,
		Simulated: trade.Simulated,
	}
	if pos.PriceBasisKnown() {
		data.EntryUSD = model.Ptr(pos.EntryPriceUSD)
	}
	if trade.USDValuationKnown() {
		data.ExitUSD = model.Ptr(trade.PriceUSD)
	}
	if model.Finite(pos.CostSOL) && pos.CostSOL > 0 && model.Finite(trade.PnLSOL) {
		pct := trade.PnLSOL / pos.CostSOL * 100
		if model.Finite(pct) {
			data.PnLPct = &pct
		}
	}
	return data
}

func render(n model.Notification) string {
	t := n.Trade
	if t != nil && n.Signal != nil {
		s := n.Signal
		return fmt.Sprintf(
			"<b>%s %s</b>%s\nScore <b>%d</b>/100 — %d KOLs\nAmount <b>%.3f SOL</b> (tip %.4f)\nSignature <code>%s</code>\n%s\n\n<b>Why:</b> %s",
			strings.ToUpper(string(t.Side)), html.EscapeString(short(t.Token)), simulated(t), s.Score, s.KOLCount,
			t.AmountSOL, t.TipSOL, html.EscapeString(t.Signature), explorer(t.Chain, t.Token),
			html.EscapeString(strings.Join(s.Reasons, " • ")),
		)
	}
	if t != nil {
		return fmt.Sprintf(
			"<b>%s %s</b>%s\n%s\nSize <b>%.3f SOL</b>\nP&amp;L <b>%+.4f SOL</b>\nSignature <code>%s</code>\n\n<b>Why:</b> %s",
			strings.ToUpper(string(t.Side)), html.EscapeString(short(t.Token)), simulated(t),
			explorer(t.Chain, t.Token), t.AmountSOL, t.PnLSOL, html.EscapeString(t.Signature),
			html.EscapeString(n.Text),
		)
	}
	return html.EscapeString(n.Text)
}

func simulated(t *model.TradeResult) string {
	if t.Simulated {
		return " <b>SIMULATED</b>"
	}
	return ""
}

func explorer(chain model.Chain, token string) string {
	if chain == model.ChainSolana {
		return fmt.Sprintf(`<a href="https://solscan.io/token/%s">Solscan</a>`, html.EscapeString(token))
	}
	return fmt.Sprintf(`<a href="https://etherscan.io/token/%s">Etherscan</a>`, html.EscapeString(token))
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
		"<b>nerau</b> — meme coin sniper\n\nEngine: <b>%s</b>\nWallet: %d KOLs tracked\nAuto-buy: <b>%.3f SOL</b> @ %.1f%% slippage (tip %.4f)\nMin score: <b>%d</b>\n\n/status /settings /positions /pnl /pause /resume /kol_manage",
		onOff(s.EngineRunning), st.Wallets, s.AutoBuyAmount, s.SlippagePct, s.JitoTipSOL, s.MinScore,
	)
	_, err := ctx.EffectiveMessage.Reply(bot, text, &gotgbot.SendMessageOpts{ParseMode: "HTML"})
	return err
}

func (b *Bot) onResearchStart(bot *gotgbot.Bot, ctx *ext.Context) error {
	return b.reply(bot, ctx, researchHelpText)
}

func (b *Bot) onResearchHelp(bot *gotgbot.Bot, ctx *ext.Context) error {
	return b.reply(bot, ctx, researchHelpText)
}

func (b *Bot) onResearchStatus(bot *gotgbot.Bot, ctx *ext.Context) error {
	return b.replyHTML(bot, ctx, b.researchStatusAt(time.Now()))
}

func (b *Bot) researchStatusAt(now time.Time) string {
	b.runCtxMu.RLock()
	startedAt := b.runStartedAt
	b.runCtxMu.RUnlock()

	uptime := "not running"
	if !startedAt.IsZero() {
		elapsed := now.Sub(startedAt)
		if elapsed < 0 {
			elapsed = 0
		}
		uptime = elapsed.Round(time.Second).String()
	}

	b.analyzerMu.RLock()
	analyzerConfigured := b.analyzer != nil
	slots := b.analysisSlots
	b.analyzerMu.RUnlock()
	active, capacity := 0, 0
	if slots != nil {
		active, capacity = len(slots), cap(slots)
	}
	analyzer := "unavailable"
	if analyzerConfigured {
		analyzer = "configured"
	}

	return fmt.Sprintf(
		"<b>Research status</b>\nMode: <b>read-only</b>\nRuntime uptime: %s\nAnalyzer: %s\nActive analyses: %d/%d\nProvider/RPC health: not probed by /status",
		html.EscapeString(uptime), analyzer, active, capacity,
	)
}

func (b *Bot) onAnalyze(bot *gotgbot.Bot, ctx *ext.Context) error {
	args := ctx.Args()
	if len(args) != 1 || !validMint(args[0]) {
		return b.reply(bot, ctx, "Usage: /analyze <exact Solana mint address>")
	}
	requestCtx := b.handlerContext()
	signal, err := b.analyzeReadOnly(requestCtx, args[0])
	if err != nil {
		// Analyzer errors may contain provider URLs or token data; keep them private.
		return b.sendResearchMessage(requestCtx, bot, ctx.EffectiveMessage, "Analysis unavailable. No trade was attempted.", nil)
	}
	parts := splitResearchReport(formatResearchReport(args[0], signal))
	return b.researchDelivery().sendChunks(requestCtx, bot, ctx.EffectiveChat.Id, ctx.EffectiveMessage.MessageId, parts, &gotgbot.SendMessageOpts{
		ParseMode:          "HTML",
		LinkPreviewOptions: &gotgbot.LinkPreviewOptions{IsDisabled: true},
	})
}

func (b *Bot) reply(bot *gotgbot.Bot, ctx *ext.Context, text string) error {
	if b.researchOnly {
		return b.sendResearchMessage(b.handlerContext(), bot, ctx.EffectiveMessage, text, nil)
	}
	_, err := ctx.EffectiveMessage.Reply(bot, text, nil)
	return err
}

func (b *Bot) replyHTML(bot *gotgbot.Bot, ctx *ext.Context, text string) error {
	if b.researchOnly {
		return b.sendResearchMessage(b.handlerContext(), bot, ctx.EffectiveMessage, text, &gotgbot.SendMessageOpts{ParseMode: "HTML", LinkPreviewOptions: &gotgbot.LinkPreviewOptions{IsDisabled: true}})
	}
	_, err := ctx.EffectiveMessage.Reply(bot, text, &gotgbot.SendMessageOpts{ParseMode: "HTML", LinkPreviewOptions: &gotgbot.LinkPreviewOptions{IsDisabled: true}})
	return err
}

func (b *Bot) handlerContext() context.Context {
	b.runCtxMu.RLock()
	ctx := b.runCtx
	b.runCtxMu.RUnlock()
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

func (b *Bot) startRunContext(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(parent)
	b.runCtxMu.Lock()
	b.runCtx = ctx
	b.runStartedAt = time.Now()
	b.runCtxMu.Unlock()
	// Keep the canceled context for handlers still queued when Run exits.
	return ctx, cancel
}

func (b *Bot) researchDelivery() *researchDelivery {
	return b.delivery
}

func (b *Bot) sendResearchMessage(ctx context.Context, bot *gotgbot.Bot, message *gotgbot.Message, text string, opts *gotgbot.SendMessageOpts) error {
	if message == nil {
		return errResearchDelivery
	}
	return b.researchDelivery().sendChunks(ctx, bot, message.Chat.Id, message.MessageId, []string{text}, opts)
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

func (b *Bot) onPositions(bot *gotgbot.Bot, ctx *ext.Context) error {
	if b.pg == nil {
		_, err := ctx.EffectiveMessage.Reply(bot, "POSTGRES_ENABLED=false: positions are not persisted.", nil)
		return err
	}
	positions, err := b.pg.Positions(context.Background(), ctx.EffectiveChat.Id)
	if err != nil {
		return err
	}
	if len(positions) == 0 {
		_, err = ctx.EffectiveMessage.Reply(bot, "No open positions.", nil)
		return err
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "<b>%d open positions</b>", len(positions))
	for _, pos := range positions {
		entry := "unavailable (review legacy accounting)"
		if pos.PriceBasisKnown() {
			entry = fmt.Sprintf("$%.9g", pos.EntryPriceUSD)
		}
		fmt.Fprintf(&sb, "\n\n<b>%s</b>\nNet entry USD %s · qty %.6g\nCost %.4f SOL · opened %s",
			html.EscapeString(short(pos.Token)), entry, pos.Quantity, pos.CostSOL,
			pos.OpenedAt.UTC().Format("2006-01-02 15:04"))
	}
	_, err = ctx.EffectiveMessage.Reply(bot, sb.String(), &gotgbot.SendMessageOpts{ParseMode: "HTML"})
	return err
}

func (b *Bot) onPnL(bot *gotgbot.Bot, ctx *ext.Context) error {
	if b.pg == nil {
		_, err := ctx.EffectiveMessage.Reply(bot, "POSTGRES_ENABLED=false: PnL is not persisted.", nil)
		return err
	}
	p, err := b.pg.PnL(context.Background(), ctx.EffectiveChat.Id)
	if err != nil {
		return err
	}
	text := fmt.Sprintf(
		"<b>PnL</b>\nBuys: %d (%.4f SOL)\nSells: %d (%.4f SOL)\nNet: <b>%+.4f SOL</b>",
		p.Buys, p.SpentSOL, p.Sells, p.BackSOL, p.NetSOL,
	)
	_, err = ctx.EffectiveMessage.Reply(bot, text, &gotgbot.SendMessageOpts{ParseMode: "HTML"})
	return err
}

func (b *Bot) onPause(bot *gotgbot.Bot, ctx *ext.Context) error {
	return b.setEngineRunning(bot, ctx, false)
}

func (b *Bot) onResume(bot *gotgbot.Bot, ctx *ext.Context) error {
	return b.setEngineRunning(bot, ctx, true)
}

// setEngineRunning stops new buys only. The exit loop reads positions
// independently, so pausing never leaves a position without a stop.
func (b *Bot) setEngineRunning(bot *gotgbot.Bot, ctx *ext.Context, running bool) error {
	chatID := ctx.EffectiveChat.Id
	if b.researchOnly || b.settingsStore == nil {
		_, err := ctx.EffectiveMessage.Reply(bot, "POSTGRES_ENABLED=false: settings are read-only.", nil)
		return err
	}
	_, err := b.settingsStore.UpdateSetting(context.Background(), chatID, model.SettingUpdate{
		Field:   model.SettingEngineRunning,
		Running: running,
	})
	if err != nil {
		_, replyErr := ctx.EffectiveMessage.Reply(bot, "Cannot change the engine", nil)
		return errors.Join(err, replyErr)
	}
	text := "Engine paused. New buys are disabled; open positions are still managed by the exit loop."
	if running {
		text = "Engine resumed. New buys are enabled."
	}
	_, err = ctx.EffectiveMessage.Reply(bot, text, nil)
	return err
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
		row("set:buy:", "0.05 SOL", "0.05", "0.1 SOL", "0.1", "0.5 SOL", "0.5"),
		row("set:slip:", "5%", "5", "10%", "10", "15%", "15"),
		row("set:tip:", "0.001", "0.001", "0.005", "0.005", "0.01", "0.01"),
		row("set:score:", "80", "80", "85", "85", "90", "90"),
		{{Text: toggle, CallbackData: "set:toggle"}},
	}}
}

// onSettingButton applies a value chosen from the inline keyboard, so no
// conversation state has to be tracked between messages.
func (b *Bot) onSettingButton(bot *gotgbot.Bot, ctx *ext.Context) error {
	cq := ctx.CallbackQuery
	if cq == nil || cq.Message == nil || ctx.EffectiveChat == nil {
		return nil
	}

	chatID := ctx.EffectiveChat.Id
	if err := b.authorize(chatID, ctx.EffectiveChat.Type); err != nil {
		_, err2 := cq.Answer(bot, &gotgbot.AnswerCallbackQueryOpts{Text: err.Error()})
		return err2
	}

	payload, prefixed := strings.CutPrefix(cq.Data, "set:")
	key, value, separated := strings.Cut(payload, ":")
	update, parseErr := model.ParseSettingUpdate(key, value)
	if !prefixed || (key == "toggle" && separated) || parseErr != nil {
		_, err := cq.Answer(bot, &gotgbot.AnswerCallbackQueryOpts{Text: "invalid setting"})
		return err
	}
	if b.researchOnly || b.settingsStore == nil {
		_, err := cq.Answer(bot, &gotgbot.AnswerCallbackQueryOpts{Text: "settings are read-only"})
		return err
	}
	s, err := b.settingsStore.UpdateSetting(context.Background(), chatID, update)
	if err != nil {
		_, answerErr := cq.Answer(bot, &gotgbot.AnswerCallbackQueryOpts{Text: "Cannot update settings"})
		return errors.Join(err, answerErr)
	}
	_, _ = cq.Answer(bot, nil)
	_, _, err = cq.Message.EditText(bot, &gotgbot.EditMessageTextOpts{
		Text:        settingsText(s),
		ParseMode:   "HTML",
		ReplyMarkup: settingsKeyboard(s),
	})
	return err
}

func (b *Bot) onKOLManage(bot *gotgbot.Bot, ctx *ext.Context) error {
	args := ctx.Args()
	state := context.Background()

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

// guarded restricts a command to the configured operator chat. Control is
// fail-closed: with no TELEGRAM_ADMIN_CHAT_ID nobody can drive the bot.
func (b *Bot) guarded(fn func(*gotgbot.Bot, *ext.Context) error) func(*gotgbot.Bot, *ext.Context) error {
	return func(bot *gotgbot.Bot, ctx *ext.Context) error {
		if err := b.authorize(ctx.EffectiveChat.Id, ctx.EffectiveChat.Type); err != nil {
			_, replyErr := ctx.EffectiveMessage.Reply(bot, err.Error(), nil)
			return replyErr
		}
		return fn(bot, ctx)
	}
}

func (b *Bot) guardedResearch(fn func(*gotgbot.Bot, *ext.Context) error) func(*gotgbot.Bot, *ext.Context) error {
	return func(bot *gotgbot.Bot, ctx *ext.Context) error {
		if !b.authorizedResearchMessage(ctx.EffectiveMessage) {
			_, replyErr := ctx.EffectiveMessage.Reply(bot, "Research commands require the configured private admin chat and user.", nil)
			return replyErr
		}
		return fn(bot, ctx)
	}
}

func (b *Bot) authorizedResearchMessage(message *gotgbot.Message) bool {
	if b.chatID == 0 || message == nil || message.Chat.Id != b.chatID || message.Chat.Type != "private" {
		return false
	}
	return message.From != nil && !message.From.IsBot && message.From.Id == b.chatID &&
		message.SenderChat == nil && message.SenderBusinessBot == nil && message.BusinessConnectionId == ""
}

func validMint(mint string) bool {
	if len(mint) < 32 || len(mint) > 44 {
		return false
	}
	_, err := solana.PublicKeyFromBase58(mint)
	return err == nil
}

// authorize restricts control commands to the configured operator chat in a
// private conversation: in a group every member shares the chat ID, so a match
// there would let any member spend or reconfigure.
func (b *Bot) authorize(chatID int64, chatType string) error {
	if b.chatID == 0 {
		return fmt.Errorf("TELEGRAM_ADMIN_CHAT_ID not set: control commands are disabled")
	}
	if chatType != "private" {
		return fmt.Errorf("control commands are only accepted in a private chat with the bot")
	}
	if chatID == b.chatID {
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
		b.logger().Warn("telegram load settings", "err", err)
		return model.DefaultSettings(chatID)
	}
	return s
}

func onOff(v bool) string {
	if v {
		return "running"
	}
	return "stopped"
}
