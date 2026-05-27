package kline

import (
	"context"
	"log"
	"sync/atomic"
	"time"

	"cex_backend/internal/infra/influxdb"

	"github.com/influxdata/influxdb-client-go/v2/api/write"
)

// 璇ユ枃浠惰礋璐绾挎暟鎹殑寮傛鍏ュ簱锛屽啓鍏nfluxDB

// writeChan K绾挎暟鎹紓姝ュ啓鍏ラ€氶亾
var writeChan = make(chan *Kline, 100000)
var writeSuccessCount uint64

// SendAsync 异步发送K线到写入队列
func SendAsync(k *Kline) {
	if !canPersist(k) {
		return
	}

	select {
	case writeChan <- k:
	default:
		log.Printf("K绾块€氶亾宸叉弧锛屼涪寮冩暟鎹? %s %s", k.Symbol, k.Period)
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

// StartDBWriter 启动数据库写入协程
func StartDBWriter() {
	go func() {
		log.Println("K线数据库写入协程已启动")
		for k := range writeChan {
			writeToInflux(k)
		}
	}()
}

// writeToInflux 鎵цInfluxDB鏁版嵁鍐欏叆
func writeToInflux(k *Kline) {
	api := influxdb.GetWriteAPI()
	if api == nil {
		log.Println("InfluxDB 鏈垵濮嬪寲")
		return
	}

	point := write.NewPointWithMeasurement("kline").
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
		log.Printf("K线写入失败 symbol=%s period=%s start=%d err=%v", k.Symbol, k.Period, k.StartTime, err)
		return
	}

	count := atomic.AddUint64(&writeSuccessCount, 1)
	if count <= 10 || count%100 == 0 {
		log.Printf("K线写入成功 symbol=%s period=%s start=%d close=%f count=%d", k.Symbol, k.Period, k.StartTime, k.Close, count)
	}
}
