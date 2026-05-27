package service

import (
	assetModel "cex_backend/internal/biz/asset/model"
	"cex_backend/internal/biz/spot/model"
	marketModel "cex_backend/internal/biz/spot/model/market"
	"cex_backend/internal/biz/spot/repo"
	"cex_backend/internal/biz/spot/service/kline"
	marketSvc "cex_backend/internal/biz/spot/service/market"
	"cex_backend/internal/engine/core"
	"log"
	"sort"
	"strconv"
	"time"

	"gorm.io/gorm"
)

type SpotService struct {
	db        *gorm.DB
	klineRepo *repo.KlineRepo
	tickerSvc *marketSvc.TickerService
}

func NewSpotService(db *gorm.DB, tickerSvc *marketSvc.TickerService) *SpotService {
	return &SpotService{
		db:        db,
		klineRepo: repo.NewKlineRepo(),
		tickerSvc: tickerSvc,
	}
}

func (s *SpotService) GetKline(symbol, interval, startTime, endTime string) ([]kline.Kline, error) {
	now := time.Now()
	var start int64
	var end int64

	if startTime == "" || endTime == "" {
		end = now.UnixMilli()
		switch interval {
		case kline.Period1M:
			start = now.Add(-200 * time.Minute).UnixMilli()
		case kline.Period5M:
			start = now.Add(-1000 * time.Minute).UnixMilli()
		case kline.Period15M:
			start = now.Add(-3000 * time.Minute).UnixMilli()
		case kline.Period1H:
			start = now.Add(-200 * time.Hour).UnixMilli()
		case kline.Period1D:
			start = now.Add(-200 * 24 * time.Hour).UnixMilli()
		default:
			start = now.Add(-200 * time.Minute).UnixMilli()
		}
	} else {
		start, _ = strconv.ParseInt(startTime, 10, 64)
		end, _ = strconv.ParseInt(endTime, 10, 64)
	}

	data, err := s.klineRepo.QueryHistoryKline(symbol, interval, start, end, 200)
	if err != nil {
		return nil, err
	}

	list := make([]kline.Kline, 0, len(data))
	for _, item := range data {
		if len(item) < 6 {
			continue
		}

		list = append(list, kline.Kline{
			Symbol:    symbol,
			Period:    interval,
			StartTime: toInt64(item[0]),
			Open:      toFloat64(item[1]),
			High:      toFloat64(item[2]),
			Low:       toFloat64(item[3]),
			Close:     toFloat64(item[4]),
			Volume:    toFloat64(item[5]),
		})
	}

	if shouldBackfillKlineFromTrades(list, interval, end, 200) {
		tradeList, err := s.buildKlineFromTrades(symbol, interval, start, end, 200)
		if err != nil {
			return nil, err
		}
		if len(tradeList) > 0 {
			log.Printf("Kline backfill from trades: symbol=%s interval=%s influx=%d trade=%d", symbol, interval, len(list), len(tradeList))
			list = mergeKlineList(list, tradeList, 200)
			for i := range tradeList {
				item := tradeList[i]
				kline.SendAsync(&item)
			}
		}
	}
	if len(list) < 200 {
		recentList, err := s.buildRecentKlineFromTrades(symbol, interval, 200)
		if err != nil {
			return nil, err
		}
		if len(recentList) > 0 {
			log.Printf("Kline recent backfill from trades: symbol=%s interval=%s current=%d recent=%d", symbol, interval, len(list), len(recentList))
			list = mergeKlineList(list, recentList, 200)
			for i := range recentList {
				item := recentList[i]
				kline.SendAsync(&item)
			}
		}
	}

	return list, nil
}

// shouldBackfillKlineFromTrades 判断 HTTP K 线是否需要用成交表补齐。
// InfluxDB 可能只缺最近几根 K 线，不能只在完全为空时才回退，否则页面刷新会短暂空窗。
func shouldBackfillKlineFromTrades(list []kline.Kline, interval string, end int64, limit int) bool {
	if len(list) == 0 || len(list) < limit {
		return true
	}
	last := list[len(list)-1]
	periodMS := periodMilliseconds(interval)
	currentStart := (end / periodMS) * periodMS
	return last.StartTime < currentStart-periodMS
}

