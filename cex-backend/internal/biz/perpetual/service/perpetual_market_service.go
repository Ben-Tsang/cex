package service

import (
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/repo"
	kline "cex_backend/internal/biz/perpetual/service/kline"
	spotService "cex_backend/internal/biz/spot/service"
	perpetualEngine "cex_backend/internal/engine/core/perpetual"
	"errors"
	"math"
	"sort"
	"strconv"
	"time"
)

// PerpetualMarketService 负责永续合约公开行情。
// 该服务只读取永续合约撮合引擎和永续成交表，不复用现货订单簿数据。
type PerpetualMarketService struct {
	tradeRepo *repo.PerpetualTradeRepo
	spotSvc   *spotService.SpotService
}

// NewPerpetualMarketService 创建永续合约行情服务。
func NewPerpetualMarketService(tradeRepo *repo.PerpetualTradeRepo, spotSvc *spotService.SpotService) *PerpetualMarketService {
	return &PerpetualMarketService{tradeRepo: tradeRepo, spotSvc: spotSvc}
}

// GetDepth 查询永续合约订单簿深度。
// 返回买盘 bids 和卖盘 asks，数据来自 internal/engine/core/perpetual 的独立撮合引擎。
func (s *PerpetualMarketService) GetDepth(symbol string, limit int) (map[string]any, error) {
	if symbol == "" {
		return nil, errors.New("symbol required")
	}
	if limit <= 0 {
		limit = 16
	}
	bids, asks := perpetualEngine.GetOrderBook(symbol).Depth8Aggregate()
	bids, asks = sanitizePerpetualDepthRows(bids, asks)
	return map[string]any{
		"symbol": symbol,
		"bids":   limitDepthRows(bids, limit),
		"asks":   limitDepthRows(asks, limit),
	}, nil
}

// GetRecentTrades 查询永续合约公开最新成交记录。
func (s *PerpetualMarketService) GetRecentTrades(symbol string, limit int) ([]model.PerpetualTrade, error) {
	if symbol == "" {
		return nil, errors.New("symbol required")
	}
	if s.tradeRepo == nil {
		return nil, errors.New("perpetual trade repo required")
	}
	return s.tradeRepo.ListRecentBySymbol(symbol, limit)
}

// GetPrice 查询永续合约价格参考链路。
// 指数价先使用本平台现货最新价；标记价基于指数价加合约溢价修正；资金费率用合约价相对指数价的偏离做简化估算。
func (s *PerpetualMarketService) GetPrice(symbol string) (map[string]any, error) {
	if symbol == "" {
		return nil, errors.New("symbol required")
	}
	indexPrice, err := s.indexPrice(symbol)
	if err != nil {
		return nil, err
	}
	contractPrice, err := s.contractReferencePrice(symbol, indexPrice)
	if err != nil {
		return nil, err
	}
	premiumRate := calcPerpetualPremiumRate(contractPrice, indexPrice)
	markPremiumRate := clampFloat(premiumRate, -0.0005, 0.0005)
	markPrice := indexPrice * (1 + markPremiumRate)
	if markPrice <= 0 {
		markPrice = contractPrice
	}
	fundingRate := clampFloat(premiumRate*100, -0.75, 0.75)
	ticker, err := s.tradeRepo.BuildTicker24h(symbol, time.Now().Add(-24*time.Hour))
	if err != nil {
		return nil, err
	}
	lastPrice := contractPrice
	if ticker.LastPrice > 0 {
		lastPrice = ticker.LastPrice
	}
	high24h := ticker.High24h
	if high24h <= 0 {
		high24h = contractPrice
	}
	low24h := ticker.Low24h
	if low24h <= 0 {
		low24h = contractPrice
	}
	return map[string]any{
		"symbol":          symbol,
		"lastPrice":       lastPrice,
		"indexPrice":      indexPrice,
		"markPrice":       markPrice,
		"open24h":         ticker.Open24h,
		"high24h":         high24h,
		"low24h":          low24h,
		"volume24h":       ticker.Volume24h,
		"turnover24h":     ticker.Turnover24h,
		"amount24h":       ticker.Turnover24h,
		"volume":          ticker.Volume24h,
		"amount":          ticker.Turnover24h,
		"changeRate":      ticker.ChangeRate,
		"premiumRate":     premiumRate * 100,
		"markPremiumRate": markPremiumRate * 100,
		"fundingRate":     fundingRate,
		"source":          "spot_ticker",
		"formula":         "markPrice = indexPrice * (1 + clamp((contractPrice-indexPrice)/indexPrice, -0.05%, 0.05%))",
	}, nil
}

