// Package dto provides Data Transfer Objects for API requests and responses.
package dto

import "time"

// CreateEventRequest represents the schema for creating a new calendar event.
type CreateEventRequest struct {
	UserID   string     `json:"user_id" form:"user_id" binding:"required"`
	Date     time.Time  `json:"date" form:"date" time_format:"2006-01-02T15:04:05" binding:"required"`
	Title    string     `json:"title" form:"title" binding:"required"`
	Reminder *time.Time `json:"reminder,omitempty" form:"reminder" time_format:"2006-01-02T15:04:05"`
}

// UpdateEventRequest represents the schema for updating an existing calendar event.
type UpdateEventRequest struct {
	UserID   string     `json:"user_id" form:"user_id" binding:"required"`
	EventID  string     `json:"event_id" form:"event_id" binding:"required"`
	Title    string     `json:"title" form:"title" binding:"required"`
	Date     time.Time  `json:"date" form:"date" time_format:"2006-01-02T15:04:05" binding:"required"`
	Reminder *time.Time `json:"reminder,omitempty" form:"reminder" time_format:"2006-01-02T15:04:05"`
}

// DeleteEventRequest represents the schema for removing a specific calendar event.
type DeleteEventRequest struct {
	UserID  string `json:"user_id" form:"user_id" binding:"required"`
	EventID string `json:"event_id" form:"event_id" binding:"required"`
}

// GetEventsRequest represents the schema for retrieving events filtered by user and date.
type GetEventsRequest struct {
	UserID          string    `json:"user_id" form:"user_id" binding:"required"`
	Date            time.Time `json:"date" form:"date" time_format:"2006-01-02" binding:"required"`
	IncludeArchived bool      `form:"include_archived"`
}
