// Package app coordinates the initialization and execution of the entire application.
package app

import (
	"context"
	"time"

	"github.com/akhmed9505/calendar-service/internal/api/handler"
	"github.com/akhmed9505/calendar-service/internal/api/middleware"
	"github.com/akhmed9505/calendar-service/internal/api/router"
	"github.com/akhmed9505/calendar-service/internal/api/server"
	"github.com/akhmed9505/calendar-service/internal/config"
	eventrepo "github.com/akhmed9505/calendar-service/internal/repository/event"
	eventsvc "github.com/akhmed9505/calendar-service/internal/service/event"
	"github.com/akhmed9505/calendar-service/internal/validator"
	"github.com/akhmed9505/calendar-service/internal/worker"
)

// App encapsulates all core components, including the server, logger, and background workers.
type App struct {
	Server   *server.Server
	Logger   *middleware.Logger
	Archiver *worker.Archiver
	Reminder *worker.Reminder
}

// New assembles the application by initializing configurations, dependencies, and services.
func New() (*App, error) {
	// Load application configuration settings.
	cfg := config.Must()

	// Initialize the structured logging component.
	appLogger, err := middleware.New(middleware.Config{Level: cfg.Logger.Level})
	if err != nil {
		return nil, err
	}

	// Initialize the input validation engine.
	v := validator.New()

	// Initialize the data persistence layer.
	eventRepo := eventrepo.New()

	// Initialize the business logic service layer.
	eventService := eventsvc.New(eventRepo)

	// Initialize the API request handlers.
	h := handler.New(eventService, v)

	// Configure the HTTP request router with appropriate middleware.
	r := router.New(h, appLogger, 10*time.Second)

	// Configure the HTTP server with the defined router and address.
	srv := server.New(r, appLogger, ":"+cfg.Server.Port, 10*time.Second)

	// Initialize background workers for automated tasks.
	archiver := worker.NewArchiver(eventService, 30, appLogger)
	reminder := worker.NewReminder(eventService, 1*time.Minute, appLogger)

	return &App{
		Server:   srv,
		Logger:   appLogger,
		Archiver: archiver,
		Reminder: reminder,
	}, nil
}

// Run executes the application's main processes and ensures a graceful shutdown of all components.
func (a *App) Run(ctx context.Context) error {
	a.Logger.Info("starting HTTP server and workers")

	// Launch background processes.
	a.Archiver.Start()
	a.Reminder.Start()

	// Start the HTTP server and block until the context is cancelled.
	err := a.Server.Run(ctx)

	// Ensure background workers are stopped cleanly before exiting.
	a.Archiver.Stop()
	a.Reminder.Stop()

	// Flush any remaining log entries.
	_ = a.Logger.Sync()

	return err
}
