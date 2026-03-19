package main

import (
	"net/http"

	"go-observability-stack/gateway/internal/client"
	"go-observability-stack/gateway/internal/config"
	"go-observability-stack/gateway/internal/handler"
	"go-observability-stack/gateway/internal/router"
	"go-observability-stack/pkg/logger"

	"go.uber.org/zap"
)

func main() {
	logger.Init()
	defer logger.Sync()

	cfg := config.Load()

	userClient := client.NewUserClient(cfg.UserServiceAddr)

	userHandler := handler.NewUserHandler(userClient)

	router.SetupRoutes(userHandler)

	logger.Log.Info("Gateway running",
		zap.String("port", cfg.HTTPPort),
		zap.String("user_service", cfg.UserServiceAddr),
	)

	err := http.ListenAndServe(":"+cfg.HTTPPort, nil)
	if err != nil {
		logger.Log.Fatal("failed to start server", zap.Error(err))
	}
}
