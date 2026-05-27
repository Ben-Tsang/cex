package main

import (
	"cex_backend/internal/infra/config"
	"cex_backend/internal/infra/influxdb"
	"cex_backend/internal/infra/logger"
	"cex_backend/internal/infra/rabbitmq"
	"cex_backend/internal/support/web/validate"
	"fmt"
	"os"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// loadConfig 初始化配置并校验关键启动参数。
func loadConfig() (*config.AppConfig, error) {
	if err := config.Init(); err != nil {
		return nil, fmt.Errorf("配置初始化失败: %w", err)
	}

	cfg, err := config.Get()
	if err != nil {
		return nil, fmt.Errorf("获取配置实例失败: %w", err)
	}

	if cfg.App.HTTPPort <= 0 {
		return nil, fmt.Errorf("端口配置非法: %d", cfg.App.HTTPPort)
	}

	return cfg, nil
}

// initBase 初始化日志、参数校验器和 InfluxDB 等基础组件。
func initBase(cfg *config.AppConfig) {
	if err := logger.InitLogger(cfg.App.Env); err != nil {
		fmt.Printf("初始化 logger 失败: %v\n", err)
		os.Exit(1)
	}
	logger.L.Info("logger 初始化成功")

	validate.InitValidator()
	logger.L.Info("参数校验器初始化成功")

	influxdb.Init()
}

// initMQ 初始化 RabbitMQ 消费者，用于处理异步日志等后台消息。
func initMQ(cfg *config.AppConfig, gormDB *gorm.DB) {
	mqconn, err := rabbitmq.Connect(cfg.RabbitMQ)
	if err != nil {
		logger.L.Fatal("初始化 RabbitMQ 连接失败", zap.Error(err))
	}

	mqconn.Channel.Qos(1, 0, false)
	dispatcher := rabbitmq.NewDispatcher()
	dispatcher.AutoRegister(gormDB)
	consumer := rabbitmq.NewConsumer(mqconn.Channel, dispatcher, "logger_queue")

	go func() {
		logger.L.Info("启动 RabbitMQ 消费者")
		msgs, err := consumer.Consume()
		if err != nil {
			logger.L.Fatal("RabbitMQ 消费失败", zap.Error(err))
		}
		consumer.Process(msgs)
	}()
}
