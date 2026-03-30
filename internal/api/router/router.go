// Package router configures the HTTP routes and middleware for the application.
package router

import (
	"time"

	"github.com/akhmed9505/calendar-service/internal/api/handler"
	"github.com/akhmed9505/calendar-service/internal/api/middleware"
	"github.com/gin-gonic/gin"
)

// New initializes a new HTTP router, applies global middleware, and defines API endpoints.
func New(h *handler.Handler, logger *middleware.Logger, timeout time.Duration) *gin.Engine {
	r := gin.New()

	// Register global middleware for panic recovery, request logging, and timeouts.
	r.Use(middleware.Recovery(logger))
	r.Use(middleware.LoggerMiddleware(logger))
	r.Use(middleware.Timeout(timeout))

	// Define API routes for event management and retrieval.
	r.POST("/create_event", h.CreateEvent)
	r.POST("/update_event", h.UpdateEvent)
	r.POST("/delete_event", h.DeleteEvent)

	r.GET("/events_for_day", h.GetEventsForDay)
	r.GET("/events_for_week", h.GetEventsForWeek)
	r.GET("/events_for_month", h.GetEventsForMonth)

	return r
}
