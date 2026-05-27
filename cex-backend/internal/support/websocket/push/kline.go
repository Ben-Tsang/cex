package push

import wsCore "cex_backend/internal/support/websocket/core"

func SendKline(manager *wsCore.Manager, topic string, data any) {
	Broadcast(manager, topic, "kline", data)
}
