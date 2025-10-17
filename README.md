# taller-challenge
Taller challenge repository

# Pending
- I couldn't test the service with supabase. 
- Add metrics
- Add a pipline
- Dockerize the service
- Improve the test, should be 80% min coverage

## Events API

POST /events

- Accepts JSON: `title`, `description` (optional), `start_time`, `end_time` (RFC3339)
- Validates: non-empty title (<=100 chars), `start_time < end_time`
- Persists into PostgreSQL with generated UUID `id` and `created_at` set to now
- Returns `201` with created event

### Example request

```bash
curl -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Kickoff",
    "description": "Project start",
    "start_time": "2025-10-17T10:00:00Z",
    "end_time": "2025-10-17T11:00:00Z"
  }'
```

### Response

```json
{
  "id": "d3f1a2a7-3b2c-4b3c-9a1e-1b2c3d4e5f6a",
  "title": "Kickoff",
  "description": "Project start",
  "start_time": "2025-10-17T10:00:00Z",
  "end_time": "2025-10-17T11:00:00Z",
  "created_at": "2025-10-17T09:55:00Z"
}
```

## Running locally

1. Ensure PostgreSQL is running and accessible.
2. Set one of:
   - `SUPABASE_DB_URL` (preferred, must be Postgres DSN like `postgres://user:pass@host:port/db?sslmode=require`)
   - `DATABASE_URL` (fallback, Postgres DSN)
   - Note: Do NOT use your Supabase HTTPS REST URL here (e.g., `https://...supabase.co`).
   - If your password includes special characters (`?`, `#`, `@`, etc.), URL-encode it.
3. Run the server:

```bash
go run ./cmd
```

The server listens on `:8080`.

## Database schema

Created automatically on startup:

```sql
CREATE TABLE IF NOT EXISTS events (
    id UUID PRIMARY KEY,
    title VARCHAR(100) NOT NULL,
    description TEXT,
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);
```

## Project structure

- `internal/app/http`: Controllers, DTOs, HTTP handlers
- `internal/domain`: Domain models and services
- `internal/infraestructure/postgres`: DB connection and repositories

