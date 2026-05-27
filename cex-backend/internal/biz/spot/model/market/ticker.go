package market

type Ticker struct {
	Symbol string `json:"symbol"`

	LastPrice float64 `json:"lastPrice"`

	High24h float64 `json:"high24h"`
	Low24h  float64 `json:"low24h"`

	Volume24h float64 `json:"volume24h"`
	Amount24h float64 `json:"amount24h"`

	Open24h float64 `json:"open24h"`

	ChangeRate float64 `json:"changeRate"`
}