// mergeKlineList 按 StartTime 合并 K 线，后者覆盖前者并保留最近 limit 根。
func mergeKlineList(primary, patch []kline.Kline, limit int) []kline.Kline {
	if limit <= 0 {
		limit = 200
	}
	klineMap := make(map[int64]kline.Kline, len(primary)+len(patch))
	for _, item := range primary {
		if item.StartTime > 0 && item.Open > 0 && item.Close > 0 {
			klineMap[item.StartTime] = item
		}
	}
	for _, item := range patch {
		if item.StartTime > 0 && item.Open > 0 && item.Close > 0 {
			klineMap[item.StartTime] = item
		}
	}
	startTimes := make([]int64, 0, len(klineMap))
	for startTime := range klineMap {
		startTimes = append(startTimes, startTime)
	}
	sort.Slice(startTimes, func(i, j int) bool {
		return startTimes[i] < startTimes[j]
	})
	if len(startTimes) > limit {
		startTimes = startTimes[len(startTimes)-limit:]
	}
	list := make([]kline.Kline, 0, len(startTimes))
	for _, startTime := range startTimes {
		list = append(list, klineMap[startTime])
	}
	return list
}

func (s *SpotService) buildKlineFromTrades(symbol, interval string, start, end int64, limit int) ([]kline.Kline, error) {
	var trades []model.Trade
	err := s.db.Where("symbol = ? AND created_at >= ? AND created_at <= ?",
		symbol,
		time.UnixMilli(start),
		time.UnixMilli(end),
	).Order("created_at ASC").Find(&trades).Error
	if err != nil {
		return nil, err
	}
	return buildSpotKlineFromTradeRows(symbol, interval, trades, limit), nil
}

// buildRecentKlineFromTrades 从最近成交倒查生成 K 线，用于解决页面刷新时最近窗口无成交但历史有成交的问题。
func (s *SpotService) buildRecentKlineFromTrades(symbol, interval string, limit int) ([]kline.Kline, error) {
	if limit <= 0 {
		limit = 200
	}
	var trades []model.Trade
	err := s.db.
		Where("symbol = ?", symbol).
		Order("created_at DESC, id DESC").
		Limit(50000).
		Find(&trades).Error
	if err != nil {
		return nil, err
	}
	for i, j := 0, len(trades)-1; i < j; i, j = i+1, j-1 {
		trades[i], trades[j] = trades[j], trades[i]
	}
	return buildSpotKlineFromTradeRows(symbol, interval, trades, limit), nil
}

// buildSpotKlineFromTradeRows 把成交明细聚合为 OHLCV K 线。
func buildSpotKlineFromTradeRows(symbol, interval string, trades []model.Trade, limit int) []kline.Kline {
	periodMS := periodMilliseconds(interval)
	klineMap := make(map[int64]*kline.Kline)

	for _, trade := range trades {
		startTime := (trade.CreatedAt.UTC().UnixMilli() / periodMS) * periodMS
		item, ok := klineMap[startTime]
		if !ok {
			klineMap[startTime] = &kline.Kline{
				Symbol:    symbol,
				Period:    interval,
				StartTime: startTime,
				Open:      trade.Price,
				High:      trade.Price,
				Low:       trade.Price,
				Close:     trade.Price,
				Volume:    trade.Amount,
			}
			continue
		}

		if trade.Price > item.High {
			item.High = trade.Price
		}
		if trade.Price < item.Low {
			item.Low = trade.Price
		}
		item.Close = trade.Price
		item.Volume += trade.Amount
	}

	startTimes := make([]int64, 0, len(klineMap))
	for startTime := range klineMap {
		startTimes = append(startTimes, startTime)
	}
	sort.Slice(startTimes, func(i, j int) bool {
		return startTimes[i] < startTimes[j]
	})

	if len(startTimes) > limit {
		startTimes = startTimes[len(startTimes)-limit:]
	}

	list := make([]kline.Kline, 0, len(startTimes))
	for _, startTime := range startTimes {
		list = append(list, *klineMap[startTime])
	}

	return list
}

func periodMilliseconds(interval string) int64 {
	switch interval {
	case kline.Period5M:
		return int64((5 * time.Minute) / time.Millisecond)
	case kline.Period15M:
		return int64((15 * time.Minute) / time.Millisecond)
	case kline.Period1H:
		return int64(time.Hour / time.Millisecond)
	case kline.Period1D:
		return int64((24 * time.Hour) / time.Millisecond)
	default:
		return int64(time.Minute / time.Millisecond)
	}
}

func toFloat64(v interface{}) float64 {
	if v == nil {
		return 0
	}
	switch val := v.(type) {
	case float64:
		return val
	case int64:
		return float64(val)
	case int:
		return float64(val)
	default:
		return 0
	}
}

func toInt64(v interface{}) int64 {
	if v == nil {
		return 0
	}
	switch val := v.(type) {
	case int64:
		return val
	case int:
		return int64(val)
	case float64:
		return int64(val)
	default:
		return 0
	}
}

