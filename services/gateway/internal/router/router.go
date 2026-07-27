// Package router assembles the gateway HTTP surface: middleware chain, health
// probe, and the proxy routes to downstream services.
package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	apperrors "github.com/eskapdk/spseicb-modern/pkg/errors"
	"github.com/eskapdk/spseicb-modern/pkg/logger"
	"github.com/eskapdk/spseicb-modern/pkg/response"
	authpb "github.com/eskapdk/spseicb-modern/proto/gen/auth"
	"github.com/eskapdk/spseicb-modern/services/gateway/internal/config"
	"github.com/eskapdk/spseicb-modern/services/gateway/internal/middleware"
	"github.com/eskapdk/spseicb-modern/services/gateway/internal/proxy"
)

// publicPaths bypass token verification. Everything else is denied by default.
var publicPaths = map[string]struct{}{
	"/health":              {},
	"/api/v1/auth/login":   {},
	"/api/v1/auth/refresh": {},
}

// New builds the gateway router. Routes lists the downstream services to which
// verified traffic is forwarded.
func New(
	cfg config.Config,
	authClient authpb.AuthServiceClient,
	routes []proxy.Route,
	log *zap.Logger,
) (*gin.Engine, error) {
	r := gin.New()
	r.Use(
		gin.Recovery(),
		middleware.RequestID(),
		middleware.SecurityHeaders(cfg.IsProduction()),
		middleware.CORS(cfg.AllowedOrigins),
		logger.GinMiddleware(log),
		middleware.Authenticate(authClient, publicPaths),
	)

	// GET /health — gateway liveness. Answered locally so the probe stays green
	// even while a downstream service is restarting.
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, response.Response{
			Success: true,
			Data:    gin.H{"status": "ok", "service": "gateway"},
		})
	})

	for _, route := range routes {
		if err := register(r, route, log); err != nil {
			return nil, err
		}
	}

	r.NoRoute(func(c *gin.Context) {
		response.Error(c, apperrors.NewNotFoundError("Route not mapped in gateway"))
	})

	return r, nil
}

// register wires one downstream service into the router. Both the bare prefix
// and its subtree are registered so /api/v1/auth and /api/v1/auth/login match.
func register(r *gin.Engine, route proxy.Route, log *zap.Logger) error {
	rp, err := proxy.New(route.Target, log)
	if err != nil {
		return err
	}

	handler := func(c *gin.Context) {
		rp.ServeHTTP(c.Writer, c.Request)
	}

	r.Any(route.Prefix, handler)
	r.Any(route.Prefix+"/*proxyPath", handler)
	log.Info("route registered",
		zap.String("prefix", route.Prefix),
		zap.String("target", route.Target),
	)
	return nil
}
