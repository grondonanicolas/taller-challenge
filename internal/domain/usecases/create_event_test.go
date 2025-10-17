package usecases_test

import (
    "context"
    "testing"
    "time"

    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
    "github.com/grondonanicolas/taller-challenge/internal/domain/models"
    "github.com/grondonanicolas/taller-challenge/internal/domain/usecases"
)

type repoStub struct{
    created models.Event
    err error
}

func (r *repoStub) Create(ctx context.Context, evt models.Event) (models.Event, error) { return evt, r.err }
func (r *repoStub) List(ctx context.Context) ([]models.Event, error) { return nil, nil }
func (r *repoStub) GetByID(ctx context.Context, id uuid.UUID) (models.Event, error) { return models.Event{}, nil }

func TestCreateEvent_AssignsIDAndPersists(t *testing.T) {
    repo := &repoStub{}
    svc := usecases.NewService(repo)
    input := usecases.CreateEventInput{
        Title: "t",
        StartTime: time.Now().UTC(),
        EndTime: time.Now().UTC().Add(time.Hour),
    }
    evt, err := svc.CreateEvent(context.Background(), input)
    require.NoError(t, err)
    require.Equal(t, input.Title, evt.Title)
    require.NotEqual(t, uuid.Nil, evt.ID)
}


