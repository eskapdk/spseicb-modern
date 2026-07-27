# Task 6: Go API Gateway

This task guides you through implementing the Go-based API Gateway that routes HTTP requests and authenticates them via gRPC backend calls.

## Prerequisites
- Completed Task 5.
- Current Directory: `services/gateway`

## Step-by-Step Instructions

### 1. Initialize API Gateway dependencies
Add dependencies (Gin framework & gRPC client packages):
* **Commands:**
  ```bash
  go get github.com/gin-gonic/gin@v1.10.0
  go get google.golang.org/grpc@v1.65.0
  ```

### 2. Implement the API Gateway Proxy handler
Create the gateway reverse proxy router matching tokens to the auth-service dial connection:
* **File:** `services/gateway/cmd/main.go`
* **Content:**
  ```go
  package main

  import (
  	"context"
  	"log"
  	"net/http"
  	"net/http/httputil"
  	"net/url"
  	"strings"
  	"time"

  	"github.com/gin-gonic/gin"
  	"google.golang.org/grpc"
  	"google.golang.org/grpc/credentials/insecure"
  	authpb "github.com/eskapdk/spseicb-modern/proto/gen/auth"
  )

  func main() {
  	r := gin.Default()

  	// Establish client connection to backend auth-service gRPC port
  	conn, err := grpc.Dial("localhost:9081", grpc.WithTransportCredentials(insecure.NewCredentials()))
  	if err != nil {
  		log.Fatalf("failed to connect to auth-service: %v", err)
  	}
  	defer conn.Close()
  	authClient := authpb.NewAuthServiceClient(conn)

  	// Routing proxies
  	authServiceURL, _ := url.Parse("http://localhost:8081")
  	authProxy := httputil.NewSingleHostReverseProxy(authServiceURL)

  	// The gateway answers its own liveness probe. Proxying /health downstream
  	// would report the gateway as unhealthy whenever auth-service restarts,
  	// and returns 502 rather than the 200 the success checklist expects.
  	r.GET("/health", func(c *gin.Context) {
  		c.JSON(http.StatusOK, gin.H{
  			"success": true,
  			"data":    gin.H{"status": "ok", "service": "gateway"},
  		})
  	})

  	r.Any("/*proxyPath", func(c *gin.Context) {
  		path := c.Request.URL.Path

  		// Login is public: it is how a caller obtains a token in the first place.
  		if path == "/api/v1/auth/login" {
  			authProxy.ServeHTTP(c.Writer, c.Request)
  			return
  		}

  		// Capture authorization token
  		authHeader := c.GetHeader("Authorization")
  		if !strings.HasPrefix(authHeader, "Bearer ") {
  			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": gin.H{"code": "UNAUTHORIZED", "message": "Missing Bearer Token"}})
  			return
  		}
  		token := strings.TrimPrefix(authHeader, "Bearer ")

  		ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
  		defer cancel()

  		// Verify token authenticity via gRPC query
  		resp, err := authClient.ValidateToken(ctx, &authpb.ValidateTokenRequest{Token: token})
  		if err != nil || !resp.Valid {
  			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": gin.H{"code": "INVALID_TOKEN", "message": "Token verification failed"}})
  			return
  		}

  		// Add verified context payload parameters into forwarded headers
  		c.Request.Header.Set("X-User-ID", resp.UserId)
  		c.Request.Header.Set("X-User-Roles", strings.Join(resp.Roles, ","))

  		if strings.HasPrefix(path, "/api/v1/auth") {
  			authProxy.ServeHTTP(c.Writer, c.Request)
  			return
  		}

  		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": gin.H{"code": "ROUTE_NOT_FOUND", "message": "Route not mapped in gateway"}})
  	})

  	log.Printf("Gateway listening on :8080")
  	r.Run(":8080")
  }
  ```

### 3. Verify Gateway compilation
Verify compilation succeeds:
* **Command:**
  ```bash
  go build -o tmp/gateway cmd/main.go
  ```
* **Expected Output:** Compiles successfully without warnings.

### 4. Commit Changes
Save your progress:
* **Commands:**
  ```bash
  git add services/gateway/
  git commit -m "feat(gateway): implement proxy gateway with JWT gRPC validation checks"
  ```
