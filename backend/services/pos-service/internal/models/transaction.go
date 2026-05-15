package models

import (
	"time"

	"github.com/google/uuid"
)

type TransactionStatus string

const (
	StatusInProgress       TransactionStatus = "in_progress"
	StatusCompleted        TransactionStatus = "completed"
	StatusVoided           TransactionStatus = "voided"
	StatusSuspended        TransactionStatus = "suspended"
	StatusRefunded         TransactionStatus = "refunded"
	StatusPartiallyRefunded TransactionStatus = "partially_refunded"
)

type PaymentMethod string

const (
	PaymentCash       PaymentMethod = "cash"
	PaymentCreditCard PaymentMethod = "credit_card"
	PaymentDebitCard  PaymentMethod = "debit_card"
	PaymentNFC        PaymentMethod = "nfc"
	PaymentGiftCard   PaymentMethod = "gift_card"
	PaymentLoyalty    PaymentMethod = "loyalty_points"
	PaymentStoreCredit PaymentMethod = "store_credit"
)

type Transaction struct {
	ID                    uuid.UUID         `json:"id"`
	OrgID                 uuid.UUID         `json:"org_id"`
	StoreID               uuid.UUID         `json:"store_id"`
	RegisterID            uuid.UUID         `json:"register_id"`
	ShiftID               uuid.UUID         `json:"shift_id"`
	CashierID             uuid.UUID         `json:"cashier_id"`
	CustomerID            *uuid.UUID        `json:"customer_id,omitempty"`
	TransactionNumber     string            `json:"transaction_number"`
	Status                TransactionStatus `json:"status"`
	Subtotal              float64           `json:"subtotal"`
	TaxTotal              float64           `json:"tax_total"`
	DiscountTotal         float64           `json:"discount_total"`
	Total                 float64           `json:"total"`
	CurrencyCode          string            `json:"currency_code"`
	ItemsCount            int               `json:"items_count"`
	LoyaltyPointsEarned   int               `json:"loyalty_points_earned"`
	LoyaltyPointsRedeemed int               `json:"loyalty_points_redeemed"`
	IsReturn              bool              `json:"is_return"`
	OriginalTransactionID *uuid.UUID        `json:"original_transaction_id,omitempty"`
	Notes                 string            `json:"notes,omitempty"`
	Items                 []TransactionItem `json:"items,omitempty"`
	Payments              []Payment         `json:"payments,omitempty"`
	CompletedAt           *time.Time        `json:"completed_at,omitempty"`
	CreatedAt             time.Time         `json:"created_at"`
	UpdatedAt             time.Time         `json:"updated_at"`
}

type TransactionItem struct {
	ID             uuid.UUID  `json:"id"`
	TransactionID  uuid.UUID  `json:"transaction_id"`
	ProductID      uuid.UUID  `json:"product_id"`
	SKU            string     `json:"sku"`
	Name           string     `json:"name"`
	Quantity       float64    `json:"quantity"`
	UnitPrice      float64    `json:"unit_price"`
	DiscountAmount float64    `json:"discount_amount"`
	TaxAmount      float64    `json:"tax_amount"`
	TaxRate        float64    `json:"tax_rate"`
	Total          float64    `json:"total"`
	IsWeighted     bool       `json:"is_weighted"`
	IsVoided       bool       `json:"is_voided"`
	VoidedBy       *uuid.UUID `json:"voided_by,omitempty"`
	VoidedReason   string     `json:"voided_reason,omitempty"`
	PromotionID    *uuid.UUID `json:"promotion_id,omitempty"`
	BatchID        *uuid.UUID `json:"batch_id,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

type Payment struct {
	ID                uuid.UUID     `json:"id"`
	TransactionID     uuid.UUID     `json:"transaction_id"`
	PaymentMethod     PaymentMethod `json:"payment_method"`
	Amount            float64       `json:"amount"`
	Tendered          float64       `json:"tendered,omitempty"`
	ChangeAmount      float64       `json:"change_amount"`
	Status            string        `json:"status"`
	ReferenceNumber   string        `json:"reference_number,omitempty"`
	CardLastFour      string        `json:"card_last_four,omitempty"`
	CardBrand         string        `json:"card_brand,omitempty"`
	AuthorizationCode string        `json:"authorization_code,omitempty"`
	GiftCardID        *uuid.UUID    `json:"gift_card_id,omitempty"`
	CreatedAt         time.Time     `json:"created_at"`
}

type CreateTransactionRequest struct {
	StoreID    uuid.UUID  `json:"store_id"`
	RegisterID uuid.UUID  `json:"register_id"`
	ShiftID    uuid.UUID  `json:"shift_id"`
	CustomerID *uuid.UUID `json:"customer_id,omitempty"`
}

type AddItemRequest struct {
	ProductID  uuid.UUID `json:"product_id"`
	SKU        string    `json:"sku"`
	Name       string    `json:"name"`
	Quantity   float64   `json:"quantity"`
	UnitPrice  float64   `json:"unit_price"`
	TaxRate    float64   `json:"tax_rate"`
	IsWeighted bool      `json:"is_weighted"`
}

type AddPaymentRequest struct {
	PaymentMethod     PaymentMethod `json:"payment_method"`
	Amount            float64       `json:"amount"`
	Tendered          float64       `json:"tendered,omitempty"`
	ReferenceNumber   string        `json:"reference_number,omitempty"`
	CardLastFour      string        `json:"card_last_four,omitempty"`
	CardBrand         string        `json:"card_brand,omitempty"`
	AuthorizationCode string        `json:"authorization_code,omitempty"`
	GiftCardID        *uuid.UUID    `json:"gift_card_id,omitempty"`
}

type VoidItemRequest struct {
	Reason string `json:"reason"`
}

type RefundRequest struct {
	Items []RefundItemRequest `json:"items"`
	Reason string             `json:"reason"`
}

type RefundItemRequest struct {
	TransactionItemID uuid.UUID `json:"transaction_item_id"`
	Quantity          float64   `json:"quantity"`
}

type Receipt struct {
	TransactionNumber string            `json:"transaction_number"`
	StoreName         string            `json:"store_name"`
	StoreAddress      string            `json:"store_address"`
	CashierName       string            `json:"cashier_name"`
	Items             []ReceiptItem     `json:"items"`
	Subtotal          float64           `json:"subtotal"`
	TaxTotal          float64           `json:"tax_total"`
	DiscountTotal     float64           `json:"discount_total"`
	Total             float64           `json:"total"`
	Payments          []ReceiptPayment  `json:"payments"`
	LoyaltyEarned     int               `json:"loyalty_earned"`
	DateTime          time.Time         `json:"date_time"`
}

type ReceiptItem struct {
	Name     string  `json:"name"`
	Quantity float64 `json:"quantity"`
	Price    float64 `json:"price"`
	Total    float64 `json:"total"`
	Discount float64 `json:"discount,omitempty"`
}

type ReceiptPayment struct {
	Method string  `json:"method"`
	Amount float64 `json:"amount"`
	Change float64 `json:"change,omitempty"`
}
