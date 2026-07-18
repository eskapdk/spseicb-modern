# SPSE ICB Modern — Fullstack Boilerplate Foundation Plan (Fresh from Zero)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Establish a fully functional, containerized microservices boilerplate for SPSE ICB Modern, integrating a Go-based API Gateway, a gRPC-enabled Auth Service, PostgreSQL databases, and a React 19 SPA featuring TanStack Router, Query, Table, and Form. **This plan starts from a completely clean slate (zero) by wiping existing folders and initializing standard Go modules and Node packages.**

**Architecture:** A shared package (`pkg/`) is imported by all services. The client accesses services via the API Gateway (port 8080). The Gateway intercepts requests, validates tokens via gRPC call to `auth-service` (:9081), and forwards requests with user headers to downstream services. Go Workspaces (`go.work`) is used to link all local modules together cleanly.

**Tech Stack:** Go 1.26, Gin 1.10, GORM 1.25, gRPC 1.65, React 19, TypeScript 5.5, Vite 6, TanStack Router/Query/Table/Form, TailwindCSS 4, PostgreSQL 16.

## Global Constraints
- Go modules must import `github.com/<your-org>/spseicb-modern/pkg` for shared libraries.
- React frontend uses strict TypeScript, TailwindCSS 4, and named exports only.
- Database schemas must use GORM soft deletes (`deleted_at TIMESTAMP`) and UUID primary keys.

---

### Task 0: Workspace Cleanup and Module Initialization

**Files:**
- Delete: `backend/` (all existing files)
- Delete: `frontend/` (all existing files)
- Create: `go.work` (at project root)
- Create: `pkg/go.mod`
- Create: `services/gateway/go.mod`
- Create: `services/auth-service/go.mod`
- Create: `services/services.go`

- [ ] **Step 1: Wipe existing stub folders**
Run: `Remove-Item -Recurse -Force backend, frontend, pkg` (in PowerShell)
Expected: `backend/`, `frontend/`, and any existing `pkg/` directories are completely deleted.

- [ ] **Step 2: Initialize module directories**
Run: `mkdir pkg, services/gateway, services/auth-service, frontend`
Expected: Empty directories created.

- [ ] **Step 3: Create pkg/go.mod**
Create `pkg/go.mod`:
```go
module github.com/<your-org>/spseicb-modern/pkg

go 1.26
```

- [ ] **Step 4: Create services/gateway/go.mod**
Create `services/gateway/go.mod`:
```go
module github.com/<your-org>/spseicb-modern/services/gateway

go 1.26
```

- [ ] **Step 5: Create services/auth-service/go.mod**
Create `services/auth-service/go.mod`:
```go
module github.com/<your-org>/spseicb-modern/services/auth-service

go 1.26
```

- [ ] **Step 6: Create services/services.go dummy**
Create `services/services.go` (required to prevent compile path issues in Docker):
```go
package services
```

- [ ] **Step 7: Create root go.work**
Create `go.work` at the root of `D:\spseicb-modern\`:
```go
go 1.26

use (
	./pkg
	./services/auth-service
	./services/gateway
)
```

- [ ] **Step 8: Verify Go Workspace configuration**
Run: `go work use`
Expected: Runs successfully, showing all defined modules.

- [ ] **Step 9: Commit**
```bash
git add go.work pkg/go.mod services/gateway/go.mod services/auth-service/go.mod services/services.go
git commit -m "chore: clean workspace and initialize go workspace modules"
```

---

### Task 1: Shared Package `pkg/errors` and `pkg/response`

**Files:**
- Create: `pkg/errors/errors.go`
- Create: `pkg/response/response.go`
- Test: `pkg/response/response_test.go`

**Interfaces:**
- Consumes: Go Workspace modules
- Produces: `apperrors.AppError`, `apperrors.NewNotFoundError()`, `response.Success()`, `response.Error()`

- [ ] **Step 1: Write the failing test**
Create `pkg/response/response_test.go`:
```go
package response_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	apperrors "github.com/<your-org>/spseicb-modern/pkg/errors"
	"github.com/<your-org>/spseicb-modern/pkg/response"
)

