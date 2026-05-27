package kline

import (
	"cex_backend/internal/support/websocket/core"
	"sync"
)

// 该文件负责管理所有交易对的K线工作器，保证唯一不重复

// 全局 WS 管理器（在程序启动时初始化赋值）
var WsManager *core.Manager

// 全局K线管理器实例
var manager = &KlineManager{
	workers: make(map[string]*KlineWorker),
}

// KlineManager K线工作器管理器
type KlineManager struct {
	sync.RWMutex
	workers map[string]*KlineWorker
}

// GetWorker 获取或创建一个交易对的K线工作器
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
