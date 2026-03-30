package event

import (
	"testing"
	"time"

	"github.com/akhmed9505/calendar-service/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// TestRepository_CRUD verifies the basic Create, Read, Update, and Delete operations
// within the in-memory storage, ensuring data consistency and cleanup.
func TestRepository_CRUD(t *testing.T) {
	repo := New()
	uID := "user-1"
	event := domain.NewEvent(uID, time.Now().Add(time.Hour), "Meeting")

	t.Run("Create and Retrieve", func(t *testing.T) {
		// Persist a new event and verify it can be retrieved by date.
		err := repo.CreateEvent(event)
		assert.NoError(t, err)

		events, err := repo.GetEventsForDay(uID, event.Date)
		assert.NoError(t, err)
		assert.Len(t, events, 1)
		assert.Equal(t, "Meeting", events[0].Title)
	})

	t.Run("Update Event", func(t *testing.T) {
		// Modify event details and verify that changes are reflected in storage.
		newTime := time.Now().Add(2 * time.Hour)
		err := repo.UpdateEvent(uID, event.ID, "New Title", newTime, nil)
		assert.NoError(t, err)

		events, _ := repo.GetEventsForDay(uID, newTime)
		assert.Equal(t, "New Title", events[0].Title)
		assert.NotNil(t, events[0].UpdatedAt)
	})

	t.Run("Delete Event", func(t *testing.T) {
		// Remove an event and ensure the storage is cleared, including empty user maps.
		err := repo.DeleteEvent(uID, event.ID)
		assert.NoError(t, err)

		events, _ := repo.GetEventsForDay(uID, time.Now())
		assert.Empty(t, events)

		// Verify that the internal user entry is completely removed from the map.
		repo.mu.RLock()
		_, exists := repo.events[uID]
		repo.mu.RUnlock()
		assert.False(t, exists)
	})
}

// TestRepository_Filtering ensures that range-based queries (weekly and monthly)
// accurately filter events based on the specified time boundaries.
func TestRepository_Filtering(t *testing.T) {
	repo := New()
	uID := "user-filter"

	// Set a fixed base date for predictable testing (Wednesday, Dec 10, 2025).
	baseDate := time.Date(2025, 12, 10, 10, 0, 0, 0, time.UTC)

	e1 := domain.NewEvent(uID, baseDate, "Today")
	e2 := domain.NewEvent(uID, baseDate.AddDate(0, 0, 2), "Friday")
	e3 := domain.NewEvent(uID, baseDate.AddDate(0, 0, 7), "Next Week")

	_ = repo.CreateEvent(e1)
	_ = repo.CreateEvent(e2)
	_ = repo.CreateEvent(e3)

	t.Run("GetEventsForWeek", func(t *testing.T) {
		// Should retrieve events for the current week only (e1 and e2).
		events, err := repo.GetEventsForWeek(uID, baseDate)
		assert.NoError(t, err)
		assert.Len(t, events, 2)
	})

	t.Run("GetEventsForMonth", func(t *testing.T) {
		// Should retrieve all events falling within the same calendar month.
		events, err := repo.GetEventsForMonth(uID, baseDate)
		assert.NoError(t, err)
		assert.Len(t, events, 3)
	})
}

// TestRepository_Archive validates the logic for moving expired events to the archive
// and verifies accessibility from the archived storage.
func TestRepository_Archive(t *testing.T) {
	repo := New()
	uID := uuid.New().String()
	now := time.Now()

	oldEvent := domain.NewEvent(uID, now.Add(-24*time.Hour), "Old")
	newEvent := domain.NewEvent(uID, now.Add(24*time.Hour), "New")

	_ = repo.CreateEvent(oldEvent)
	_ = repo.CreateEvent(newEvent)

	t.Run("Archive Execution", func(t *testing.T) {
		// Using 'now' as the cutoff, events from the past should be moved to archive.
		count := repo.ArchiveOldEvents(now)
		assert.Equal(t, 1, count)

		// Verify only the future event remains in active storage.
		active, _ := repo.GetEventsForDay(uID, now.Add(24*time.Hour))
		assert.Len(t, active, 1)
		assert.Equal(t, "New", active[0].Title)

		// Verify the old event is correctly stored in the archive.
		archived, err := repo.GetArchivedEvents(uID)
		assert.NoError(t, err)
		assert.Len(t, archived, 1)
		assert.Equal(t, "Old", archived[0].Title)
	})
}
