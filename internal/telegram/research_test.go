package telegram

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/PaulSonOfLars/gotgbot/v2"

	"nerau/internal/model"
)

type analyzerFunc func(context.Context, string, model.Chain, int, model.Settings) (*model.Signal, error)

func (f analyzerFunc) Analyze(ctx context.Context, token string, chain model.Chain, kolCount int, settings model.Settings) (*model.Signal, error) {
	return f(ctx, token, chain, kolCount, settings)
}

type fakeResearchSender struct {
	errs    []error
	sent    []string
	options []*gotgbot.SendMessageOpts
	clock   func()
}

func (f *fakeResearchSender) SendMessageWithContext(_ context.Context, chatID int64, text string, opts *gotgbot.SendMessageOpts) (*gotgbot.Message, error) {
	if chatID != 42 {
		return nil, errors.New("unexpected fake chat")
	}
	if f.clock != nil {
		f.clock()
	}
	f.sent = append(f.sent, text)
	f.options = append(f.options, opts)
	if len(f.errs) == 0 {
		return &gotgbot.Message{}, nil
	}
	err := f.errs[0]
	f.errs = f.errs[1:]
	return nil, err
}

type fakeDeliveryClock struct {
	now    time.Time
	waits  []time.Duration
	cancel bool
}

func (f *fakeDeliveryClock) current() time.Time { return f.now }

func (f *fakeDeliveryClock) wait(ctx context.Context, duration time.Duration) error {
	f.waits = append(f.waits, duration)
	if f.cancel {
		return context.Canceled
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	f.now = f.now.Add(duration)
	return nil
}

func TestValidMint(t *testing.T) {
	if !validMint("11111111111111111111111111111111") {
		t.Fatal("expected valid base58 public key")
	}
	for _, mint := range []string{"", "not-a-mint", "1111111111111111111111111111111", strings.Repeat("1", 45)} {
		if validMint(mint) {
			t.Errorf("validMint(%q) = true, want false", mint)
		}
	}
}

func TestResearchAuthorizationRequiresPrivateAdminUser(t *testing.T) {
	bot := NewResearch("", 42, nil)
	valid := &gotgbot.Message{Chat: gotgbot.Chat{Id: 42, Type: "private"}, From: &gotgbot.User{Id: 42}}
	cases := []struct {
		name string
		msg  *gotgbot.Message
		want bool
	}{
		{name: "admin private chat", msg: valid, want: true},
		{name: "nil message", msg: nil},
		{name: "wrong chat", msg: &gotgbot.Message{Chat: gotgbot.Chat{Id: 41, Type: "private"}, From: &gotgbot.User{Id: 42}}},
		{name: "wrong sender", msg: &gotgbot.Message{Chat: gotgbot.Chat{Id: 42, Type: "private"}, From: &gotgbot.User{Id: 41}}},
		{name: "bot sender", msg: &gotgbot.Message{Chat: gotgbot.Chat{Id: 42, Type: "private"}, From: &gotgbot.User{Id: 42, IsBot: true}}},
		{name: "group", msg: &gotgbot.Message{Chat: gotgbot.Chat{Id: 42, Type: "group"}, From: &gotgbot.User{Id: 42}}},
		{name: "sender chat", msg: &gotgbot.Message{Chat: gotgbot.Chat{Id: 42, Type: "private"}, From: &gotgbot.User{Id: 42}, SenderChat: &gotgbot.Chat{Id: 42}}},
		{name: "business message", msg: &gotgbot.Message{Chat: gotgbot.Chat{Id: 42, Type: "private"}, From: &gotgbot.User{Id: 42}, BusinessConnectionId: "business"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := bot.authorizedResearchMessage(tc.msg); got != tc.want {
				t.Fatalf("authorizedResearchMessage() = %t, want %t", got, tc.want)
			}
		})
	}
	for _, adminChatID := range []int64{0, -42} {
		if NewResearch("", adminChatID, nil).authorizedResearchMessage(valid) {
			t.Errorf("admin chat ID %d must reject all messages", adminChatID)
		}
	}
}

func TestResearchRunRejectsMissingAdminBeforePolling(t *testing.T) {
	for _, adminChatID := range []int64{0, -42} {
		err := NewResearch("not-used", adminChatID, nil).Run(context.Background())
		if err == nil || !strings.Contains(err.Error(), "TELEGRAM_ADMIN_CHAT_ID") {
			t.Fatalf("Run() with admin ID %d error = %v, want missing-admin configuration error", adminChatID, err)
		}
	}
}

func TestNewResearchHasNoDatabaseDependencies(t *testing.T) {
	bot := NewResearch("", 42, nil)
	if !bot.researchOnly || bot.state != nil || bot.pg != nil || bot.pipeline != nil {
		t.Fatal("NewResearch() must be isolated from trading state")
	}
	if strings.Contains(researchHelpText, "&lt;") || !strings.Contains(researchHelpText, "/analyze <exact Solana mint address>") {
		t.Fatalf("research help text is not plain-text usable: %q", researchHelpText)
	}
}

func TestResearchStatusReportsRuntimeAndCapacityWithoutClaimingSourceHealth(t *testing.T) {
	bot := NewResearch("", 42, analyzerFunc(func(context.Context, string, model.Chain, int, model.Settings) (*model.Signal, error) {
		return nil, nil
	}))
	startedAt := time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)
	bot.runCtxMu.Lock()
	bot.runStartedAt = startedAt
	bot.runCtxMu.Unlock()
	bot.analysisSlots <- struct{}{}

	got := bot.researchStatusAt(startedAt.Add(90 * time.Second))
	for _, want := range []string{
		"Research status",
		"Mode: <b>read-only</b>",
		"Runtime uptime: 1m30s",
		"Analyzer: configured",
		"Active analyses: 1/2",
		"Provider/RPC health: not probed by /status",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("researchStatusAt() missing %q in %q", want, got)
		}
	}
	for _, forbidden := range []string{"healthy", "https://", "provider body", "mint"} {
		if strings.Contains(strings.ToLower(got), forbidden) {
			t.Errorf("researchStatusAt() contains unsupported or sensitive detail %q: %q", forbidden, got)
		}
	}
}

