package kline

import (
	"cex_backend/internal/support/websocket/push"
	"log"
	"sync"
	"time"
)

// KlineWorker 单个永续合约的 K 线聚合工作器。
type KlineWorker struct {
	symbol    string
	tradeChan chan Trade
	klineMap  map[string]*Kline
	mu        sync.RWMutex
}

// NewKlineWorker 创建并启动一个永续 K 线工作器。
func NewKlineWorker(symbol string) *KlineWorker {
	w := &KlineWorker{
		symbol:    symbol,
		tradeChan: make(chan Trade, 10000),
		klineMap:  make(map[string]*Kline),
	}
	w.autoCreateNewKline(time.Now().UTC())
	go w.run()
	return w
}

// PushTrade 把一笔成交投递到工作器队列。
func (w *KlineWorker) PushTrade(trade Trade) {
	select {
	case w.tradeChan <- trade:
	default:
		log.Printf("永续 K 线通道已满，丢弃数据: %s", w.symbol)
	}
}

func (w *KlineWorker) run() {
	minuteTicker := time.NewTicker(1 * time.Minute)
	defer minuteTicker.Stop()

	log.Printf("永续 K 线工作器已启动: %s", w.symbol)

	for {
		select {
		case <-minuteTicker.C:
			w.autoCreateNewKline(time.Now().UTC())

		case trade := <-w.tradeChan:
			w.calcKline(trade)
			w.pushUpdate()
		}
	}
}

func (w *KlineWorker) calcKline(trade Trade) {
	w.mu.Lock()
	defer w.mu.Unlock()
	now := trade.Time.UTC()

	for _, period := range allPeriods {
		start := getPeriodStart(now, period)
		k, exist := w.klineMap[period]

		if !exist || k.StartTime != start {
			k = &Kline{
				Symbol:    w.symbol,
				Period:    period,
				StartTime: start,
				Open:      trade.Price,
				High:      trade.Price,
				Low:       trade.Price,
				Close:     trade.Price,
				Volume:    0,
			}
			w.klineMap[period] = k
		}

		if trade.Price > k.High {
			k.High = trade.Price
		}
		if trade.Price < k.Low {
			k.Low = trade.Price
		}
		k.Close = trade.Price
		k.Volume += trade.Volume

		snapshot := *k
		SendAsync(&snapshot)
	}
}

func (w *KlineWorker) pushUpdate() {
	w.mu.RLock()
	defer w.mu.RUnlock()

	now := time.Now().UTC()
	for _, period := range allPeriods {
		start := getPeriodStart(now, period)
		k := w.klineMap[period]
		if k == nil || k.StartTime != start {
			continue
		}

		topic := "perpetual_kline:" + w.symbol + ":" + period
		push.SendPerpetualKline(WsManager, topic, k)
	}
}

func (w *KlineWorker) autoCreateNewKline(now time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()

	for _, period := range allPeriods {
		start := getPeriodStart(now, period)
		k, exist := w.klineMap[period]

		if !exist {
			w.klineMap[period] = &Kline{
				Symbol:    w.symbol,
				Period:    period,
				StartTime: start,
				Open:      0,
				High:      0,
				Low:       0,
				Close:     0,
				Volume:    0,
			}
			continue
		}

		if k.StartTime != start {
			SendAsync(k)

			open := k.Close
			if open < 0 {
				open = 0
			}
			w.klineMap[period] = &Kline{
				Symbol:    w.symbol,
				Period:    period,
				StartTime: start,
				Open:      open,
				High:      open,
				Low:       open,
				Close:     open,
				Volume:    0,
			}
		}
	}
}
