package main

import (
	"net"

	"go-observability-stack/pkg/logger"
	"go-observability-stack/proto/userpb"
	"go-observability-stack/user-service/internal/config"
	"go-observability-stack/user-service/internal/handler"
	"go-observability-stack/user-service/internal/repository"
	"go-observability-stack/user-service/internal/service"

	"go.uber.org/zap"
	"google.golang.org/grpc"
)

func main() {
	logger.Init()
	defer logger.Sync()

	cfg := config.Load()

	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		logger.Log.Fatal("failed to listen", zap.Error(err))
	}

	repo := repository.NewUserRepository()
	svc := service.NewUserService(repo)
	h := handler.NewUserHandler(svc)

	grpcServer := grpc.NewServer()
	userpb.RegisterUserServiceServer(grpcServer, h)

	logger.Log.Info("User Service running", zap.String("port", cfg.GRPCPort))

	if err := grpcServer.Serve(lis); err != nil {
		logger.Log.Fatal("failed to serve", zap.Error(err))
	}
}
