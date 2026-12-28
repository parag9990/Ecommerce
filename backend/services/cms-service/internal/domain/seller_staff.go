package domain

import "time"

type SellerStaff struct {
	StaffID   string
	SellerID  string
	UserID    string
	Role      Role
	Status    StaffStatus
	InvitedBy string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (s SellerStaff) Active() bool {
	return s.Status.IsActive()
}

// TeamMember excludes all invitation credentials.
type TeamMember struct {
	StaffID   string    `json:"staff_id"`
	SellerID  string    `json:"seller_id"`
	UserID    string    `json:"user_id"`
	Email     string    `json:"email"`
	FullName  string    `json:"full_name"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
