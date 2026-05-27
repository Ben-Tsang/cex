package perpetual

import (
	"cex_backend/internal/engine/core/common"
	engineModel "cex_backend/internal/engine/model"
	"errors"
	"sync"
	"time"
)

// OnTradeFunc 是永续合约撮合引擎产生成交后的回调函数。
// 撮合引擎只负责发出成交事件，账户、仓位、手续费和风控结算由上层业务服务处理。
type OnTradeFunc func(trade *engineModel.Trade)

// PerpetualMatchingEngine 是永续合约独立撮合引擎。
// 它只负责价格时间优先撮合和内存订单簿变更，不直接处理保证金和仓位结算。
type PerpetualMatchingEngine struct {
	mu      sync.RWMutex                 // 保护订单簿映射和成交回调替换。
	books   map[string]*common.OrderBook // 每个永续合约交易对对应一个独立订单簿。
	onTrade OnTradeFunc                  // 撮合成交后的可选通知回调。
}

// NewPerpetualMatchingEngine 创建一个空的永续合约撮合引擎。
func NewPerpetualMatchingEngine() *PerpetualMatchingEngine {
	return &PerpetualMatchingEngine{books: make(map[string]*common.OrderBook)}
}

// DefaultEngine 是当前进程内默认使用的永续合约撮合引擎实例。
var DefaultEngine = NewPerpetualMatchingEngine()

// InitOrderBooks 为已启用的永续合约交易对预创建订单簿。
// 已存在的订单簿不会被覆盖，避免重复初始化时清空内存挂单。
func (e *PerpetualMatchingEngine) InitOrderBooks(symbols []string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, symbol := range symbols {
		if _, ok := e.books[symbol]; !ok {
			e.books[symbol] = common.NewOrderBook(symbol)
		}
	}
}

// GetOrderBook 获取指定交易对的订单簿，不存在时会懒加载创建。
// 写锁内二次检查是为了避免并发下单时为同一个交易对创建出多个订单簿。
func (e *PerpetualMatchingEngine) GetOrderBook(symbol string) *common.OrderBook {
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

// OnTrade 注册撮合成交回调，供上层业务在成交后触发结算或推送。
func (e *PerpetualMatchingEngine) OnTrade(f OnTradeFunc) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.onTrade = f
}

// SubmitOrder 提交永续合约限价委托，并尝试与订单簿对手方撮合。
// 未成交数量会继续挂在订单簿中，完全成交的订单会被标记为 completed。
func (e *PerpetualMatchingEngine) SubmitOrder(order *engineModel.Order) (*engineModel.SubmitResult, error) {
	if order == nil || order.Symbol == "" || order.Amount <= 0 {
		return nil, errors.New("invalid perpetual order")
	}
	isMarketOrder := order.Type == "market"
	if !isMarketOrder && order.Price <= 0 {
		return nil, errors.New("invalid perpetual limit price")
	}
	if order.CreatedAt.IsZero() {
		order.CreatedAt = time.Now()
	}

	book := e.GetOrderBook(order.Symbol)
	result := &engineModel.SubmitResult{Order: order}

	book.Lock()
	// 撮合过程必须从价格检查到订单簿变更全程持有订单簿锁，
	// 否则两个 taker 可能并发吃到同一笔 maker 挂单。
	switch order.Side {
	case engineModel.BookSideBuy:
		e.matchBuy(book, order, result, isMarketOrder)
	case engineModel.BookSideSell:
		e.matchSell(book, order, result, isMarketOrder)
	default:
		book.Unlock()
		return nil, errors.New("unsupported perpetual order side")
	}

	// 撮合完成后，只有剩余未成交数量才需要继续留在订单簿。
	if order.Amount-order.DealAmount > common.AmountEps && !isMarketOrder {
		order.Status = engineModel.OrderStatusWaiting
		if order.DealAmount > common.AmountEps {
			order.Status = engineModel.OrderStatusPartial
		}
		book.AddOrderNoLock(order)
	} else if order.DealAmount <= common.AmountEps {
		order.Status = engineModel.OrderStatusCanceled
	} else {
		order.Status = engineModel.OrderStatusCompleted
	}
	book.Unlock()

	e.emitTrades(result.Trades)
	return result, nil
}

// CancelOrder 从内存订单簿中移除一笔仍在挂单中的永续合约委托。
// 数据库状态修改和冻结保证金释放由上层订单服务负责处理。
func (e *PerpetualMatchingEngine) CancelOrder(order *engineModel.Order) (*engineModel.Order, error) {
	if order == nil || order.Symbol == "" {
		return nil, errors.New("invalid perpetual order")
	}
	book := e.GetOrderBook(order.Symbol)
	book.Lock()
	defer book.Unlock()
	if !book.RemoveOrderNoLock(order) {
		return nil, errors.New("perpetual order not found in order book")
	}
	order.Status = engineModel.OrderStatusCanceled
	return order, nil
}

