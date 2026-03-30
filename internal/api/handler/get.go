// Package handler implements the HTTP handlers for the calendar service API.
package handler

import (
	"github.com/akhmed9505/calendar-service/internal/api/dto"
	"github.com/akhmed9505/calendar-service/internal/api/response"
	"github.com/gin-gonic/gin"
)

// GetEventsForDay handles the HTTP request to retrieve all events for a specific user on a given day.
func (h *Handler) GetEventsForDay(c *gin.Context) {
	var req dto.GetEventsRequest
	// Bind and validate the request parameters from the query string.
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, h.validator.FormatValidationErrors(err))
		return
	}

	// Fetch events for the specified day via the service layer.
	events, err := h.service.GetEventsForDay(req.UserID, req.Date, req.IncludeArchived)
	if err != nil {
		response.ServiceUnavailable(c, err.Error())
		return
	}

	response.OK(c, events)
}

// GetEventsForWeek handles the HTTP request to retrieve all events for a specific user within a given week.
func (h *Handler) GetEventsForWeek(c *gin.Context) {
	var req dto.GetEventsRequest
	// Bind and validate the request parameters from the query string.
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, h.validator.FormatValidationErrors(err))
		return
	}

	// Fetch events for the specified week via the service layer.
	events, err := h.service.GetEventsForWeek(req.UserID, req.Date, req.IncludeArchived)
	if err != nil {
		response.ServiceUnavailable(c, err.Error())
		return
	}

	response.OK(c, events)
}

// GetEventsForMonth handles the HTTP request to retrieve all events for a specific user within a given month.
func (h *Handler) GetEventsForMonth(c *gin.Context) {
	var req dto.GetEventsRequest
	// Bind and validate the request parameters from the query string.
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, h.validator.FormatValidationErrors(err))
		return
	}

	// Fetch events for the specified month via the service layer.
	events, err := h.service.GetEventsForMonth(req.UserID, req.Date, req.IncludeArchived)
	if err != nil {
		response.ServiceUnavailable(c, err.Error())
		return
	}

	response.OK(c, events)
}
