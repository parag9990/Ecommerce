package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/parag/ecommerce/backend/shared/platform/cleanup"

	"github.com/example/ecommerce-platform/backend/services/cms-service/internal/domain"
)

type MySQLSellerStaffRepository struct {
	db *sql.DB
}

func NewMySQLSellerStaffRepository(db *sql.DB) (*MySQLSellerStaffRepository, error) {
	if db == nil {
		return nil, errors.New("mysql db is required")
	}
	return &MySQLSellerStaffRepository{db: db}, nil
}

func (r *MySQLSellerStaffRepository) GetBySellerAndUser(ctx context.Context, sellerID string, userID string) (domain.SellerStaff, error) {
	const query = `
SELECT staff_id, seller_id, user_id, role, status, COALESCE(invited_by, ''), created_at, updated_at
FROM seller_staff
WHERE seller_id = ? AND user_id = ?
LIMIT 1`

	var staff domain.SellerStaff
	var role string
	var status string
	if err := r.db.QueryRowContext(ctx, query, strings.TrimSpace(sellerID), strings.TrimSpace(userID)).Scan(
		&staff.StaffID,
		&staff.SellerID,
		&staff.UserID,
		&role,
		&status,
		&staff.InvitedBy,
		&staff.CreatedAt,
		&staff.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.SellerStaff{}, domain.ErrSellerStaffNotFound
		}
		return domain.SellerStaff{}, err
	}
	staff.Role = domain.Role(strings.TrimSpace(role))
	staff.Status = domain.StaffStatus(status).Normalized()
	return staff, nil
}

func (r *MySQLSellerStaffRepository) ListTeam(ctx context.Context, seller, status string, limit, offset int) ([]domain.TeamMember, int, error) {
	const scope = " FROM seller_staff WHERE seller_id=? AND status <> 'revoked' AND (?='' OR status=?)"
	var total int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*)"+scope, seller, status, status).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.QueryContext(ctx, `SELECT staff_id,seller_id,COALESCE(user_id,''),COALESCE(email,''),COALESCE(full_name,''),role,status,created_at,updated_at`+scope+" ORDER BY id LIMIT ? OFFSET ?", seller, status, status, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer cleanup.Close(rows)
	members := make([]domain.TeamMember, 0, limit)
	for rows.Next() {
		var m domain.TeamMember
		if err := rows.Scan(&m.StaffID, &m.SellerID, &m.UserID, &m.Email, &m.FullName, &m.Role, &m.Status, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, 0, err
		}
		if m.FullName == "" && m.Email == "" {
			m.FullName = m.UserID
		}
		members = append(members, m)
	}
	return members, total, rows.Err()
}
