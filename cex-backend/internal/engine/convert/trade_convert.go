package convert

import (
	appModel "cex_backend/internal/biz/spot/model"
	engineModel "cex_backend/internal/engine/model"
)

func ToModelTrades(trades []*engineModel.Trade) []*appModel.Trade {
	list := make([]*appModel.Trade, 0, len(trades))
	for _, trade := range trades {
		if trade == nil {
			continue
		}
		list = append(list, &appModel.Trade{
			Symbol:   trade.Symbol,
			Price:    trade.Price,
			Amount:   trade.Amount,
			Total:    trade.Total,
			BuyID:    trade.BuyID,
			SellID:   trade.SellID,
			BuyerID:  trade.BuyerID,
			SellerID: trade.SellerID,
		})
	}
	return list
}
