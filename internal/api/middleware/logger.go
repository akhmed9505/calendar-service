// Package middleware provides HTTP middleware components for the calendar service.
package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Config defines the configuration settings for the structured logger.
type Config struct {
	Level string `yaml:"level"`
}

// Logger is a wrapper around the zap.Logger to provide application-specific logging.
type Logger struct {
	*zap.Logger
}

// New initializes and returns a new Logger instance based on the provided configuration.
func New(cfg Config) (*Logger, error) {
	var zapCfg zap.Config

	// Configure logger based on the environment level.
	if cfg.Level == "debug" {
		zapCfg = zap.NewDevelopmentConfig()
		zapCfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	} else {
		zapCfg = zap.NewProductionConfig()
	}

	zapCfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	// Parse and set the atomic logging level.
	level := zap.NewAtomicLevel()
	if err := level.UnmarshalText([]byte(cfg.Level)); err != nil {
		level = zap.NewAtomicLevelAt(zap.InfoLevel)
	}
	zapCfg.Level = level

	// Build the zap logger with caller information.
	zapLogger, err := zapCfg.Build(zap.AddCaller())
	if err != nil {
		return nil, err
	}

	return &Logger{zapLogger}, nil
}

// Sync flushes any buffered log entries to the underlying output.
func (l *Logger) Sync() error {
	return l.Logger.Sync()
}

// LoggerMiddleware returns a middleware that logs incoming HTTP request details.
func LoggerMiddleware(logger *Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		// Log request metadata after the handler has executed.
		sugar := logger.Sugar()
		sugar.Infow("http request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration", time.Since(start),
		)
	}
}
