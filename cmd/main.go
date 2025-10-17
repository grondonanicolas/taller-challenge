package main

import (
    "context"
    "log/slog"
    "log"
    "net/http"
    "os"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/grondonanicolas/taller-challenge/internal/domain/usecases"
    "github.com/grondonanicolas/taller-challenge/internal/app/http/handler"
    "github.com/grondonanicolas/taller-challenge/internal/infraestructure/postgres"
    "github.com/grondonanicolas/taller-challenge/internal/infraestructure/repository"
)

func main() {
    setupLogger()
    // Prefer Supabase env vars when provided
    dsn := getenv("SUPABASE_DB_URL", "")
    if dsn == "" {
        dsn = getenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable")
    }
    // No API key injection: DSN must contain full credentials

    db, err := postgres.Open(dsn)
    if err != nil {
        log.Fatalf("failed to open database: %v", err)
    }
    defer db.Close()

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    if err := postgres.EnsureSchema(ctx, db); err != nil {
        log.Fatalf("failed to ensure schema: %v", err)
    }

    repo := repository.NewEventRepository(db)
    svc := usecases.NewService(repo)
    eh := handler.NewEventHandler(svc)

    r := gin.Default()
    r.POST("/events", eh.CreateEvent)
    r.GET("/events", eh.ListEvents)
    r.GET("/events/:id", eh.GetEventByID)

    srv := &http.Server{
        Addr:           ":8080",
        Handler:        r,
        ReadTimeout:    10 * time.Second,
        WriteTimeout:   10 * time.Second,
        MaxHeaderBytes: 1 << 20,
    }
    log.Printf("server started on %s", srv.Addr)
    if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        log.Fatalf("server error: %v", err)
    }
}

func getenv(key, def string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return def
}

func setupLogger() {
    level := os.Getenv("LOG_LEVEL")
    var lvl slog.Level
    switch level {
    case "DEBUG", "debug":
        lvl = slog.LevelDebug
    case "WARN", "warn", "warning":
        lvl = slog.LevelWarn
    case "ERROR", "error":
        lvl = slog.LevelError
    default:
        lvl = slog.LevelInfo
    }
    handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})
    slog.SetDefault(slog.New(handler))
}
