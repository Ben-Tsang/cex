package push

import wsCore "cex_backend/internal/support/websocket/core"

// SendPerpetualDepth 推送永续合约独立订单簿深度。
func SendPerpetualDepth(manager *wsCore.Manager, symbol string, bids [][]float64, asks [][]float64) error {
	Broadcast(manager, "perpetual_depth:"+symbol, "perpetual_depth", BuildDepthPayload("perpetual:"+symbol, symbol, bids, asks))
	return nil
}
