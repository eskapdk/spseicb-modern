// Command gateway runs the API gateway: the single public entry point. It
// verifies every request against the auth service over gRPC and forwards the
// authenticated call to the service that owns the route.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/eskapdk/spseicb-modern/pkg/logger"
	authpb "github.com/eskapdk/spseicb-modern/proto/gen/auth"
	"github.com/eskapdk/spseicb-modern/services/gateway/internal/config"
	"github.com/eskapdk/spseicb-modern/services/gateway/internal/proxy"
	"github.com/eskapdk/spseicb-modern/services/gateway/internal/router"
)

func main() {
	cfg := config.Load()

	log := logger.New(cfg.LogLevel)
	defer func() { _ = log.Sync() }() // Sync failure on shutdown is not actionable.

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// NewClient is lazy: the gateway starts even if auth-service is still
	// booting, and each call reconnects as needed.
	conn, err := grpc.NewClient(cfg.AuthGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal("dial auth-service", zap.String("addr", cfg.AuthGRPCAddr), zap.Error(err))
	}
	defer func() { _ = conn.Close() }()

	routes := []proxy.Route{
		{Prefix: "/api/v1/auth", Target: cfg.AuthHTTPAddr},
	}

	engine, err := router.New(cfg, authpb.NewAuthServiceClient(conn), routes, log)
	if err != nil {
		log.Fatal("build router", zap.Error(err))
	}

	server := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("gateway listening", zap.String("addr", server.Addr))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("serve HTTP: %w", err)
		}
	}()

	select {
	case err := <-errCh:
		log.Error("gateway stopped unexpectedly", zap.Error(err))
	case <-ctx.Done():
		log.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", zap.Error(err))
	}
	log.Info("gateway stopped")
}
