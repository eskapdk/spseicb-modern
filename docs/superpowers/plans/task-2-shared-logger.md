# Task 2: Shared Package `pkg/logger` (Zap with Request ID)

This task guides you through implementing structured Logging using Zap, configured as Gin middleware to capture correlation IDs.

## Prerequisites
- Completed Task 1.
- Current Directory: `D:\spseicb-modern\pkg`

## Step-by-Step Instructions

### 1. Write the Unit Test
Create a test to check if logger middleware intercepts and processes Gin requests with correlation tracing headers:
* **File:** `D:\spseicb-modern\pkg\logger\logger_test.go`
* **Content:**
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

### 2. Verify Test Fails
Confirm the test fails to compile (TDD verification):
* **Command:**
  ```bash
  go test -v ./logger/...
  ```
* **Expected Output:** Compiler error indicating package `logger` is undefined.

### 3. Add Dependencies
Install Uber Zap logger package:
* **Command:**
  ```bash
  go get go.uber.org/zap@v1.28.0
  ```

### 4. Implement Structured Logger Middleware
Write the logging utilities and standard structured logs extractor:
* **File:** `D:\spseicb-modern\pkg\logger\logger.go`
* **Content:**
  ```go
  package logger

  import (
  	"time"
  	"github.com/gin-gonic/gin"
  	"go.uber.org/zap"
  	"go.uber.org/zap/zapcore"
  )

  // New instantiates a production-ready structured logger context.
  func New(levelStr string) *zap.Logger {
  	config := zap.NewProductionConfig()
  	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
  	log, _ := config.Build()
  	return log
  }

  // GinMiddleware intercepts requests to log method, path, HTTP status, and Request ID.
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

### 5. Verify Tests Pass
Run tests:
* **Command:**
  ```bash
  go test -v ./logger/...
  ```
* **Expected Output:**
  ```
  === RUN   TestLogger_Middleware
  {"level":"info","ts":"...","caller":"logger/logger.go:30","msg":"Request handled","request_id":"test-uuid-1234","method":"GET","path":"/ping","query":"","status":200,"latency":0}
  --- PASS: TestLogger_Middleware (0.00s)
  PASS
  ok      github.com/<your-org>/spseicb-modern/pkg/logger    0.012s
  ```

### 6. Commit Changes
Save your progress:
* **Commands:**
  ```bash
  git add pkg/logger/logger.go pkg/logger/logger_test.go pkg/go.mod pkg/go.sum
  git commit -m "feat(pkg): add structured logging middleware via zap"
  ```
