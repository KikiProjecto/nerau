package telegram

import (
	"context"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/PaulSonOfLars/gotgbot/v2"

	"nerau/internal/model"
)

const (
	maxConcurrentAnalyses   = 2
	analysisTimeout         = 20 * time.Second
	maxReportItems          = 12
	maxReportTextRunes      = 220
	maxReportFieldBytes     = 240
	maxTelegramReportSize   = 3900
	maxTelegramChunks       = 4
	maxResearchRetryAfter   = 5 * time.Second
	researchDeliveryTimeout = 20 * time.Second
)

var (
	errAnalyzerUnavailable = errors.New("read-only analyzer unavailable")
	errAnalysisBusy        = errors.New("analysis capacity reached")
	errResearchDelivery    = errors.New("research message delivery failed")
)

type researchDeliveryFailure struct {
	sent  int
	total int
}

func (e *researchDeliveryFailure) Error() string {
	return fmt.Sprintf("%v: delivered %d/%d report parts", errResearchDelivery, e.sent, e.total)
}

func (e *researchDeliveryFailure) Unwrap() error { return errResearchDelivery }

type researchMessageSender interface {
	SendMessageWithContext(context.Context, int64, string, *gotgbot.SendMessageOpts) (*gotgbot.Message, error)
}

type researchDelivery struct {
	gate     chan struct{}
	lastSent map[int64]time.Time
	now      func() time.Time
	wait     func(context.Context, time.Duration) error
}

func newResearchDelivery(now func() time.Time, wait func(context.Context, time.Duration) error) *researchDelivery {
	return &researchDelivery{gate: make(chan struct{}, 1), lastSent: make(map[int64]time.Time), now: now, wait: wait}
}

