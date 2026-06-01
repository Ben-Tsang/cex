package push

import wsCore "cex_backend/internal/support/websocket/core"

// SendPerpetualTicker 推送永续合约行情摘要。
func SendPerpetualTicker(manager *wsCore.Manager, symbol string, data any) {
	Broadcast(manager, "perpetual_ticker:"+symbol, "perpetual_ticker", data)
}
