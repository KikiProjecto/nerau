// Package telegram implements Module 5: the bot is a remote control and an
// alerting surface, never a place where trading logic lives.
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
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
	ProcessStats() Stats
	OperatorSettings(context.Context, int64) (model.OperatorSettings, error)
	// Only live configuration returns a nil snapshot without an error.
	SimulatedPortfolio(context.Context, int64) (*model.SimulatedPortfolio, error)
}

// Stats is shared with the pipeline so a new hold cannot get lost in an adapter.
type Stats = model.PipelineStats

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
	bot           atomic.Pointer[gotgbot.Bot]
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
	if ctx == nil {
		return errors.New("telegram context is nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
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
		return errors.New("telegram bot initialization failed")
	}
	return b.poll(ctx, bot)
}

func (b *Bot) poll(ctx context.Context, bot *gotgbot.Bot) error {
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
	updater := ext.NewUpdater(newJoiningDispatcher(dispatcher), &ext.UpdaterOpts{Logger: logger})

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
	defer b.bot.Store(nil)
	err := runPollingLifecycle(runCtx,
		func() error {
			if err := updater.StartPolling(bot, &ext.PollingOpts{
				DropPendingUpdates: !b.researchOnly,
				GetUpdatesOpts:     pollingGetUpdatesOpts(),
			}); err != nil {
				return err
			}
			b.bot.Store(bot)
			return nil
		},
		updater.Stop,
	)
	if err != nil && err != ctx.Err() {
		if b.researchOnly {
			return fmt.Errorf("telegram research polling failed")
		}
		return errors.New("telegram polling failed")
	}
	return ctx.Err()
}

// Each updater owns exactly one polling bot. Its Stop closes the update
// channel before stopping the dispatcher. Wait for the receiving loop to
// finish registering handlers before the dispatcher waits for them.
type joiningDispatcher struct {
	dispatcher ext.UpdateDispatcher
	done       chan struct{}
}

func newJoiningDispatcher(d ext.UpdateDispatcher) *joiningDispatcher {
	return &joiningDispatcher{dispatcher: d, done: make(chan struct{})}
}

func (d *joiningDispatcher) Start(bot *gotgbot.Bot, updates <-chan json.RawMessage) {
	defer close(d.done)
	d.dispatcher.Start(bot, updates)
}

func (d *joiningDispatcher) Stop() {
	<-d.done
	d.dispatcher.Stop()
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
	if err := ctx.Err(); err != nil {
		return err
	}
	bot := b.bot.Load()
	if !b.Enabled() {
		b.logger().Info("notification", "kind", n.Kind, "text", n.Text)
		return nil
	}
	if bot == nil {
		return errors.New("telegram notification client unavailable")
	}
	chatID := b.chatID
	if chatID <= 0 {
		return fmt.Errorf("TELEGRAM_ADMIN_CHAT_ID not set")
	}
	// A closed position gets a card; if rendering or upload fails the text
	// notification below still reaches the operator.
	if n.Kind == "exit" && !n.ReconciliationRequired && n.Trade != nil && n.Position != nil {
		if err := sendPnLCard(ctx, bot, chatID, n); err == nil {
			return nil
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		b.logger().Warn("telegram PnL card failed, sending text")
	}
	_, err := bot.SendMessageWithContext(ctx, chatID, render(n), &gotgbot.SendMessageOpts{
		ParseMode:          "HTML",
		LinkPreviewOptions: &gotgbot.LinkPreviewOptions{IsDisabled: true},
	})
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("telegram notification delivery failed")
	}
	return nil
}

