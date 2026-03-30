// Package middleware provides HTTP middleware components for the calendar service.
package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Timeout returns a middleware that limits the maximum duration for processing a request.
// If the duration is exceeded, it returns a 503 Service Unavailable error.
func Timeout(timeout time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Create a new context with the specified timeout.
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()

		// Update the request with the new timed-out context.
		c.Request = c.Request.WithContext(ctx)

		done := make(chan struct{})

		// Process the request in a separate goroutine to allow for timeout interruption.
		go func() {
			c.Next()
			close(done)
		}()

		select {
		case <-ctx.Done():
			// Return an error if the context is canceled or the deadline is exceeded.
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"error": "request timeout",
			})
		case <-done:
			// Request completed within the allowed time.
		}
	}
}
