package main

import (
	"cex_backend/internal/infra/logger"

	"go.uber.org/zap"
)

// main 是服务启动入口，只负责串起应用生命周期。
func main() {
	app, err := NewApplication()
	if err != nil {
		logger.L.Error("应用初始化失败", zap.Error(err))
		return
	}

	app.Start()
	app.WaitShutdown()
}
