package common

import (
	engineModel "cex_backend/internal/engine/model"
	"sort"
	"sync"
)

type OrderBook struct {
	symbol string
	bids   []*engineModel.Order
	asks   []*engineModel.Order
	mu     sync.Mutex
}

func NewOrderBook(symbol string) *OrderBook {
	return &OrderBook{
		symbol: symbol,
		bids:   make([]*engineModel.Order, 0, 1000),
		asks:   make([]*engineModel.Order, 0, 1000),
	}
}

func (ob *OrderBook) Lock() { ob.mu.Lock() }

func (ob *OrderBook) Unlock() { ob.mu.Unlock() }

func (ob *OrderBook) AddOrder(order *engineModel.Order) {
	if order == nil {
		return
	}
	ob.mu.Lock()
	defer ob.mu.Unlock()
	ob.AddOrderNoLock(order)
}

func (ob *OrderBook) AddOrderNoLock(order *engineModel.Order) {
	if order == nil {
		return
	}
	switch order.Side {
	case engineModel.BookSideBuy:
		ob.bids = append(ob.bids, order)
		sort.SliceStable(ob.bids, func(i, j int) bool {
			if ob.bids[i].Price != ob.bids[j].Price {
				return ob.bids[i].Price > ob.bids[j].Price
			}
			return ob.bids[i].CreatedAt.Before(ob.bids[j].CreatedAt)
		})
	case engineModel.BookSideSell:
		ob.asks = append(ob.asks, order)
		sort.SliceStable(ob.asks, func(i, j int) bool {
			if ob.asks[i].Price != ob.asks[j].Price {
				return ob.asks[i].Price < ob.asks[j].Price
			}
			return ob.asks[i].CreatedAt.Before(ob.asks[j].CreatedAt)
		})
	}
}

func (ob *OrderBook) RemoveOrder(order *engineModel.Order) bool {
	if order == nil {
		return false
	}
	ob.mu.Lock()
	defer ob.mu.Unlock()
	return ob.RemoveOrderNoLock(order)
}

func (ob *OrderBook) RemoveOrderNoLock(order *engineModel.Order) bool {
	if order == nil {
		return false
	}
	target := &ob.bids
	if order.Side == engineModel.BookSideSell {
		target = &ob.asks
	}
	for i, item := range *target {
		if item.ID == order.ID {
			*target = append((*target)[:i], (*target)[i+1:]...)
			return true
		}
	}
	return false
}

func (ob *OrderBook) BestBuyNoLock() *engineModel.Order {
	if len(ob.bids) == 0 {
		return nil
	}
	return ob.bids[0]
}

func (ob *OrderBook) BestSellNoLock() *engineModel.Order {
	if len(ob.asks) == 0 {
		return nil
	}
	return ob.asks[0]
}

func (ob *OrderBook) GetBestBuy() *engineModel.Order {
	ob.mu.Lock()
	defer ob.mu.Unlock()
	return ob.BestBuyNoLock()
}

func (ob *OrderBook) GetBestSell() *engineModel.Order {
	ob.mu.Lock()
	defer ob.mu.Unlock()
	return ob.BestSellNoLock()
}

func (ob *OrderBook) Depth8Aggregate() (bids [][]float64, asks [][]float64) {
	ob.mu.Lock()
	defer ob.mu.Unlock()
	return aggregateLevels(ob.bids, true, 8), aggregateLevels(ob.asks, false, 8)
}

func (ob *OrderBook) Depth8() (bids [][]float64, asks [][]float64) {
	ob.mu.Lock()
	defer ob.mu.Unlock()
	return firstLevels(ob.bids, 8), firstLevels(ob.asks, 8)
}

func firstLevels(orders []*engineModel.Order, limit int) [][]float64 {
	levels := make([][]float64, 0, limit)
	for _, order := range orders {
		if len(levels) >= limit {
			break
		}
		remain := order.Amount - order.DealAmount
		if remain > AmountEps {
			levels = append(levels, []float64{order.Price, remain})
		}
	}
	return levels
}

func aggregateLevels(orders []*engineModel.Order, desc bool, limit int) [][]float64 {
	amountByPrice := make(map[float64]float64)
	for _, order := range orders {
		remain := order.Amount - order.DealAmount
		if remain > AmountEps {
			amountByPrice[order.Price] += remain
		}
	}

	prices := make([]float64, 0, len(amountByPrice))
	for price := range amountByPrice {
		prices = append(prices, price)
	}
	sort.Slice(prices, func(i, j int) bool {
		if desc {
			return prices[i] > prices[j]
		}
		return prices[i] < prices[j]
	})

	levels := make([][]float64, 0, limit)
	for i, price := range prices {
		if i >= limit {
			break
		}
		levels = append(levels, []float64{price, amountByPrice[price]})
	}
	return levels
}
