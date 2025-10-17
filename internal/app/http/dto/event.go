package dto

import (
    "errors"
    "time"

    "github.com/grondonanicolas/taller-challenge/internal/domain/models"
    "github.com/grondonanicolas/taller-challenge/internal/domain/usecases"
)

type CreateEventRequest struct {
    Title       string  `json:"title"`
    Description *string `json:"description"`
    StartTime   string  `json:"start_time"`
    EndTime     string  `json:"end_time"`
}

func (r CreateEventRequest) Validate() (usecases.CreateEventInput, error) {
    if len(r.Title) == 0 {
        return usecases.CreateEventInput{}, errors.New("title is required")
    }
    if len(r.Title) > 100 {
        return usecases.CreateEventInput{}, errors.New("title must be <= 100 characters")
    }
    start, err := time.Parse(time.RFC3339, r.StartTime)
    if err != nil {
        return usecases.CreateEventInput{}, errors.New("start_time must be RFC3339 timestamp")
    }
    end, err := time.Parse(time.RFC3339, r.EndTime)
    if err != nil {
        return usecases.CreateEventInput{}, errors.New("end_time must be RFC3339 timestamp")
    }
    if !start.Before(end) {
        return usecases.CreateEventInput{}, errors.New("start_time must be before end_time")
    }
    return usecases.CreateEventInput{
        Title:       r.Title,
        Description: r.Description,
        StartTime:   start,
        EndTime:     end,
    }, nil
}

type EventResponse struct {
    ID          string  `json:"id"`
    Title       string  `json:"title"`
    Description *string `json:"description"`
    StartTime   string  `json:"start_time"`
    EndTime     string  `json:"end_time"`
    CreatedAt   string  `json:"created_at"`
}

func FromDomain(e models.Event) EventResponse {
    return EventResponse{
        ID:          e.ID.String(),
        Title:       e.Title,
        Description: e.Description,
        StartTime:   e.StartTime.UTC().Format(time.RFC3339),
        EndTime:     e.EndTime.UTC().Format(time.RFC3339),
        CreatedAt:   e.CreatedAt.UTC().Format(time.RFC3339),
    }
}