func sendPnLCard(ctx context.Context, bot *gotgbot.Bot, chatID int64, n model.Notification) error {
	card, err := pnlrender.PnLCard(pnlCardData(n))
	if err != nil {
		return err
	}
	_, err = bot.SendPhotoWithContext(ctx, chatID, &gotgbot.FileReader{Name: "pnl.png", Data: bytes.NewReader(card)}, &gotgbot.SendPhotoOpts{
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
	if n.Kind == "error" || n.ReconciliationRequired {
		heading := "WARNING"
		// Errors carrying a fill always need review, including older alerts
		// that predate the explicit flag for submissions without receipts.
		if n.ReconciliationRequired || t != nil {
			heading = "RECONCILIATION REQUIRED"
		}
		if t != nil && t.Simulated {
			heading += " SIMULATED"
		}
		return fmt.Sprintf("<b>%s</b>\n%s", heading, html.EscapeString(n.Text))
	}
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
	return b.operatorReply(bot, ctx, "start")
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
	return b.operatorReply(bot, ctx, "status")
}

func executionStatus(st Stats) string {
	mode := "Live configuration (Jupiter V1 signing refused)"
	if st.Simulated {
		mode = "SIMULATED (in memory)"
	}
	hold := "no"
	if st.AccountingHold {
		hold = "yes"
	}
	text := fmt.Sprintf("%s\nPending position exits: %d\nUnresolved tokens: %d\nAccounting hold: %s", mode, st.PendingExits, st.UnresolvedTokens, hold)
	if st.AccountingHold || st.UnresolvedTokens > 0 {
		text += "\n<b>New buys blocked pending reconciliation.</b> Resuming or restarting cannot reconcile a fill."
	}
	return text
}

func ping(d time.Duration) string {
	if d == 0 {
		return "unavailable"
	}
	return d.Round(time.Microsecond).String()
}

func (b *Bot) operatorPortfolio(chatID int64) (*model.SimulatedPortfolio, error) {
	if b.pipeline == nil || chatID <= 0 || chatID != b.chatID {
		return nil, model.ErrUnavailable
	}
	return b.pipeline.SimulatedPortfolio(b.handlerContext(), chatID)
}

func simulationHeading(view *model.SimulatedPortfolio) string {
	text := "<b>SIMULATED</b> · This process only\n"
	if view.ReconciliationRequired {
		text += "Reconciliation required. Recorded totals may be incomplete.\n"
	}
	return text
}

func (b *Bot) onPositions(bot *gotgbot.Bot, ctx *ext.Context) error {
	view, err := b.operatorPortfolio(ctx.EffectiveChat.Id)
	const unavailable = "Position ledger unavailable. Check /status."
	if err != nil || (view == nil && b.pg == nil) {
		_, replyErr := ctx.EffectiveMessage.Reply(bot, unavailable, nil)
		return replyErr
	}
	var positions []model.Position
	var sb strings.Builder
	if view != nil {
		sb.WriteString(simulationHeading(view))
		positions = view.Open
	} else {
		positions, err = b.pg.Positions(b.handlerContext(), ctx.EffectiveChat.Id)
		if err != nil {
			_, replyErr := ctx.EffectiveMessage.Reply(bot, unavailable, nil)
			return replyErr
		}
		sb.WriteString("<b>Persisted positions</b>\n")
	}
	if len(positions) == 0 {
		sb.WriteString("No open positions recorded.")
	} else {
		fmt.Fprintf(&sb, "<b>Open positions: %d</b>", len(positions))
	}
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
	view, err := b.operatorPortfolio(ctx.EffectiveChat.Id)
	if err != nil || (view == nil && b.pg == nil) {
		_, err := ctx.EffectiveMessage.Reply(bot, "PnL unavailable. Check /status.", nil)
		return err
	}
	if view != nil {
		text := fmt.Sprintf("%sClosed positions: %d\nOpen positions: %d\nRealized PnL: <b>%+.4f SOL</b>\nExcludes open positions, fees, slippage and rent.",
			simulationHeading(view), view.Closed, len(view.Open), view.RealizedPnLSOL)
		_, err := ctx.EffectiveMessage.Reply(bot, text, &gotgbot.SendMessageOpts{ParseMode: "HTML"})
		return err
	}
	p, err := b.pg.PnL(b.handlerContext(), ctx.EffectiveChat.Id)
	if err != nil {
		_, replyErr := ctx.EffectiveMessage.Reply(bot, "PnL unavailable. Check /status.", nil)
		return replyErr
	}
	text := fmt.Sprintf(
		"<b>Persisted trade history</b>\nBuys: %d (%.4f SOL)\nSells: %d (%.4f SOL)\nNet cash flow: <b>%+.4f SOL</b>",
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
	_, err := b.settingsStore.UpdateSetting(b.handlerContext(), chatID, model.SettingUpdate{
		Field:   model.SettingEngineRunning,
		Running: running,
	})
	if err != nil {
		_, replyErr := ctx.EffectiveMessage.Reply(bot, "Cannot change the engine", nil)
		return errors.Join(err, replyErr)
	}
	text := "Engine paused. New buys are disabled; open positions are still managed by the exit loop."
	if running {
		text = "Engine resumed. Risk checks and reconciliation holds still apply. Check /status for pending exits and holds."
	}
	_, err = ctx.EffectiveMessage.Reply(bot, text, nil)
	return err
}

func (b *Bot) onSettings(bot *gotgbot.Bot, ctx *ext.Context) error {
	return b.operatorReply(bot, ctx, "settings")
}

// All three display commands use the pipeline's view. Only /status probes
// store health. Neither a successful ping nor a running setting clears a hold.
func (b *Bot) operatorReply(bot *gotgbot.Bot, ctx *ext.Context, command string) error {
	request := b.handlerContext()
	if err := request.Err(); err != nil {
		return err
	}
	chatID := ctx.EffectiveChat.Id
	if b.pipeline == nil || chatID <= 0 || chatID != b.chatID || b.researchOnly {
		return b.reply(bot, ctx, "Operator status unavailable.")
	}
	var st Stats
	if command == "status" {
		st = b.pipeline.Stats(request)
	} else {
		st = b.pipeline.ProcessStats()
	}
	view, err := b.pipeline.OperatorSettings(request, chatID)
	if request.Err() != nil {
		return request.Err()
	}
	s := view.Effective
	available := err == nil && s.ChatID == chatID
	writable := available && view.FromStore && b.settingsStore != nil
	settings := "Engine setting: <b>unavailable</b>\nBuy admission requires valid settings. Check /settings again."
	if available {
		origin := "configuration (read-only)"
		if view.FromStore {
			origin = "PostgreSQL"
			if !writable {
				origin += " (read-only)"
			}
		}
		settings = fmt.Sprintf("Settings source: %s\nEngine setting: <b>%s</b>", origin, onOff(s.EngineRunning))
		if !s.EngineRunning {
			settings += "\nNew buys paused. The pause does not disable exit monitoring."
		}
		if command != "status" {
			settings += "\n" + settingsValues(s)
		}
	}
	opts := &gotgbot.SendMessageOpts{ParseMode: "HTML", ReplyParameters: &gotgbot.ReplyParameters{MessageId: ctx.EffectiveMessage.MessageId}}
	text := settings + "\n\n" + executionStatus(st)
	switch command {
	case "start":
		text = fmt.Sprintf("<b>nerau</b>\n%s\nKOL wallets: <b>%d</b>\n\n/status /settings /positions /pnl /kol_manage", text, st.Wallets)
		if writable {
			text += " /pause /resume"
		}
	case "settings":
		text = "<b>Effective settings</b>\n" + text
		if writable {
			text += "\n\nTap a value to apply it."
			opts.ReplyMarkup = settingsKeyboard(s)
		}
	case "status":
		text = fmt.Sprintf(
			"<b>Process status</b>\n%s\nUptime: %s\nKOL wallets: <b>%d</b>\nRedis ping: %s\nPostgres ping: %s\n\nEvents: %d\nSignals: %d\nBuys admitted: %d\nValid buy receipts: %d\nEntries recorded: %d\nPosition exits recorded: %d",
			text, st.Uptime, st.Wallets, ping(st.RedisPing), ping(st.PostgresPing),
			st.Events, st.Signals, st.Approved, st.Trades, st.RecordedBuys, st.RecordedExits,
		)
	}
	_, err = bot.SendMessageWithContext(request, chatID, text, opts)
	if err != nil {
		return errors.New("telegram operator reply failed")
	}
	return nil
}

// Keep familiar minimum decimal places without rounding small amounts to zero.
func settingNumber(v float64, places int) string {
	text := strconv.FormatFloat(v, 'f', -1, 64)
	_, fraction, _ := strings.Cut(text, ".")
	if len(fraction) < places {
		return strconv.FormatFloat(v, 'f', places, 64)
	}
	return text
}

func settingsValues(s model.Settings) string {
	return fmt.Sprintf(
		"Auto-buy: <b>%s SOL</b>\nSlippage: <b>%s%%</b>\nJito tip: <b>%s SOL</b>\nMin score: <b>%d</b>\nMin KOLs: <b>%d</b>\nMax token age: <b>%d min</b>",
		settingNumber(s.AutoBuyAmount, 3), settingNumber(s.SlippagePct, 0), settingNumber(s.JitoTipSOL, 4), s.MinScore, s.MinKOLs, s.MaxTokenAgeMin,
	)
}

// The callback reports the row returned by the update. Do not issue a second
// read that could attribute a concurrent operator's change to this action.
func settingsText(s model.Settings) string {
	text := fmt.Sprintf("<b>Stored settings</b>\nEngine: <b>%s</b>\n%s", onOff(s.EngineRunning), settingsValues(s))
	if s.MinScore == 0 || s.MinKOLs == 0 || s.MaxTokenAgeMin == 0 {
		text += "\nZero score, KOL or age limits inherit configuration. See /settings."
	}
	return text + "\n\nTap a value to apply it."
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
	s, err := b.settingsStore.UpdateSetting(b.handlerContext(), chatID, update)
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
	state := b.handlerContext()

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

func onOff(v bool) string {
	if v {
		return "running"
	}
	return "stopped"
}
