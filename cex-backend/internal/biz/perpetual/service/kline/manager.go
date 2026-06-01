package kline

import (
	"cex_backend/internal/support/websocket/core"
	"sync"
)

// 该文件管理所有永续合约的 K 线工作器，保证每个交易对唯一不重复。

// 全局 WS 管理器（在程序启动时初始化赋值）
var WsManager *core.Manager

// 永续 K 线工作器管理器实例（与现货 K 线管理器相互独立）
var manager = &KlineManager{
	workers: make(map[string]*KlineWorker),
}

// KlineManager 永续 K 线工作器管理器。
type KlineManager struct {
	sync.RWMutex
	workers map[string]*KlineWorker
}

// GetWorker 获取或创建一个永续合约的 K 线工作器。
func GetWorker(symbol string) *KlineWorker {
	manager.RLock()
	worker, ok := manager.workers[symbol]
	manager.RUnlock()

	if ok {
		return worker
	}

	manager.Lock()
	defer manager.Unlock()

	if worker, ok = manager.workers[symbol]; ok {
		return worker
	}

	worker = NewKlineWorker(symbol)
	manager.workers[symbol] = worker
	return worker
}
