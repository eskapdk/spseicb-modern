// Command auth-service runs the authentication microservice. It serves two
// listeners: gRPC for internal token validation calls from the gateway, and
// HTTP for the REST surface the gateway proxies through.
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"

	"github.com/eskapdk/spseicb-modern/pkg/logger"
	authpb "github.com/eskapdk/spseicb-modern/proto/gen/auth"
	"github.com/eskapdk/spseicb-modern/services/auth-service/internal/config"
	grpchandler "github.com/eskapdk/spseicb-modern/services/auth-service/internal/handler/grpc"
	"github.com/eskapdk/spseicb-modern/services/auth-service/internal/handler/rest"
	"github.com/eskapdk/spseicb-modern/services/auth-service/internal/usecase"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("auth-service: load config: %v", err))
	}

	log := logger.New(cfg.LogLevel)
	defer func() { _ = log.Sync() }() // Sync failure on shutdown is not actionable.

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Manual dependency injection — all wiring is explicit (constitution §2.4).
	authUseCase := usecase.NewAuthUseCase(cfg.JWTSecret)
	grpcServer := newGRPCServer(authUseCase)
	httpServer := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           rest.NewRouter(log),
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 2)
	go serveGRPC(grpcServer, cfg.GRPCPort, log, errCh)
	go serveHTTP(httpServer, log, errCh)

	select {
	case err := <-errCh:
		log.Error("auth-service stopped unexpectedly", zap.Error(err))
	case <-ctx.Done():
		log.Info("shutdown signal received")
	}

	shutdown(grpcServer, httpServer, log)
}

func newGRPCServer(uc *usecase.AuthUseCase) *grpc.Server {
	server := grpc.NewServer()
	authpb.RegisterAuthServiceServer(server, grpchandler.NewAuthServer(uc))
	return server
}

func serveGRPC(server *grpc.Server, port string, log *zap.Logger, errCh chan<- error) {
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		errCh <- fmt.Errorf("listen on gRPC port %s: %w", port, err)
		return
	}

	log.Info("auth-service gRPC listening", zap.String("addr", ":"+port))
	if err := server.Serve(lis); err != nil {
		errCh <- fmt.Errorf("serve gRPC: %w", err)
	}
}

func serveHTTP(server *http.Server, log *zap.Logger, errCh chan<- error) {
	log.Info("auth-service HTTP listening", zap.String("addr", server.Addr))
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		errCh <- fmt.Errorf("serve HTTP: %w", err)
	}
}

func shutdown(grpcServer *grpc.Server, httpServer *http.Server, log *zap.Logger) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	grpcServer.GracefulStop()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Error("http graceful shutdown failed", zap.Error(err))
	}
	log.Info("auth-service stopped")
}