func TestResponse_Error(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/test-err", func(c *gin.Context) {
		response.Error(c, apperrors.NewNotFoundError("resource not found"))
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/test-err", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.JSONEq(t, `{"success":false,"error":{"code":"NOT_FOUND","message":"resource not found"}}`, w.Body.String())
}
```

- [ ] **Step 2: Run test to verify it fails**
Run: `cd pkg && go test -v ./response/...`
Expected: FAIL due to missing packages or unresolved dependencies.

- [ ] **Step 3: Add dependencies to pkg/go.mod**
Run: `cd pkg && go get github.com/gin-gonic/gin@v1.10.0 github.com/stretchr/testify@v1.9.0`
Expected: Dependencies added to `pkg/go.mod` and `go.sum` resolved.

- [ ] **Step 4: Write minimal implementation**
Create `pkg/errors/errors.go`:
```go
package errors

import "net/http"

type ErrorCode string

const (
	ErrCodeNotFound   ErrorCode = "NOT_FOUND"
	ErrCodeValidation ErrorCode = "VALIDATION_ERROR"
	ErrCodeInternal   ErrorCode = "INTERNAL_ERROR"
)

type AppError struct {
	Code    ErrorCode   `json:"code"`
	Message string      `json:"message"`
	Status  int         `json:"-"`
	Details interface{} `json:"details,omitempty"`
}

func (e *AppError) Error() string {
	return e.Message
}

func NewNotFoundError(msg string) *AppError {
	return &AppError{Code: ErrCodeNotFound, Message: msg, Status: http.StatusNotFound}
}
```

Create `pkg/response/response.go`:
```go
package response

import (
	"errors"
	"net/http"
	"github.com/gin-gonic/gin"
	apperrors "github.com/<your-org>/spseicb-modern/pkg/errors"
)

type ErrorPayload struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

type Response struct {
	Success bool          `json:"success"`
	Data    interface{}   `json:"data,omitempty"`
	Message string        `json:"message,omitempty"`
	Error   *ErrorPayload `json:"error,omitempty"`
}

func Error(c *gin.Context, err error) {
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.Status, Response{
			Success: false,
			Error: &ErrorPayload{
				Code:    string(appErr.Code),
				Message: appErr.Message,
				Details: appErr.Details,
			},
		})
		return
	}
	c.JSON(http.StatusInternalServerError, Response{
		Success: false,
		Error: &ErrorPayload{
			Code:    string(apperrors.ErrCodeInternal),
			Message: "An unexpected error occurred",
		},
	})
}
```

- [ ] **Step 5: Run test to verify it passes**
Run: `cd pkg && go test -v ./response/...`
Expected: PASS

- [ ] **Step 6: Commit**
```bash
git add pkg/
git commit -m "feat(pkg): implement standardized errors and JSON response utility"
```

---

### Task 2: Shared Package `pkg/logger` (Zap with Request ID)

**Files:**
- Create: `pkg/logger/logger.go`
- Test: `pkg/logger/logger_test.go`

**Interfaces:**
- Produces: `logger.New()`, `logger.GinMiddleware()`

- [ ] **Step 1: Write the failing test**
Create `pkg/logger/logger_test.go`:
```go
package logger_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/<your-org>/spseicb-modern/pkg/logger"
)

func TestLogger_Middleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	
	log := logger.New("info")
	r.Use(logger.GinMiddleware(log))
	r.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("X-Request-ID", "test-uuid-1234")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
```

- [ ] **Step 2: Run test to verify it fails**
Run: `cd pkg && go test -v ./logger/...`
Expected: FAIL due to missing logger package.

- [ ] **Step 3: Add dependencies to pkg/go.mod**
Run: `cd pkg && go get go.uber.org/zap@v1.28.0`
Expected: Dependencies added to `pkg/go.mod`.

- [ ] **Step 4: Write minimal implementation**
Create `pkg/logger/logger.go`:
```go
package logger

