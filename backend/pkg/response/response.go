package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// SuccessResponse represents a successful API response.
type SuccessResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
}

// ErrorDetail holds the error code and message.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ErrorResponse represents a failed API response.
type ErrorResponse struct {
	Success bool        `json:"success"`
	Error   ErrorDetail `json:"error"`
}

// Success sends a standardized success JSON response with HTTP 200.
func Success(c *gin.Context, data interface{}, message string) {
	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Data:    data,
		Message: message,
	})
}

// Error sends a standardized error JSON response with the given HTTP status code.
func Error(c *gin.Context, httpCode int, errCode string, message string) {
	c.JSON(httpCode, ErrorResponse{
		Success: false,
		Error: ErrorDetail{
			Code:    errCode,
			Message: message,
		},
	})
}
