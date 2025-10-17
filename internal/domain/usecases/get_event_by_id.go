package usecases

import (
    "context"
    "log/slog"

    "github.com/google/uuid"
    "github.com/grondonanicolas/taller-challenge/internal/domain/models"
)

// GetEventByID returns a single event by its UUID.
func (s *service) GetEventByID(ctx context.Context, id uuid.UUID) (models.Event, error) {
    slog.Debug("getting event by id", "id", id)
    e, err := s.repo.GetByID(ctx, id)
    if err != nil {
        slog.Error("get event failed", "id", id, "error", err)
        return models.Event{}, err
    }
    slog.Info("event retrieved", "id", e.ID)
    return e, nil
}