func waitResearchContext(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (d *researchDelivery) sendChunks(parent context.Context, sender researchMessageSender, chatID, replyTo int64, chunks []string, opts *gotgbot.SendMessageOpts) error {
	if d == nil || sender == nil || d.now == nil || d.wait == nil || chatID <= 0 || len(chunks) == 0 || len(chunks) > maxTelegramChunks {
		return errResearchDelivery
	}
	ctx, cancel := context.WithTimeout(parent, researchDeliveryTimeout)
	defer cancel()

	select {
	case d.gate <- struct{}{}:
		defer func() { <-d.gate }()
	case <-ctx.Done():
		return researchDeliveryError(0, len(chunks))
	}
	sent := 0
	lastSent := d.lastSent[chatID]
	for _, chunk := range chunks {
		if !lastSent.IsZero() {
			delay := time.Second - d.now().Sub(lastSent)
			if delay > 0 {
				if err := d.wait(ctx, delay); err != nil {
					return researchDeliveryError(sent, len(chunks))
				}
			}
		}
		for attempt := 0; ; attempt++ {
			if ctx.Err() != nil {
				return researchDeliveryError(sent, len(chunks))
			}
			replyOpts := copyResearchReplyOptions(opts, replyTo)
			_, err := sender.SendMessageWithContext(ctx, chatID, chunk, replyOpts)
			lastSent = d.now()
			d.lastSent[chatID] = lastSent
			if err == nil {
				sent++
				break
			}
			if attempt > 0 {
				return researchDeliveryError(sent, len(chunks))
			}
			var telegramErr *gotgbot.TelegramError
			if !errors.As(err, &telegramErr) || telegramErr.Code != 429 || telegramErr.ResponseParams == nil {
				return researchDeliveryError(sent, len(chunks))
			}
			retryAfter := telegramErr.ResponseParams.RetryAfter
			if retryAfter <= 0 || retryAfter > int64(maxResearchRetryAfter/time.Second) {
				return researchDeliveryError(sent, len(chunks))
			}
			if err := d.wait(ctx, time.Duration(retryAfter)*time.Second); err != nil {
				return researchDeliveryError(sent, len(chunks))
			}
		}
	}
	return nil
}

func copyResearchReplyOptions(opts *gotgbot.SendMessageOpts, replyTo int64) *gotgbot.SendMessageOpts {
	var copy gotgbot.SendMessageOpts
	if opts != nil {
		copy = *opts
	}
	copy.AllowPaidBroadcast = false
	if replyTo > 0 {
		copy.ReplyParameters = &gotgbot.ReplyParameters{MessageId: replyTo, AllowSendingWithoutReply: true}
	}
	return &copy
}

func researchDeliveryError(sent, total int) error {
	return &researchDeliveryFailure{sent: sent, total: total}
}

const researchHelpText = "Research-only mode. Use /analyze <exact Solana mint address> for a read-only report. No trade or settings controls are available."

type tokenRedactingHandler struct {
	next  slog.Handler
	token string
}

func newTokenRedactingLogger(token string) *slog.Logger {
	return slog.New(&tokenRedactingHandler{next: slog.Default().Handler(), token: token})
}

func (h *tokenRedactingHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h *tokenRedactingHandler) Handle(ctx context.Context, record slog.Record) error {
	if h.token == "" {
		return h.next.Handle(ctx, record)
	}
	clean := slog.NewRecord(record.Time, record.Level, h.redact(record.Message), record.PC)
	record.Attrs(func(attr slog.Attr) bool {
		clean.AddAttrs(h.redactAttr(attr))
		return true
	})
	return h.next.Handle(ctx, clean)
}

func (h *tokenRedactingHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	clean := make([]slog.Attr, len(attrs))
	for i, attr := range attrs {
		clean[i] = h.redactAttr(attr)
	}
	return &tokenRedactingHandler{next: h.next.WithAttrs(clean), token: h.token}
}

func (h *tokenRedactingHandler) WithGroup(name string) slog.Handler {
	return &tokenRedactingHandler{next: h.next.WithGroup(h.redact(name)), token: h.token}
}

func (h *tokenRedactingHandler) redact(value string) string {
	if h.token == "" {
		return value
	}
	return strings.ReplaceAll(value, h.token, "[REDACTED]")
}

func (h *tokenRedactingHandler) redactAttr(attr slog.Attr) slog.Attr {
	attr.Key = h.redact(attr.Key)
	attr.Value = h.redactValue(attr.Value)
	return attr
}

func (h *tokenRedactingHandler) redactValue(value slog.Value) slog.Value {
	value = value.Resolve()
	switch value.Kind() {
	case slog.KindString:
		return slog.StringValue(h.redact(value.String()))
	case slog.KindGroup:
		attrs := value.Group()
		for i, attr := range attrs {
			attrs[i] = h.redactAttr(attr)
		}
		return slog.GroupValue(attrs...)
	case slog.KindAny:
		switch raw := value.Any().(type) {
		case error:
			return slog.StringValue(h.redact(raw.Error()))
		case fmt.Stringer:
			return slog.StringValue(h.redact(raw.String()))
		case string:
			return slog.StringValue(h.redact(raw))
		}
	}
	return value
}

// Analyzer is the engine's read-only selection API. Implementations must not
// execute trades; manual analysis always supplies zero observed KOL confluence.
type Analyzer interface {
	Analyze(context.Context, string, model.Chain, int, model.Settings) (*model.Signal, error)
}

func (b *Bot) analyzeReadOnly(parent context.Context, mint string) (*model.Signal, error) {
	b.analyzerMu.RLock()
	analyzer, slots := b.analyzer, b.analysisSlots
	b.analyzerMu.RUnlock()
	if analyzer == nil || slots == nil {
		return nil, errAnalyzerUnavailable
	}
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
	default:
		return nil, errAnalysisBusy
	}
	ctx, cancel := context.WithTimeout(parent, analysisTimeout)
	defer cancel()
	signal, err := analyzer.Analyze(ctx, mint, model.ChainSolana, 0, model.Settings{})
	if err != nil {
		return nil, errAnalyzerUnavailable
	}
	if signal == nil {
		return nil, errAnalyzerUnavailable
	}
	if signal.Token != mint || signal.Chain != model.ChainSolana || signal.KOLCount != 0 || signal.Approved {
		return nil, errAnalyzerUnavailable
	}
	return signal, nil
}