func TestTokenRedactingHandlerCleansMessagesAttrsGroupsAndErrors(t *testing.T) {
	const token = "123456:secret-token"
	var output bytes.Buffer
	logger := slog.New(&tokenRedactingHandler{
		next:  slog.NewTextHandler(&output, nil),
		token: token,
	}).With("bootstrap", slog.Group("request", "url", "https://api.telegram.org/bot"+token+"/getUpdates", "cause", fmt.Errorf("HTTP 401 from bot%s", token))).WithGroup("poll")
	logger.Error("request failed for https://api.telegram.org/bot"+token+"/getUpdates", "error", fmt.Errorf("HTTP 401 Unauthorized: bot%s", token), "nested", slog.Group("detail", "url", "bot"+token))

	got := output.String()
	if strings.Contains(got, token) {
		t.Fatalf("log output leaked token: %s", got)
	}
	for _, want := range []string{"request failed", "getUpdates", "HTTP 401", "Unauthorized", "[REDACTED]", "bootstrap", "request", "poll", "nested", "detail"} {
		if !strings.Contains(got, want) {
			t.Errorf("log output lost actionable context %q: %s", want, got)
		}
	}
}

func TestPollingRequestTimeoutExceedsLongPollAndLibraryDefault(t *testing.T) {
	opts := pollingGetUpdatesOpts()
	if opts == nil || opts.RequestOpts == nil {
		t.Fatal("long-poll request options must set an explicit HTTP timeout")
	}
	longPollDuration := time.Duration(opts.Timeout) * time.Second
	if opts.RequestOpts.Timeout <= longPollDuration {
		t.Fatalf("HTTP timeout %s must exceed long-poll timeout %s", opts.RequestOpts.Timeout, longPollDuration)
	}
	if opts.RequestOpts.Timeout <= gotgbot.DefaultTimeout {
		t.Fatalf("HTTP timeout %s must exceed gotgbot default %s", opts.RequestOpts.Timeout, gotgbot.DefaultTimeout)
	}
}

func TestAnalyzeReadOnlyUsesSolanaAndNoManualKOLs(t *testing.T) {
	wantMint := "11111111111111111111111111111111"
	called := false
	bot := NewResearch("", 42, analyzerFunc(func(_ context.Context, mint string, chain model.Chain, kolCount int, settings model.Settings) (*model.Signal, error) {
		called = true
		if mint != wantMint || chain != model.ChainSolana || kolCount != 0 || settings != (model.Settings{}) {
			t.Fatalf("Analyze args = (%q, %q, %d, %+v)", mint, chain, kolCount, settings)
		}
		return &model.Signal{Token: mint, Chain: chain}, nil
	}))
	if _, err := bot.analyzeReadOnly(context.Background(), wantMint); err != nil {
		t.Fatalf("analyzeReadOnly() error = %v", err)
	}
	if !called {
		t.Fatal("analyzer was not called")
	}
}

