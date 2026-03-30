// Package handler implements the HTTP handlers for the calendar service API.
package handler

import (
	"github.com/akhmed9505/calendar-service/internal/api/dto"
	"github.com/akhmed9505/calendar-service/internal/api/response"
	"github.com/gin-gonic/gin"
)

// UpdateEvent handles the HTTP request to modify an existing calendar event.
func (h *Handler) UpdateEvent(c *gin.Context) {
	var req dto.UpdateEventRequest

	// Bind and validate the incoming request body against the DTO.
	if err := c.ShouldBind(&req); err != nil {
		errorsMap := h.validator.FormatValidationErrors(err)
		response.BadRequest(c, errorsMap)
		return
	}

	// Invoke the service layer to apply updates to the specified event.
	if err := h.service.UpdateEvent(req.UserID, req.EventID, req.Title, req.Date, req.Reminder); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// Return a successful response indicating the event was updated.
	response.OK(c, map[string]interface{}{
		"message":  "event updated",
		"event_id": req.EventID,
	})
}
