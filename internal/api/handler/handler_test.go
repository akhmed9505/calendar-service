package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/akhmed9505/calendar-service/internal/api/dto"
	"github.com/akhmed9505/calendar-service/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

// setupTest initializes a Gin test context, a response recorder, and mock dependencies.
func setupTest(t *testing.T) (*gin.Context, *httptest.ResponseRecorder, *MockService, *MockValidator, *Handler) {
	t.Helper()

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	ctrl := gomock.NewController(t)
	mockService := NewMockService(ctrl)
	mockValidator := NewMockValidator(ctrl)
	handler := New(mockService, mockValidator)

	return c, w, mockService, mockValidator, handler
}

// TestHandler_CreateEvent tests the creation of events via POST requests.
func TestHandler_CreateEvent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		requestBody    dto.CreateEventRequest
		setupMocks     func(*MockService, *MockValidator)
		expectedStatus int
		expectedError  string
	}{
		{
			name: "success_create_event_without_reminder",
			requestBody: dto.CreateEventRequest{
				UserID: "user-123",
				Date:   time.Date(2026, 3, 29, 10, 0, 0, 0, time.UTC),
				Title:  "Team Meeting",
			},
			setupMocks: func(s *MockService, v *MockValidator) {
				v.EXPECT().FormatValidationErrors(gomock.Any()).Return(nil).Times(0)
				s.EXPECT().CreateEvent(gomock.Any()).Return(nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "success_create_event_with_reminder",
			requestBody: dto.CreateEventRequest{
				UserID:   "user-456",
				Date:     time.Date(2026, 4, 1, 14, 0, 0, 0, time.UTC),
				Title:    "Doctor Appointment",
				Reminder: ptrTime(time.Date(2026, 4, 1, 13, 45, 0, 0, time.UTC)),
			},
			setupMocks: func(s *MockService, v *MockValidator) {
				v.EXPECT().FormatValidationErrors(gomock.Any()).Return(nil).Times(0)
				s.EXPECT().CreateEvent(gomock.Any()).Return(nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "validation_error_missing_required_field",
			requestBody: dto.CreateEventRequest{
				UserID: "",
				Date:   time.Date(2026, 3, 29, 10, 0, 0, 0, time.UTC),
				Title:  "Test",
			},
			setupMocks: func(s *MockService, v *MockValidator) {
				v.EXPECT().FormatValidationErrors(gomock.Any()).Return(map[string]string{
					"user_id": "user_id is required",
				})
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "user_id is required",
		},
		{
			name: "service_error_create_event",
			requestBody: dto.CreateEventRequest{
				UserID: "user-789",
				Date:   time.Date(2026, 3, 29, 10, 0, 0, 0, time.UTC),
				Title:  "Failing Event",
			},
			setupMocks: func(s *MockService, v *MockValidator) {
				v.EXPECT().FormatValidationErrors(gomock.Any()).Return(nil).Times(0)
				s.EXPECT().CreateEvent(gomock.Any()).Return(errors.New("database error"))
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "database error",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c, w, mockService, mockValidator, handler := setupTest(t)

			bodyBytes, err := json.Marshal(tt.requestBody)
			assert.NoError(t, err)
			c.Request = httptest.NewRequest(http.MethodPost, "/events", bytes.NewReader(bodyBytes))
			c.Request.Header.Set("Content-Type", "application/json")

			if tt.setupMocks != nil {
				tt.setupMocks(mockService, mockValidator)
			}

			handler.CreateEvent(c)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus >= 400 && tt.expectedError != "" {
				var resp map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &resp)
				assert.NoError(t, err)
				assert.Contains(t, resp, "error")
			}
		})
	}
}

// TestHandler_GetEventsForDay tests retrieving events for a specific date via GET requests.
func TestHandler_GetEventsForDay(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		queryParams    string
		setupMocks     func(*MockService, *MockValidator)
		expectedStatus int
		expectedCount  int
	}{
		{
			name:        "success_get_events_for_day",
			queryParams: "?user_id=user-123&date=2026-03-29&include_archived=false",
			setupMocks: func(s *MockService, v *MockValidator) {
				v.EXPECT().FormatValidationErrors(gomock.Any()).Return(nil).Times(0)
				s.EXPECT().GetEventsForDay("user-123", gomock.Any(), false).Return([]domain.Event{
					{ID: "evt-1", Title: "Morning Standup"},
					{ID: "evt-2", Title: "Lunch"},
				}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedCount:  2,
		},
		{
			name:        "validation_error_invalid_date",
			queryParams: "?user_id=user-123&date=invalid-date",
			setupMocks: func(s *MockService, v *MockValidator) {
				v.EXPECT().FormatValidationErrors(gomock.Any()).Return(map[string]string{
					"date": "date is invalid (datetime)",
				})
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:        "service_error_fetching_events",
			queryParams: "?user_id=user-123&date=2026-03-29",
			setupMocks: func(s *MockService, v *MockValidator) {
				v.EXPECT().FormatValidationErrors(gomock.Any()).Return(nil).Times(0)
				s.EXPECT().GetEventsForDay("user-123", gomock.Any(), gomock.Any()).Return(nil, errors.New("repository error"))
			},
			expectedStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c, w, mockService, mockValidator, handler := setupTest(t)

			c.Request = httptest.NewRequest(http.MethodGet, "/events/day"+tt.queryParams, nil)

			if tt.setupMocks != nil {
				tt.setupMocks(mockService, mockValidator)
			}

			handler.GetEventsForDay(c)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK && tt.expectedCount > 0 {
				var resp map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &resp)
				assert.NoError(t, err)
				result, ok := resp["result"].([]interface{})
				assert.True(t, ok)
				assert.Len(t, result, tt.expectedCount)
			}
		})
	}
}

// TestHandler_GetEventsForWeek tests retrieving events for a seven-day period.
func TestHandler_GetEventsForWeek(t *testing.T) {
	t.Parallel()

	t.Run("success_get_events_for_week", func(t *testing.T) {
		c, w, mockService, mockValidator, handler := setupTest(t)

		c.Request = httptest.NewRequest(http.MethodGet, "/events/week?user_id=user-1&date=2026-03-29", nil)

		mockValidator.EXPECT().FormatValidationErrors(gomock.Any()).Return(nil).Times(0)
		mockService.EXPECT().GetEventsForWeek("user-1", gomock.Any(), gomock.Any()).Return([]domain.Event{
			{ID: "evt-w1", Title: "Weekly Planning"},
		}, nil)

		handler.GetEventsForWeek(c)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("validation_error", func(t *testing.T) {
		c, w, _, mockValidator, handler := setupTest(t)

		c.Request = httptest.NewRequest(http.MethodGet, "/events/week?user_id=&date=2026-03-29", nil)

		mockValidator.EXPECT().FormatValidationErrors(gomock.Any()).Return(map[string]string{
			"user_id": "user_id is required",
		})

		handler.GetEventsForWeek(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

// TestHandler_GetEventsForMonth tests retrieving events for a full calendar month.
func TestHandler_GetEventsForMonth(t *testing.T) {
	t.Parallel()

	t.Run("success_get_events_for_month", func(t *testing.T) {
		c, w, mockService, mockValidator, handler := setupTest(t)

		c.Request = httptest.NewRequest(http.MethodGet, "/events/month?user_id=user-1&date=2026-03-01", nil)

		mockValidator.EXPECT().FormatValidationErrors(gomock.Any()).Return(nil).Times(0)
		mockService.EXPECT().GetEventsForMonth("user-1", gomock.Any(), gomock.Any()).Return([]domain.Event{}, nil)

		handler.GetEventsForMonth(c)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("service_unavailable", func(t *testing.T) {
		c, w, mockService, mockValidator, handler := setupTest(t)

		c.Request = httptest.NewRequest(http.MethodGet, "/events/month?user_id=user-1&date=2026-03-01", nil)

		mockValidator.EXPECT().FormatValidationErrors(gomock.Any()).Return(nil).Times(0)
		mockService.EXPECT().GetEventsForMonth("user-1", gomock.Any(), gomock.Any()).Return(nil, errors.New("db timeout"))

		handler.GetEventsForMonth(c)

		assert.Equal(t, http.StatusServiceUnavailable, w.Code)
	})
}

// TestHandler_UpdateEvent tests the update functionality for existing events.
func TestHandler_UpdateEvent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		requestBody    dto.UpdateEventRequest
		setupMocks     func(*MockService, *MockValidator)
		expectedStatus int
	}{
		{
			name: "success_update_event",
			requestBody: dto.UpdateEventRequest{
				UserID:  "user-123",
				EventID: "evt-456",
				Title:   "Updated Title",
				Date:    time.Date(2026, 4, 5, 15, 0, 0, 0, time.UTC),
			},
			setupMocks: func(s *MockService, v *MockValidator) {
				v.EXPECT().FormatValidationErrors(gomock.Any()).Return(nil).Times(0)
				s.EXPECT().UpdateEvent("user-123", "evt-456", "Updated Title", gomock.Any(), gomock.Any()).Return(nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "validation_error",
			requestBody: dto.UpdateEventRequest{
				UserID:  "",
				EventID: "evt-456",
				Title:   "Test",
				Date:    time.Date(2026, 4, 5, 15, 0, 0, 0, time.UTC),
			},
			setupMocks: func(s *MockService, v *MockValidator) {
				v.EXPECT().FormatValidationErrors(gomock.Any()).Return(map[string]string{
					"user_id": "user_id is required",
				})
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "service_error",
			requestBody: dto.UpdateEventRequest{
				UserID:  "user-123",
				EventID: "evt-not-found",
				Title:   "Test",
				Date:    time.Date(2026, 4, 5, 15, 0, 0, 0, time.UTC),
			},
			setupMocks: func(s *MockService, v *MockValidator) {
				v.EXPECT().FormatValidationErrors(gomock.Any()).Return(nil).Times(0)
				s.EXPECT().UpdateEvent("user-123", "evt-not-found", "Test", gomock.Any(), gomock.Any()).Return(errors.New("event not found"))
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c, w, mockService, mockValidator, handler := setupTest(t)

			bodyBytes, err := json.Marshal(tt.requestBody)
			assert.NoError(t, err)
			c.Request = httptest.NewRequest(http.MethodPut, "/events", bytes.NewReader(bodyBytes))
			c.Request.Header.Set("Content-Type", "application/json")

			if tt.setupMocks != nil {
				tt.setupMocks(mockService, mockValidator)
			}

			handler.UpdateEvent(c)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

// TestHandler_DeleteEvent tests the deletion of events.
func TestHandler_DeleteEvent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		requestBody    dto.DeleteEventRequest
		setupMocks     func(*MockService, *MockValidator)
		expectedStatus int
	}{
		{
			name: "success_delete_event",
			requestBody: dto.DeleteEventRequest{
				UserID:  "user-123",
				EventID: "evt-789",
			},
			setupMocks: func(s *MockService, v *MockValidator) {
				v.EXPECT().FormatValidationErrors(gomock.Any()).Return(nil).Times(0)
				s.EXPECT().DeleteEvent("user-123", "evt-789").Return(nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "validation_error_missing_event_id",
			requestBody: dto.DeleteEventRequest{
				UserID:  "user-123",
				EventID: "",
			},
			setupMocks: func(s *MockService, v *MockValidator) {
				v.EXPECT().FormatValidationErrors(gomock.Any()).Return(map[string]string{
					"event_id": "event_id is required",
				})
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "service_error_deleting",
			requestBody: dto.DeleteEventRequest{
				UserID:  "user-123",
				EventID: "evt-789",
			},
			setupMocks: func(s *MockService, v *MockValidator) {
				v.EXPECT().FormatValidationErrors(gomock.Any()).Return(nil).Times(0)
				s.EXPECT().DeleteEvent("user-123", "evt-789").Return(errors.New("delete failed"))
			},
			expectedStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c, w, mockService, mockValidator, handler := setupTest(t)

			bodyBytes, err := json.Marshal(tt.requestBody)
			assert.NoError(t, err)
			c.Request = httptest.NewRequest(http.MethodDelete, "/events", bytes.NewReader(bodyBytes))
			c.Request.Header.Set("Content-Type", "application/json")

			if tt.setupMocks != nil {
				tt.setupMocks(mockService, mockValidator)
			}

			handler.DeleteEvent(c)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var resp map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &resp)
				assert.NoError(t, err)
				assert.Equal(t, "event deleted", resp["result"].(map[string]interface{})["message"])
			}
		})
	}
}

// ptrTime is a helper function that returns a pointer to the given time.Time value.
func ptrTime(t time.Time) *time.Time {
	return &t
}
