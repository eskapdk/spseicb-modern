package logger_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eskapdk/spseicb-modern/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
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
