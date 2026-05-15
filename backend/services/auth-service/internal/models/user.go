package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID                 uuid.UUID  `json:"id"`
	OrgID              uuid.UUID  `json:"org_id"`
	EmployeeID         string     `json:"employee_id,omitempty"`
	Email              string     `json:"email"`
	Username           string     `json:"username"`
	PasswordHash       string     `json:"-"`
	FirstName          string     `json:"first_name"`
	LastName           string     `json:"last_name"`
	Role               string     `json:"role"`
	StoreID            *uuid.UUID `json:"store_id,omitempty"`
	Phone              string     `json:"phone,omitempty"`
	IsActive           bool       `json:"is_active"`
	MFAEnabled         bool       `json:"mfa_enabled"`
	LastLoginAt        *time.Time `json:"last_login_at,omitempty"`
	FailedLoginAttempts int       `json:"failed_login_attempts"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token     string `json:"token"`
	ExpiresAt int64  `json:"expires_at"`
	User      User   `json:"user"`
}

type RegisterRequest struct {
	OrgID      uuid.UUID  `json:"org_id"`
	Email      string     `json:"email"`
	Username   string     `json:"username"`
	Password   string     `json:"password"`
	FirstName  string     `json:"first_name"`
	LastName   string     `json:"last_name"`
	Role       string     `json:"role"`
	StoreID    *uuid.UUID `json:"store_id,omitempty"`
	EmployeeID string     `json:"employee_id,omitempty"`
	Phone      string     `json:"phone,omitempty"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type UpdateRoleRequest struct {
	Role string `json:"role"`
}
