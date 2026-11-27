package Middlewares

import (
	"boilerplate-go/Config"

	"fmt"
	ginmiddleware "github.com/ahmadsaubani/go-logging-lib/middleware"
	"github.com/gin-gonic/gin"

	"github.com/ahmadsaubani/go-logging-lib"
)

// Middleware returns the main middleware that injects request metadata
func Middleware() gin.HandlerFunc {
	return ginmiddleware.GinMiddleware(Config.AppLogger)
}

// GinLogger returns the access logger middleware
func GinLogger() gin.HandlerFunc {
	return ginmiddleware.GinLogger(Config.AppLogger)
}

// HTTPErrorLogger returns the HTTP error logger middleware
func HTTPErrorLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		status := c.Writer.Status()

		if status >= 400 {
			err := fmt.Errorf("HTTP Error (status: %d)", status)

			logging.SetLoggedError(c, err)
		}
	}
}

// RecoveryWithLogger returns the panic recovery middleware with logging
func RecoveryWithLogger() gin.HandlerFunc {
	return ginmiddleware.GinRecovery(Config.AppLogger)
}