// matchBuy 处理买入委托，持续吃掉价格不高于买入限价的最优卖单。
func (e *PerpetualMatchingEngine) matchBuy(book *common.OrderBook, taker *engineModel.Order, result *engineModel.SubmitResult, market bool) {
	for taker.Amount-taker.DealAmount > common.AmountEps {
		maker := book.BestSellNoLock()
		// 买入限价单只能撮合价格小于等于自己限价的卖单；市价单只要求存在卖方对手盘。
		if maker == nil || (!market && maker.Price > taker.Price) {
			break
		}
		e.fill(book, taker, maker, result, true)
	}
}

// matchSell 处理卖出委托，持续吃掉价格不低于卖出限价的最优买单。
func (e *PerpetualMatchingEngine) matchSell(book *common.OrderBook, taker *engineModel.Order, result *engineModel.SubmitResult, market bool) {
	for taker.Amount-taker.DealAmount > common.AmountEps {
		maker := book.BestBuyNoLock()
		// 卖出限价单只能撮合价格大于等于自己限价的买单；市价单只要求存在买方对手盘。
		if maker == nil || (!market && maker.Price < taker.Price) {
			break
		}
		e.fill(book, taker, maker, result, false)
	}
}

// fill 执行一笔 maker-taker 撮合，并把生成的成交记录追加到撮合结果中。
// 成交价格采用 maker 价格，也就是 taker 接受订单簿中已有挂单的价格。
func (e *PerpetualMatchingEngine) fill(book *common.OrderBook, taker, maker *engineModel.Order, result *engineModel.SubmitResult, takerIsBuy bool) {
	amount := common.MinFloat64(taker.Amount-taker.DealAmount, maker.Amount-maker.DealAmount)
	if amount <= common.AmountEps {
		book.RemoveOrderNoLock(maker)
		return
	}

	// 订单簿中的挂单提供成交价，这是主流交易所常见的 maker price 规则。
	price := maker.Price
	taker.DealAmount += amount
	taker.DealTotal += amount * price
	maker.DealAmount += amount
	maker.DealTotal += amount * price
	maker.Status = engineModel.OrderStatusPartial
	if maker.Amount-maker.DealAmount <= common.AmountEps {
		maker.Status = engineModel.OrderStatusCompleted
		// maker 完全成交后必须立刻移出订单簿，避免后续 taker 重复撮合。
		book.RemoveOrderNoLock(maker)
	}

	trade := &engineModel.Trade{
		Symbol:    taker.Symbol,
		Side:      taker.Side,
		Price:     price,
		Amount:    amount,
		Total:     amount * price,
		CreatedAt: time.Now(),
	}
	if takerIsBuy {
		// taker 是买方，maker 是卖方。
		trade.BuyID = taker.ID
		trade.SellID = maker.ID
		trade.BuyerID = taker.UserID
		trade.SellerID = maker.UserID
	} else {
		// maker 是买方，taker 是卖方。
		trade.BuyID = maker.ID
		trade.SellID = taker.ID
		trade.BuyerID = maker.UserID
		trade.SellerID = taker.UserID
	}
	result.Trades = append(result.Trades, trade)
	result.MakerOrders = append(result.MakerOrders, maker)
}

// emitTrades 在订单簿变更完成后触发成交回调。
// 这样可以把撮合过程和上层结算、推送失败隔离开，避免回调影响订单簿锁内逻辑。
func (e *PerpetualMatchingEngine) emitTrades(trades []*engineModel.Trade) {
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

// InitOrderBooks 在默认永续合约撮合引擎上初始化交易对订单簿。
func InitOrderBooks(symbols []string) { DefaultEngine.InitOrderBooks(symbols) }

// GetOrderBook 从默认永续合约撮合引擎中获取指定交易对订单簿。
func GetOrderBook(symbol string) *common.OrderBook { return DefaultEngine.GetOrderBook(symbol) }

// OnTrade 在默认永续合约撮合引擎上注册成交回调。
func OnTrade(f OnTradeFunc) { DefaultEngine.OnTrade(f) }

// SubmitOrder 向默认永续合约撮合引擎提交委托。
func SubmitOrder(order *engineModel.Order) (*engineModel.SubmitResult, error) {
	return DefaultEngine.SubmitOrder(order)
}

// CancelOrder 从默认永续合约撮合引擎中撤销委托。
func CancelOrder(order *engineModel.Order) (*engineModel.Order, error) {
	return DefaultEngine.CancelOrder(order)
}
