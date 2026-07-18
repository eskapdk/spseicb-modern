# Task 1: Shared Package `pkg/errors` and `pkg/response`

This task guides you through implementing standardized error codes (`pkg/errors`) and uniform JSON response formatting (`pkg/response`) with accompanying tests.

## Prerequisites
- Completed Task 0.
- Current Directory: `D:\spseicb-modern\pkg`

## Step-by-Step Instructions

### 1. Write the Unit Test
Create a test file to verify error formatting works on a Gin context:
* **File:** `D:\spseicb-modern\pkg\response\response_test.go`
* **Content:**
  ```go
  package response_test

  import (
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

### 2. Verify Test Fails
Attempt to run tests to confirm the compilation error (TDD pattern):
* **Command:**
  ```bash
  cd pkg
  go test -v ./response/...
  ```
* **Expected Output:** Compiler error indicating packages `errors` and `response` are undefined.

### 3. Add Dependencies
Install required Go external packages for the shared library:
* **Command:**
  ```bash
  go get github.com/gin-gonic/gin@v1.10.0
  go get github.com/stretchr/testify@v1.9.0
  ```

### 4. Implement Standardized Errors
Create the custom error mappings:
* **File:** `D:\spseicb-modern\pkg\errors\errors.go`
* **Content:**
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

### 5. Implement JSON Response Formatter
Create the formatter logic to translate raw and app errors into client payloads:
* **File:** `D:\spseicb-modern\pkg\response\response.go`
* **Content:**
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

### 6. Verify Tests Pass
Run the tests again:
* **Command:**
  ```bash
  go test -v ./response/...
  ```
* **Expected Output:**
  ```
  === RUN   TestResponse_Error
  --- PASS: TestResponse_Error (0.00s)
  PASS
  ok      github.com/<your-org>/spseicb-modern/pkg/response  0.015s
  ```

### 7. Commit Changes
Save your progress:
* **Commands:**
  ```bash
  git add pkg/errors/errors.go pkg/response/response.go pkg/response/response_test.go pkg/go.mod pkg/go.sum
  git commit -m "feat(pkg): implement standardized errors and JSON response utility"
  ```
