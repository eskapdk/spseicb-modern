package middleware

import (
	"context"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	apperrors "github.com/eskapdk/spseicb-modern/pkg/errors"
	"github.com/eskapdk/spseicb-modern/pkg/response"
	authpb "github.com/eskapdk/spseicb-modern/proto/gen/auth"
)

// validateTimeout bounds the gRPC call so a stalled auth-service cannot pin
// gateway goroutines open.
const validateTimeout = 2 * time.Second

// Identity headers injected after a token is verified. Downstream services
// authorize against these and must never trust client-supplied equivalents.
const (
	UserIDHeader    = "X-User-ID"
	UserEmailHeader = "X-User-Email"
	UserRolesHeader = "X-User-Roles"
)

// Authenticate verifies the bearer token against the auth service over gRPC and
// injects the resolved identity into the forwarded request.
//
// publicPaths are exempt from verification (login, health probes).
func Authenticate(client authpb.AuthServiceClient, publicPaths map[string]struct{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, isPublic := publicPaths[c.Request.URL.Path]; isPublic {
			c.Next()
			return
		}

		token, ok := bearerToken(c.GetHeader("Authorization"))
		if !ok {
			abort(c, apperrors.NewUnauthorizedError("Missing or malformed Bearer token"))
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), validateTimeout)
		defer cancel()

		resp, err := client.ValidateToken(ctx, &authpb.ValidateTokenRequest{Token: token})
		if err != nil {
			// The auth service is unreachable or timed out — that is a gateway
			// fault, not a client one, so it must not read as 401.
			abort(c, apperrors.NewInternalError("Authentication service unavailable"))
			return
		}
		if !resp.GetValid() {
			abort(c, apperrors.NewUnauthorizedError("Token verification failed"))
			return
		}

		// Strip any client-supplied identity before injecting the verified one.
		c.Request.Header.Set(UserIDHeader, resp.GetUserId())
		c.Request.Header.Set(UserEmailHeader, resp.GetEmail())
		c.Request.Header.Set(UserRolesHeader, strings.Join(resp.GetRoles(), ","))

		c.Next()
	}
}

// bearerToken extracts the credential from an Authorization header value.
func bearerToken(header string) (string, bool) {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return "", false
	}
	token := strings.TrimSpace(strings.TrimPrefix(header, prefix))
	return token, token != ""
}

func abort(c *gin.Context, err error) {
	response.Error(c, err)
	c.Abort()
}
