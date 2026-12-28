package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/parag/ecommerce/backend/shared/platform/cleanup"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/parag/ecommerce/backend/services/user-service/internal/domain"
)

func TestMySQLAddressRepositorySetDefaultAddress(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New returned error: %v", err)
	}
	defer cleanup.Close(db)

	repo, err := NewMySQLAddressRepository(db, WithLogger(testLogger()))
	if err != nil {
		t.Fatalf("NewMySQLAddressRepository returned error: %v", err)
	}

	audit := domain.NewMutationAudit("user_123", fixedRepositoryTime())

	mock.ExpectBegin()
	mock.ExpectQuery(`(?s)SELECT address_id.*FROM user_addresses.*FOR UPDATE`).
		WithArgs("user_123", "addr_123").
		WillReturnRows(sqlmock.NewRows([]string{"address_id"}).AddRow("addr_123"))
	mock.ExpectExec(`(?s)UPDATE user_addresses.*SET is_default = FALSE`).
		WithArgs(audit.ActorID, audit.At, "user_123").
		WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec(`(?s)UPDATE user_addresses.*SET is_default = TRUE`).
		WithArgs(audit.ActorID, audit.At, "user_123", "addr_123").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err = repo.SetDefaultAddress(context.Background(), "user_123", "addr_123", audit)
	if err != nil {
		t.Fatalf("SetDefaultAddress returned error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestMySQLAddressRepositoryLockUserForAddressMutation(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New returned error: %v", err)
	}
	defer cleanup.Close(db)

	repo, err := NewMySQLAddressRepository(db, WithLogger(testLogger()))
	if err != nil {
		t.Fatalf("NewMySQLAddressRepository returned error: %v", err)
	}

	mock.ExpectQuery(`(?s)SELECT user_id.*FROM users.*FOR UPDATE`).
		WithArgs("user_123").
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow("user_123"))

	if err := repo.LockUserForAddressMutation(context.Background(), "user_123"); err != nil {
		t.Fatalf("LockUserForAddressMutation returned error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestMySQLAddressRepositorySetDefaultAddressNotFoundRollsBack(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New returned error: %v", err)
	}
	defer cleanup.Close(db)

	repo, err := NewMySQLAddressRepository(db, WithLogger(testLogger()))
	if err != nil {
		t.Fatalf("NewMySQLAddressRepository returned error: %v", err)
	}

	audit := domain.NewMutationAudit("user_123", fixedRepositoryTime())

	mock.ExpectBegin()
	mock.ExpectQuery(`(?s)SELECT address_id.*FROM user_addresses.*FOR UPDATE`).
		WithArgs("user_123", "addr_missing").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	err = repo.SetDefaultAddress(context.Background(), "user_123", "addr_missing", audit)
	if !errors.Is(err, domain.ErrAddressNotFound) {
		t.Fatalf("expected ErrAddressNotFound, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestMySQLAddressRepositoryDeleteAddressNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New returned error: %v", err)
	}
	defer cleanup.Close(db)

	repo, err := NewMySQLAddressRepository(db, WithLogger(testLogger()))
	if err != nil {
		t.Fatalf("NewMySQLAddressRepository returned error: %v", err)
	}

	audit := domain.NewMutationAudit("user_123", fixedRepositoryTime())

	mock.ExpectExec(`(?s)UPDATE user_addresses.*SET.*status = 'deleted'`).
		WithArgs(audit.ActorID, audit.At, audit.ActorID, audit.At, "user_123", "addr_missing").
		WillReturnResult(sqlmock.NewResult(0, 0))

	err = repo.DeleteAddress(context.Background(), "user_123", "addr_missing", audit)
	if !errors.Is(err, domain.ErrAddressNotFound) {
		t.Fatalf("expected ErrAddressNotFound, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestAddressInsertDoesNotRoundIntoFuture(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup.Close(db)
	repo, err := NewMySQLAddressRepository(db, WithLogger(testLogger()))
	if err != nil {
		t.Fatal(err)
	}
	base := fixedRepositoryTime()
	created := base.Add(800 * time.Millisecond)
	a := domain.Address{}
	a.CreatedAt, a.UpdatedAt = created, created
	mock.ExpectExec("INSERT INTO user_addresses").WithArgs("", "", "", nil, "", nil, "", "", "", "", false, "", "", "", base, base).WillReturnResult(sqlmock.NewResult(1, 1))
	if err := repo.insertAddress(context.Background(), db, a); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
