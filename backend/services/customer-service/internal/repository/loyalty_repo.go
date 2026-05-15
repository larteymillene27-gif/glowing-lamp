package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/customer-service/internal/models"
)

type LoyaltyRepository struct {
	pool *pgxpool.Pool
}

func NewLoyaltyRepository(pool *pgxpool.Pool) *LoyaltyRepository {
	return &LoyaltyRepository{pool: pool}
}

func (r *LoyaltyRepository) AddTransaction(ctx context.Context, lt *models.LoyaltyTransaction) error {
	lt.ID = uuid.New()
	lt.CreatedAt = time.Now().UTC()

	_, err := r.pool.Exec(ctx, `
		INSERT INTO loyalty_transactions (id, customer_id, transaction_id, points_earned,
			points_redeemed, cashback_earned, cashback_redeemed, description, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		lt.ID, lt.CustomerID, lt.TransactionID, lt.PointsEarned, lt.PointsRedeemed,
		lt.CashbackEarned, lt.CashbackRedeemed, lt.Description, lt.CreatedAt,
	)
	return err
}

func (r *LoyaltyRepository) GetHistory(ctx context.Context, customerID uuid.UUID, limit, offset int) ([]models.LoyaltyTransaction, int64, error) {
	var total int64
	r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM loyalty_transactions WHERE customer_id = $1`, customerID).Scan(&total)

	rows, err := r.pool.Query(ctx, `
		SELECT id, customer_id, transaction_id, points_earned, points_redeemed,
			cashback_earned, cashback_redeemed, description, created_at
		FROM loyalty_transactions WHERE customer_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		customerID, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var txns []models.LoyaltyTransaction
	for rows.Next() {
		var t models.LoyaltyTransaction
		rows.Scan(&t.ID, &t.CustomerID, &t.TransactionID, &t.PointsEarned,
			&t.PointsRedeemed, &t.CashbackEarned, &t.CashbackRedeemed,
			&t.Description, &t.CreatedAt)
		txns = append(txns, t)
	}
	return txns, total, nil
}
