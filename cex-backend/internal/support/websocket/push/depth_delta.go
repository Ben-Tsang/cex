package push

import "sync"

type depthCacheItem struct {
	Bids     map[float64]float64
	Asks     map[float64]float64
	Sequence int64
}

var depthCache = struct {
	sync.Mutex
	items map[string]*depthCacheItem
}{
	items: make(map[string]*depthCacheItem),
}

// BuildDepthPayload 生成订单簿推送载荷。
// 第一次推送完整 snapshot，后续推送增量 delta；delta 中 amount=0 表示该价格档位已删除。
func BuildDepthPayload(key string, symbol string, bids [][]float64, asks [][]float64) map[string]any {
	depthCache.Lock()
	defer depthCache.Unlock()

	nextBids := rowsToMap(bids)
	nextAsks := rowsToMap(asks)
	item := depthCache.items[key]
	if item == nil {
		item = &depthCacheItem{Sequence: 1}
		depthCache.items[key] = item
		item.Bids = nextBids
		item.Asks = nextAsks
		return map[string]any{
			"symbol":   symbol,
			"type":     "snapshot",
			"sequence": item.Sequence,
			"bids":     bids,
			"asks":     asks,
		}
	}

	item.Sequence++
	bidDelta := buildRowDelta(item.Bids, nextBids)
	askDelta := buildRowDelta(item.Asks, nextAsks)
	item.Bids = nextBids
	item.Asks = nextAsks
	return map[string]any{
		"symbol":   symbol,
		"type":     "delta",
		"sequence": item.Sequence,
		"bids":     bidDelta,
		"asks":     askDelta,
	}
}

func rowsToMap(rows [][]float64) map[float64]float64 {
	next := make(map[float64]float64, len(rows))
	for _, row := range rows {
		if len(row) < 2 || row[0] <= 0 {
			continue
		}
		next[row[0]] = row[1]
	}
	return next
}

func buildRowDelta(prev map[float64]float64, next map[float64]float64) [][]float64 {
	delta := make([][]float64, 0)
	for price, amount := range next {
		if prev[price] != amount {
			delta = append(delta, []float64{price, amount})
		}
	}
	for price := range prev {
		if _, ok := next[price]; !ok {
			delta = append(delta, []float64{price, 0})
		}
	}
	return delta
}
