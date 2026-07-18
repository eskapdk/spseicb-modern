package response

import (
	"errors"
	"net/http"

	apperrors "github.com/eskapdk/spseicb-modern/pkg/errors"
	"github.com/gin-gonic/gin"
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
