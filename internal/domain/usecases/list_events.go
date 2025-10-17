package usecases

import (
    "context"
    "log/slog"

    "github.com/grondonanicolas/taller-challenge/internal/domain/models"
)

// ListEvents returns all events ordered by start time ascending.
func (s *service) ListEvents(ctx context.Context) ([]models.Event, error) {
    slog.Debug("listing events")
    events, err := s.repo.List(ctx)
    if err != nil {
        slog.Error("list events failed", "error", err)
        return nil, err
    }
    slog.Info("events listed", "count", len(events))
    return events, nil
}