func formatResearchReport(mint string, signal *model.Signal) string {
	var out strings.Builder
	out.WriteString("<b>RESEARCH ONLY — NO TRADE</b>\n")
	fmt.Fprintf(&out, "Mint: <code>%s</code>\n", safeHTML(mint))
	if signal == nil {
		out.WriteString("Analysis result unavailable.")
		return out.String()
	}
	out.WriteString("Analysis decision: <b>NOT AUTHORIZED FOR TRADING</b>\n")
	fmt.Fprintf(&out, "Deterministic score: <b>%d/100</b> (not a win probability or return forecast)\n", signal.Score)
	fmt.Fprintf(&out, "Manual KOL count: %d (no manual confluence supplied)\n", signal.KOLCount)

	out.WriteString("\n<b>Market observations</b>\n")
	if signal.Market == nil {
		out.WriteString("Unavailable\n")
	} else {
		m := signal.Market
		name, symbol := knownText(m.Name), knownText(m.Symbol)
		fmt.Fprintf(&out, "Name/symbol: %s / %s\n", safeHTML(name), safeHTML(symbol))
		fmt.Fprintf(&out, "Source: %s · retrieved UTC %s\n", safeHTML(knownText(m.Source)), formatTime(m.ObservedAt))
		out.WriteString("Upstream source freshness: unverified\n")
		fmt.Fprintf(&out, "Price: %s · selected-pool liquidity: %s USD (%s)\n", formatFloat(m.PriceUSD), formatFloat(m.LiquidityUSD), safeHTML(knownText(m.LiquidityScope)))
		fmt.Fprintf(&out, "5m volume: %s USD · buys/sells: %s/%s · price change: %s\n", formatFloat(m.Volume5mUSD), formatInt(m.Buys5m), formatInt(m.Sells5m), formatOptionalFloat(m.PriceChange5mPct, "%"))
		fmt.Fprintf(&out, "Provider market cap: %s · FDV: %s\n", formatOptionalFloat(m.MarketCapUSD, " USD (provider-reported)"), formatOptionalFloat(m.FDVUSD, " USD (FDV)"))
		fmt.Fprintf(&out, "Pair created: %s · age basis: %s\n", formatTime(m.PairCreatedAt), safeHTML(knownText(m.AgeBasis)))
		fmt.Fprintf(&out, "Previous 5m volume: %s · 5m volume change: %s\n", formatOptionalFloat(m.PrevVolumeUSD, " USD"), formatOptionalSurge(m))
		if len(m.MetadataWarnings) > 0 {
			out.WriteString("Metadata warnings:\n")
			writeReportList(&out, m.MetadataWarnings)
		}
	}

	out.WriteString("\n<b>Deterministic checks</b>\n")
	if len(signal.Checks) == 0 {
		out.WriteString("No gate-check details returned by the analyzer.\n")
	} else {
		for _, check := range signal.Checks[:min(len(signal.Checks), maxReportItems)] {
			fmt.Fprintf(&out, "• %s: <b>%s</b> — %s\n", safeHTML(check.Name), safeHTML(check.Status), safeHTML(check.Reason))
		}
	}
	if len(signal.Reasons) > 0 {
		out.WriteString("\n<b>Decision reasons</b>\n")
		writeReportList(&out, signal.Reasons)
	}

	out.WriteString("\n<b>Security</b>\n")
	if s := signal.Security; s == nil {
		out.WriteString("Unavailable\n")
	} else {
		fmt.Fprintf(&out, "Mint/freeze authority revoked: %s/%s · honeypot: %s\n", formatOptionalBool(s.MintRevoked), formatOptionalBool(s.FreezeRevoked), formatOptionalBool(s.Honeypot))
		fmt.Fprintf(&out, "Buy/sell tax: %s/%s · LP locked: %s · dev holding: %s\n", formatOptionalFloat(s.BuyTaxPct, "%"), formatOptionalFloat(s.SellTaxPct, "%"), formatOptionalFloat(s.LPLockedPct, "%"), formatOptionalFloat(s.DevHoldPct, "%"))
	}

	out.WriteString("\n<b>Holder and attention observations</b>\n")
	if b := signal.Bubble; b == nil {
		out.WriteString("Holder data unavailable\n")
	} else {
		clusters := "unavailable"
		if b.ClusterCount > 0 {
			clusters = strconv.Itoa(b.ClusterCount)
		}
		fmt.Fprintf(&out, "Top 10: %s · insider: %s · largest cluster: %s · holders: %s · linked clusters: %s · observed: %s\n", formatOptionalFloat(b.Top10Pct, "%"), formatOptionalFloat(b.InsiderPct, "%"), formatOptionalFloat(b.MaxClusterPct, "%"), formatInt(b.HolderCount), clusters, formatTime(b.ObservedAt))
		if b.SupplyRaw != "" {
			decimals := "unavailable"
			if b.SupplyDecimals != nil {
				decimals = strconv.Itoa(*b.SupplyDecimals)
			}
			fmt.Fprintf(&out, "Total supply: %s base units · decimals: %s · RPC slot: %s\n", safeHTML(b.SupplyRaw), decimals, formatSlot(b.SupplySlot))
		} else {
			out.WriteString("Total supply: unavailable\n")
		}
	}
	if v := signal.Virality; v == nil {
		out.WriteString("Virality data unavailable\n")
	} else {
		fmt.Fprintf(&out, "Mentions/15m: %s · paid boost: %s\n", formatInt(v.Mentions15m), formatOptionalBool(v.DexPaid))
	}

	out.WriteString("\n<b>Missing evidence</b>\n")
	if len(signal.MissingEvidence) == 0 {
		out.WriteString("No missing-evidence list returned by the analyzer.\n")
	} else {
		writeReportList(&out, signal.MissingEvidence)
	}
	out.WriteString("\n<b>Risk notes</b>\n")
	if len(signal.RiskNotes) == 0 {
		out.WriteString("No risk-note list returned by the analyzer.\n")
	} else {
		writeReportList(&out, signal.RiskNotes)
	}
	out.WriteString("\nRead-only analysis only. This result does not authorize or execute a trade.")
	return out.String()
}

