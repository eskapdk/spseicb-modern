package response_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	apperrors "github.com/eskapdk/spseicb-modern/pkg/errors"
	"github.com/eskapdk/spseicb-modern/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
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
