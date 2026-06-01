package kline

import (
	"cex_backend/internal/infra/influxdb"
	"context"
	"errors"
	"sort"
	"strconv"
	"time"
)

// QueryHistory 从 InfluxDB 的 perpetual_kline measurement 查询历史永续 K 线。
// 返回按时间升序排列的 Kline 列表，供 REST 行情接口直接使用。
func QueryHistory(symbol, interval string, startTime, endTime int64, limit int) ([]Kline, error) {
	if symbol == "" || interval == "" {
		return nil, errors.New("symbol or interval is empty")
	}
	if limit <= 0 {
		limit = 200
	}

	queryAPI := influxdb.GetQueryAPI()
	if queryAPI == nil {
		return nil, errors.New("influxdb query api not initialized")
	}

	start := time.UnixMilli(startTime).Format(time.RFC3339)
	end := time.UnixMilli(endTime).Format(time.RFC3339)
	bucket := influxdb.GetBucket()

	flux := `
from(bucket: "` + bucket + `")
  |> range(start: ` + start + `, stop: ` + end + `)
  |> filter(fn: (r) => r._measurement == "` + Measurement + `" and r.symbol == "` + symbol + `" and r.period == "` + interval + `")
  |> pivot(rowKey:["_time"], columnKey: ["_field"], valueColumn: "_value")
  |> sort(columns: ["_time"], desc: true)
  |> limit(n: ` + strconv.Itoa(limit) + `)
  |> sort(columns: ["_time"], desc: false)
`

	result, err := queryAPI.Query(context.Background(), flux)
	if err != nil {
		return nil, err
	}
	defer result.Close()

	list := make([]Kline, 0, limit)
	for result.Next() {
		record := result.Record()
		list = append(list, Kline{
			Symbol:    symbol,
			Period:    interval,
			StartTime: record.Time().UnixMilli(),
			Open:      toFloat64(record.ValueByKey("open")),
			High:      toFloat64(record.ValueByKey("high")),
			Low:       toFloat64(record.ValueByKey("low")),
			Close:     toFloat64(record.ValueByKey("close")),
			Volume:    toFloat64(record.ValueByKey("volume")),
		})
	}
	if err := result.Err(); err != nil {
		return nil, err
	}
	sort.Slice(list, func(i, j int) bool { return list[i].StartTime < list[j].StartTime })
	return list, nil
}

func toFloat64(v interface{}) float64 {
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
