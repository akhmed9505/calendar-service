// Package handler implements the HTTP handlers for the calendar service API.
//
//go:generate mockgen -source=interfaces.go -destination=mocks.go -package=handler
package handler

import (
	"time"

	"github.com/akhmed9505/calendar-service/internal/domain"
)

// Service defines the business logic operations required by the API handlers.
type Service interface {
	CreateEvent(domain.Event) error
	UpdateEvent(userID, eventID, newTitle string, newDate time.Time, newReminder *time.Time) error
	DeleteEvent(userID, eventID string) error
	GetEventsForDay(userID string, day time.Time, includeArchived bool) ([]domain.Event, error)
	GetEventsForWeek(userID string, day time.Time, includeArchived bool) ([]domain.Event, error)
	GetEventsForMonth(userID string, day time.Time, includeArchived bool) ([]domain.Event, error)
	GetEventsWithReminders(userID string) []domain.Event
	RemoveReminder(userID, eventID string) error
}

// Validator defines the interface for validating request data and formatting errors.
type Validator interface {
	Validate(i interface{}) error
	FormatValidationErrors(err error) map[string]string
}
