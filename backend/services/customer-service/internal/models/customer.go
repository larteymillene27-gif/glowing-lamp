package models

import (
	"time"

	"github.com/google/uuid"
)

type Customer struct {
	ID               uuid.UUID              `json:"id"`
	OrgID            uuid.UUID              `json:"org_id"`
	MemberNumber     string                 `json:"member_number"`
	Email            string                 `json:"email,omitempty"`
	Phone            string                 `json:"phone,omitempty"`
	FirstName        string                 `json:"first_name"`
	LastName         string                 `json:"last_name"`
	DateOfBirth      *time.Time             `json:"date_of_birth,omitempty"`
	LoyaltyTier      string                 `json:"loyalty_tier"`
	LoyaltyPoints    int                    `json:"loyalty_points"`
	LifetimePoints   int                    `json:"lifetime_points"`
	CashbackBalance  float64                `json:"cashback_balance"`
	TotalSpent       float64                `json:"total_spent"`
	VisitCount       int                    `json:"visit_count"`
	LastVisitAt      *time.Time             `json:"last_visit_at,omitempty"`
	Preferences      map[string]interface{} `json:"preferences,omitempty"`
	MarketingConsent bool                   `json:"marketing_consent"`
	IsActive         bool                   `json:"is_active"`
	CreatedAt        time.Time              `json:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at"`
}

type CreateCustomerRequest struct {
	Email            string     `json:"email,omitempty"`
	Phone            string     `json:"phone,omitempty"`
	FirstName        string     `json:"first_name"`
	LastName         string     `json:"last_name"`
	DateOfBirth      *time.Time `json:"date_of_birth,omitempty"`
	MarketingConsent bool       `json:"marketing_consent"`
}

type LoyaltyTransaction struct {
	ID               uuid.UUID  `json:"id"`
	CustomerID       uuid.UUID  `json:"customer_id"`
	TransactionID    *uuid.UUID `json:"transaction_id,omitempty"`
	PointsEarned     int        `json:"points_earned"`
	PointsRedeemed   int        `json:"points_redeemed"`
	CashbackEarned   float64    `json:"cashback_earned"`
	CashbackRedeemed float64    `json:"cashback_redeemed"`
	Description      string     `json:"description"`
	CreatedAt        time.Time  `json:"created_at"`
}

type EarnPointsRequest struct {
	TransactionID *uuid.UUID `json:"transaction_id,omitempty"`
	Points        int        `json:"points"`
	Cashback      float64    `json:"cashback"`
	Description   string     `json:"description"`
}

type RedeemPointsRequest struct {
	Points      int     `json:"points"`
	Cashback    float64 `json:"cashback"`
	Description string  `json:"description"`
}

type LoyaltyBalance struct {
	CustomerID      uuid.UUID `json:"customer_id"`
	MemberNumber    string    `json:"member_number"`
	LoyaltyTier     string    `json:"loyalty_tier"`
	Points          int       `json:"points"`
	LifetimePoints  int       `json:"lifetime_points"`
	CashbackBalance float64   `json:"cashback_balance"`
}