func writeReportList(out *strings.Builder, items []string) {
	for _, item := range items[:min(len(items), maxReportItems)] {
		fmt.Fprintf(out, "• %s\n", safeHTML(item))
	}
	if len(items) > maxReportItems {
		fmt.Fprintf(out, "• %d additional items omitted\n", len(items)-maxReportItems)
	}
}

func safeHTML(value string) string {
	var clean strings.Builder
	clean.Grow(min(len(value), maxReportFieldBytes))
	count := 0
	escapedBytes := 0
	truncated := false
	for _, r := range value {
		if count >= maxReportTextRunes {
			truncated = true
			break
		}
		if unicode.IsControl(r) {
			r = ' '
		}
		escapedBytes += len(html.EscapeString(string(r)))
		if escapedBytes > maxReportFieldBytes {
			truncated = true
			break
		}
		clean.WriteRune(r)
		count++
	}
	value = strings.TrimSpace(clean.String())
	if truncated {
		value += "…"
	}
	return html.EscapeString(value)
}

func splitResearchReport(report string) []string {
	const truncationNotice = "Further report details omitted."
	var chunks []string
	var current strings.Builder
	for _, line := range strings.Split(report, "\n") {
		if len(line) > maxTelegramReportSize {
			line = safeHTML(line)
		}
		if current.Len() > 0 && current.Len()+1+len(line) > maxTelegramReportSize {
			chunks = append(chunks, current.String())
			current.Reset()
			if len(chunks) == maxTelegramChunks-1 {
				remaining := maxTelegramReportSize - len(truncationNotice) - 1
				for _, remainingLine := range strings.Split(line, "\n") {
					if current.Len()+len(remainingLine)+1 > remaining {
						break
					}
					if current.Len() > 0 {
						current.WriteByte('\n')
					}
					current.WriteString(remainingLine)
				}
				current.WriteString("\n" + truncationNotice)
				chunks = append(chunks, current.String())
				return chunks
			}
		}
		if current.Len() > 0 {
			current.WriteByte('\n')
		}
		current.WriteString(line)
	}
	if current.Len() > 0 {
		chunks = append(chunks, current.String())
	}
	return chunks
}

func knownText(value string) string {
	if strings.TrimSpace(value) == "" {
		return "unknown"
	}
	return value
}

func formatTime(value time.Time) string {
	if value.IsZero() {
		return "unavailable"
	}
	return value.UTC().Format(time.RFC3339)
}

func formatFloat(value float64) string {
	if !model.Finite(value) {
		return "unavailable"
	}
	return strconv.FormatFloat(value, 'g', 6, 64)
}

func formatOptionalFloat(value *float64, suffix string) string {
	if value == nil || !model.Finite(*value) {
		return "unavailable"
	}
	return formatFloat(*value) + suffix
}

func formatOptionalSurge(m *model.MarketMetrics) string {
	if m.PrevVolumeUSD == nil || !model.Finite(*m.PrevVolumeUSD) || *m.PrevVolumeUSD <= 0 {
		return "unavailable"
	}
	surge := m.VolumeSurgePct()
	if !model.Finite(surge) {
		return "unavailable"
	}
	return formatFloat(surge) + "%"
}

func formatInt(value *int) string {
	if value == nil {
		return "unavailable"
	}
	return strconv.Itoa(*value)
}

func formatOptionalBool(value *bool) string {
	if value == nil {
		return "unavailable"
	}
	return strconv.FormatBool(*value)
}

func formatSlot(slot uint64) string {
	if slot == 0 {
		return "unavailable"
	}
	return strconv.FormatUint(slot, 10)
}
