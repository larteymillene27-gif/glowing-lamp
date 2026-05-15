package models

import (
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID              uuid.UUID              `json:"id"`
	OrgID           uuid.UUID              `json:"org_id"`
	SKU             string                 `json:"sku"`
	Barcode         string                 `json:"barcode,omitempty"`
	Name            string                 `json:"name"`
	Description     string                 `json:"description,omitempty"`
	CategoryID      *uuid.UUID             `json:"category_id,omitempty"`
	Brand           string                 `json:"brand,omitempty"`
	Manufacturer    string                 `json:"manufacturer,omitempty"`
	UnitOfMeasure   string                 `json:"unit_of_measure"`
	WeightGrams     float64                `json:"weight_grams,omitempty"`
	IsWeighted      bool                   `json:"is_weighted"`
	IsTaxable       bool                   `json:"is_taxable"`
	TaxCategory     string                 `json:"tax_category"`
	IsActive        bool                   `json:"is_active"`
	IsAgeRestricted bool                   `json:"is_age_restricted"`
	MinAge          int                    `json:"min_age,omitempty"`
	ImageURL        string                 `json:"image_url,omitempty"`
	Attributes      map[string]interface{} `json:"attributes,omitempty"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
}

type CreateProductRequest struct {
	SKU             string                 `json:"sku"`
	Barcode         string                 `json:"barcode,omitempty"`
	Name            string                 `json:"name"`
	Description     string                 `json:"description,omitempty"`
	CategoryID      *uuid.UUID             `json:"category_id,omitempty"`
	Brand           string                 `json:"brand,omitempty"`
	Manufacturer    string                 `json:"manufacturer,omitempty"`
	UnitOfMeasure   string                 `json:"unit_of_measure"`
	WeightGrams     float64                `json:"weight_grams,omitempty"`
	IsWeighted      bool                   `json:"is_weighted"`
	IsTaxable       bool                   `json:"is_taxable"`
	TaxCategory     string                 `json:"tax_category"`
	IsAgeRestricted bool                   `json:"is_age_restricted"`
	MinAge          int                    `json:"min_age,omitempty"`
	ImageURL        string                 `json:"image_url,omitempty"`
	Price           float64                `json:"price"`
	Cost            float64                `json:"cost,omitempty"`
}

type Inventory struct {
	ID               uuid.UUID `json:"id"`
	ProductID        uuid.UUID `json:"product_id"`
	WarehouseID      uuid.UUID `json:"warehouse_id"`
	QuantityOnHand   float64   `json:"quantity_on_hand"`
	QuantityReserved float64   `json:"quantity_reserved"`
	QuantityOnOrder  float64   `json:"quantity_on_order"`
	ReorderPoint     float64   `json:"reorder_point"`
	ReorderQuantity  float64   `json:"reorder_quantity"`
	MaxStockLevel    float64   `json:"max_stock_level"`
	LastCountedAt    *time.Time `json:"last_counted_at,omitempty"`
	LastReceivedAt   *time.Time `json:"last_received_at,omitempty"`
	UpdatedAt        time.Time `json:"updated_at"`
	ProductName      string    `json:"product_name,omitempty"`
	SKU              string    `json:"sku,omitempty"`
}

type InventoryBatch struct {
	ID             uuid.UUID `json:"id"`
	ProductID      uuid.UUID `json:"product_id"`
	WarehouseID    uuid.UUID `json:"warehouse_id"`
	BatchNumber    string    `json:"batch_number"`
	LotNumber      string    `json:"lot_number,omitempty"`
	Quantity       float64   `json:"quantity"`
	ManufacturedAt *time.Time `json:"manufactured_at,omitempty"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
	ReceivedAt     time.Time `json:"received_at"`
	CostPerUnit    float64   `json:"cost_per_unit"`
	CreatedAt      time.Time `json:"created_at"`
}

