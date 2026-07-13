package rest

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// NewRouter creates and configures a new Gin engine with middleware and routes.
func NewRouter() *gin.Engine {
	r := gin.Default() // includes gin.Logger() and gin.Recovery()

	// CORS placeholder middleware
	r.Use(corsPlaceholder())

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "ok",
			"timestamp": time.Now().Format(time.RFC3339),
		})
	})

	// API v1 group (empty for now)
	_ = r.Group("/api/v1")

	return r
}

// corsPlaceholder is a placeholder CORS middleware.
func corsPlaceholder() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