// BuildTickerFromTrade 基于最新成交构建永续 ticker 推送负载。
func (s *PerpetualMarketService) BuildTickerFromTrade(trade *model.PerpetualTrade) (map[string]any, error) {
	if trade == nil || trade.Symbol == "" {
		return nil, errors.New("perpetual trade required")
	}
	data, err := s.GetPrice(trade.Symbol)
	if err != nil {
		return nil, err
	}
	open24h := toFloat64(data["open24h"])
	if open24h <= 0 {
		open24h = trade.Price
		data["open24h"] = open24h
	}
	turnover := trade.Notional
	if turnover <= 0 {
		turnover = trade.Price * trade.Amount
	}
	data["lastPrice"] = trade.Price
	data["high24h"] = math.Max(toFloat64(data["high24h"]), trade.Price)
	low24h := toFloat64(data["low24h"])
	if low24h <= 0 || trade.Price < low24h {
		low24h = trade.Price
	}
	data["low24h"] = low24h
	data["volume24h"] = toFloat64(data["volume24h"]) + trade.Amount
	data["turnover24h"] = toFloat64(data["turnover24h"]) + turnover
	data["amount24h"] = data["turnover24h"]
	data["volume"] = data["volume24h"]
	data["amount"] = data["turnover24h"]
	if open24h > 0 {
		data["changeRate"] = (trade.Price - open24h) / open24h * 100
	}
	return data, nil
}

// GetKline 从永续合约成交表聚合生成 K 线。
// 永续合约 K 线必须来自 perpetual_trades，不能复用现货 trades 或现货 kline。
func (s *PerpetualMarketService) GetKline(symbol, interval, startTime, endTime string) ([]kline.Kline, error) {
	if symbol == "" {
		return nil, errors.New("symbol required")
	}
	if s.tradeRepo == nil {
		return nil, errors.New("perpetual trade repo required")
	}
	if interval == "" {
		interval = kline.Period1M
	}

	end := time.Now()
	start := defaultPerpetualKlineStart(end, interval)
	if startTime != "" && endTime != "" {
		startMS, _ := strconv.ParseInt(startTime, 10, 64)
		endMS, _ := strconv.ParseInt(endTime, 10, 64)
		if startMS > 0 && endMS > 0 {
			start = time.UnixMilli(startMS)
			end = time.UnixMilli(endMS)
		}
	}

	// 优先读取 InfluxDB 中已持久化的永续 K 线；InfluxDB 不可用时降级为从成交聚合。
	list, err := kline.QueryHistory(symbol, interval, start.UnixMilli(), end.UnixMilli(), 200)
	if err != nil {
		list = nil
	}

	// InfluxDB 缺最近窗口或数据不足时，用 perpetual_trades 回补，并补写回 InfluxDB。
	if shouldBackfillPerpetualKline(list, interval, end.UnixMilli(), 200) {
		trades, terr := s.tradeRepo.ListBySymbolTimeRange(symbol, start, end)
		if terr != nil {
			return nil, terr
		}
		patch := buildPerpetualKlineFromTrades(symbol, interval, trades, 200)
		if len(patch) == 0 {
			extendedStart := start.Add(-7 * 24 * time.Hour)
			trades, terr = s.tradeRepo.ListBySymbolTimeRange(symbol, extendedStart, end)
			if terr != nil {
				return nil, terr
			}
			patch = buildPerpetualKlineFromTrades(symbol, interval, trades, 200)
		}
		if len(patch) > 0 {
			list = mergePerpetualKlineList(list, patch, 200)
			persistPerpetualKlines(patch)
		}
	}
	if len(list) < 200 {
		trades, terr := s.tradeRepo.ListRecentForKline(symbol, 50000)
		if terr != nil {
			return nil, terr
		}
		patch := buildPerpetualKlineFromTrades(symbol, interval, trades, 200)
		if len(patch) > 0 {
			list = mergePerpetualKlineList(list, patch, 200)
			persistPerpetualKlines(patch)
		}
	}
	return list, nil
}