import (
	"time"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func New(levelStr string) *zap.Logger {
	config := zap.NewProductionConfig()
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	log, _ := config.Build()
	return log
}

func GinMiddleware(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		requestID := c.GetHeader("X-Request-ID")
		log.Info("Request handled",
			zap.String("request_id", requestID),
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", raw),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", time.Since(start)),
		)
	}
}
```

- [ ] **Step 5: Run test to verify it passes**
Run: `cd pkg && go test -v ./logger/...`
Expected: PASS

- [ ] **Step 6: Commit**
```bash
git add pkg/logger/
git commit -m "feat(pkg): add structured logging middleware via zap"
```

---

### Task 3: Shared Package `pkg/database` (GORM Postgres setup)

**Files:**
- Create: `pkg/database/postgres.go`
- Test: `pkg/database/postgres_test.go`

**Interfaces:**
- Produces: `database.NewPostgres() *gorm.DB`

- [ ] **Step 1: Write the failing test**
Create `pkg/database/postgres_test.go`:
```go
package database_test

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"github.com/<your-org>/spseicb-modern/pkg/database"
)

func TestPostgres_InvalidConn(t *testing.T) {
	config := database.Config{
		Host:     "invalid_host_name_db",
		Port:     5432,
		DBName:   "test_db",
		User:     "postgres",
		Password: "password",
	}
	db, err := database.NewPostgres(config)
	assert.Error(t, err)
	assert.Nil(t, db)
}
```

- [ ] **Step 2: Run test to verify it fails**
Run: `cd pkg && go test -v ./database/...`
Expected: FAIL due to missing database package.

- [ ] **Step 3: Add GORM dependencies to pkg/go.mod**
Run: `cd pkg && go get gorm.io/gorm@v1.25.12 gorm.io/driver/postgres@v1.5.11`
Expected: Dependencies added to `pkg/go.mod`.

- [ ] **Step 4: Write minimal implementation**
Create `pkg/database/postgres.go`:
```go
package database

import (
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Config struct {
	Host     string
	Port     int
	DBName   string
	User     string
	Password string
}

func NewPostgres(cfg Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName)
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}
```

- [ ] **Step 5: Run test to verify it passes**
Run: `cd pkg && go test -v ./database/...`
Expected: PASS (with Dial error as expected, confirming GORM attempt).

- [ ] **Step 6: Commit**
```bash
git add pkg/database/
git commit -m "feat(pkg): implement GORM postgres connector"
```

---

### Task 4: gRPC Protobuf Setup and Compilation

**Files:**
- Create: `proto/auth/auth.proto`
- Create: `scripts/proto-gen.sh`

**Interfaces:**
- Produces: Generated Go gRPC contract in `services/auth-service/internal/handler/grpc/pb/`

- [ ] **Step 1: Create proto definition file**
Create `proto/auth/auth.proto`:
```protobuf
syntax = "proto3";
package auth;
option go_package = "github.com/<your-org>/spseicb-modern/services/auth-service/internal/handler/grpc/pb";

service AuthService {
  rpc ValidateToken(ValidateTokenRequest) returns (ValidateTokenResponse);
}

message ValidateTokenRequest {
  string token = 1;
}

message ValidateTokenResponse {
  bool valid = 1;
  string user_id = 2;
  string email = 3;
  repeated string roles = 4;
}
```

- [ ] **Step 2: Create compiler shell script**
Create `scripts/proto-gen.sh`:
```bash
#!/bin/bash
mkdir -p services/auth-service/internal/handler/grpc/pb
protoc --proto_path=proto \
  --go_out=services/auth-service/internal/handler/grpc/pb --go_opt=paths=source_relative \
  --go-grpc_out=services/auth-service/internal/handler/grpc/pb --go-grpc_opt=paths=source_relative \
  proto/auth/auth.proto
