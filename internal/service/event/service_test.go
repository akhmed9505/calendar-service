package event

import (
	"errors"
	"testing"
	"time"

	"github.com/akhmed9505/calendar-service/internal/domain"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

// TestService_CreateEvent verifies the event creation workflow, including
// validation logic for dates and successful repository persistence.
func TestService_CreateEvent(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockRepository(ctrl)
	svc := New(mockRepo)

	t.Run("successful creation with valid future date", func(t *testing.T) {
		uID := "user-123"
		event := domain.Event{
			UserID: uID,
			Title:  "Technical Sync",
			Date:   time.Now().Add(24 * time.Hour),
		}

		// Expect the repository to be called once with the correct event data.
		mockRepo.EXPECT().
			CreateEvent(event).
			Return(nil).
			Times(1)

		err := svc.CreateEvent(event)
		assert.NoError(t, err)
	})

	t.Run("failure when event date is in the past", func(t *testing.T) {
		uID := "user-123"
		event := domain.Event{
			UserID: uID,
			Title:  "Past Event",
			Date:   time.Now().Add(-1 * time.Hour),
		}

		// Service should catch the invalid date before calling the repository.
		err := svc.CreateEvent(event)

		assert.Error(t, err)
		assert.Equal(t, ErrInvalidEventDate, err)
	})

	t.Run("validation failure when reminder timestamp is in the past", func(t *testing.T) {
		uID := "user-123"
		pastReminder := time.Now().Add(-1 * time.Hour)
		event := domain.Event{
			UserID:   uID,
			Title:    "Invalid Reminder",
			Date:     time.Now().Add(time.Hour),
			Reminder: &pastReminder,
		}

		err := svc.CreateEvent(event)

		assert.Error(t, err)
		assert.Equal(t, "reminder cannot be in the past", err.Error())
	})
}

// TestService_UpdateEvent verifies the update procedure and enforces business validation rules.
func TestService_UpdateEvent(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockRepository(ctrl)
	svc := New(mockRepo)

	uID := "user-123"
	eventID := "evt-001"
	newTitle := "Updated Title"
	newDate := time.Now().Add(48 * time.Hour)

	t.Run("repository error propagation during update", func(t *testing.T) {
		// Verify that errors from the storage layer are correctly returned by the service.
		mockRepo.EXPECT().
			UpdateEvent(uID, eventID, newTitle, newDate, nil).
			Return(errors.New("persistence error")).
			Times(1)

		err := svc.UpdateEvent(uID, eventID, newTitle, newDate, nil)
		assert.Error(t, err)
	})
}

// TestService_GetEventsForDay validates the retrieval logic for events on a specific date.
func TestService_GetEventsForDay(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockRepository(ctrl)
	svc := New(mockRepo)

	uID := "user-123"
	targetDay := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)

	t.Run("successful retrieval of events for day", func(t *testing.T) {
		expectedEvents := []domain.Event{
			{UserID: uID, Title: "Daily Standup", Date: targetDay},
		}

		mockRepo.EXPECT().
			GetEventsForDay(uID, targetDay).
			Return(expectedEvents, nil).
			Times(1)

		events, err := svc.GetEventsForDay(uID, targetDay, false)

		assert.NoError(t, err)
		assert.Len(t, events, 1)
	})
}