func TestAnalyzeReadOnlyRejectsInconsistentSignals(t *testing.T) {
	mint := "11111111111111111111111111111111"
	for _, tc := range []struct {
		name   string
		signal *model.Signal
	}{
		{name: "wrong token", signal: &model.Signal{Token: "11111111111111111111111111111112", Chain: model.ChainSolana}},
		{name: "wrong chain", signal: &model.Signal{Token: mint, Chain: model.ChainEVM}},
		{name: "manual KOL count", signal: &model.Signal{Token: mint, Chain: model.ChainSolana, KOLCount: 1}},
		{name: "approved signal", signal: &model.Signal{Token: mint, Chain: model.ChainSolana, Approved: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bot := NewResearch("", 42, analyzerFunc(func(context.Context, string, model.Chain, int, model.Settings) (*model.Signal, error) {
				return tc.signal, nil
			}))
			if _, err := bot.analyzeReadOnly(context.Background(), mint); !errors.Is(err, errAnalyzerUnavailable) {
				t.Fatalf("analyzeReadOnly() error = %v, want unavailable", err)
			}
		})
	}
}

func TestAnalyzeReadOnlyBoundsConcurrencyAndRedactsErrors(t *testing.T) {
	entered := make(chan struct{}, maxConcurrentAnalyses)
	bot := NewResearch("", 42, analyzerFunc(func(ctx context.Context, _ string, _ model.Chain, _ int, _ model.Settings) (*model.Signal, error) {
		entered <- struct{}{}
		<-ctx.Done()
		return nil, errors.New("provider https://secret.example/path?token=secret")
	}))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, maxConcurrentAnalyses)
	for i := 0; i < maxConcurrentAnalyses; i++ {
		go func() {
			_, err := bot.analyzeReadOnly(ctx, "11111111111111111111111111111111")
			done <- err
		}()
	}
	for i := 0; i < maxConcurrentAnalyses; i++ {
		select {
		case <-entered:
		case <-time.After(time.Second):
			cancel()
			t.Fatal("analyzer did not start")
		}
	}
	if _, err := bot.analyzeReadOnly(context.Background(), "11111111111111111111111111111111"); !errors.Is(err, errAnalysisBusy) {
		cancel()
		t.Fatalf("overflow analysis error = %v, want capacity error", err)
	}
	cancel()
	for i := 0; i < maxConcurrentAnalyses; i++ {
		if err := <-done; !errors.Is(err, errAnalyzerUnavailable) || strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "https://") {
			t.Fatalf("analyzer error = %v, want redacted unavailable error", err)
		}
	}
}

func TestResearchAnalysisUsesRunContextAndCancelsOnShutdown(t *testing.T) {
	entered := make(chan struct{}, 1)
	bot := NewResearch("", 42, analyzerFunc(func(ctx context.Context, mint string, chain model.Chain, kolCount int, settings model.Settings) (*model.Signal, error) {
		entered <- struct{}{}
		<-ctx.Done()
		return nil, ctx.Err()
	}))
	_, cancel := bot.startRunContext(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := bot.analyzeReadOnly(bot.handlerContext(), "11111111111111111111111111111111")
		done <- err
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		cancel()
		t.Fatal("analysis did not start")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, errAnalyzerUnavailable) {
			t.Fatalf("analysis error = %v, want redacted cancellation result", err)
		}
	case <-time.After(time.Second):
		t.Fatal("analysis did not stop after run context cancellation")
	}
}

func TestResearchDeliveryPacesChunksAndRetriesBounded429(t *testing.T) {
	clock := &fakeDeliveryClock{now: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)}
	api429 := &gotgbot.TelegramError{
		Method:         "sendMessage",
		Code:           429,
		Description:    "retry after https://api.telegram.org/botsecret-token",
		ResponseParams: &gotgbot.ResponseParameters{RetryAfter: 2},
	}
	sender := &fakeResearchSender{errs: []error{api429}, clock: func() { clock.now = clock.now.Add(10 * time.Millisecond) }}
	delivery := newResearchDelivery(clock.current, clock.wait)
	chunks := []string{"<b>first</b>", "<b>second</b>"}
	err := delivery.sendChunks(context.Background(), sender, 42, 7, chunks, &gotgbot.SendMessageOpts{ParseMode: "HTML", AllowPaidBroadcast: true})
	if err != nil {
		t.Fatalf("sendChunks() error = %v", err)
	}
	if len(sender.sent) != 3 || sender.sent[0] != chunks[0] || sender.sent[1] != chunks[0] || sender.sent[2] != chunks[1] {
		t.Fatalf("sent chunks = %#v, want first/retry/second in order", sender.sent)
	}
	if len(clock.waits) != 2 || clock.waits[0] != 2*time.Second || clock.waits[1] <= 0 || clock.waits[1] > time.Second {
		t.Fatalf("waits = %#v, want bounded 429 delay then pacing delay", clock.waits)
	}
	for _, opts := range sender.options {
		if opts == nil || opts.AllowPaidBroadcast || opts.ParseMode != "HTML" || opts.ReplyParameters == nil || opts.ReplyParameters.MessageId != 7 {
			t.Fatalf("research reply options = %+v, want HTML reply with paid broadcast disabled", opts)
		}
	}
}