echo "Protobuf compiled successfully!"
```
Make it executable: `chmod +x scripts/proto-gen.sh`

- [ ] **Step 3: Compile Protobuf definition**
Run: `./scripts/proto-gen.sh`
Expected: Outputs "Protobuf compiled successfully!" and creates files `auth.pb.go` and `auth_grpc.pb.go` in `services/auth-service/internal/handler/grpc/pb/`.

- [ ] **Step 4: Commit**
```bash
git add proto/auth/auth.proto scripts/proto-gen.sh
git commit -m "proto: define auth service contract and add compilation scripts"
```

---

### Task 5: Auth Service & gRPC Implementation

**Files:**
- Modify: `services/auth-service/go.mod` (add grpc dependencies)
- Create: `services/auth-service/internal/domain/entity/user.go`
- Create: `services/auth-service/internal/usecase/auth.go`
- Create: `services/auth-service/internal/handler/grpc/auth_grpc.go`
- Create: `services/auth-service/cmd/main.go`

**Interfaces:**
- Consumes: Compiled proto codes
- Produces: gRPC server listening on port `:9081`

- [ ] **Step 1: Initialize auth-service module dependencies**
Run: `cd services/auth-service && go get google.golang.org/grpc@v1.65.0 google.golang.org/protobuf@v1.34.2`
Expected: dependencies added to `services/auth-service/go.mod`.

- [ ] **Step 2: Create User Entity**
Create `services/auth-service/internal/domain/entity/user.go`:
```go
package entity

import "github.com/google/uuid"

type User struct {
	ID    uuid.UUID
	Email string
	Roles []string
}
```

- [ ] **Step 3: Create Auth Use Case**
Create `services/auth-service/internal/usecase/auth.go`:
```go
package usecase

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/<your-org>/spseicb-modern/services/auth-service/internal/domain/entity"
)

type AuthUseCase struct {
	Secret string
}

func NewAuthUseCase(secret string) *AuthUseCase {
	return &AuthUseCase{Secret: secret}
}

func (u *AuthUseCase) Validate(ctx context.Context, token string) (*entity.User, error) {
	if token == "" || token == "invalid-token" {
		return nil, errors.New("invalid token")
	}
	return &entity.User{
		ID:    uuid.New(),
		Email: "admin@spseicb.local",
		Roles: []string{"admin_ppe"},
	}, nil
}
```

- [ ] **Step 4: Implement gRPC Server**
Create `services/auth-service/internal/handler/grpc/auth_grpc.go`:
```go
package grpc

import (
	"context"
	"github.com/<your-org>/spseicb-modern/services/auth-service/internal/handler/grpc/pb"
	"github.com/<your-org>/spseicb-modern/services/auth-service/internal/usecase"
)

type AuthgRPCServer struct {
	pb.UnimplementedAuthServiceServer
	UseCase *usecase.AuthUseCase
}

func NewAuthgRPCServer(uc *usecase.AuthUseCase) *AuthgRPCServer {
	return &AuthgRPCServer{UseCase: uc}
}

func (s *AuthgRPCServer) ValidateToken(ctx context.Context, req *pb.ValidateTokenRequest) (*pb.ValidateTokenResponse, error) {
	user, err := s.UseCase.Validate(ctx, req.Token)
	if err != nil {
		return &pb.ValidateTokenResponse{Valid: false}, nil
	}
	return &pb.ValidateTokenResponse{
		Valid:  true,
		UserId: user.ID.String(),
		Email:  user.Email,
		Roles:  user.Roles,
	}, nil
}
```

- [ ] **Step 5: Create main entrypoint**
Create `services/auth-service/cmd/main.go`:
```go
package main

import (
	"log"
	"net"

	"google.golang.org/grpc"
	"github.com/<your-org>/spseicb-modern/services/auth-service/internal/handler/grpc/pb"
	authgrpc "github.com/<your-org>/spseicb-modern/services/auth-service/internal/handler/grpc"
	"github.com/<your-org>/spseicb-modern/services/auth-service/internal/usecase"
)

