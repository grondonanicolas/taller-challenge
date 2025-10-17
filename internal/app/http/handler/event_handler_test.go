package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/grondonanicolas/taller-challenge/internal/domain/models"
	"github.com/grondonanicolas/taller-challenge/internal/domain/usecases"
	"github.com/stretchr/testify/require"
)

type svcStub struct{}

func (s *svcStub) CreateEvent(ctx context.Context, input usecases.CreateEventInput) (models.Event, error) {
	return models.Event{}, nil
}
func (s *svcStub) ListEvents(ctx context.Context) ([]models.Event, error) {
	return []models.Event{{ID: uuid.New(), Title: "t", StartTime: time.Now(), EndTime: time.Now()}}, nil
}
func (s *svcStub) GetEventByID(ctx context.Context, id uuid.UUID) (models.Event, error) {
	return models.Event{ID: id, Title: "t", StartTime: time.Now(), EndTime: time.Now()}, nil
}

func TestListEvents(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewEventHandler(&svcStub{})
	r := gin.New()
	r.GET("/events", h.ListEvents)
	req := httptest.NewRequest(http.MethodGet, "/events", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
}
