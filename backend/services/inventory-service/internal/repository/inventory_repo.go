package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/inventory-service/internal/models"
)

type InventoryRepository struct {
	pool *pgxpool.Pool
}

func NewInventoryRepository(pool *pgxpool.Pool) *InventoryRepository {
	return &InventoryRepository{pool: pool}
}

func (r *InventoryRepository) GetByProductAndWarehouse(ctx context.Context, productID, warehouseID uuid.UUID) (*models.Inventory, error) {
	inv := &models.Inventory{}
	query := `
		SELECT i.id, i.product_id, i.warehouse_id, i.quantity_on_hand, i.quantity_reserved,
			i.quantity_on_order, i.reorder_point, i.reorder_quantity, i.max_stock_level,
			i.last_counted_at, i.last_received_at, i.updated_at, p.name, p.sku
		FROM inventory i JOIN products p ON p.id = i.product_id
		WHERE i.product_id = $1 AND i.warehouse_id = $2`

	err := r.pool.QueryRow(ctx, query, productID, warehouseID).Scan(
		&inv.ID, &inv.ProductID, &inv.WarehouseID, &inv.QuantityOnHand,
		&inv.QuantityReserved, &inv.QuantityOnOrder, &inv.ReorderPoint,
		&inv.ReorderQuantity, &inv.MaxStockLevel, &inv.LastCountedAt,
		&inv.LastReceivedAt, &inv.UpdatedAt, &inv.ProductName, &inv.SKU,
	)
	if err != nil {
		return nil, err
	}
	return inv, nil
}

func (r *InventoryRepository) ListByWarehouse(ctx context.Context, warehouseID uuid.UUID, limit, offset int) ([]models.Inventory, int64, error) {
	var total int64
	r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM inventory WHERE warehouse_id = $1`, warehouseID,
	).Scan(&total)

	query := `
		SELECT i.id, i.product_id, i.warehouse_id, i.quantity_on_hand, i.quantity_reserved,
			i.quantity_on_order, i.reorder_point, i.reorder_quantity, i.max_stock_level,
			i.updated_at, p.name, p.sku
		FROM inventory i JOIN products p ON p.id = i.product_id
		WHERE i.warehouse_id = $1
		ORDER BY p.name LIMIT $2 OFFSET $3`

	rows, err := r.pool.Query(ctx, query, warehouseID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []models.Inventory
	for rows.Next() {
		var inv models.Inventory
		err := rows.Scan(
			&inv.ID, &inv.ProductID, &inv.WarehouseID, &inv.QuantityOnHand,
			&inv.QuantityReserved, &inv.QuantityOnOrder, &inv.ReorderPoint,
			&inv.ReorderQuantity, &inv.MaxStockLevel, &inv.UpdatedAt,
			&inv.ProductName, &inv.SKU,
		)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, inv)
	}
	return items, total, nil
}

func (r *InventoryRepository) AdjustStock(ctx context.Context, adj models.StockAdjustment, userID uuid.UUID) error {
	dbTx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer dbTx.Rollback(ctx)

	_, err = dbTx.Exec(ctx,
		`UPDATE inventory SET quantity_on_hand = quantity_on_hand + $1, updated_at = $2
		 WHERE product_id = $3 AND warehouse_id = $4`,
		adj.Quantity, time.Now().UTC(), adj.ProductID, adj.WarehouseID,
	)
	if err != nil {
		return err
	}

	_, err = dbTx.Exec(ctx,
		`INSERT INTO inventory_movements (id, product_id, warehouse_id, movement_type, quantity, batch_id, notes, performed_by, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		uuid.New(), adj.ProductID, adj.WarehouseID, adj.MovementType,
		adj.Quantity, adj.BatchID, adj.Reason, userID, time.Now().UTC(),
	)
	if err != nil {
		return err
	}

	return dbTx.Commit(ctx)
}

func (r *InventoryRepository) GetMovements(ctx context.Context, warehouseID uuid.UUID, limit, offset int) ([]models.InventoryMovement, int64, error) {
	var total int64
	r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM inventory_movements WHERE warehouse_id = $1`, warehouseID,
	).Scan(&total)

	query := `
		SELECT m.id, m.product_id, m.warehouse_id, m.movement_type, m.quantity,
			m.reference_type, m.reference_id, m.batch_id, m.notes, m.performed_by,
			m.created_at, p.name, p.sku
		FROM inventory_movements m JOIN products p ON p.id = m.product_id
		WHERE m.warehouse_id = $1
		ORDER BY m.created_at DESC LIMIT $2 OFFSET $3`

	rows, err := r.pool.Query(ctx, query, warehouseID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var movements []models.InventoryMovement
	for rows.Next() {
		var m models.InventoryMovement
		err := rows.Scan(
			&m.ID, &m.ProductID, &m.WarehouseID, &m.MovementType, &m.Quantity,
			&m.ReferenceType, &m.ReferenceID, &m.BatchID, &m.Notes, &m.PerformedBy,
			&m.CreatedAt, &m.ProductName, &m.SKU,
		)
		if err != nil {
			return nil, 0, err
		}
		movements = append(movements, m)
	}
	return movements, total, nil
}

func (r *InventoryRepository) GetLowStock(ctx context.Context, warehouseID uuid.UUID) ([]models.Inventory, error) {
	query := `
		SELECT i.id, i.product_id, i.warehouse_id, i.quantity_on_hand,
			i.reorder_point, i.reorder_quantity, i.updated_at, p.name, p.sku
		FROM inventory i JOIN products p ON p.id = i.product_id
		WHERE i.warehouse_id = $1 AND i.quantity_on_hand <= i.reorder_point
		ORDER BY (i.quantity_on_hand / NULLIF(i.reorder_point, 0))`

	rows, err := r.pool.Query(ctx, query, warehouseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.Inventory
	for rows.Next() {
		var inv models.Inventory
		err := rows.Scan(
			&inv.ID, &inv.ProductID, &inv.WarehouseID, &inv.QuantityOnHand,
			&inv.ReorderPoint, &inv.ReorderQuantity, &inv.UpdatedAt,
			&inv.ProductName, &inv.SKU,
		)
		if err != nil {
			return nil, err
		}
		items = append(items, inv)
	}
	return items, nil
}

func (r *InventoryRepository) GetExpiring(ctx context.Context, warehouseID uuid.UUID, withinDays int) ([]models.InventoryBatch, error) {
	query := `
		SELECT id, product_id, warehouse_id, batch_number, lot_number, quantity,
			manufactured_at, expires_at, received_at, cost_per_unit, created_at
		FROM inventory_batches
		WHERE warehouse_id = $1 AND expires_at <= NOW() + ($2 || ' days')::interval AND quantity > 0
		ORDER BY expires_at`

	rows, err := r.pool.Query(ctx, query, warehouseID, withinDays)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var batches []models.InventoryBatch
	for rows.Next() {
		var b models.InventoryBatch
		err := rows.Scan(
			&b.ID, &b.ProductID, &b.WarehouseID, &b.BatchNumber, &b.LotNumber,
			&b.Quantity, &b.ManufacturedAt, &b.ExpiresAt, &b.ReceivedAt,
			&b.CostPerUnit, &b.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		batches = append(batches, b)
	}
	return batches, nil
}
