package push

func SendTrade(topic string, data any) {
	Broadcast(nil, topic, "trade", data)
}
