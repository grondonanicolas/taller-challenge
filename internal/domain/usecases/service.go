package usecases

import (
    "context"

    "github.com/google/uuid"
    "github.com/grondonanicolas/taller-challenge/internal/domain/models"
)

//go:generate mockery --name=EventRepository --output=./mocks --outpkg=mocks --with-expecter
//go:generate mockery --name=Service --output=./mocks --outpkg=mocks --with-expecter

// EventRepository abstracts persistence for events.
type EventRepository interface {
    Create(ctx context.Context, evt models.Event) (models.Event, error)
    List(ctx context.Context) ([]models.Event, error)
    GetByID(ctx context.Context, id uuid.UUID) (models.Event, error)
}

// Service exposes event use cases.
type Service interface {
    CreateEvent(ctx context.Context, input CreateEventInput) (models.Event, error)
    ListEvents(ctx context.Context) ([]models.Event, error)
    GetEventByID(ctx context.Context, id uuid.UUID) (models.Event, error)
}

type service struct {
    repo EventRepository
}

func NewService(repo EventRepository) Service {
    return &service{repo: repo}
}


