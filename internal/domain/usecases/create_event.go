package usecases

import (
    "context"
    "time"
    "log/slog"

    "github.com/google/uuid"
    "github.com/grondonanicolas/taller-challenge/internal/domain/models"
)

// CreateEventInput represents the validated input for creating an event.
type CreateEventInput struct {
	Title       string
	Description *string
	StartTime   time.Time
	EndTime     time.Time
}

// EventRepository abstracts persistence for events.
// CreateEvent use case implementation lives here.

// CreateEvent generates IDs and timestamps, then persists the event.
func (s *service) CreateEvent(ctx context.Context, input CreateEventInput) (models.Event, error) {
    slog.Info("creating event", "title", input.Title)
    evt := models.Event{
		ID:          uuid.New(),
		Title:       input.Title,
		Description: input.Description,
		StartTime:   input.StartTime,
		EndTime:     input.EndTime,
	}
    out, err := s.repo.Create(ctx, evt)
    if err != nil {
        slog.Error("create event failed", "error", err)
        return models.Event{}, err
    }
    slog.Info("event created", "id", out.ID)
    return out, nil
}
