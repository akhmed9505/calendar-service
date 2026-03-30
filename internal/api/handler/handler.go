// Package handler implements the HTTP handlers for the calendar service API.
package handler

// Handler manages HTTP request processing by delegating to service and validator layers.
type Handler struct {
	service   Service
	validator Validator
}

// New initializes and returns a new Handler instance with the provided dependencies.
func New(s Service, v Validator) *Handler {
	return &Handler{
		service:   s,
		validator: v,
	}
}
