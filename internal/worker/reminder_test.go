package worker

import (
	"testing"
	"time"

	"github.com/akhmed9505/calendar-service/internal/api/middleware"
	"github.com/akhmed9505/calendar-service/internal/domain"
	"github.com/akhmed9505/calendar-service/internal/repository/event"
	eventSvc "github.com/akhmed9505/calendar-service/internal/service/event"
	"github.com/stretchr/testify/assert"
)

// TestReminder_CheckReminders verifies that the worker identifies due reminders,
// triggers the notification logic, and cleans up the reminder state afterward.
func TestReminder_CheckReminders(t *testing.T) {
	// Setup dependencies
	repo := event.New()
	logger, _ := middleware.New(middleware.Config{Level: "info"})
	svc := eventSvc.New(repo)

	uID := "test-user-123"

	// 1. Create an event with a reminder in the past (expected to be triggered).
	pastReminder := time.Now().Add(-10 * time.Minute)
	eventWithReminder := domain.NewEventWithReminder(
		uID,
		time.Now().Add(time.Hour),
		"Past Event",
		pastReminder,
	)
	_ = repo.CreateEvent(eventWithReminder)

	// 2. Create an event with a reminder in the future (expected to be ignored).
	futureReminder := time.Now().Add(time.Hour)
	eventFuture := domain.NewEventWithReminder(
		uID,
		time.Now().Add(2*time.Hour),
		"Future Event",
		futureReminder,
	)
	_ = repo.CreateEvent(eventFuture)

	// Initialize the worker.
	r := NewReminder(svc, 10*time.Millisecond, logger)

	t.Run("should process past reminders and remove them", func(t *testing.T) {
		// Execute the check manually to verify logic without waiting for the ticker.
		r.checkReminders()

		// Retrieve all remaining active reminders from the repository.
		reminders := repo.GetAllEventsWithReminders()

		// Verify that only the future event still has an active reminder.
		assert.Len(t, reminders, 1)
		assert.Equal(t, "Future Event", reminders[0].Title)
	})
}

// TestReminder_Lifecycle ensures the worker manages its background goroutine
// correctly through the Start and Stop lifecycle methods.
func TestReminder_Lifecycle(t *testing.T) {
	repo := event.New()
	logger, _ := middleware.New(middleware.Config{Level: "info"})
	svc := eventSvc.New(repo)

	r := NewReminder(svc, 10*time.Millisecond, logger)

	t.Run("Start and Stop", func(t *testing.T) {
		r.Start()

		// Allow the worker to run briefly to ensure the goroutine is active.
		time.Sleep(20 * time.Millisecond)

		done := make(chan bool)
		go func() {
			r.Stop()
			done <- true
		}()

		select {
		case <-done:
			// Success: worker stopped gracefully within the expected timeframe.
		case <-time.After(1 * time.Second):
			// Failure: worker failed to respond to the stop signal (possible deadlock).
			t.Fatal("worker stop timed out")
		}
	})
}
