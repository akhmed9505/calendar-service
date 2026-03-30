// Package event implements the business logic for managing calendar events.
//
//go:generate mockgen -source=interfaces.go -destination=mocks.go -package=event
package event

import (
	"time"

	"github.com/akhmed9505/calendar-service/internal/domain"
)

// Repository defines the storage contract for persisting and retrieving calendar events.
type Repository interface {
	CreateEvent(e domain.Event) error
	UpdateEvent(userID, eventID, newTitle string, newDate time.Time, newReminder *time.Time) error
	DeleteEvent(userID, eventID string) error
	GetEventsForDay(userID string, day time.Time) ([]domain.Event, error)
	GetEventsForWeek(userID string, day time.Time) ([]domain.Event, error)
	GetEventsForMonth(userID string, day time.Time) ([]domain.Event, error)
	GetEventsWithReminders(userID string) []domain.Event
	GetAllEventsWithReminders() []domain.Event
	RemoveReminder(userID, eventID string) error
	ArchiveOldEvents(cutoff time.Time) int
	GetArchivedEvents(userID string) ([]domain.Event, error)
}
