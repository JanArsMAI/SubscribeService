package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/JanArsMAI/SubscribeService/docs"
	"github.com/JanArsMAI/SubscribeService/internal/config"
	"github.com/JanArsMAI/SubscribeService/internal/di"
	"github.com/JanArsMAI/SubscribeService/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func listenRESTServer(r *gin.Engine, log *zap.Logger, cfg config.ServerConfig) *http.Server {
	PORT := cfg.Port
	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", PORT),
		Handler: r,
	}
	go func() {
		log.Info("Starting REST server on :%s\n", zap.String("port", PORT))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start REST server: %v", zap.Error(err))
		}
	}()
	return server
}

func main() {
	zapLogger := logger.NewLogger()
	zapLogger.Info("initialized zap logger with basic configs. Starting initializing app...")
	path := os.Getenv("CONFIG_PATH")
	if path == "" {
		path = "config/config.yaml"
	}

	zapLogger.Info("Configuring app...")
	cfg, err := config.InitConfig(path)
	if err != nil {
		zapLogger.Fatal("Error while opening configs", zap.Error(err))
	}

	r := gin.Default()
	di.ConfigureApp(r, zapLogger, cfg)
	zapLogger.Info("Application initialization complete. Starting services...")
	serverREST := listenRESTServer(r, zapLogger, cfg.ServerCfg)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	zapLogger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := serverREST.Shutdown(ctx); err != nil {
		zapLogger.Fatal("Server forced to shutdown: %v", zap.Error(err))
	}
	zapLogger.Info("Server stopped")
}
