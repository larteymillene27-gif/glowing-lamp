package events

import (
	"time"

	"github.com/google/uuid"
)

type EventType string

const (
	TransactionCompleted    EventType = "transaction.completed"
	TransactionVoided       EventType = "transaction.voided"
	TransactionRefunded     EventType = "transaction.refunded"
	InventoryUpdated        EventType = "inventory.updated"
	InventoryLowStock       EventType = "inventory.low_stock"
	InventoryExpiringSoon   EventType = "inventory.expiring_soon"
	PurchaseOrderCreated    EventType = "purchase_order.created"
	PurchaseOrderReceived   EventType = "purchase_order.received"
	PriceUpdated            EventType = "price.updated"
	PromotionActivated      EventType = "promotion.activated"
	PromotionDeactivated    EventType = "promotion.deactivated"
	CustomerCreated         EventType = "customer.created"
	CustomerLoyaltyUpdated  EventType = "customer.loyalty_updated"
	CustomerTierChanged     EventType = "customer.tier_changed"
	ShiftOpened             EventType = "shift.opened"
	ShiftClosed             EventType = "shift.closed"
	CashDropPerformed       EventType = "cash_drop.performed"
	StoreStatusChanged      EventType = "store.status_changed"
	UserAuthenticated       EventType = "user.authenticated"
	UserAuthFailed          EventType = "user.auth_failed"
	AuditEntry              EventType = "audit.entry"
)

type Event struct {
	ID        uuid.UUID   `json:"id"`
	Type      EventType   `json:"type"`
	Source    string      `json:"source"`
	OrgID     uuid.UUID   `json:"org_id"`
	StoreID   uuid.UUID   `json:"store_id,omitempty"`
	UserID    uuid.UUID   `json:"user_id,omitempty"`
	Payload   interface{} `json:"payload"`
	Timestamp time.Time   `json:"timestamp"`
	Version   int         `json:"version"`
}

func NewEvent(eventType EventType, source string, orgID uuid.UUID, payload interface{}) Event {
	return Event{
		ID:        uuid.New(),
		Type:      eventType,
		Source:    source,
		OrgID:     orgID,
		Payload:   payload,
		Timestamp: time.Now().UTC(),
		Version:   1,
	}
}

func (e Event) WithStore(storeID uuid.UUID) Event {
	e.StoreID = storeID
	return e
}

func (e Event) WithUser(userID uuid.UUID) Event {
	e.UserID = userID
	return e
}

type TransactionCompletedPayload struct {
	TransactionID     uuid.UUID `json:"transaction_id"`
	TransactionNumber string    `json:"transaction_number"`
	StoreID           uuid.UUID `json:"store_id"`
	RegisterID        uuid.UUID `json:"register_id"`
	CashierID         uuid.UUID `json:"cashier_id"`
	CustomerID        uuid.UUID `json:"customer_id,omitempty"`
	Total             float64   `json:"total"`
	ItemsCount        int       `json:"items_count"`
	PaymentMethods    []string  `json:"payment_methods"`
}

type InventoryUpdatedPayload struct {
	ProductID     uuid.UUID `json:"product_id"`
	WarehouseID   uuid.UUID `json:"warehouse_id"`
	SKU           string    `json:"sku"`
	PrevQuantity  float64   `json:"prev_quantity"`
	NewQuantity   float64   `json:"new_quantity"`
	MovementType  string    `json:"movement_type"`
	ReferenceID   uuid.UUID `json:"reference_id,omitempty"`
}

type CustomerLoyaltyPayload struct {
	CustomerID   uuid.UUID `json:"customer_id"`
	MemberNumber string    `json:"member_number"`
	PointsEarned int       `json:"points_earned"`
	TotalPoints  int       `json:"total_points"`
	Tier         string    `json:"tier"`
}