type InventoryMovement struct {
	ID            uuid.UUID `json:"id"`
	ProductID     uuid.UUID `json:"product_id"`
	WarehouseID   uuid.UUID `json:"warehouse_id"`
	MovementType  string    `json:"movement_type"`
	Quantity      float64   `json:"quantity"`
	ReferenceType string    `json:"reference_type,omitempty"`
	ReferenceID   *uuid.UUID `json:"reference_id,omitempty"`
	BatchID       *uuid.UUID `json:"batch_id,omitempty"`
	Notes         string    `json:"notes,omitempty"`
	PerformedBy   *uuid.UUID `json:"performed_by,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	ProductName   string    `json:"product_name,omitempty"`
	SKU           string    `json:"sku,omitempty"`
}

type StockAdjustment struct {
	ProductID    uuid.UUID `json:"product_id"`
	WarehouseID  uuid.UUID `json:"warehouse_id"`
	Quantity     float64   `json:"quantity"`
	MovementType string    `json:"movement_type"`
	Reason       string    `json:"reason"`
	BatchID      *uuid.UUID `json:"batch_id,omitempty"`
}

type StockCountRequest struct {
	WarehouseID uuid.UUID        `json:"warehouse_id"`
	Items       []StockCountItem `json:"items"`
}

type StockCountItem struct {
	ProductID     uuid.UUID `json:"product_id"`
	CountedQty    float64   `json:"counted_qty"`
}

type Supplier struct {
	ID           uuid.UUID `json:"id"`
	OrgID        uuid.UUID `json:"org_id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	ContactName  string    `json:"contact_name,omitempty"`
	Email        string    `json:"email,omitempty"`
	Phone        string    `json:"phone,omitempty"`
	AddressLine1 string    `json:"address_line1,omitempty"`
	City         string    `json:"city,omitempty"`
	State        string    `json:"state,omitempty"`
	PostalCode   string    `json:"postal_code,omitempty"`
	CountryCode  string    `json:"country_code,omitempty"`
	PaymentTerms int       `json:"payment_terms"`
	LeadTimeDays int       `json:"lead_time_days"`
	Rating       float64   `json:"rating,omitempty"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type PurchaseOrder struct {
	ID               uuid.UUID           `json:"id"`
	OrgID            uuid.UUID           `json:"org_id"`
	OrderNumber      string              `json:"order_number"`
	SupplierID       uuid.UUID           `json:"supplier_id"`
	WarehouseID      uuid.UUID           `json:"warehouse_id"`
	Status           string              `json:"status"`
	Subtotal         float64             `json:"subtotal"`
	TaxAmount        float64             `json:"tax_amount"`
	ShippingCost     float64             `json:"shipping_cost"`
	Total            float64             `json:"total"`
	CurrencyCode     string              `json:"currency_code"`
	ExpectedDelivery *time.Time          `json:"expected_delivery,omitempty"`
	Notes            string              `json:"notes,omitempty"`
	ApprovedBy       *uuid.UUID          `json:"approved_by,omitempty"`
	ApprovedAt       *time.Time          `json:"approved_at,omitempty"`
	CreatedBy        uuid.UUID           `json:"created_by"`
	Items            []PurchaseOrderItem `json:"items,omitempty"`
	SupplierName     string              `json:"supplier_name,omitempty"`
	CreatedAt        time.Time           `json:"created_at"`
	UpdatedAt        time.Time           `json:"updated_at"`
}

type PurchaseOrderItem struct {
	ID               uuid.UUID `json:"id"`
	PurchaseOrderID  uuid.UUID `json:"purchase_order_id"`
	ProductID        uuid.UUID `json:"product_id"`
	QuantityOrdered  float64   `json:"quantity_ordered"`
	QuantityReceived float64   `json:"quantity_received"`
	UnitCost         float64   `json:"unit_cost"`
	TotalCost        float64   `json:"total_cost"`
	Notes            string    `json:"notes,omitempty"`
	ProductName      string    `json:"product_name,omitempty"`
}

type CreatePurchaseOrderRequest struct {
	SupplierID       uuid.UUID                    `json:"supplier_id"`
	WarehouseID      uuid.UUID                    `json:"warehouse_id"`
	ExpectedDelivery *time.Time                   `json:"expected_delivery,omitempty"`
	Notes            string                       `json:"notes,omitempty"`
	Items            []CreatePurchaseOrderItem     `json:"items"`
}

type CreatePurchaseOrderItem struct {
	ProductID uuid.UUID `json:"product_id"`
	Quantity  float64   `json:"quantity"`
	UnitCost  float64   `json:"unit_cost"`
}

type ReceivePurchaseOrderRequest struct {
	Items []ReceiveItem `json:"items"`
}

type ReceiveItem struct {
	PurchaseOrderItemID uuid.UUID `json:"purchase_order_item_id"`
	QuantityReceived    float64   `json:"quantity_received"`
	BatchNumber         string    `json:"batch_number,omitempty"`
	ExpiresAt           *time.Time `json:"expires_at,omitempty"`
}
