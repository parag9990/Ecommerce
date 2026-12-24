package repository

import (
	"context"
	"testing"
	"time"

	"github.com/parag/ecommerce/backend/shared/platform/cleanup"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/parag/ecommerce/backend/services/user-service/internal/events"
)

func TestMySQLOutboxRepositoryInsert(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New returned error: %v", err)
	}
	defer cleanup.Close(db)

	repo, err := NewMySQLOutboxRepository(db, WithLogger(testLogger()))
	if err != nil {
		t.Fatalf("NewMySQLOutboxRepository returned error: %v", err)
	}

	event := events.OutboxEvent{
		EventID:       "evt_123",
		EventType:     "UserCreated",
		EventVersion:  1,
		Topic:         "user.events",
		AggregateType: "user",
		AggregateID:   "user_123",
		Payload:       []byte(`{"event_id":"evt_123"}`),
		RequestID:     "req_123",
		TraceID:       "trace_123",
		OccurredAt:    fixedRepositoryTime(),
	}

	mock.ExpectExec(`(?s)INSERT INTO user_outbox_events`).
		WithArgs(
			event.EventID,
			event.EventType,
			event.EventVersion,
			event.Topic,
			event.AggregateType,
			event.AggregateID,
			string(event.Payload),
			event.RequestID,
			event.TraceID,
			event.OccurredAt,
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.Insert(context.Background(), event); err != nil {
		t.Fatalf("Insert returned error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestMySQLOutboxRepositoryLockPending(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New returned error: %v", err)
	}
	defer cleanup.Close(db)

	repo, err := NewMySQLOutboxRepository(db, WithLogger(testLogger()))
	if err != nil {
		t.Fatalf("NewMySQLOutboxRepository returned error: %v", err)
	}

	now := fixedRepositoryTime()
	rows := sqlmock.NewRows([]string{
		"id",
		"event_id",
		"event_type",
		"event_version",
		"topic",
		"aggregate_type",
		"aggregate_id",
		"payload",
		"request_id",
		"trace_id",
		"status",
		"attempts",
		"occurred_at",
	}).AddRow(int64(10), "evt_123", "UserCreated", 1, "user.events", "user", "user_123", []byte(`{"event_id":"evt_123"}`), "req_123", nil, "pending", 0, now)

	mock.ExpectBegin()
	mock.ExpectQuery(`(?s)SELECT.*FROM user_outbox_events.*FOR UPDATE SKIP LOCKED`).
		WithArgs(10).
		WillReturnRows(rows)
	mock.ExpectExec(`(?s)UPDATE user_outbox_events.*SET locked_until = \?.*WHERE id IN \(\?\)`).
		WithArgs(sqlmock.AnyArg(), int64(10)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	locked, err := repo.LockPending(context.Background(), 10, time.Minute)
	if err != nil {
		t.Fatalf("LockPending returned error: %v", err)
	}
	if len(locked) != 1 || locked[0].EventID != "evt_123" {
		t.Fatalf("locked rows = %#v", locked)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestMySQLOutboxRepositoryMarkFailedDead(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New returned error: %v", err)
	}
	defer cleanup.Close(db)

	repo, err := NewMySQLOutboxRepository(db, WithLogger(testLogger()))
	if err != nil {
		t.Fatalf("NewMySQLOutboxRepository returned error: %v", err)
	}

	mock.ExpectExec(`(?s)UPDATE user_outbox_events.*SET.*status = \?.*attempts = attempts \+ 1`).
		WithArgs(events.StatusDead, nil, "publish failed", "evt_123").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = repo.MarkFailed(context.Background(), "evt_123", events.OutboxFailure{
		LastError: "publish failed",
		Dead:      true,
		FailedAt:  fixedRepositoryTime(),
	})
	if err != nil {
		t.Fatalf("MarkFailed returned error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestMySQLOutboxRepositoryStats(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New returned error: %v", err)
	}
	defer cleanup.Close(db)

	repo, err := NewMySQLOutboxRepository(db, WithLogger(testLogger()))
	if err != nil {
		t.Fatalf("NewMySQLOutboxRepository returned error: %v", err)
	}

	mock.ExpectQuery(`(?s)SELECT.*COUNT\(\*\).*TIMESTAMPDIFF.*FROM user_outbox_events`).
		WillReturnRows(sqlmock.NewRows([]string{"pending", "oldest_age_microseconds"}).AddRow(int64(3), int64(2_500_000)))

	stats, err := repo.Stats(context.Background())
	if err != nil {
		t.Fatalf("Stats returned error: %v", err)
	}
	if stats.Pending != 3 || stats.OldestPendingAge != 2500*time.Millisecond {
		t.Fatalf("stats = %#v", stats)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}
