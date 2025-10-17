package repository

import (
	"context"
	"regexp"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/grondonanicolas/taller-challenge/internal/domain/models"
	"github.com/stretchr/testify/require"
)

func TestCreate_ReturnsInsertedEvent(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	r := NewEventRepository(db)
	e := models.Event{ID: uuid.New(), Title: "t", StartTime: time.Now(), EndTime: time.Now()}

	rows := sqlmock.NewRows([]string{"id", "title", "description", "start_time", "end_time", "created_at"}).
		AddRow(e.ID, e.Title, e.Description, e.StartTime, e.EndTime, time.Now())
	mock.ExpectQuery(regexp.QuoteMeta("INSERT INTO events")).
		WithArgs(e.ID, e.Title, e.Description, e.StartTime, e.EndTime).
		WillReturnRows(rows)

	out, err := r.Create(context.Background(), e)
	require.NoError(t, err)
	require.Equal(t, e.ID, out.ID)
	require.Equal(t, e.Title, out.Title)
	require.NoError(t, mock.ExpectationsWereMet())
}