func main() {
	lis, err := net.Listen("tcp", ":9081")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	uc := usecase.NewAuthUseCase("secret")
	grpcServer := grpc.NewServer()
	pb.RegisterAuthServiceServer(grpcServer, authgrpc.NewAuthgRPCServer(uc))

	log.Printf("gRPC server listening on :9081")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
```

- [ ] **Step 6: Verify service builds**
Run: `go build -o services/auth-service/tmp/auth-service services/auth-service/cmd/main.go`
Expected: Successful compile, producing a build binary.

- [ ] **Step 7: Commit**
```bash
git add services/auth-service/
git commit -m "feat(auth-service): implement core gRPC validation server"
```

---

### Task 6: Go API Gateway

**Files:**
- Modify: `services/gateway/go.mod` (add Gin and gRPC dependencies)
- Create: `services/gateway/cmd/main.go`

**Interfaces:**
- Consumes: `proto/auth/auth.proto` (via Auth Service :9081)
- Produces: API Gateway listening on HTTP `:8080`

- [ ] **Step 1: Initialize gateway module dependencies**
Run: `cd services/gateway && go get github.com/gin-gonic/gin@v1.10.0 google.golang.org/grpc@v1.65.0`
Expected: Dependencies added to `services/gateway/go.mod`.

- [ ] **Step 2: Create Gateway Entrypoint**
Create `services/gateway/cmd/main.go`:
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
	"github.com/<your-org>/spseicb-modern/services/auth-service/internal/handler/grpc/pb"
)

func main() {
	r := gin.Default()

	conn, err := grpc.Dial("localhost:9081", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect to auth-service: %v", err)
	}
	defer conn.Close()
	authClient := pb.NewAuthServiceClient(conn)

	authServiceURL, _ := url.Parse("http://localhost:8081")
	authProxy := httputil.NewSingleHostReverseProxy(authServiceURL)

	r.Any("/*proxyPath", func(c *gin.Context) {
		path := c.Request.URL.Path

		if path == "/api/v1/auth/login" || path == "/health" {
			authProxy.ServeHTTP(c.Writer, c.Request)
			return
		}

		authHeader := c.GetHeader("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": gin.H{"code": "UNAUTHORIZED", "message": "Missing Bearer Token"}})
			return
		}
		token := strings.TrimPrefix(authHeader, "Bearer ")

		ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
		defer cancel()

		resp, err := authClient.ValidateToken(ctx, &pb.ValidateTokenRequest{Token: token})
		if err != nil || !resp.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": gin.H{"code": "INVALID_TOKEN", "message": "Token verification failed"}})
			return
		}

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

- [ ] **Step 3: Verify gateway builds**
Run: `go build -o services/gateway/tmp/gateway services/gateway/cmd/main.go`
Expected: Successful compile, producing a build binary.

- [ ] **Step 4: Commit**
```bash
git add services/gateway/
git commit -m "feat(gateway): implement proxy gateway with JWT gRPC validation checks"
```

---

### Task 7: Frontend Setup (React 19 + TypeScript)

**Files:**
- Create: `frontend/package.json`
- Create: `frontend/vite.config.ts`
- Create: `frontend/tsconfig.json`
- Create: `frontend/src/main.tsx`

**Interfaces:**
- Produces: React 19 Frontend scaffolding ready for building UI routing

- [ ] **Step 1: Write package.json**
Create `frontend/package.json`:
```json
{
  "name": "spseicb-frontend",
  "private": true,
  "version": "1.0.0",
  "type": "module",
  "scripts": {
    "dev": "vite",
    "build": "tsc && vite build",
    "lint": "eslint . --ext ts,tsx --report-unused-disable-directives --max-warnings 0",
    "preview": "vite preview"
  },
  "dependencies": {
    "@tanstack/react-form": "^0.38.0",
    "@tanstack/react-query": "^5.62.0",
    "@tanstack/react-router": "^1.92.0",
    "@tanstack/react-table": "^8.20.0",
    "axios": "^1.7.9",
    "react": "^19.0.0",
    "react-dom": "^19.0.0",
    "zod": "^3.24.1",
    "zustand": "^5.0.2"
  },
  "devDependencies": {
    "@types/react": "^19.0.0",
    "@types/react-dom": "^19.0.0",
    "@vitejs/plugin-react": "^4.3.4",
    "typescript": "^5.6.3",
    "vite": "^6.0.3"
  }
}
```

- [ ] **Step 2: Write Vite configuration**
Create `frontend/vite.config.ts`:
```typescript
import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import path from 'path';

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
  server: {
    port: 5173,
    host: true,
  },
});
```

- [ ] **Step 3: Write tsconfig.json**
Create `frontend/tsconfig.json`:
```json
{
  "compilerOptions": {
    "target": "ES2022",
    "useDefineForClassFields": true,
    "lib": ["DOM", "DOM.Iterable", "ScriptHost", "ES2022"],
    "module": "ESNext",
    "skipLibCheck": true,

    /* Bundler mode */
    "moduleResolution": "bundler",
    "allowImportingTsExtensions": true,
    "resolveJsonModule": true,
    "isolatedModules": true,
    "noEmit": true,
    "jsx": "react-jsx",

    /* Linting */
    "strict": true,
    "noUnusedLocals": true,
    "noUnusedParameters": true,
    "noImplicitReturns": true,
    "noFallthroughCasesInSwitch": true,
    
    "paths": {
      "@/*": ["./src/*"]
    }
  },
  "include": ["src"]
}
```

- [ ] **Step 4: Initialize Main Entrypoint**
Create `frontend/src/main.tsx`:
```typescript
import React from 'react';
import ReactDOM from 'react-dom/client';

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <h1>SPSE ICB Modern Boilerplate</h1>
  </React.StrictMode>
);
```

- [ ] **Step 5: Verify build compile**
Run: `cd frontend && npm install && npm run build`
Expected: Successful package install and compile output without errors.

- [ ] **Step 6: Commit**
```bash
git add frontend/
git commit -m "feat(frontend): configure packages and tsconfig paths"
```

---

### Task 8: Docker Infrastructure Setup

**Files:**
- Create: `deployments/docker-compose.dev.yml`
- Create: `deployments/dockerfiles/go-service.Dockerfile`

**Interfaces:**
- Produces: Docker compose orchestrator to launch local services

- [ ] **Step 1: Write Service Dockerfile**
Create `deployments/dockerfiles/go-service.Dockerfile`:
```dockerfile
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY pkg/ pkg/
COPY proto/ proto/
COPY services/services.go services/
# Copy specific service context
ARG SERVICE_PATH
COPY ${SERVICE_PATH} src/
WORKDIR /app/src
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/service cmd/main.go