// shouldBackfillPerpetualKline 判断 InfluxDB 返回的 K 线是否需要用成交表补齐。
// InfluxDB 可能只缺最近几根，不能只在完全为空时才回退，否则刷新会短暂空窗。
func shouldBackfillPerpetualKline(list []kline.Kline, interval string, end int64, limit int) bool {
	if len(list) == 0 || len(list) < limit {
		return true
	}
	last := list[len(list)-1]
	periodMS := perpetualKlinePeriodMilliseconds(interval)
	currentStart := (end / periodMS) * periodMS
	return last.StartTime < currentStart-periodMS
}

// persistPerpetualKlines 把成交回补出来的 K 线补写回 InfluxDB，保证下次刷新可直接命中。
func persistPerpetualKlines(list []kline.Kline) {
	for i := range list {
		item := list[i]
		kline.SendAsync(&item)
	}
}

// indexPrice 返回指数价格，当前阶段使用本平台现货最新价作为单一指数源。
func (s *PerpetualMarketService) indexPrice(symbol string) (float64, error) {
	if s.spotSvc == nil {
		return 0, nil
	}
	return s.spotSvc.GetLatestPrice(symbol)
}

// contractReferencePrice 返回合约参考价，优先使用永续最近成交价，缺失时使用订单簿中间价，最后回退到指数价。
func (s *PerpetualMarketService) contractReferencePrice(symbol string, indexPrice float64) (float64, error) {
	if s.tradeRepo != nil {
		price, err := s.tradeRepo.LatestPrice(symbol)
		if err != nil {
			return 0, err
		}
		if price > 0 {
			return price, nil
		}
	}
	bids, asks := perpetualEngine.GetOrderBook(symbol).Depth8Aggregate()
	bids, asks = sanitizePerpetualDepthRows(bids, asks)
	if len(bids) > 0 && len(asks) > 0 && bids[0][0] > 0 && asks[0][0] > 0 {
		return (bids[0][0] + asks[0][0]) / 2, nil
	}
	return indexPrice, nil
}

// defaultPerpetualKlineStart 计算默认查询窗口，保持每次加载最近 200 根 K 线。
func defaultPerpetualKlineStart(end time.Time, interval string) time.Time {
	switch interval {
	case kline.Period5M:
		return end.Add(-1000 * time.Minute)
	case kline.Period15M:
		return end.Add(-3000 * time.Minute)
	case kline.Period1H:
		return end.Add(-200 * time.Hour)
	case kline.Period1D:
		return end.Add(-200 * 24 * time.Hour)
	default:
		return end.Add(-200 * time.Minute)
	}
}

