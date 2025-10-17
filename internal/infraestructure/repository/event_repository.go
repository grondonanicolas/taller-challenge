package repository

import (
    "context"
    "database/sql"

    "github.com/google/uuid"
    "github.com/grondonanicolas/taller-challenge/internal/domain/models"
)

type EventRepository struct {
    db *sql.DB
}

func NewEventRepository(db *sql.DB) *EventRepository {
    return &EventRepository{db: db}
}

// Ensure EventRepository implements usecases.EventRepository indirectly via method signature compatibility.
func (r *EventRepository) Create(ctx context.Context, evt models.Event) (models.Event, error) {
    const q = `
INSERT INTO events (id, title, description, start_time, end_time)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, title, description, start_time, end_time, created_at`
    row := r.db.QueryRowContext(ctx, q, evt.ID, evt.Title, evt.Description, evt.StartTime, evt.EndTime)
    var out models.Event
    if err := row.Scan(&out.ID, &out.Title, &out.Description, &out.StartTime, &out.EndTime, &out.CreatedAt); err != nil {
        return models.Event{}, err
    }
    return out, nil
}

func (r *EventRepository) List(ctx context.Context) ([]models.Event, error) {
    const q = `
SELECT id, title, description, start_time, end_time, created_at
FROM events
ORDER BY start_time ASC`
    rows, err := r.db.QueryContext(ctx, q)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var events []models.Event
    for rows.Next() {
        var e models.Event
        if err := rows.Scan(&e.ID, &e.Title, &e.Description, &e.StartTime, &e.EndTime, &e.CreatedAt); err != nil {
            return nil, err
        }
        events = append(events, e)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }
    return events, nil
}

func (r *EventRepository) GetByID(ctx context.Context, id uuid.UUID) (models.Event, error) {
    const q = `
SELECT id, title, description, start_time, end_time, created_at
FROM events
WHERE id = $1`
    var e models.Event
    err := r.db.QueryRowContext(ctx, q, id).Scan(&e.ID, &e.Title, &e.Description, &e.StartTime, &e.EndTime, &e.CreatedAt)
    if err == sql.ErrNoRows {
        return models.Event{}, err
    }
    if err != nil {
        return models.Event{}, err
    }
    return e, nil
}


