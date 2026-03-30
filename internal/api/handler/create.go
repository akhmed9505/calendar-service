// Package handler implements the HTTP handlers for the calendar service API.
package handler

import (
	"github.com/akhmed9505/calendar-service/internal/api/dto"
	"github.com/akhmed9505/calendar-service/internal/api/response"
	"github.com/akhmed9505/calendar-service/internal/domain"
	"github.com/gin-gonic/gin"
)

// CreateEvent handles the HTTP request to create a new calendar event.
func (h *Handler) CreateEvent(c *gin.Context) {
	var req dto.CreateEventRequest

	// Bind and validate the incoming JSON or form request.
	if err := c.ShouldBind(&req); err != nil {
		errorsMap := h.validator.FormatValidationErrors(err)
		response.BadRequest(c, errorsMap)
		return
	}

	// Map DTO to domain entity, handling optional reminder field.
	var e domain.Event
	if req.Reminder != nil {
		e = domain.NewEventWithReminder(req.UserID, req.Date, req.Title, *req.Reminder)
	} else {
		e = domain.NewEvent(req.UserID, req.Date, req.Title)
	}

	// Persist the event using the business logic service.
	if err := h.service.CreateEvent(e); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// Return a successful response with the created event ID.
	response.Created(c, map[string]interface{}{
		"message": "event created",
		"id":      e.ID,
	})
}
