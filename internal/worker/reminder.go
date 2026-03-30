// Package worker implements background processes for automated maintenance tasks.
package worker

import (
	"context"
	"sync"
	"time"

	"github.com/akhmed9505/calendar-service/internal/api/middleware"
	"github.com/akhmed9505/calendar-service/internal/domain"
	"github.com/akhmed9505/calendar-service/internal/service/event"
	"go.uber.org/zap"
)

// Reminder periodically monitors events to trigger notifications based on scheduled reminder times.
type Reminder struct {
	service  *event.Service
	interval time.Duration
	logger   *middleware.Logger

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// NewReminder initializes a new Reminder worker with a specific execution interval and logger.
func NewReminder(s *event.Service, interval time.Duration, logger *middleware.Logger) *Reminder {
	ctx, cancel := context.WithCancel(context.Background())
	return &Reminder{
		service:  s,
		interval: interval,
		logger:   logger,
		ctx:      ctx,
		cancel:   cancel,
	}
}

// Start begins the background monitoring routine.
func (r *Reminder) Start() {
	r.logger.Info("starting reminder worker")
	r.wg.Add(1)
	go r.run()
}

// Stop signals the reminder worker to shut down and waits for all active tasks to finish.
func (r *Reminder) Stop() {
	r.cancel()
	r.wg.Wait()
	r.logger.Info("reminder worker stopped")
}

// run manages the ticker loop for scanning and processing reminders.
func (r *Reminder) run() {
	defer r.wg.Done()
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-r.ctx.Done():
			// Exit the loop upon context cancellation.
			return
		case <-ticker.C:
			// Execute the periodic check for due reminders.
			r.checkReminders()
		}
	}
}

// checkReminders retrieves events with active reminders and processes those that have reached their deadline.
func (r *Reminder) checkReminders() {
	now := time.Now()
	events := r.service.GetAllEventsWithReminders()

	for _, e := range events {
		// Trigger the reminder if the scheduled time has passed.
		if e.Reminder != nil && e.Reminder.Before(now) {
			r.sendReminder(e)
		}
	}
}

// sendReminder logs the reminder event and removes the reminder from the event to prevent duplicate triggers.
func (r *Reminder) sendReminder(e domain.Event) {
	r.logger.Info("reminder triggered",
		zap.String("event_id", e.ID),
		zap.String("user_id", e.UserID),
		zap.String("title", e.Title),
		zap.Time("reminder_time", *e.Reminder),
	)

	// Clean up the reminder state after it has been successfully triggered.
	if err := r.service.RemoveReminder(e.UserID, e.ID); err != nil {
		r.logger.Error("failed to remove reminder", zap.Error(err))
	}
}
