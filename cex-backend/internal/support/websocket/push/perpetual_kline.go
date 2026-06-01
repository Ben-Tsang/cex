package push

import wsCore "cex_backend/internal/support/websocket/core"

// SendPerpetualKline 推送永续合约独立 K 线更新。
// event 固定为 perpetual_kline，前端按 event 名分发；topic 携带 symbol 与 period 用于订阅过滤。
func SendPerpetualKline(manager *wsCore.Manager, topic string, data any) {
	Broadcast(manager, topic, "perpetual_kline", data)
}
