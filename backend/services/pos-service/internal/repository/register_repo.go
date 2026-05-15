package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/pos-service/internal/models"
)

type RegisterRepository struct {
	pool *pgxpool.Pool
}

func NewRegisterRepository(pool *pgxpool.Pool) *RegisterRepository {
	return &RegisterRepository{pool: pool}
}

func (r *RegisterRepository) Create(ctx context.Context, reg *models.Register) error {
	reg.ID = uuid.New()
	reg.CreatedAt = time.Now().UTC()
	reg.IsActive = true

	query := `
		INSERT INTO pos_registers (id, store_id, register_number, name, is_self_checkout, is_active, hardware_config, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err := r.pool.Exec(ctx, query,
		reg.ID, reg.StoreID, reg.RegisterNumber, reg.Name,
		reg.IsSelfCheckout, reg.IsActive, reg.HardwareConfig, reg.CreatedAt,
	)
	return err
}

func (r *RegisterRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Register, error) {
	reg := &models.Register{}
	query := `
		SELECT id, store_id, register_number, name, is_self_checkout, is_active, hardware_config, created_at
		FROM pos_registers WHERE id = $1`

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&reg.ID, &reg.StoreID, &reg.RegisterNumber, &reg.Name,
		&reg.IsSelfCheckout, &reg.IsActive, &reg.HardwareConfig, &reg.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return reg, nil
}

func (r *RegisterRepository) ListByStore(ctx context.Context, storeID uuid.UUID) ([]models.Register, error) {
	query := `
		SELECT id, store_id, register_number, name, is_self_checkout, is_active, hardware_config, created_at
		FROM pos_registers WHERE store_id = $1 ORDER BY register_number`

	rows, err := r.pool.Query(ctx, query, storeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var registers []models.Register
	for rows.Next() {
		var reg models.Register
		err := rows.Scan(
			&reg.ID, &reg.StoreID, &reg.RegisterNumber, &reg.Name,
			&reg.IsSelfCheckout, &reg.IsActive, &reg.HardwareConfig, &reg.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		registers = append(registers, reg)
	}
	return registers, nil
}

func (r *RegisterRepository) Update(ctx context.Context, id uuid.UUID, req *models.UpdateRegisterRequest) error {
	query := `
		UPDATE pos_registers SET
			name = COALESCE(NULLIF($1, ''), name),
			is_self_checkout = COALESCE($2, is_self_checkout),
			is_active = COALESCE($3, is_active)
		WHERE id = $4`

	_, err := r.pool.Exec(ctx, query, req.Name, req.IsSelfCheckout, req.IsActive, id)
	return err
}
