package handler

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "github.com/grondonanicolas/taller-challenge/internal/domain/usecases"
    "github.com/grondonanicolas/taller-challenge/internal/app/http/dto"
)

// EventHandler defines HTTP handlers for event-related operations.
type EventHandler interface {
    CreateEvent(c *gin.Context)
    ListEvents(c *gin.Context)
    GetEventByID(c *gin.Context)
}

type eventHandler struct {
    svc usecases.Service
}

func NewEventHandler(svc usecases.Service) EventHandler {
    return &eventHandler{svc: svc}
}

// POST /events
func (h *eventHandler) CreateEvent(c *gin.Context) {
    var req dto.CreateEventRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON payload"})
        return
    }
    input, err := req.Validate()
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    evt, err := h.svc.CreateEvent(c.Request.Context(), input)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create event"})
        return
    }
    c.JSON(http.StatusCreated, dto.FromDomain(evt))
}

// GET /events
func (h *eventHandler) ListEvents(c *gin.Context) {
    events, err := h.svc.ListEvents(c.Request.Context())
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list events"})
        return
    }
    out := make([]dto.EventResponse, 0, len(events))
    for _, e := range events {
        out = append(out, dto.FromDomain(e))
    }
    c.JSON(http.StatusOK, out)
}

// GET /events/:id
func (h *eventHandler) GetEventByID(c *gin.Context) {
    idStr := c.Param("id")
    id, err := uuid.Parse(idStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
        return
    }
    e, err := h.svc.GetEventByID(c.Request.Context(), id)
    if err != nil {
        // For simplicity, return 404 on not found (sql.ErrNoRows bubbles up)
        c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
        return
    }
    c.JSON(http.StatusOK, dto.FromDomain(e))
}


