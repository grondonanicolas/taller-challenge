package models

import (
    "time"

    "github.com/google/uuid"
)

// Event is the domain entity representing a calendar event.
type Event struct {
    ID          uuid.UUID
    Title       string
    Description *string
    StartTime   time.Time
    EndTime     time.Time
    CreatedAt   time.Time
}


