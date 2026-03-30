// Package server implements the HTTP server lifecycle management.
package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/akhmed9505/calendar-service/internal/api/middleware"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Server manages the underlying HTTP server and its lifecycle operations.
type Server struct {
	httpServer *http.Server
	logger     *middleware.Logger
}

// New initializes and returns a new Server instance with configured timeouts and routing.
func New(router *gin.Engine, logger *middleware.Logger, addr string, timeout time.Duration) *Server {
	srv := &http.Server{
		Addr:           addr,
		Handler:        router,
		ReadTimeout:    timeout,
		WriteTimeout:   timeout,
		IdleTimeout:    2 * timeout,
		MaxHeaderBytes: 1 << 20, // 1 MB
	}

	return &Server{
		httpServer: srv,
		logger:     logger,
	}
}

// Run starts the HTTP server and handles graceful shutdown upon context cancellation.
func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)

	// Execute ListenAndServe in a separate goroutine to prevent blocking.
	go func() {
		s.logger.Info("starting server", zap.String("addr", s.httpServer.Addr))
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("server crashed: %w", err)
		}
		errCh <- nil
	}()

	select {
	case <-ctx.Done():
		// Initiate graceful shutdown when the parent context is cancelled.
		s.logger.Info("shutdown signal received, stopping server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := s.httpServer.Shutdown(shutdownCtx); err != nil {
			s.logger.Error("server graceful shutdown failed", zap.Error(err))
			if closeErr := s.httpServer.Close(); closeErr != nil {
				s.logger.Error("server forced close failed", zap.Error(closeErr))
			}
			return err
		}
		s.logger.Info("server stopped gracefully")
		return nil

	case err := <-errCh:
		// Return error if the server fails to start or crashes unexpectedly.
		return err
	}
}
