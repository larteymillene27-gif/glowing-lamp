package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/inventory-service/internal/models"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/inventory-service/internal/repository"
)

var (
	ErrProductNotFound = errors.New("product not found")
	ErrInvalidQuantity = errors.New("invalid quantity")
)

type InventoryService struct {
	inventoryRepo     *repository.InventoryRepository
	productRepo       *repository.ProductRepository
	supplierRepo      *repository.SupplierRepository
	purchaseOrderRepo *repository.PurchaseOrderRepository
}

func NewInventoryService(
	invRepo *repository.InventoryRepository,
	prodRepo *repository.ProductRepository,
	supRepo *repository.SupplierRepository,
	poRepo *repository.PurchaseOrderRepository,
) *InventoryService {
	return &InventoryService{
		inventoryRepo:     invRepo,
		productRepo:       prodRepo,
		supplierRepo:      supRepo,
		purchaseOrderRepo: poRepo,
	}
}

func (s *InventoryService) CreateProduct(ctx context.Context, req models.CreateProductRequest, orgID uuid.UUID) (*models.Product, error) {
	p := &models.Product{
		OrgID:           orgID,
		SKU:             req.SKU,
		Barcode:         req.Barcode,
		Name:            req.Name,
		Description:     req.Description,
		CategoryID:      req.CategoryID,
		Brand:           req.Brand,
		Manufacturer:    req.Manufacturer,
		UnitOfMeasure:   req.UnitOfMeasure,
		WeightGrams:     req.WeightGrams,
		IsWeighted:      req.IsWeighted,
		IsTaxable:       req.IsTaxable,
		TaxCategory:     req.TaxCategory,
		IsAgeRestricted: req.IsAgeRestricted,
		MinAge:          req.MinAge,
		ImageURL:        req.ImageURL,
	}

	if p.UnitOfMeasure == "" {
		p.UnitOfMeasure = "each"
	}
	if p.TaxCategory == "" {
		p.TaxCategory = "standard"
	}

	if err := s.productRepo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *InventoryService) GetProduct(ctx context.Context, id uuid.UUID) (*models.Product, error) {
	return s.productRepo.GetByID(ctx, id)
}

func (s *InventoryService) GetProductByBarcode(ctx context.Context, barcode string) (*models.Product, error) {
	return s.productRepo.GetByBarcode(ctx, barcode)
}

func (s *InventoryService) ListProducts(ctx context.Context, orgID uuid.UUID, limit, offset int) ([]models.Product, int64, error) {
	return s.productRepo.List(ctx, orgID, limit, offset)
}

func (s *InventoryService) SearchProducts(ctx context.Context, orgID uuid.UUID, query string, limit int) ([]models.Product, error) {
	if limit == 0 {
		limit = 20
	}
	return s.productRepo.Search(ctx, orgID, query, limit)
}

func (s *InventoryService) UpdateProduct(ctx context.Context, id uuid.UUID, p *models.Product) error {
	return s.productRepo.Update(ctx, id, p)
}

func (s *InventoryService) GetInventory(ctx context.Context, warehouseID uuid.UUID, limit, offset int) ([]models.Inventory, int64, error) {
	return s.inventoryRepo.ListByWarehouse(ctx, warehouseID, limit, offset)
}

func (s *InventoryService) AdjustStock(ctx context.Context, adj models.StockAdjustment, userID uuid.UUID) error {
	if adj.Quantity == 0 {
		return ErrInvalidQuantity
	}
	return s.inventoryRepo.AdjustStock(ctx, adj, userID)
}

func (s *InventoryService) GetMovements(ctx context.Context, warehouseID uuid.UUID, limit, offset int) ([]models.InventoryMovement, int64, error) {
	return s.inventoryRepo.GetMovements(ctx, warehouseID, limit, offset)
}

func (s *InventoryService) GetLowStock(ctx context.Context, warehouseID uuid.UUID) ([]models.Inventory, error) {
	return s.inventoryRepo.GetLowStock(ctx, warehouseID)
}

func (s *InventoryService) GetExpiring(ctx context.Context, warehouseID uuid.UUID, days int) ([]models.InventoryBatch, error) {
	if days == 0 {
		days = 30
	}
	return s.inventoryRepo.GetExpiring(ctx, warehouseID, days)
}

func (s *InventoryService) CreateSupplier(ctx context.Context, sup *models.Supplier) error {
	return s.supplierRepo.Create(ctx, sup)
}

func (s *InventoryService) GetSupplier(ctx context.Context, id uuid.UUID) (*models.Supplier, error) {
	return s.supplierRepo.GetByID(ctx, id)
}

func (s *InventoryService) ListSuppliers(ctx context.Context, orgID uuid.UUID, limit, offset int) ([]models.Supplier, int64, error) {
	return s.supplierRepo.List(ctx, orgID, limit, offset)
}

func (s *InventoryService) UpdateSupplier(ctx context.Context, id uuid.UUID, sup *models.Supplier) error {
	return s.supplierRepo.Update(ctx, id, sup)
}

func (s *InventoryService) CreatePurchaseOrder(ctx context.Context, req models.CreatePurchaseOrderRequest, orgID, userID uuid.UUID) (*models.PurchaseOrder, error) {
	po := &models.PurchaseOrder{
		OrgID:            orgID,
		SupplierID:       req.SupplierID,
		WarehouseID:      req.WarehouseID,
		ExpectedDelivery: req.ExpectedDelivery,
		Notes:            req.Notes,
		CurrencyCode:     "USD",
		CreatedBy:        userID,
	}

	var subtotal float64
	for _, item := range req.Items {
		total := item.Quantity * item.UnitCost
		subtotal += total
		po.Items = append(po.Items, models.PurchaseOrderItem{
			ProductID:       item.ProductID,
			QuantityOrdered: item.Quantity,
			UnitCost:        item.UnitCost,
			TotalCost:       total,
		})
	}

	po.Subtotal = subtotal
	po.Total = subtotal

	if err := s.purchaseOrderRepo.Create(ctx, po); err != nil {
		return nil, err
	}
	return po, nil
}

func (s *InventoryService) GetPurchaseOrder(ctx context.Context, id uuid.UUID) (*models.PurchaseOrder, error) {
	return s.purchaseOrderRepo.GetByID(ctx, id)
}

func (s *InventoryService) ListPurchaseOrders(ctx context.Context, orgID uuid.UUID, limit, offset int) ([]models.PurchaseOrder, int64, error) {
	return s.purchaseOrderRepo.List(ctx, orgID, limit, offset)
}

func (s *InventoryService) ApprovePurchaseOrder(ctx context.Context, id, approvedBy uuid.UUID) error {
	return s.purchaseOrderRepo.Approve(ctx, id, approvedBy)
}

func (s *InventoryService) CancelPurchaseOrder(ctx context.Context, id uuid.UUID) error {
	return s.purchaseOrderRepo.UpdateStatus(ctx, id, "cancelled")
}
