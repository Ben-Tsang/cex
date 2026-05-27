package model

type SubmitResult struct {
	Order       *Order
	Trades      []*Trade
	MakerOrders []*Order
}
