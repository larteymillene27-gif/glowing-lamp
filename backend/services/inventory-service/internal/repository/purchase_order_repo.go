package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/inventory-service/internal/models"
)

type PurchaseOrderRepository struct {
	pool *pgxpool.Pool
}

func NewPurchaseOrderRepository(pool *pgxpool.Pool) *PurchaseOrderRepository {
	return &PurchaseOrderRepository{pool: pool}
}

func (r *PurchaseOrderRepository) Create(ctx context.Context, po *models.PurchaseOrder) error {
	po.ID = uuid.New()
	po.OrderNumber = fmt.Sprintf("PO-%s-%s", po.SupplierID.String()[:8], time.Now().Format("20060102150405"))
	po.Status = "draft"
	po.CreatedAt = time.Now().UTC()
	po.UpdatedAt = po.CreatedAt

	dbTx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer dbTx.Rollback(ctx)

	_, err = dbTx.Exec(ctx,
		`INSERT INTO purchase_orders (id, org_id, order_number, supplier_id, warehouse_id, status,
			subtotal, tax_amount, shipping_cost, total, currency_code, expected_delivery,
			notes, created_by, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`,
		po.ID, po.OrgID, po.OrderNumber, po.SupplierID, po.WarehouseID, po.Status,
		po.Subtotal, po.TaxAmount, po.ShippingCost, po.Total, po.CurrencyCode,
		po.ExpectedDelivery, po.Notes, po.CreatedBy, po.CreatedAt, po.UpdatedAt,
	)
	if err != nil {
		return err
	}

	for i := range po.Items {
		item := &po.Items[i]
		item.ID = uuid.New()
		item.PurchaseOrderID = po.ID

		_, err = dbTx.Exec(ctx,
			`INSERT INTO purchase_order_items (id, purchase_order_id, product_id, quantity_ordered, unit_cost, total_cost, notes)
			 VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			item.ID, item.PurchaseOrderID, item.ProductID,
			item.QuantityOrdered, item.UnitCost, item.TotalCost, item.Notes,
		)
		if err != nil {
			return err
		}
	}

	return dbTx.Commit(ctx)
}

func (r *PurchaseOrderRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.PurchaseOrder, error) {
	po := &models.PurchaseOrder{}
	query := `
		SELECT po.id, po.org_id, po.order_number, po.supplier_id, po.warehouse_id, po.status,
			po.subtotal, po.tax_amount, po.shipping_cost, po.total, po.currency_code,
			po.expected_delivery, po.notes, po.approved_by, po.approved_at, po.created_by,
			po.created_at, po.updated_at, s.name
		FROM purchase_orders po JOIN suppliers s ON s.id = po.supplier_id
		WHERE po.id = $1`

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&po.ID, &po.OrgID, &po.OrderNumber, &po.SupplierID, &po.WarehouseID,
		&po.Status, &po.Subtotal, &po.TaxAmount, &po.ShippingCost, &po.Total,
		&po.CurrencyCode, &po.ExpectedDelivery, &po.Notes, &po.ApprovedBy,
		&po.ApprovedAt, &po.CreatedBy, &po.CreatedAt, &po.UpdatedAt, &po.SupplierName,
	)
	if err != nil {
		return nil, err
	}

	itemsQuery := `
		SELECT poi.id, poi.purchase_order_id, poi.product_id, poi.quantity_ordered,
			poi.quantity_received, poi.unit_cost, poi.total_cost, poi.notes, p.name
		FROM purchase_order_items poi JOIN products p ON p.id = poi.product_id
		WHERE poi.purchase_order_id = $1`

	rows, err := r.pool.Query(ctx, itemsQuery, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item models.PurchaseOrderItem
		err := rows.Scan(&item.ID, &item.PurchaseOrderID, &item.ProductID,
			&item.QuantityOrdered, &item.QuantityReceived, &item.UnitCost,
			&item.TotalCost, &item.Notes, &item.ProductName)
		if err != nil {
			return nil, err
		}
		po.Items = append(po.Items, item)
	}

	return po, nil
}

func (r *PurchaseOrderRepository) List(ctx context.Context, orgID uuid.UUID, limit, offset int) ([]models.PurchaseOrder, int64, error) {
	var total int64
	r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM purchase_orders WHERE org_id = $1`, orgID).Scan(&total)

	query := `
		SELECT po.id, po.org_id, po.order_number, po.supplier_id, po.warehouse_id,
			po.status, po.total, po.currency_code, po.expected_delivery,
			po.created_at, s.name
		FROM purchase_orders po JOIN suppliers s ON s.id = po.supplier_id
		WHERE po.org_id = $1
		ORDER BY po.created_at DESC LIMIT $2 OFFSET $3`

	rows, err := r.pool.Query(ctx, query, orgID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var orders []models.PurchaseOrder
	for rows.Next() {
		var po models.PurchaseOrder
		err := rows.Scan(&po.ID, &po.OrgID, &po.OrderNumber, &po.SupplierID,
			&po.WarehouseID, &po.Status, &po.Total, &po.CurrencyCode,
			&po.ExpectedDelivery, &po.CreatedAt, &po.SupplierName)
		if err != nil {
			return nil, 0, err
		}
		orders = append(orders, po)
	}
	return orders, total, nil
}

func (r *PurchaseOrderRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE purchase_orders SET status = $1, updated_at = $2 WHERE id = $3`,
		status, time.Now().UTC(), id,
	)
	return err
}

func (r *PurchaseOrderRepository) Approve(ctx context.Context, id, approvedBy uuid.UUID) error {
	now := time.Now().UTC()
	_, err := r.pool.Exec(ctx,
		`UPDATE purchase_orders SET status = 'approved', approved_by = $1, approved_at = $2, updated_at = $2 WHERE id = $3`,
		approvedBy, now, id,
	)
	return err
}
