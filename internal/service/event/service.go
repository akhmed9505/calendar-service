// Package event implements the business logic for managing calendar events.
package event

import (
	"errors"
	"time"

	"github.com/akhmed9505/calendar-service/internal/domain"
)

var (
	// ErrInvalidEventDate is returned when an event date is set in the past.
	ErrInvalidEventDate = errors.New("event date cannot be in the past")
	// ErrInvalidReminder is returned when a reminder is scheduled after the event or in the past.
	ErrInvalidReminder = errors.New("reminder cannot be before event date")
)

// Service coordinates event operations and enforces business rules.
type Service struct {
	repo Repository
}

// New initializes and returns a new Service instance with the provided repository.
func New(r Repository) *Service {
	return &Service{repo: r}
}

// CreateEvent validates and persists a new calendar event.
func (s *Service) CreateEvent(e domain.Event) error {
	now := time.Now()
	// Ensure the event is scheduled for a future time.
	if e.Date.Before(now) {
		return ErrInvalidEventDate
	}

	// Validate reminder constraints if one is provided.
	if e.Reminder != nil {
		if e.Reminder.After(e.Date) {
			return errors.New("reminder cannot be after event date")
		}
		if e.Reminder.Before(now) {
			return errors.New("reminder cannot be in the past")
		}
	}

	return s.repo.CreateEvent(e)
}

// UpdateEvent modifies an existing event after validating the new parameters.
func (s *Service) UpdateEvent(userID, eventID, newTitle string, newDate time.Time, newReminder *time.Time) error {
	now := time.Now()
	// Ensure the new date is not in the past.
	if newDate.Before(now) {
		return ErrInvalidEventDate
	}

	// Validate the updated reminder constraints.
	if newReminder != nil {
		if newReminder.After(newDate) {
			return errors.New("reminder cannot be after event date")
		}
		if newReminder.Before(now) {
			return errors.New("reminder cannot be in the past")
		}
	}

	return s.repo.UpdateEvent(userID, eventID, newTitle, newDate, newReminder)
}

// DeleteEvent removes an event from the underlying repository.
func (s *Service) DeleteEvent(userID, eventID string) error {
	return s.repo.DeleteEvent(userID, eventID)
}

// GetEventsForDay retrieves events for a specific day, optionally including those from the archive.
func (s *Service) GetEventsForDay(userID string, day time.Time, includeArchived bool) ([]domain.Event, error) {
	events, err := s.repo.GetEventsForDay(userID, day)
	if err != nil {
		return nil, err
	}

	if includeArchived {
		archived, _ := s.repo.GetArchivedEvents(userID)
		// Filter archived events that match the requested date.
		for _, e := range archived {
			if e.Date.Format("2006-01-02") == day.Format("2006-01-02") {
				events = append(events, e)
			}
		}
	}

	return events, nil
}

// GetEventsForWeek retrieves events within a weekly range, optionally including archived items.
func (s *Service) GetEventsForWeek(userID string, day time.Time, includeArchived bool) ([]domain.Event, error) {
	events, err := s.repo.GetEventsForWeek(userID, day)
	if err != nil {
		return nil, err
	}

	if includeArchived {
		weekday := int(day.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		start := time.Date(day.Year(), day.Month(), day.Day()-weekday+1, 0, 0, 0, 0, day.Location())
		end := start.AddDate(0, 0, 7)

		archived, _ := s.repo.GetArchivedEvents(userID)
		// Filter archived events that fall within the specified week.
		for _, e := range archived {
			if !e.Date.Before(start) && e.Date.Before(end) {
				events = append(events, e)
			}
		}
	}

	return events, nil
}

// GetEventsForMonth retrieves events within a monthly range, optionally including archived items.
func (s *Service) GetEventsForMonth(userID string, day time.Time, includeArchived bool) ([]domain.Event, error) {
	events, err := s.repo.GetEventsForMonth(userID, day)
	if err != nil {
		return nil, err
	}

	if includeArchived {
		start := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, day.Location())
		end := start.AddDate(0, 1, 0)

		archived, _ := s.repo.GetArchivedEvents(userID)
		// Filter archived events that fall within the specified calendar month.
		for _, e := range archived {
			if !e.Date.Before(start) && e.Date.Before(end) {
				events = append(events, e)
			}
		}
	}

	return events, nil
}

// GetEventsWithReminders returns all active events for a user that have reminders set.
func (s *Service) GetEventsWithReminders(userID string) []domain.Event {
	return s.repo.GetEventsWithReminders(userID)
}

// GetAllEventsWithReminders returns all events with reminders across all users.
func (s *Service) GetAllEventsWithReminders() []domain.Event {
	return s.repo.GetAllEventsWithReminders()
}

// RemoveReminder clears the reminder from a specific event.
func (s *Service) RemoveReminder(userID, eventID string) error {
	return s.repo.RemoveReminder(userID, eventID)
}

// ArchiveOldEvents triggers the archiving process for events older than the cutoff.
func (s *Service) ArchiveOldEvents(cutoff time.Time) int {
	return s.repo.ArchiveOldEvents(cutoff)
}

// GetArchivedEvents retrieves all events that have been moved to the archive for a user.
func (s *Service) GetArchivedEvents(userID string) ([]domain.Event, error) {
	return s.repo.GetArchivedEvents(userID)
}
