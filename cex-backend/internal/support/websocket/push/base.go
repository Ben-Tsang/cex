package push

import (
	wsCore "cex_backend/internal/support/websocket/core"
	"encoding/json"
)

var Manager *wsCore.Manager

func Broadcast(manager *wsCore.Manager, topic string, event string, data any) {
	if manager == nil {
		manager = Manager
	}
	if manager == nil {
		return
	}
	payload, err := json.Marshal(map[string]any{
		"event": event,
		"data":  data,
	})
	if err == nil {
		manager.Broadcast(topic, payload)
	}
}