func TestResearchDeliveryRejectsLong429AndReportsPartialProgressWithoutDetails(t *testing.T) {
	clock := &fakeDeliveryClock{now: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)}
	api429 := &gotgbot.TelegramError{Method: "sendMessage", Code: 429, Description: "secret token https://api.telegram.org/botsecret-token", ResponseParams: &gotgbot.ResponseParameters{RetryAfter: int64(maxResearchRetryAfter/time.Second) + 1}}
	sender := &fakeResearchSender{errs: []error{api429}}
	delivery := newResearchDelivery(clock.current, clock.wait)
	err := delivery.sendChunks(context.Background(), sender, 42, 7, []string{"sent", "not sent"}, nil)
	if !errors.Is(err, errResearchDelivery) || !strings.Contains(err.Error(), "0/2") {
		t.Fatalf("sendChunks() error = %v, want safe 0/2 partial-delivery error", err)
	}
	var deliveryErr *researchDeliveryFailure
	if !errors.As(err, &deliveryErr) || deliveryErr.sent != 0 || deliveryErr.total != 2 {
		t.Fatalf("delivery progress = %+v, want 0/2", deliveryErr)
	}
	if strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "https://") || len(sender.sent) != 1 {
		t.Fatalf("delivery error leaked provider detail or retried an over-budget delay: %v; sent=%#v", err, sender.sent)
	}
}

func TestResearchDeliveryCancellationDuringPacingStopsFurtherChunks(t *testing.T) {
	clock := &fakeDeliveryClock{now: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC), cancel: true}
	sender := &fakeResearchSender{}
	delivery := newResearchDelivery(clock.current, clock.wait)
	err := delivery.sendChunks(context.Background(), sender, 42, 7, []string{"one", "two"}, nil)
	if !errors.Is(err, errResearchDelivery) || !strings.Contains(err.Error(), "1/2") || len(sender.sent) != 1 {
		t.Fatalf("sendChunks() error=%v sent=%#v, want one delivered chunk then cancellation", err, sender.sent)
	}
}

func TestResearchDeliveryCanceledQueuedReportDoesNotWaitForCurrentReport(t *testing.T) {
	clock := &fakeDeliveryClock{now: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)}
	enteredWait := make(chan struct{}, 1)
	releaseWait := make(chan struct{})
	delivery := newResearchDelivery(clock.current, func(ctx context.Context, delay time.Duration) error {
		enteredWait <- struct{}{}
		select {
		case <-releaseWait:
			clock.now = clock.now.Add(delay)
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	sender := &fakeResearchSender{}
	firstDone := make(chan error, 1)
	go func() {
		firstDone <- delivery.sendChunks(context.Background(), sender, 42, 7, []string{"first", "second"}, nil)
	}()
	select {
	case <-enteredWait:
	case <-time.After(time.Second):
		close(releaseWait)
		t.Fatal("first report did not reach inter-chunk wait")
	}
	queuedCtx, cancel := context.WithCancel(context.Background())
	cancel()
	started := time.Now()
	err := delivery.sendChunks(queuedCtx, sender, 42, 8, []string{"queued"}, nil)
	if !errors.Is(err, errResearchDelivery) || time.Since(started) > 100*time.Millisecond || len(sender.sent) != 1 {
		close(releaseWait)
		t.Fatalf("canceled queued delivery error=%v duration=%s sent=%#v", err, time.Since(started), sender.sent)
	}
	close(releaseWait)
	select {
	case err := <-firstDone:
		if err != nil || len(sender.sent) != 2 {
			t.Fatalf("first delivery error=%v sent=%#v", err, sender.sent)
		}
	case <-time.After(time.Second):
		t.Fatal("first report did not finish after releasing its wait")
	}
}

func TestResearchDeliveryRedactsSecond429(t *testing.T) {
	clock := &fakeDeliveryClock{now: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)}
	api429 := &gotgbot.TelegramError{Method: "sendMessage", Code: 429, Description: "secret token https://api.telegram.org/botsecret-token", ResponseParams: &gotgbot.ResponseParameters{RetryAfter: 1}}
	sender := &fakeResearchSender{errs: []error{api429, api429}}
	delivery := newResearchDelivery(clock.current, clock.wait)
	err := delivery.sendChunks(context.Background(), sender, 42, 7, []string{"one"}, nil)
	if !errors.Is(err, errResearchDelivery) || strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "https://") || len(sender.sent) != 2 {
		t.Fatalf("sendChunks() error=%v sent=%#v, want sanitized bounded retry failure", err, sender.sent)
	}
}

