package pipeline

import (
	"context"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"nerau/internal/model"
)

type harnessHotState struct {
	mu       sync.Mutex
	events   []model.BuyEvent
	seen     map[string]bool
	buys     map[string]map[string]time.Time
	counts   []int64
	cached   []model.Signal
	recorded chan model.BuyEvent
}

func (s *harnessHotState) RecordBuy(ctx context.Context, event model.BuyEvent) (bool, error) {
	s.mu.Lock()
	fresh := !s.seen[event.Signature]
	s.seen[event.Signature] = true
	if s.buys[event.Token] == nil {
		s.buys[event.Token] = make(map[string]time.Time)
	}
	s.buys[event.Token][event.Wallet] = event.At
	s.events = append(s.events, event)
	s.mu.Unlock()
	select {
	case s.recorded <- event:
		return fresh, nil
	case <-ctx.Done():
		return false, ctx.Err()
	}
}

func (s *harnessHotState) KOLCount(_ context.Context, token string, window time.Duration, now time.Time) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var count int64
	for wallet, at := range s.buys[token] {
		if at.Before(now.Add(-window)) {
			delete(s.buys[token], wallet)
		} else {
			count++
		}
	}
	s.counts = append(s.counts, count)
	return count, nil
}

func (s *harnessHotState) CacheSignal(_ context.Context, signal model.Signal) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cached = append(s.cached, signal)
	return nil
}

type harnessListener struct {
	events             []model.BuyEvent
	recorded           <-chan model.BuyEvent
	delivered, stopped chan struct{}
	release, finished  chan struct{}
}

func (l *harnessListener) Run(ctx context.Context, _ []string, out chan<- model.BuyEvent) error {
	defer close(l.finished)
	for _, event := range l.events {
		select {
		case out <- event:
		case <-ctx.Done():
			return ctx.Err()
		}
		select {
		case recorded := <-l.recorded:
			if recorded != event {
				return model.ErrUnavailable
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	close(l.delivered)
	<-ctx.Done()
	close(l.stopped)
	<-l.release
	return ctx.Err()
}

type harnessUnavailablePillars struct {
	market, security, holders, virality atomic.Uint64
}

func (p *harnessUnavailablePillars) Metrics(context.Context, string, model.Chain) (*model.MarketMetrics, error) {
	p.market.Add(1)
	return nil, model.ErrUnavailable
}

func (p *harnessUnavailablePillars) Check(context.Context, string, model.Chain) (*model.SecurityReport, error) {
	p.security.Add(1)
	return nil, model.ErrUnavailable
}

func (p *harnessUnavailablePillars) Analyze(context.Context, string, model.Chain) (*model.BubbleReport, error) {
	p.holders.Add(1)
	return nil, model.ErrUnavailable
}

func (p *harnessUnavailablePillars) Signal(context.Context, string, model.Chain) (*model.ViralityReport, error) {
	p.virality.Add(1)
	return nil, model.ErrUnavailable
}

type harnessEffects struct {
	buy, sell, notify, native, http atomic.Uint64
}

func (e *harnessEffects) Buy(context.Context, model.TradeRequest) (*model.TradeResult, error) {
	e.buy.Add(1)
	return nil, model.ErrUnavailable
}

func (e *harnessEffects) Sell(context.Context, model.TradeRequest) (*model.TradeResult, error) {
	e.sell.Add(1)
	return nil, model.ErrUnavailable
}

func (e *harnessEffects) Notify(context.Context, model.Notification) error {
	e.notify.Add(1)
	return model.ErrUnavailable
}

func (e *harnessEffects) SOLUSD(context.Context) (*model.NativePrice, error) {
	e.native.Add(1)
	return nil, model.ErrUnavailable
}

func (e *harnessEffects) RoundTrip(*http.Request) (*http.Response, error) {
	e.http.Add(1)
	return nil, model.ErrUnavailable
}

type harnessWallets struct{ wallets []string }

func (w harnessWallets) Wallets(context.Context) ([]string, error) {
	return append([]string(nil), w.wallets...), nil
}
func (harnessWallets) AddWallet(context.Context, string) error     { return model.ErrUnavailable }
func (harnessWallets) Ping(context.Context) (time.Duration, error) { return 0, nil }

type harnessPositions struct {
	*memPositions
	entered, stopped, release, finished  chan struct{}
	enteredOnce, stoppedOnce, finishOnce sync.Once
	writes                               atomic.Uint64
}

func (p *harnessPositions) Positions(ctx context.Context, _ int64) ([]model.Position, error) {
	p.enteredOnce.Do(func() { close(p.entered) })
	<-ctx.Done()
	p.stoppedOnce.Do(func() { close(p.stopped) })
	<-p.release
	p.finishOnce.Do(func() { close(p.finished) })
	return nil, ctx.Err()
}

func (p *harnessPositions) OpenPosition(context.Context, model.Position) (bool, error) {
	p.writes.Add(1)
	return false, model.ErrUnavailable
}
func (p *harnessPositions) UpdatePositionPeak(context.Context, int64, float64) error {
	p.writes.Add(1)
	return model.ErrUnavailable
}
func (p *harnessPositions) UpdatePositionQuantity(context.Context, int64, float64) error {
	p.writes.Add(1)
	return model.ErrUnavailable
}
func (p *harnessPositions) ClosePosition(context.Context, int64, float64, time.Time) error {
	p.writes.Add(1)
	return model.ErrUnavailable
}
func (p *harnessPositions) RealizedPnL(context.Context, int64, time.Time) (float64, error) {
	p.writes.Add(1)
	return 0, model.ErrUnavailable
}
