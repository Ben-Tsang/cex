package kline

import (
	wsCore "cex_backend/internal/support/websocket/core"
	"log"
	"time"
)

// 该文件定义永续合约 K 线系统的核心类型与初始化入口。
// 永续 K 线必须和现货 K 线物理隔离：独立的内存工作器、独立的 InfluxDB measurement、
// 独立的 WS 推送 topic，避免相同 symbol（如 BTCUSDT）的现货/永续数据互相污染。

// K线周期常量
const (
	Period1M  = "1m"
	Period5M  = "5m"
	Period15M = "15m"
	Period1H  = "1h"
	Period1D  = "1d"
)

// 所有支持的K线周期
var allPeriods = []string{Period1M, Period5M, Period15M, Period1H, Period1D}

// Kline 永续合约 K 线数据结构。
type Kline struct {
	Symbol    string  // 合约交易对
	Period    string  // 周期
	StartTime int64   // 开始时间戳(毫秒)
	Open      float64 // 开盘价
	High      float64 // 最高价
	Low       float64 // 最低价
	Close     float64 // 收盘价
	Volume    float64 // 成交量
}

// Trade 单笔成交数据。
type Trade struct {
	Price  float64   // 成交价格
	Volume float64   // 成交数量
	Time   time.Time // 成交时间
}

// InitKlineSystem 初始化永续合约 K 线系统。
// symbols 为已启用的永续合约交易对集合，wsManager 用于实时推送。
func InitKlineSystem(symbols []string, wsManager *wsCore.Manager) {
	StartDBWriter()
	WsManager = wsManager

	manager.Lock()
	defer manager.Unlock()

	for _, symbol := range symbols {
		if symbol == "" {
			continue
		}
		if _, ok := manager.workers[symbol]; !ok {
			manager.workers[symbol] = NewKlineWorker(symbol)
		}
	}
	log.Printf("永续 K 线系统初始化完成，共加载 %d 个合约", len(symbols))
}

// PushTrade 外部推送成交数据，驱动永续 K 线实时聚合。
func PushTrade(symbol string, price, volume float64) {
	if symbol == "" || price <= 0 || volume <= 0 {
		return
	}
	worker := GetWorker(symbol)
	worker.PushTrade(Trade{
		Price:  price,
		Volume: volume,
		Time:   time.Now(),
	})
}

// getPeriodStart 计算周期开始时间（毫秒）。
func getPeriodStart(t time.Time, period string) int64 {
	switch period {
	case Period1M:
		return t.Truncate(1 * time.Minute).UnixMilli()
	case Period5M:
		return t.Truncate(5 * time.Minute).UnixMilli()
	case Period15M:
		return t.Truncate(15 * time.Minute).UnixMilli()
	case Period1H:
		return t.Truncate(1 * time.Hour).UnixMilli()
	case Period1D:
		return t.Truncate(24 * time.Hour).UnixMilli()
	default:
		return t.UnixMilli()
	}
}