func (s *SpotService) GetTicker24h(symbol string) (any, error) {
	if s.tickerSvc != nil {
		if ticker := s.tickerSvc.Get(symbol); ticker != nil {
			return tickerToResponse(ticker), nil
		}
	}

	start := time.Now().Add(-24 * time.Hour)
	ticker, err := s.buildTicker24hFromDB(symbol, start)
	if err != nil {
		return nil, err
	}
	if s.tickerSvc != nil {
		s.tickerSvc.Set(symbol, ticker)
	}

	return tickerToResponse(ticker), nil
}

// GetLatestPrice 返回现货交易对最新成交价。
// 该方法给永续合约指数价提供本平台现货参考价，优先读取内存 ticker，缺失时回退查询 trades 表。
func (s *SpotService) GetLatestPrice(symbol string) (float64, error) {
	if symbol == "" {
		return 0, nil
	}
	if s.tickerSvc != nil {
		if ticker := s.tickerSvc.Get(symbol); ticker != nil && ticker.LastPrice > 0 {
			return ticker.LastPrice, nil
		}
	}
	var last model.Trade
	if err := s.db.
		Select("price").
		Where("symbol = ?", symbol).
		Order("created_at DESC, id DESC").
		First(&last).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return 0, nil
		}
		return 0, err
	}
	return last.Price, nil
}

func (s *SpotService) buildTicker24hFromDB(symbol string, start time.Time) (*marketModel.Ticker, error) {
	ticker := &marketModel.Ticker{Symbol: symbol}

	var first model.Trade
	if err := s.db.
		Select("price").
		Where("symbol = ? AND created_at >= ?", symbol, start).
		Order("created_at ASC, id ASC").
		First(&first).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return ticker, nil
		}
		return nil, err
	}

	var last model.Trade
	if err := s.db.
		Select("price").
		Where("symbol = ? AND created_at >= ?", symbol, start).
		Order("created_at DESC, id DESC").
		First(&last).Error; err != nil {
		return nil, err
	}

	var agg struct {
		High   float64
		Low    float64
		Volume float64
		Amount float64
	}
	if err := s.db.Model(&model.Trade{}).
		Select("MAX(price) AS high, MIN(price) AS low, COALESCE(SUM(amount), 0) AS volume, COALESCE(SUM(total), 0) AS amount").
		Where("symbol = ? AND created_at >= ?", symbol, start).
		Scan(&agg).Error; err != nil {
		return nil, err
	}

	ticker.Open24h = first.Price
	ticker.LastPrice = last.Price
	ticker.High24h = agg.High
	ticker.Low24h = agg.Low
	ticker.Volume24h = agg.Volume
	ticker.Amount24h = agg.Amount
	if ticker.Open24h > 0 {
		ticker.ChangeRate = (ticker.LastPrice - ticker.Open24h) / ticker.Open24h * 100
	}

	return ticker, nil
}

func tickerToResponse(ticker *marketModel.Ticker) map[string]any {
	if ticker == nil {
		ticker = &marketModel.Ticker{}
	}

	return map[string]any{
		"symbol":         ticker.Symbol,
		"lastPrice":      ticker.LastPrice,
		"open24h":        ticker.Open24h,
		"high24h":        ticker.High24h,
		"low24h":         ticker.Low24h,
		"volume24h":      ticker.Volume24h,
		"amount24h":      ticker.Amount24h,
		"changeRate":     ticker.ChangeRate,
		"last_price":     ticker.LastPrice,
		"change_percent": ticker.ChangeRate,
		"high":           ticker.High24h,
		"low":            ticker.Low24h,
		"volume":         ticker.Volume24h,
	}
}

func (s *SpotService) GetDepth(symbol string, limit int) (map[string]any, error) {
	ob := core.GetOrderBook(symbol)
	if ob == nil {
		return map[string]any{
			"bids": [][]float64{},
			"asks": [][]float64{},
		}, nil
	}

	bids, asks := ob.Depth8Aggregate()
	if len(bids) > limit {
		bids = bids[:limit]
	}
	if len(asks) > limit {
		asks = asks[:limit]
	}

	return map[string]any{
		"bids": bids,
		"asks": asks,
	}, nil
}

func (s *SpotService) GetTrades(symbol string, limit int) ([]model.Trade, error) {
	var trades []model.Trade
	err := s.db.
		Select("id, created_at, updated_at, symbol, price, amount, total, buy_id, sell_id, buyer_id, seller_id").
		Where("symbol = ?", symbol).
		Order("created_at DESC, id DESC").
		Limit(limit).
		Find(&trades).Error
	return trades, err
}

func (s *SpotService) GetUserBalance(userId uint64) ([]assetModel.UserBalance, error) {
	var list []assetModel.UserBalance
	err := s.db.Where("user_id = ?", userId).Find(&list).Error
	return list, err
}
