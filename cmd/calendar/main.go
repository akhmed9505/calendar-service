// Package main is the entry point for the calendar service application.
package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/akhmed9505/calendar-service/internal/app"
)

// main initializes the application and handles its lifecycle.
func main() {
	// Create a context that is canceled on SIGINT or SIGTERM signals.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Initialize the application with all required dependencies.
	a, err := app.New()
	if err != nil {
		log.Fatalf("failed to initialize application: %v", err)
	}

	// Flush all buffered log entries before the application exits.
	defer func() {
		if err := a.Logger.Sync(); err != nil {
			log.Printf("failed to sync logger: %v", err)
		}
	}()

	// Start the application and block until the context is canceled.
	if err := a.Run(ctx); err != nil {
		a.Logger.Sugar().Errorf("application stopped with error: %v", err)
	}

	a.Logger.Info("application gracefully stopped")
}
