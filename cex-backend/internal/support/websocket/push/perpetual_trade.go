package push

import wsCore "cex_backend/internal/support/websocket/core"

// SendPerpetualTrade 推送永续合约独立最新成交。
func SendPerpetualTrade(manager *wsCore.Manager, symbol string, data any) {
	Broadcast(manager, "perpetual_trades:"+symbol, "perpetual_trade", data)
}