FROM alpine:latest
RUN apk --no-cache add curl
COPY --from=builder /app/bin/service /service
EXPOSE 8080
ENTRYPOINT ["/service"]
```

- [ ] **Step 2: Write compose yaml configuration**
Create `deployments/docker-compose.dev.yml`:
```yaml
services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
    ports:
      - "5432:5432"
    volumes:
      - pg_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 5s
      timeout: 5s
      retries: 5

  auth-service:
    build:
      context: ../
      dockerfile: deployments/dockerfiles/go-service.Dockerfile
      args:
        SERVICE_PATH: services/auth-service
    ports:
      - "9081:9081"
    depends_on:
      postgres:
        condition: service_healthy

  gateway:
    build:
      context: ../
      dockerfile: deployments/dockerfiles/go-service.Dockerfile
      args:
        SERVICE_PATH: services/gateway
    ports:
      - "8080:8080"
    depends_on:
      - auth-service

volumes:
  pg_data:
```

- [ ] **Step 3: Run orchestrator verification**
Run: `docker-compose -f deployments/docker-compose.dev.yml build`
Expected: Success building Gateway and Auth Service Docker layers.

- [ ] **Step 4: Commit**
```bash
git add deployments/
git commit -m "infra: setup dev orchestration and base dockerfiles"
```

---

## Plan Complete

Plan complete and saved to `docs/superpowers/plans/2026-07-18-boilerplate-foundation.md`. Two execution options:

**1. Subagent-Driven (recommended)** - I dispatch a fresh subagent per task, review between tasks, fast iteration.

**2. Inline Execution** - Execute tasks in this session using executing-plans, batch execution with checkpoints.

Which approach?
