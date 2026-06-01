package spot

import (
	"cex_backend/internal/engine/core/common"
	engineModel "cex_backend/internal/engine/model"
	"errors"
	"sync"
	"time"
)

type OrderBook = common.OrderBook

type OnTradeFunc func(trade *engineModel.Trade)

type SpotMatchingEngine struct {
	mu      sync.RWMutex
	books   map[string]*OrderBook
	onTrade OnTradeFunc
}

func NewSpotMatchingEngine() *SpotMatchingEngine {
	return &SpotMatchingEngine{books: make(map[string]*OrderBook)}
}

var DefaultEngine = NewSpotMatchingEngine()

func (e *SpotMatchingEngine) InitOrderBooks(symbols []string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, symbol := range symbols {
		if _, ok := e.books[symbol]; !ok {
			e.books[symbol] = common.NewOrderBook(symbol)
		}
	}
}

func (e *SpotMatchingEngine) GetOrderBook(symbol string) *OrderBook {
	e.mu.RLock()
	book, ok := e.books[symbol]
	e.mu.RUnlock()
	if ok {
		return book
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if book, ok = e.books[symbol]; !ok {
		book = common.NewOrderBook(symbol)
		e.books[symbol] = book
	}
	return book
}

func (e *SpotMatchingEngine) OnTrade(f OnTradeFunc) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.onTrade = f
}

func (e *SpotMatchingEngine) SubmitOrder(order *engineModel.Order) (*engineModel.SubmitResult, error) {
	if order == nil || order.Symbol == "" || order.Amount <= 0 || order.Price <= 0 {
		return nil, errors.New("invalid spot order")
	}
	if order.CreatedAt.IsZero() {
		order.CreatedAt = time.Now()
	}

	book := e.GetOrderBook(order.Symbol)
	result := &engineModel.SubmitResult{Order: order}
	isMarketOrder := order.Type == "market"

	book.Lock()
	switch order.Side {
	case engineModel.BookSideBuy:
		e.matchBuy(book, order, result, isMarketOrder)
	case engineModel.BookSideSell:
		e.matchSell(book, order, result, isMarketOrder)
	default:
		book.Unlock()
		return nil, errors.New("unsupported spot order side")
	}

	if order.Amount-order.DealAmount > common.AmountEps {
		if isMarketOrder {
			order.Status = engineModel.OrderStatusCanceled
		} else {
			order.Status = engineModel.OrderStatusWaiting
			if order.DealAmount > common.AmountEps {
				order.Status = engineModel.OrderStatusPartial
			}
			book.AddOrderNoLock(order)
		}
	} else {
		order.Status = engineModel.OrderStatusCompleted
	}
	book.Unlock()

	e.emitTrades(result.Trades)
	return result, nil
}

func (e *SpotMatchingEngine) CancelOrder(order *engineModel.Order) (*engineModel.Order, error) {
	if order == nil || order.Symbol == "" {
		return nil, errors.New("invalid spot order")
	}
	book := e.GetOrderBook(order.Symbol)
	book.Lock()
	defer book.Unlock()
	if !book.RemoveOrderNoLock(order) {
		return nil, errors.New("spot order not found in order book")
	}
	order.Status = engineModel.OrderStatusCanceled
	return order, nil
}

func (e *SpotMatchingEngine) matchBuy(book *OrderBook, taker *engineModel.Order, result *engineModel.SubmitResult, market bool) {
	for taker.Amount-taker.DealAmount > common.AmountEps {
		maker := book.BestSellNoLock()
		if maker == nil || (!market && maker.Price > taker.Price) {
			break
		}
		e.fill(book, taker, maker, result, true)
	}
}

func (e *SpotMatchingEngine) matchSell(book *OrderBook, taker *engineModel.Order, result *engineModel.SubmitResult, market bool) {
	for taker.Amount-taker.DealAmount > common.AmountEps {
		maker := book.BestBuyNoLock()
		if maker == nil || (!market && maker.Price < taker.Price) {
			break
		}
		e.fill(book, taker, maker, result, false)
	}
}

func (e *SpotMatchingEngine) fill(book *OrderBook, taker, maker *engineModel.Order, result *engineModel.SubmitResult, takerIsBuy bool) {
	amount := common.MinFloat64(taker.Amount-taker.DealAmount, maker.Amount-maker.DealAmount)
	if amount <= common.AmountEps {
		book.RemoveOrderNoLock(maker)
		return
	}
	price := maker.Price
	taker.DealAmount += amount
	taker.DealTotal += amount * price
	maker.DealAmount += amount
	maker.DealTotal += amount * price
	maker.Status = engineModel.OrderStatusPartial
	if maker.Amount-maker.DealAmount <= common.AmountEps {
		maker.Status = engineModel.OrderStatusCompleted
		book.RemoveOrderNoLock(maker)
	}
	trade := &engineModel.Trade{Symbol: taker.Symbol, Price: price, Amount: amount, Total: amount * price, CreatedAt: time.Now()}
	if takerIsBuy {
		trade.BuyID, trade.SellID = taker.ID, maker.ID
		trade.BuyerID, trade.SellerID = taker.UserID, maker.UserID
	} else {
		trade.BuyID, trade.SellID = maker.ID, taker.ID
		trade.BuyerID, trade.SellerID = maker.UserID, taker.UserID
	}
	result.Trades = append(result.Trades, trade)
	result.MakerOrders = append(result.MakerOrders, maker)
}

func (e *SpotMatchingEngine) emitTrades(trades []*engineModel.Trade) {
	e.mu.RLock()
	callback := e.onTrade
	e.mu.RUnlock()
	if callback == nil {
		return
	}
	for _, trade := range trades {
		callback(trade)
	}
}

func InitOrderBooks(symbols []string)       { DefaultEngine.InitOrderBooks(symbols) }
func GetOrderBook(symbol string) *OrderBook { return DefaultEngine.GetOrderBook(symbol) }
func OnTrade(f OnTradeFunc)                 { DefaultEngine.OnTrade(f) }
func SubmitOrder(order *engineModel.Order) (*engineModel.SubmitResult, error) {
	return DefaultEngine.SubmitOrder(order)
}
func CancelOrder(order *engineModel.Order) (*engineModel.Order, error) {
	return DefaultEngine.CancelOrder(order)
}
