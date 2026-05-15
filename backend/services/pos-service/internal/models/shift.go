package models

import (
	"time"

	"github.com/google/uuid"
)

type ShiftStatus string

const (
	ShiftOpen        ShiftStatus = "open"
	ShiftClosed      ShiftStatus = "closed"
	ShiftBalanced    ShiftStatus = "balanced"
	ShiftDiscrepancy ShiftStatus = "discrepancy"
)

type CashierShift struct {
	ID             uuid.UUID   `json:"id"`
	RegisterID     uuid.UUID   `json:"register_id"`
	CashierID      uuid.UUID   `json:"cashier_id"`
	StoreID        uuid.UUID   `json:"store_id"`
	Status         ShiftStatus `json:"status"`
	OpeningAmount  float64     `json:"opening_amount"`
	ClosingAmount  *float64    `json:"closing_amount,omitempty"`
	ExpectedAmount *float64    `json:"expected_amount,omitempty"`
	CashDropsTotal float64     `json:"cash_drops_total"`
	Discrepancy    *float64    `json:"discrepancy,omitempty"`
	OpenedAt       time.Time   `json:"opened_at"`
	ClosedAt       *time.Time  `json:"closed_at,omitempty"`
	Notes          string      `json:"notes,omitempty"`
}

type OpenShiftRequest struct {
	RegisterID    uuid.UUID `json:"register_id"`
	StoreID       uuid.UUID `json:"store_id"`
	OpeningAmount float64   `json:"opening_amount"`
}

type CloseShiftRequest struct {
	ClosingAmount float64 `json:"closing_amount"`
	Notes         string  `json:"notes,omitempty"`
}

type CashDropRequest struct {
	Amount float64 `json:"amount"`
	Notes  string  `json:"notes,omitempty"`
}

type CashDrop struct {
	ID          uuid.UUID `json:"id"`
	ShiftID     uuid.UUID `json:"shift_id"`
	Amount      float64   `json:"amount"`
	PerformedBy uuid.UUID `json:"performed_by"`
	VerifiedBy  *uuid.UUID `json:"verified_by,omitempty"`
	Notes       string    `json:"notes,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type ShiftSummary struct {
	Shift             CashierShift `json:"shift"`
	TransactionCount  int          `json:"transaction_count"`
	TotalSales        float64      `json:"total_sales"`
	TotalRefunds      float64      `json:"total_refunds"`
	TotalVoids        float64      `json:"total_voids"`
	CashTotal         float64      `json:"cash_total"`
	CardTotal         float64      `json:"card_total"`
	OtherTotal        float64      `json:"other_total"`
	ItemsSold         int          `json:"items_sold"`
	CashDrops         []CashDrop   `json:"cash_drops"`
	AverageBasketSize float64      `json:"average_basket_size"`
}

type Register struct {
	ID             uuid.UUID `json:"id"`
	StoreID        uuid.UUID `json:"store_id"`
	RegisterNumber int       `json:"register_number"`
	Name           string    `json:"name"`
	IsSelfCheckout bool      `json:"is_self_checkout"`
	IsActive       bool      `json:"is_active"`
	HardwareConfig map[string]interface{} `json:"hardware_config"`
	CreatedAt      time.Time `json:"created_at"`
}

type CreateRegisterRequest struct {
	StoreID        uuid.UUID              `json:"store_id"`
	RegisterNumber int                    `json:"register_number"`
	Name           string                 `json:"name"`
	IsSelfCheckout bool                   `json:"is_self_checkout"`
	HardwareConfig map[string]interface{} `json:"hardware_config,omitempty"`
}

type UpdateRegisterRequest struct {
	Name           string                 `json:"name,omitempty"`
	IsSelfCheckout *bool                  `json:"is_self_checkout,omitempty"`
	IsActive       *bool                  `json:"is_active,omitempty"`
	HardwareConfig map[string]interface{} `json:"hardware_config,omitempty"`
}
