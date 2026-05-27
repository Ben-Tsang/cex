package influxdb

import (
	"cex_backend/internal/infra/config"
	"context"
	"log"
	"sync"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api"
)

const (
	URL    = "http://localhost:8086"
	Token  = "OQSdUejagmM7sSzl7MPFqEaCLY1jehrne69ZDQ-hKo0d86qiar3XuFFkmPb63vpNpyNBNvXm_VyKoE4cSs-1Aw=="
	Org    = "1"
	Bucket = "cex"
)

var (
	client   influxdb2.Client
	writeAPI api.WriteAPIBlocking
	queryAPI api.QueryAPI
	org      string
	bucket   string
	once     sync.Once
)

func Init() {
	once.Do(func() {
		cfg, _ := config.Get()
		influxCfg := cfg.InfluxDB

		log.Printf("[InfluxDB] init url=%s org=%s bucket=%s", influxCfg.URL, influxCfg.Org, influxCfg.Bucket)
		client = influxdb2.NewClient(influxCfg.URL, influxCfg.Token)

		_, err := client.Ping(context.Background())
		if err != nil {
			log.Fatalf("[InfluxDB] connect failed: %v", err)
		}

		writeAPI = client.WriteAPIBlocking(influxCfg.Org, influxCfg.Bucket)
		queryAPI = client.QueryAPI(influxCfg.Org)
		org = influxCfg.Org
		bucket = influxCfg.Bucket

		log.Println("[InfluxDB] connected")
	})
}

func Close() {
	if client != nil {
		client.Close()
		log.Println("[InfluxDB] closed")
	}
}

func GetWriteAPI() api.WriteAPIBlocking {
	return writeAPI
}

func GetQueryAPI() api.QueryAPI {
	return queryAPI
}

func GetBucket() string {
	if bucket != "" {
		return bucket
	}
	return Bucket
}

func GetOrg() string {
	if org != "" {
		return org
	}
	return Org
}
