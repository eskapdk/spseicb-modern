// Package rest exposes the auth service HTTP surface. The gateway is the only
// caller: it proxies /api/v1/auth/* here after it has verified the token.
package rest

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	apperrors "github.com/eskapdk/spseicb-modern/pkg/errors"
	"github.com/eskapdk/spseicb-modern/pkg/logger"
	"github.com/eskapdk/spseicb-modern/pkg/response"
)

// NewRouter builds the auth service HTTP router.
func NewRouter(log *zap.Logger) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), logger.GinMiddleware(log))

	// GET /health — liveness probe, no auth required.
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, response.Response{
			Success: true,
			Data:    gin.H{"status": "ok", "service": "auth-service"},
		})
	})

	v1 := r.Group("/api/v1/auth")
	{
		// POST /api/v1/auth/login — public; the gateway forwards it unverified.
		v1.POST("/login", login)
		// GET /api/v1/auth/me — requires the identity headers the gateway injects.
		v1.GET("/me", me)
	}

	// Anything else under this service answers in the standard error envelope
	// instead of Gin's bare 404 page.
	r.NoRoute(func(c *gin.Context) {
		response.Error(c, apperrors.NewNotFoundError("Route not found in auth-service"))
	})

	return r
}

// login issues an access token for valid credentials.
//
// The boilerplate returns a stub token so the end-to-end gateway flow can be
// exercised; swap in the real credential check once the user repository lands.
func login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=8"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.NewValidationError("Invalid login payload", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Success: true,
		Message: "Login successful",
		Data: gin.H{
			"token": "mock-token",
			"user":  gin.H{"email": req.Email, "roles": []string{"admin_ppe"}},
		},
	})
}

// me echoes back the identity the gateway resolved for this request. Services
// must never trust the client for identity — only these injected headers.
func me(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		response.Error(c, apperrors.NewUnauthorizedError("Missing gateway identity headers"))
		return
	}

	// Roles arrive as one comma-joined header value; split them so the JSON
	// contract matches /login, which already returns an array.
	var roles []string
	if raw := c.GetHeader("X-User-Roles"); raw != "" {
		roles = strings.Split(raw, ",")
	}

	c.JSON(http.StatusOK, response.Response{
		Success: true,
		Data: gin.H{
			"user_id": userID,
			"email":   c.GetHeader("X-User-Email"),
			"roles":   roles,
		},
	})
}
