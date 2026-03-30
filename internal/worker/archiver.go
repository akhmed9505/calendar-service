// Package worker implements background processes for automated maintenance tasks.
package worker

import (
	"context"
	"sync"
	"time"

	"github.com/akhmed9505/calendar-service/internal/api/middleware"
	eventservice "github.com/akhmed9505/calendar-service/internal/service/event"
	"go.uber.org/zap"
)

// Archiver periodically identifies and moves expired events to the archive storage.
type Archiver struct {
	service     *eventservice.Service
	archiveDays int
	logger      *middleware.Logger

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// NewArchiver initializes a new Archiver with the specified retention period and logger.
func NewArchiver(s *eventservice.Service, archiveDays int, logger *middleware.Logger) *Archiver {
	ctx, cancel := context.WithCancel(context.Background())

	return &Archiver{
		service:     s,
		archiveDays: archiveDays,
		logger:      logger,
		ctx:         ctx,
		cancel:      cancel,
	}
}

// Start launches the archiver's background routine.
func (a *Archiver) Start() {
	a.logger.Info("starting archiver worker")
	a.wg.Add(1)
	go a.run()
}

// Stop signals the archiver to shut down and waits for the current operation to complete.
func (a *Archiver) Stop() {
	a.cancel()
	a.wg.Wait()
	a.logger.Info("archiver worker stopped")
}

// run executes the archival logic at a fixed hourly interval.
func (a *Archiver) run() {
	defer a.wg.Done()

	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-a.ctx.Done():
			// Exit the loop when the context is cancelled.
			return
		case <-ticker.C:
			// Trigger the archival process.
			a.archive()
		}
	}
}

// archive calculates the cutoff date and requests the service to process old events.
func (a *Archiver) archive() {
	cutoff := time.Now().AddDate(0, 0, -a.archiveDays)
	count := a.service.ArchiveOldEvents(cutoff)
	if count > 0 {
		a.logger.Info("archived old events", zap.Int("count", count))
	}
}
