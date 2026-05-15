package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/pos-service/internal/models"
)

type TransactionRepository struct {
	pool *pgxpool.Pool
}

func NewTransactionRepository(pool *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{pool: pool}
}

func (r *TransactionRepository) Create(ctx context.Context, tx *models.Transaction) error {
	tx.ID = uuid.New()
	tx.TransactionNumber = generateTransactionNumber(tx.StoreID)
	tx.Status = models.StatusInProgress
	tx.CreatedAt = time.Now().UTC()
	tx.UpdatedAt = tx.CreatedAt

	query := `
		INSERT INTO transactions (
			id, org_id, store_id, register_id, shift_id, cashier_id, customer_id,
			transaction_number, status, subtotal, tax_total, discount_total, total,
			currency_code, items_count, is_return, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)`

	_, err := r.pool.Exec(ctx, query,
		tx.ID, tx.OrgID, tx.StoreID, tx.RegisterID, tx.ShiftID, tx.CashierID,
		tx.CustomerID, tx.TransactionNumber, tx.Status, tx.Subtotal, tx.TaxTotal,
		tx.DiscountTotal, tx.Total, tx.CurrencyCode, tx.ItemsCount, tx.IsReturn,
		tx.CreatedAt, tx.UpdatedAt,
	)
	return err
}

func (r *TransactionRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Transaction, error) {
	tx := &models.Transaction{}
	query := `
		SELECT id, org_id, store_id, register_id, shift_id, cashier_id, customer_id,
			transaction_number, status, subtotal, tax_total, discount_total, total,
			currency_code, items_count, loyalty_points_earned, loyalty_points_redeemed,
			is_return, original_transaction_id, notes, completed_at, created_at, updated_at
		FROM transactions WHERE id = $1`

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&tx.ID, &tx.OrgID, &tx.StoreID, &tx.RegisterID, &tx.ShiftID, &tx.CashierID,
		&tx.CustomerID, &tx.TransactionNumber, &tx.Status, &tx.Subtotal, &tx.TaxTotal,
		&tx.DiscountTotal, &tx.Total, &tx.CurrencyCode, &tx.ItemsCount,
		&tx.LoyaltyPointsEarned, &tx.LoyaltyPointsRedeemed, &tx.IsReturn,
		&tx.OriginalTransactionID, &tx.Notes, &tx.CompletedAt, &tx.CreatedAt, &tx.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	items, err := r.GetItems(ctx, id)
	if err != nil {
		return nil, err
	}
	tx.Items = items

	payments, err := r.GetPayments(ctx, id)
	if err != nil {
		return nil, err
	}
	tx.Payments = payments

	return tx, nil
}

func (r *TransactionRepository) AddItem(ctx context.Context, item *models.TransactionItem) error {
	item.ID = uuid.New()
	item.CreatedAt = time.Now().UTC()

	query := `
		INSERT INTO transaction_items (
			id, transaction_id, product_id, sku, name, quantity, unit_price,
			discount_amount, tax_amount, tax_rate, total, is_weighted, promotion_id, batch_id, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`

	_, err := r.pool.Exec(ctx, query,
		item.ID, item.TransactionID, item.ProductID, item.SKU, item.Name,
		item.Quantity, item.UnitPrice, item.DiscountAmount, item.TaxAmount,
		item.TaxRate, item.Total, item.IsWeighted, item.PromotionID, item.BatchID,
		item.CreatedAt,
	)
	return err
}

