package kline

import (
	"context"
	"log"
	"sync/atomic"
	"time"

	"cex_backend/internal/infra/influxdb"

	"github.com/influxdata/influxdb-client-go/v2/api/write"
)

// 该文件负责永续 K 线数据的异步入库，写入 InfluxDB 的 perpetual_kline measurement。
// 与现货 kline measurement 物理隔离，避免相同 symbol 的数据互相覆盖。

// Measurement 永续 K 线在 InfluxDB 中的 measurement 名称。
const Measurement = "perpetual_kline"

// writeChan 永续 K 线异步写入通道。
var writeChan = make(chan *Kline, 100000)
var writeSuccessCount uint64

// SendAsync 异步发送永续 K 线到写入队列。
func SendAsync(k *Kline) {
	if !canPersist(k) {
		return
	}

	select {
	case writeChan <- k:
	default:
		log.Printf("永续 K 线通道已满，丢弃数据: %s %s", k.Symbol, k.Period)
	}
}

func canPersist(k *Kline) bool {
	if k == nil {
		return false
	}
	return k.Symbol != "" &&
		k.Period != "" &&
		k.StartTime > 0 &&
		k.Open > 0 &&
		k.High > 0 &&
		k.Low > 0 &&
		k.Close > 0
}

// StartDBWriter 启动永续 K 线数据库写入协程。
func StartDBWriter() {
	go func() {
		log.Println("永续 K 线数据库写入协程已启动")
		for k := range writeChan {
			writeToInflux(k)
		}
	}()
}

func writeToInflux(k *Kline) {
	api := influxdb.GetWriteAPI()
	if api == nil {
		log.Println("InfluxDB 未初始化")
		return
	}

	point := write.NewPointWithMeasurement(Measurement).
		AddTag("symbol", k.Symbol).
		AddTag("period", k.Period).
		AddField("open", k.Open).
		AddField("high", k.High).
		AddField("low", k.Low).
		AddField("close", k.Close).
		AddField("volume", k.Volume).
		SetTime(time.UnixMilli(k.StartTime))

	err := api.WritePoint(context.Background(), point)
	if err != nil {
		log.Printf("永续 K 线写入失败 symbol=%s period=%s start=%d err=%v", k.Symbol, k.Period, k.StartTime, err)
		return
	}

	count := atomic.AddUint64(&writeSuccessCount, 1)
	if count <= 10 || count%100 == 0 {
		log.Printf("永续 K 线写入成功 symbol=%s period=%s start=%d close=%f count=%d", k.Symbol, k.Period, k.StartTime, k.Close, count)
	}
}
