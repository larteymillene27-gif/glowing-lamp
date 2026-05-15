package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/pos-service/internal/models"
)

type ShiftRepository struct {
	pool *pgxpool.Pool
}

func NewShiftRepository(pool *pgxpool.Pool) *ShiftRepository {
	return &ShiftRepository{pool: pool}
}

func (r *ShiftRepository) OpenShift(ctx context.Context, shift *models.CashierShift) error {
	shift.ID = uuid.New()
	shift.Status = models.ShiftOpen
	shift.OpenedAt = time.Now().UTC()

	query := `
		INSERT INTO cashier_shifts (id, register_id, cashier_id, store_id, status, opening_amount, opened_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := r.pool.Exec(ctx, query,
		shift.ID, shift.RegisterID, shift.CashierID, shift.StoreID,
		shift.Status, shift.OpeningAmount, shift.OpenedAt,
	)
	return err
}

func (r *ShiftRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.CashierShift, error) {
	shift := &models.CashierShift{}
	query := `
		SELECT id, register_id, cashier_id, store_id, status, opening_amount,
			closing_amount, expected_amount, cash_drops_total, discrepancy,
			opened_at, closed_at, notes
		FROM cashier_shifts WHERE id = $1`

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&shift.ID, &shift.RegisterID, &shift.CashierID, &shift.StoreID,
		&shift.Status, &shift.OpeningAmount, &shift.ClosingAmount,
		&shift.ExpectedAmount, &shift.CashDropsTotal, &shift.Discrepancy,
		&shift.OpenedAt, &shift.ClosedAt, &shift.Notes,
	)
	if err != nil {
		return nil, err
	}
	return shift, nil
}

func (r *ShiftRepository) GetCurrentByRegister(ctx context.Context, registerID uuid.UUID) (*models.CashierShift, error) {
	shift := &models.CashierShift{}
	query := `
		SELECT id, register_id, cashier_id, store_id, status, opening_amount,
			closing_amount, expected_amount, cash_drops_total, discrepancy,
			opened_at, closed_at, notes
		FROM cashier_shifts WHERE register_id = $1 AND status = 'open'
		ORDER BY opened_at DESC LIMIT 1`

	err := r.pool.QueryRow(ctx, query, registerID).Scan(
		&shift.ID, &shift.RegisterID, &shift.CashierID, &shift.StoreID,
		&shift.Status, &shift.OpeningAmount, &shift.ClosingAmount,
		&shift.ExpectedAmount, &shift.CashDropsTotal, &shift.Discrepancy,
		&shift.OpenedAt, &shift.ClosedAt, &shift.Notes,
	)
	if err != nil {
		return nil, err
	}
	return shift, nil
}

func (r *ShiftRepository) CloseShift(ctx context.Context, id uuid.UUID, closingAmount float64, notes string) error {
	now := time.Now().UTC()
	query := `
		UPDATE cashier_shifts SET
			status = 'closed', closing_amount = $1, closed_at = $2, notes = $3
		WHERE id = $4 AND status = 'open'`

	_, err := r.pool.Exec(ctx, query, closingAmount, now, notes, id)
	return err
}

func (r *ShiftRepository) AddCashDrop(ctx context.Context, drop *models.CashDrop) error {
	drop.ID = uuid.New()
	drop.CreatedAt = time.Now().UTC()

	dbTx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer dbTx.Rollback(ctx)

	_, err = dbTx.Exec(ctx,
		`INSERT INTO cash_drops (id, shift_id, amount, performed_by, notes, created_at) VALUES ($1,$2,$3,$4,$5,$6)`,
		drop.ID, drop.ShiftID, drop.Amount, drop.PerformedBy, drop.Notes, drop.CreatedAt,
	)
	if err != nil {
		return err
	}

	_, err = dbTx.Exec(ctx,
		`UPDATE cashier_shifts SET cash_drops_total = cash_drops_total + $1 WHERE id = $2`,
		drop.Amount, drop.ShiftID,
	)
	if err != nil {
		return err
	}

	return dbTx.Commit(ctx)
}

func (r *ShiftRepository) GetCashDrops(ctx context.Context, shiftID uuid.UUID) ([]models.CashDrop, error) {
	query := `
		SELECT id, shift_id, amount, performed_by, verified_by, notes, created_at
		FROM cash_drops WHERE shift_id = $1 ORDER BY created_at`

	rows, err := r.pool.Query(ctx, query, shiftID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var drops []models.CashDrop
	for rows.Next() {
		var d models.CashDrop
		err := rows.Scan(&d.ID, &d.ShiftID, &d.Amount, &d.PerformedBy, &d.VerifiedBy, &d.Notes, &d.CreatedAt)
		if err != nil {
			return nil, err
		}
		drops = append(drops, d)
	}
	return drops, nil
}
