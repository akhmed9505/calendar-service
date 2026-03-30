// Package handler implements the HTTP handlers for the calendar service API.
package handler

import (
	"github.com/akhmed9505/calendar-service/internal/api/dto"
	"github.com/akhmed9505/calendar-service/internal/api/response"
	"github.com/gin-gonic/gin"
)

// DeleteEvent handles the HTTP request to remove an existing calendar event.
func (h *Handler) DeleteEvent(c *gin.Context) {
	var req dto.DeleteEventRequest

	// Bind and validate the incoming request parameters.
	if err := c.ShouldBind(&req); err != nil {
		errorsMap := h.validator.FormatValidationErrors(err)
		response.BadRequest(c, errorsMap)
		return
	}

	// Invoke the service layer to delete the event for the specified user.
	if err := h.service.DeleteEvent(req.UserID, req.EventID); err != nil {
		response.ServiceUnavailable(c, err.Error())
		return
	}

	// Return a successful response confirming the deletion.
	response.OK(c, map[string]interface{}{
		"message":  "event deleted",
		"event_id": req.EventID,
	})
}
