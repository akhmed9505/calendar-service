// Package domain defines the core business entities for the calendar service.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// Event represents a calendar entry with associated metadata and optional notification settings.
type Event struct {
	ID        string     `json:"id"`
	UserID    string     `json:"user_id"`
	Date      time.Time  `json:"date"`
	Title     string     `json:"title"`
	Reminder  *time.Time `json:"reminder"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// NewEvent initializes and returns a new Event instance without a scheduled reminder.
func NewEvent(userID string, date time.Time, title string) Event {
	return Event{
		ID:        uuid.NewString(),
		UserID:    userID,
		Date:      date,
		Title:     title,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// NewEventWithReminder initializes and returns a new Event instance with a specific reminder timestamp.
func NewEventWithReminder(userID string, date time.Time, title string, reminder time.Time) Event {
	return Event{
		ID:        uuid.NewString(),
		UserID:    userID,
		Date:      date,
		Title:     title,
		Reminder:  &reminder,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}
