package repo

import (
	"cex_backend/internal/infra/influxdb"
	"context"
	"errors"
	"strconv"
	"time"
)

type KlineRepo struct{}

func NewKlineRepo() *KlineRepo {
	return &KlineRepo{}
}

const measurement = "kline"

func (r *KlineRepo) QueryHistoryKline(
	symbol string,
	interval string,
	startTime int64,
	endTime int64,
	limit int,
) ([][]interface{}, error) {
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
  |> filter(fn: (r) => r._measurement == "` + measurement + `" and r.symbol == "` + symbol + `" and r.period == "` + interval + `")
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

	var klineList [][]interface{}
	for result.Next() {
		record := result.Record()
		klineList = append(klineList, []interface{}{
			record.Time().UnixMilli(),
			record.ValueByKey("open"),
			record.ValueByKey("high"),
			record.ValueByKey("low"),
			record.ValueByKey("close"),
			record.ValueByKey("volume"),
		})
	}

	return klineList, result.Err()
}