func TestFormatResearchReportEscapesAndDistinguishesMarketCapAndFDV(t *testing.T) {
	marketCap, fdv, change, buys, sells := 1200.0, 2400.0, 12.5, 7, 2
	signal := &model.Signal{
		Approved:        false,
		Score:           61,
		Checks:          []model.AnalysisCheck{{Name: "Gate <mint>", Status: "failed", Reason: "missing <authority> & unavailable"}},
		MissingEvidence: []string{"<script>alert(1)</script>"},
		RiskNotes:       []string{"untrusted <metadata>"},
		Bubble:          &model.BubbleReport{SupplyRaw: "1234500", SupplyDecimals: model.Ptr(2), SupplySlot: 987},
		Market: &model.MarketMetrics{
			Name:             "<b>unsafe name</b>",
			Symbol:           "<T>",
			Source:           "market & source",
			ObservedAt:       time.Date(2026, 11, 26, 1, 2, 3, 0, time.FixedZone("offset", 3600)),
			LiquidityScope:   "selected pair",
			MarketCapUSD:     &marketCap,
			FDVUSD:           &fdv,
			PriceChange5mPct: &change,
			Buys5m:           &buys,
			Sells5m:          &sells,
			MetadataWarnings: []string{"<iframe>warning</iframe>"},
		},
	}
	got := formatResearchReport("11111111111111111111111111111111", signal)
	for _, want := range []string{
		"RESEARCH ONLY — NO TRADE",
		"NOT AUTHORIZED FOR TRADING",
		"Mint: <code>11111111111111111111111111111111</code>",
		"not a win probability",
		"Provider market cap: 1200 USD (provider-reported) · FDV: 2400 USD (FDV)",
		"selected-pool liquidity:",
		"retrieved UTC 2026-11-26T00:02:03Z",
		"Upstream source freshness: unverified",
		"&lt;b&gt;unsafe name&lt;/b&gt;",
		"&lt;script&gt;alert(1)&lt;/script&gt;",
		"&lt;iframe&gt;warning&lt;/iframe&gt;",
		"&lt;authority&gt;",
		"linked clusters: unavailable",
		"Total supply: 1234500 base units · decimals: 2 · RPC slot: 987",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("report missing %q", want)
		}
	}
	for _, forbidden := range []string{"<script>", "<iframe>", "<b>unsafe", "https://"} {
		if strings.Contains(got, forbidden) {
			t.Errorf("report contains unescaped/unrequested content %q", forbidden)
		}
	}
}

func TestSplitResearchReportBoundsChunksAtClosedLineBoundaries(t *testing.T) {
	items := make([]string, 40)
	for i := range items {
		items[i] = strings.Repeat("<&", maxReportTextRunes)
	}
	report := formatResearchReport("11111111111111111111111111111111", &model.Signal{
		Checks:          []model.AnalysisCheck{{Name: strings.Repeat("<", 500), Status: "failed", Reason: strings.Repeat("&", 500)}},
		Reasons:         items,
		MissingEvidence: items,
		RiskNotes:       items,
		Market:          &model.MarketMetrics{MetadataWarnings: items},
	})
	parts := splitResearchReport(report)
	if len(parts) == 0 || len(parts) > maxTelegramChunks {
		t.Fatalf("splitResearchReport returned %d chunks, want 1..%d", len(parts), maxTelegramChunks)
	}
	for _, part := range parts {
		if len(part) > maxTelegramReportSize {
			t.Errorf("chunk has %d bytes, limit is %d", len(part), maxTelegramReportSize)
		}
		for _, tag := range []string{"b", "code"} {
			if strings.Count(part, "<"+tag+">") != strings.Count(part, "</"+tag+">") {
				t.Errorf("chunk has unbalanced %s tags", tag)
			}
		}
	}
	if !strings.Contains(strings.Join(parts, "\n"), "Further report details omitted.") {
		t.Fatal("oversized report did not state that details were omitted")
	}
}
