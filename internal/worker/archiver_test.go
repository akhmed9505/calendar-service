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

// TestArchiver_Archive verifies that the archiver correctly calculates the cutoff
// and moves only expired events to the archive storage.
func TestArchiver_Archive(t *testing.T) {
	// Setup dependencies
	repo := event.New()
	logger, _ := middleware.New(middleware.Config{Level: "info"})
	svc := eventSvc.New(repo)

	uID := "archiver-test-user"
	now := time.Now()

	// Configure archiver with a 7-day retention period.
	archiveDays := 7
	archiver := NewArchiver(svc, archiveDays, logger)

	// Create an old event (10 days ago) - expected to be archived.
	oldEvent := domain.NewEvent(uID, now.AddDate(0, 0, -10), "Old Meeting")
	_ = repo.CreateEvent(oldEvent)

	// Create a recent event (2 days ago) - expected to remain active.
	recentEvent := domain.NewEvent(uID, now.AddDate(0, 0, -2), "Recent Meeting")
	_ = repo.CreateEvent(recentEvent)

	t.Run("should archive only events older than archiveDays", func(t *testing.T) {
		// Trigger the archival process manually for testing.
		archiver.archive()

		// Verify active events: the old one should be gone from primary storage.
		activeOld, _ := repo.GetEventsForDay(uID, oldEvent.Date)
		assert.Empty(t, activeOld)

		// The recent event must still be present in primary storage.
		activeRecent, _ := repo.GetEventsForDay(uID, recentEvent.Date)
		assert.Len(t, activeRecent, 1)
		assert.Equal(t, "Recent Meeting", activeRecent[0].Title)

		// Verify the archive: exactly one event should be moved there.
		archived, _ := repo.GetArchivedEvents(uID)
		assert.Len(t, archived, 1)
		assert.Equal(t, "Old Meeting", archived[0].Title)
	})
}

// TestArchiver_Lifecycle ensures the worker can start and stop gracefully without hanging.
func TestArchiver_Lifecycle(t *testing.T) {
	repo := event.New()
	logger, _ := middleware.New(middleware.Config{Level: "info"})
	svc := eventSvc.New(repo)

	archiver := NewArchiver(svc, 7, logger)

	t.Run("Start and Stop", func(t *testing.T) {
		archiver.Start()

		// Allow a brief moment for the goroutine to initialize.
		time.Sleep(20 * time.Millisecond)

		done := make(chan bool)
		go func() {
			archiver.Stop()
			done <- true
		}()

		select {
		case <-done:
			// Cleanup successful.
		case <-time.After(1 * time.Second):
			t.Fatal("archiver stop timed out; possible deadlock or missing context handling")
		}
	})
}