// buildPerpetualKlineFromTrades 按周期把成交聚合成 OHLC K 线。
func buildPerpetualKlineFromTrades(symbol, interval string, trades []model.PerpetualTrade, limit int) []kline.Kline {
	periodMS := perpetualKlinePeriodMilliseconds(interval)
	klineMap := make(map[int64]*kline.Kline)
	for _, trade := range trades {
		if trade.Price <= 0 || trade.Amount <= 0 {
			continue
		}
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
	sort.Slice(startTimes, func(i, j int) bool { return startTimes[i] < startTimes[j] })
	if len(startTimes) > limit {
		startTimes = startTimes[len(startTimes)-limit:]
	}

	list := make([]kline.Kline, 0, len(startTimes))
	for _, startTime := range startTimes {
		list = append(list, *klineMap[startTime])
	}
	return list
}

// mergePerpetualKlineList 按 StartTime 合并永续 K 线，后者覆盖前者并保留最近 limit 根。
func mergePerpetualKlineList(primary, patch []kline.Kline, limit int) []kline.Kline {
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
	sort.Slice(startTimes, func(i, j int) bool { return startTimes[i] < startTimes[j] })
	if len(startTimes) > limit {
		startTimes = startTimes[len(startTimes)-limit:]
	}
	list := make([]kline.Kline, 0, len(startTimes))
	for _, startTime := range startTimes {
		list = append(list, klineMap[startTime])
	}
	return list
}

// perpetualKlinePeriodMilliseconds 返回 K 线周期毫秒数。
func perpetualKlinePeriodMilliseconds(interval string) int64 {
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

// sanitizePerpetualDepthRows 清理永续合约盘口展示数据。
// 盘口接口必须保证买盘最高价小于卖盘最低价，否则页面会展示出本应被撮合掉的交叉盘口。
func sanitizePerpetualDepthRows(bids [][]float64, asks [][]float64) ([][]float64, [][]float64) {
	nextBids := copyValidDepthRows(bids)
	nextAsks := copyValidDepthRows(asks)
	if len(nextBids) == 0 || len(nextAsks) == 0 {
		return nextBids, nextAsks
	}

	minAsk := nextAsks[0][0]
	for _, row := range nextAsks {
		if row[0] < minAsk {
			minAsk = row[0]
		}
	}
	filteredBids := nextBids[:0]
	for _, row := range nextBids {
		if row[0] < minAsk {
			filteredBids = append(filteredBids, row)
		}
	}
	nextBids = filteredBids
	if len(nextBids) == 0 {
		return nextBids, nextAsks
	}

	maxBid := nextBids[0][0]
	for _, row := range nextBids {
		if row[0] > maxBid {
			maxBid = row[0]
		}
	}
	filteredAsks := nextAsks[:0]
	for _, row := range nextAsks {
		if row[0] > maxBid {
			filteredAsks = append(filteredAsks, row)
		}
	}
	return sortDepthRows(filteredBids, true), sortDepthRows(filteredAsks, false)
}

// copyValidDepthRows 复制有效盘口档位，避免直接修改撮合引擎内部切片。
func copyValidDepthRows(rows [][]float64) [][]float64 {
	next := make([][]float64, 0, len(rows))
	for _, row := range rows {
		if len(row) < 2 || row[0] <= 0 || row[1] <= 0 {
			continue
		}
		next = append(next, []float64{row[0], row[1]})
	}
	return next
}

// sortDepthRows 统一盘口排序，买盘价格高到低，卖盘价格低到高。
func sortDepthRows(rows [][]float64, desc bool) [][]float64 {
	sort.Slice(rows, func(i, j int) bool {
		if desc {
			return rows[i][0] > rows[j][0]
		}
		return rows[i][0] < rows[j][0]
	})
	return rows
}

// limitDepthRows 裁剪订单簿档位数量，避免接口一次返回过多盘口数据。
func limitDepthRows(rows [][]float64, limit int) [][]float64 {
	if limit <= 0 || len(rows) <= limit {
		return rows
	}
	return rows[:limit]
}

// calcPerpetualPremiumRate 计算合约价相对指数价的溢价率，小数形式，例如 0.001 表示 0.1%。
func calcPerpetualPremiumRate(contractPrice float64, indexPrice float64) float64 {
	if contractPrice <= 0 || indexPrice <= 0 {
		return 0
	}
	return (contractPrice - indexPrice) / indexPrice
}

// clampFloat 把浮点值限制在指定范围内。
func clampFloat(value float64, minValue float64, maxValue float64) float64 {
	return math.Max(minValue, math.Min(maxValue, value))
}

func toFloat64(value any) float64 {
	switch v := value.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case uint:
		return float64(v)
	case uint64:
		return float64(v)
	default:
		return 0
	}
}
