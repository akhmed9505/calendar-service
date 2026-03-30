package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

/**
 * TestNewLogger verifies the logger initialization logic,
 * ensuring it handles different log levels and invalid configurations gracefully.
 */
func TestNewLogger(t *testing.T) {
	t.Run("should create logger with info level by default on invalid config", func(t *testing.T) {
		// Providing an invalid log level to trigger the fallback logic
		cfg := Config{Level: "invalid-level"}
		logger, err := New(cfg)

		assert.NoError(t, err)
		assert.NotNil(t, logger)

		// Ensure the logger is functional and doesn't panic
		logger.Info("test info log")
	})

	t.Run("should create development logger for debug level", func(t *testing.T) {
		// Providing 'debug' should trigger development-specific settings
		cfg := Config{Level: "debug"}
		logger, err := New(cfg)

		assert.NoError(t, err)
		assert.NotNil(t, logger)
		logger.Debug("test debug log")
	})
}

/**
 * TestLoggerMiddleware ensures the Gin middleware correctly logs requests
 * without interrupting the request-response lifecycle.
 */
func TestLoggerMiddleware(t *testing.T) {
	// Set Gin to test mode to suppress unnecessary console output during tests
	gin.SetMode(gin.TestMode)

	t.Run("should log request and continue to next handler", func(t *testing.T) {
		// Using a No-op logger to prevent spamming the test output
		zapLogger := zap.NewNop()
		logger := &Logger{zapLogger}

		// Set up a Gin engine instance with our middleware
		r := gin.New()
		r.Use(LoggerMiddleware(logger))

		// Define a simple test route
		r.GET("/test", func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		// Create a response recorder and a mock request
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/test", nil)

		// Serve the request through the Gin engine
		r.ServeHTTP(w, req)

		// Assert that the request was processed successfully (c.Next() worked)
		assert.Equal(t, http.StatusOK, w.Code)
	})
}
