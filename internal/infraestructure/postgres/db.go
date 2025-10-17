package postgres

import (
    "context"
    "database/sql"
    "fmt"
    "net/url"
    "time"
    "log/slog"

    _ "github.com/jackc/pgx/v5/stdlib"
)

// Open establishes a database connection using pgx stdlib.
func Open(dsn string) (*sql.DB, error) {
    slog.Debug("opening database connection")
    // Validate DSN scheme to avoid passing HTTPS URLs by mistake
    if u, err := url.Parse(dsn); err == nil {
        switch u.Scheme {
        case "postgres", "postgresql", "pgx":
            // ok
        default:
            return nil, fmt.Errorf("invalid DSN scheme '%s': expected postgres:// or postgresql://; received '%s'", u.Scheme, dsn)
        }
    }
    db, err := sql.Open("pgx", dsn)
    if err != nil {
        return nil, err
    }
    db.SetMaxOpenConns(10)
    db.SetMaxIdleConns(5)
    db.SetConnMaxLifetime(30 * time.Minute)
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := db.PingContext(ctx); err != nil {
        _ = db.Close()
        return nil, fmt.Errorf("database ping failed: %w", err)
    }
    slog.Info("database connection established")
    return db, nil
}

// EnsureSchema creates the events table if it does not exist.
func EnsureSchema(ctx context.Context, db *sql.DB) error {
    const ddl = `
CREATE TABLE IF NOT EXISTS events (
    id UUID PRIMARY KEY,
    title VARCHAR(100) NOT NULL,
    description TEXT,
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
`
    _, err := db.ExecContext(ctx, ddl)
    return err
}

// Note: ensure your DSN credentials are URL-encoded if they contain special characters.


