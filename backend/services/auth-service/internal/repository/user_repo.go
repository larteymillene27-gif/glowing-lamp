package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/auth-service/internal/models"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) Create(ctx context.Context, u *models.User) error {
	u.ID = uuid.New()
	u.IsActive = true
	u.CreatedAt = time.Now().UTC()
	u.UpdatedAt = u.CreatedAt

	query := `
		INSERT INTO users (id, org_id, employee_id, email, username, password_hash,
			first_name, last_name, role, store_id, phone, is_active, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`

	_, err := r.pool.Exec(ctx, query,
		u.ID, u.OrgID, u.EmployeeID, u.Email, u.Username, u.PasswordHash,
		u.FirstName, u.LastName, u.Role, u.StoreID, u.Phone, u.IsActive,
		u.CreatedAt, u.UpdatedAt,
	)
	return err
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	u := &models.User{}
	query := `
		SELECT id, org_id, employee_id, email, username, password_hash,
			first_name, last_name, role, store_id, phone, is_active,
			mfa_enabled, last_login_at, failed_login_attempts, created_at, updated_at
		FROM users WHERE username = $1`

	err := r.pool.QueryRow(ctx, query, username).Scan(
		&u.ID, &u.OrgID, &u.EmployeeID, &u.Email, &u.Username, &u.PasswordHash,
		&u.FirstName, &u.LastName, &u.Role, &u.StoreID, &u.Phone, &u.IsActive,
		&u.MFAEnabled, &u.LastLoginAt, &u.FailedLoginAttempts, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	u := &models.User{}
	query := `
		SELECT id, org_id, employee_id, email, username, password_hash,
			first_name, last_name, role, store_id, phone, is_active,
			mfa_enabled, last_login_at, failed_login_attempts, created_at, updated_at
		FROM users WHERE id = $1`

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&u.ID, &u.OrgID, &u.EmployeeID, &u.Email, &u.Username, &u.PasswordHash,
		&u.FirstName, &u.LastName, &u.Role, &u.StoreID, &u.Phone, &u.IsActive,
		&u.MFAEnabled, &u.LastLoginAt, &u.FailedLoginAttempts, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *UserRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET last_login_at = $1, failed_login_attempts = 0 WHERE id = $2`, now, id)
	return err
}

func (r *UserRepository) IncrementFailedAttempts(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET failed_login_attempts = failed_login_attempts + 1 WHERE id = $1`, id)
	return err
}

func (r *UserRepository) UpdatePassword(ctx context.Context, id uuid.UUID, hash string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET password_hash = $1, password_changed_at = $2, updated_at = $2 WHERE id = $3`,
		hash, time.Now().UTC(), id)
	return err
}

func (r *UserRepository) UpdateRole(ctx context.Context, id uuid.UUID, role string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET role = $1, updated_at = $2 WHERE id = $3`,
		role, time.Now().UTC(), id)
	return err
}

func (r *UserRepository) ListByOrg(ctx context.Context, orgID uuid.UUID, limit, offset int) ([]models.User, int64, error) {
	var total int64
	r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE org_id = $1`, orgID).Scan(&total)

	query := `
		SELECT id, org_id, employee_id, email, username, first_name, last_name,
			role, store_id, phone, is_active, last_login_at, created_at
		FROM users WHERE org_id = $1
		ORDER BY last_name, first_name LIMIT $2 OFFSET $3`

	rows, err := r.pool.Query(ctx, query, orgID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		err := rows.Scan(&u.ID, &u.OrgID, &u.EmployeeID, &u.Email, &u.Username,
			&u.FirstName, &u.LastName, &u.Role, &u.StoreID, &u.Phone,
			&u.IsActive, &u.LastLoginAt, &u.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}
	return users, total, nil
}
