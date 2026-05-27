package kline

import (
	wsCore "cex_backend/internal/support/websocket/core"
	"log"
	"time"
)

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

// Kline K线数据结构
type Kline struct {
	Symbol    string  // 交易对
	Period    string  // 周期
	StartTime int64   // 开始时间戳(毫秒)
	Open      float64 // 开盘价
	High      float64 // 最高价
	Low       float64 // 最低价
	Close     float64 // 收盘价
	Volume    float64 // 成交量
}

// Trade 单笔成交数据
type Trade struct {
	Price  float64   // 成交价格
	Volume float64   // 成交数量
	Time   time.Time // 成交时间
}

// PairService 获取交易对列表的接口
type PairService interface {
	GetAllEnableSymbolList() ([]string, error)
}

// InitKlineSystem 初始化K线系统
func InitKlineSystem(pairService PairService, wsManager *wsCore.Manager) {
	StartDBWriter()
	WsManager = wsManager

	list, err := pairService.GetAllEnableSymbolList()
	if err != nil {
		log.Printf("K线初始化：获取交易对失败: %v", err)
		return
	}

	manager.Lock()
	defer manager.Unlock()

	for _, symbol := range list {
		if _, ok := manager.workers[symbol]; !ok {
			manager.workers[symbol] = NewKlineWorker(symbol)
		}
	}
	log.Printf("K线系统初始化完成，共加载 %d 个交易对", len(list))
}

// PushTrade 外部推送成交数据
func PushTrade(symbol string, price, volume float64) {
	worker := GetWorker(symbol)
	worker.PushTrade(Trade{
		Price:  price,
		Volume: volume,
		Time:   time.Now(),
	})
}

// getPeriodStart 计算周期开始时间（毫秒）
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
