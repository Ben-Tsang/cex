package market

import (
	appModel "cex_backend/internal/biz/spot/model"
	"cex_backend/internal/biz/spot/model/market"
	"sync"
)

type TickerService struct {
	mu sync.RWMutex

	tickers map[string]*market.Ticker
}

func NewTickerService() *TickerService {
	return &TickerService{
		tickers: make(map[string]*market.Ticker),
	}
}

func (s *TickerService) Get(symbol string) *market.Ticker {
	s.mu.RLock()
	defer s.mu.RUnlock()

	ticker := s.tickers[symbol]
	if ticker == nil {
		return nil
	}

	cp := *ticker
	return &cp
}

func (s *TickerService) Set(symbol string, ticker *market.Ticker) {
	if ticker == nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	cp := *ticker
	cp.Symbol = symbol
	s.tickers[symbol] = &cp
}

func (s *TickerService) BuildFromTrades(symbol string, trades []appModel.Trade) *market.Ticker {
	ticker := &market.Ticker{Symbol: symbol}
	if len(trades) == 0 {
		return ticker
	}

	open := trades[0].Price
	last := trades[len(trades)-1].Price
	high := open
	low := open
	volume := 0.0
	amount := 0.0

	for _, trade := range trades {
		if trade.Price > high {
			high = trade.Price
		}
		if trade.Price < low {
			low = trade.Price
		}
		volume += trade.Amount
		amount += trade.Total
	}

	ticker.Open24h = open
	ticker.LastPrice = last
	ticker.High24h = high
	ticker.Low24h = low
	ticker.Volume24h = volume
	ticker.Amount24h = amount
	if open > 0 {
		ticker.ChangeRate = (last - open) / open * 100
	}

	return ticker
}

func (s *TickerService) UpdateTrade(
	symbol string,
	price float64,
	amount float64,
	total float64,
) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ticker, ok := s.tickers[symbol]
	if !ok {
		ticker = &market.Ticker{
			Symbol:     symbol,
			LastPrice:  price,
			Open24h:    price,
			High24h:    price,
			Low24h:     price,
			Volume24h:  0,
			Amount24h:  0,
			ChangeRate: 0,
		}
		s.tickers[symbol] = ticker
	}

	if ticker.Open24h <= 0 {
		ticker.Open24h = price
	}
	if ticker.High24h <= 0 {
		ticker.High24h = price
	}
	if ticker.Low24h <= 0 {
		ticker.Low24h = price
	}

	ticker.LastPrice = price

	if price > ticker.High24h {
		ticker.High24h = price
	}

	if ticker.Low24h == 0 || price < ticker.Low24h {
		ticker.Low24h = price
	}

	ticker.Volume24h += amount
	ticker.Amount24h += total

	if ticker.Open24h > 0 {
		ticker.ChangeRate =
			(price - ticker.Open24h) / ticker.Open24h * 100
	}
}
