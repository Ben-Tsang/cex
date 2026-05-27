package main

import (
	"cex_backend/internal/infra/config"
	"cex_backend/internal/infra/influxdb"
	"cex_backend/internal/infra/logger"
	"cex_backend/internal/support/timer"
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// startHTTPServer 启动 HTTP 服务，并返回 server 供优雅关闭使用。
func startHTTPServer(cfg *config.AppConfig, r *gin.Engine) *http.Server {
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.App.HTTPPort),
		Handler:      r,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.L.Fatal("Web 服务启动失败", zap.Error(err))
		}
	}()

	logger.L.Info("Web 服务启动成功", zap.String("addr", srv.Addr))
	return srv
}

// awaitShutdown 等待系统退出信号，并关闭 HTTP、定时器和 InfluxDB。
func awaitShutdown(srv *http.Server) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	<-quit

	logger.L.Info("开始优雅关闭服务")
	timer.StopCron()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.L.Fatal("Web 服务关闭失败", zap.Error(err))
	}

	influxdb.Close()
	logger.L.Info("服务已安全退出")
}
