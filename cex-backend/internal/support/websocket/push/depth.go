package push

import wsCore "cex_backend/internal/support/websocket/core"

func SendDepth8(manager *wsCore.Manager, symbol string, bids [][]float64, asks [][]float64) error {
	Broadcast(manager, "depth:"+symbol, "depth", BuildDepthPayload("spot:"+symbol, symbol, bids, asks))
	return nil
}
