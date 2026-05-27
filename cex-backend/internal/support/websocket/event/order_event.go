package event

type OrderEvent struct {
	UserID uint64 `json:"userId"`
	Data   any    `json:"data"`
}