func (r *TransactionRepository) RemoveItem(ctx context.Context, transactionID, itemID uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE transaction_items SET is_voided = true WHERE id = $1 AND transaction_id = $2`,
		itemID, transactionID,
	)
	return err
}

func (r *TransactionRepository) GetItems(ctx context.Context, transactionID uuid.UUID) ([]models.TransactionItem, error) {
	query := `
		SELECT id, transaction_id, product_id, sku, name, quantity, unit_price,
			discount_amount, tax_amount, tax_rate, total, is_weighted, is_voided,
			voided_by, voided_reason, promotion_id, batch_id, created_at
		FROM transaction_items WHERE transaction_id = $1 ORDER BY created_at`

	rows, err := r.pool.Query(ctx, query, transactionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.TransactionItem
	for rows.Next() {
		var item models.TransactionItem
		err := rows.Scan(
			&item.ID, &item.TransactionID, &item.ProductID, &item.SKU, &item.Name,
			&item.Quantity, &item.UnitPrice, &item.DiscountAmount, &item.TaxAmount,
			&item.TaxRate, &item.Total, &item.IsWeighted, &item.IsVoided,
			&item.VoidedBy, &item.VoidedReason, &item.PromotionID, &item.BatchID,
			&item.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *TransactionRepository) AddPayment(ctx context.Context, payment *models.Payment) error {
	payment.ID = uuid.New()
	payment.CreatedAt = time.Now().UTC()

	query := `
		INSERT INTO transaction_payments (
			id, transaction_id, payment_method, amount, tendered, change_amount,
			status, reference_number, card_last_four, card_brand,
			authorization_code, gift_card_id, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`

	_, err := r.pool.Exec(ctx, query,
		payment.ID, payment.TransactionID, payment.PaymentMethod, payment.Amount,
		payment.Tendered, payment.ChangeAmount, payment.Status, payment.ReferenceNumber,
		payment.CardLastFour, payment.CardBrand, payment.AuthorizationCode,
		payment.GiftCardID, payment.CreatedAt,
	)
	return err
}

func (r *TransactionRepository) GetPayments(ctx context.Context, transactionID uuid.UUID) ([]models.Payment, error) {
	query := `
		SELECT id, transaction_id, payment_method, amount, tendered, change_amount,
			status, reference_number, card_last_four, card_brand,
			authorization_code, gift_card_id, created_at
		FROM transaction_payments WHERE transaction_id = $1 ORDER BY created_at`

	rows, err := r.pool.Query(ctx, query, transactionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []models.Payment
	for rows.Next() {
		var p models.Payment
		err := rows.Scan(
			&p.ID, &p.TransactionID, &p.PaymentMethod, &p.Amount, &p.Tendered,
			&p.ChangeAmount, &p.Status, &p.ReferenceNumber, &p.CardLastFour,
			&p.CardBrand, &p.AuthorizationCode, &p.GiftCardID, &p.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		payments = append(payments, p)
	}
	return payments, nil
}

func (r *TransactionRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status models.TransactionStatus) error {
	now := time.Now().UTC()
	query := `UPDATE transactions SET status = $1, updated_at = $2, completed_at = $3 WHERE id = $4`
	var completedAt *time.Time
	if status == models.StatusCompleted {
		completedAt = &now
	}
	_, err := r.pool.Exec(ctx, query, status, now, completedAt, id)
	return err
}

func (r *TransactionRepository) UpdateTotals(ctx context.Context, id uuid.UUID, subtotal, taxTotal, discountTotal, total float64, itemsCount int) error {
	query := `
		UPDATE transactions
		SET subtotal = $1, tax_total = $2, discount_total = $3, total = $4, items_count = $5, updated_at = $6
		WHERE id = $7`
	_, err := r.pool.Exec(ctx, query, subtotal, taxTotal, discountTotal, total, itemsCount, time.Now().UTC(), id)
	return err
}

func (r *TransactionRepository) ListByStore(ctx context.Context, storeID uuid.UUID, limit, offset int) ([]models.Transaction, int64, error) {
	var total int64
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM transactions WHERE store_id = $1`, storeID,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT id, org_id, store_id, register_id, shift_id, cashier_id,
			transaction_number, status, subtotal, tax_total, discount_total, total,
			currency_code, items_count, is_return, completed_at, created_at
		FROM transactions WHERE store_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`

	rows, err := r.pool.Query(ctx, query, storeID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var txns []models.Transaction
	for rows.Next() {
		var tx models.Transaction
		err := rows.Scan(
			&tx.ID, &tx.OrgID, &tx.StoreID, &tx.RegisterID, &tx.ShiftID,
			&tx.CashierID, &tx.TransactionNumber, &tx.Status, &tx.Subtotal,
			&tx.TaxTotal, &tx.DiscountTotal, &tx.Total, &tx.CurrencyCode,
			&tx.ItemsCount, &tx.IsReturn, &tx.CompletedAt, &tx.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		txns = append(txns, tx)
	}
	return txns, total, nil
}

func generateTransactionNumber(storeID uuid.UUID) string {
	short := storeID.String()[:8]
	ts := time.Now().Format("20060102150405")
	return fmt.Sprintf("TXN-%s-%s", short, ts)
}
