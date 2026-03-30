// Package event implements the data persistence layer for calendar events.
package event

import (
	"errors"
	"sync"
	"time"

	"github.com/akhmed9505/calendar-service/internal/domain"
)

// ErrEventNotFound is returned when a requested event is not present in the storage.
var ErrEventNotFound = errors.New("event not found")

// Repository provides a thread-safe in-memory storage for active and archived calendar events.
type Repository struct {
	mu       sync.RWMutex
	events   map[string]map[string]domain.Event
	archived map[string]map[string]domain.Event
}

// New initializes and returns a new Repository instance with empty data structures.
func New() *Repository {
	return &Repository{
		events:   make(map[string]map[string]domain.Event),
		archived: make(map[string]map[string]domain.Event),
	}
}

// CreateEvent persists a new event associated with a specific user.
func (s *Repository) CreateEvent(e domain.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	userID := e.UserID
	eventID := e.ID

	if s.events[userID] == nil {
		s.events[userID] = make(map[string]domain.Event)
	}

	s.events[userID][eventID] = e

	return nil
}

// UpdateEvent modifies the details of an existing event and updates its modification timestamp.
func (s *Repository) UpdateEvent(userID, eventID, newTitle string, newDate time.Time, newReminder *time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	events, ok := s.events[userID]
	if !ok {
		return ErrEventNotFound
	}

	event, ok := events[eventID]
	if !ok {
		return ErrEventNotFound
	}

	event.Title = newTitle
	event.Date = newDate
	event.Reminder = newReminder
	event.UpdatedAt = time.Now()

	events[eventID] = event

	return nil
}

// DeleteEvent permanently removes an event from the repository and cleans up empty user entries.
func (s *Repository) DeleteEvent(userID, eventID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	events, ok := s.events[userID]
	if !ok {
		return ErrEventNotFound
	}

	if _, ok := events[eventID]; !ok {
		return ErrEventNotFound
	}

	delete(events, eventID)

	// Clean up user entry if no events remain.
	if len(events) == 0 {
		delete(s.events, userID)
	}

	return nil
}

// GetEventsForDay retrieves all events for a specific user occurring within a single day.
func (s *Repository) GetEventsForDay(userID string, day time.Time) ([]domain.Event, error) {
	start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
	end := start.AddDate(0, 0, 1)

	return s.eventsForRange(userID, start, end)
}

// GetEventsForWeek retrieves all events for a user within the week (Monday-Sunday) of the given date.
func (s *Repository) GetEventsForWeek(userID string, day time.Time) ([]domain.Event, error) {
	weekday := int(day.Weekday())
	if weekday == 0 {
		weekday = 7 // Adjust Sunday from 0 to 7 to align with Monday as the start of the week.
	}

	start := time.Date(day.Year(), day.Month(), day.Day()-weekday+1, 0, 0, 0, 0, day.Location())
	end := start.AddDate(0, 0, 7)

	return s.eventsForRange(userID, start, end)
}

// GetEventsForMonth retrieves all events for a user within the calendar month of the given date.
func (s *Repository) GetEventsForMonth(userID string, day time.Time) ([]domain.Event, error) {
	start := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, day.Location())
	end := start.AddDate(0, 1, 0)

	return s.eventsForRange(userID, start, end)
}

// eventsForRange is a private helper to filter events within a specific time boundary.
func (s *Repository) eventsForRange(userID string, start, end time.Time) ([]domain.Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	events, ok := s.events[userID]
	if !ok {
		return []domain.Event{}, nil
	}

	result := make([]domain.Event, 0)
	for _, event := range events {
		if !event.Date.Before(start) && event.Date.Before(end) {
			result = append(result, event)
		}
	}

	return result, nil
}

// GetEventsWithReminders retrieves all active events for a specific user that have a reminder configured.
func (s *Repository) GetEventsWithReminders(userID string) []domain.Event {
	s.mu.RLock()
	defer s.mu.RUnlock()

	events, ok := s.events[userID]
	if !ok {
		return []domain.Event{}
	}

	result := make([]domain.Event, 0)
	for _, event := range events {
		if event.Reminder != nil {
			result = append(result, event)
		}
	}

	return result
}

// GetAllEventsWithReminders retrieves all events across the entire repository that have a reminder configured.
func (s *Repository) GetAllEventsWithReminders() []domain.Event {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []domain.Event

	for _, userEvents := range s.events {
		for _, event := range userEvents {
			if event.Reminder != nil {
				result = append(result, event)
			}
		}
	}

	return result
}

// RemoveReminder clears the reminder field for a specific event.
func (s *Repository) RemoveReminder(userID, eventID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	events, ok := s.events[userID]
	if !ok {
		return ErrEventNotFound
	}

	event, ok := events[eventID]
	if !ok {
		return ErrEventNotFound
	}

	event.Reminder = nil
	event.UpdatedAt = time.Now()

	events[eventID] = event

	return nil
}

// ArchiveOldEvents moves events older than the cutoff date from active storage to the archive.
func (s *Repository) ArchiveOldEvents(cutoff time.Time) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	archivedCount := 0

	for userID, userEvents := range s.events {
		for eventID, event := range userEvents {
			if event.Date.Before(cutoff) {
				if s.archived[userID] == nil {
					s.archived[userID] = make(map[string]domain.Event)
				}
				s.archived[userID][eventID] = event
				delete(userEvents, eventID)
				archivedCount++
			}
		}
		if len(userEvents) == 0 {
			delete(s.events, userID)
		}
	}
	return archivedCount
}

// GetArchivedEvents retrieves all events previously moved to the archive for a specific user.
func (s *Repository) GetArchivedEvents(userID string) ([]domain.Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	userArchive, ok := s.archived[userID]
	if !ok {
		return []domain.Event{}, nil
	}

	result := make([]domain.Event, 0, len(userArchive))
	for _, event := range userArchive {
		result = append(result, event)
	}

	return result, nil
}
