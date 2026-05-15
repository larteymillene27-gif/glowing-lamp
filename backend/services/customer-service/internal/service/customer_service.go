package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/customer-service/internal/models"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/customer-service/internal/repository"
)

type CustomerService struct {
	customerRepo *repository.CustomerRepository
	loyaltyRepo  *repository.LoyaltyRepository
}

func NewCustomerService(cr *repository.CustomerRepository, lr *repository.LoyaltyRepository) *CustomerService {
	return &CustomerService{customerRepo: cr, loyaltyRepo: lr}
}

func (s *CustomerService) CreateCustomer(ctx context.Context, req models.CreateCustomerRequest, orgID uuid.UUID) (*models.Customer, error) {
	c := &models.Customer{OrgID: orgID, Email: req.Email, Phone: req.Phone, FirstName: req.FirstName, LastName: req.LastName, DateOfBirth: req.DateOfBirth, MarketingConsent: req.MarketingConsent}
	return c, s.customerRepo.Create(ctx, c)
}

func (s *CustomerService) GetCustomer(ctx context.Context, id uuid.UUID) (*models.Customer, error) {
	return s.customerRepo.GetByID(ctx, id)
}

func (s *CustomerService) GetByMemberNumber(ctx context.Context, number string) (*models.Customer, error) {
	return s.customerRepo.GetByMemberNumber(ctx, number)
}

func (s *CustomerService) ListCustomers(ctx context.Context, orgID uuid.UUID, limit, offset int) ([]models.Customer, int64, error) {
	return s.customerRepo.List(ctx, orgID, limit, offset)
}

func (s *CustomerService) SearchCustomers(ctx context.Context, orgID uuid.UUID, q string) ([]models.Customer, error) {
	return s.customerRepo.Search(ctx, orgID, q)
}

func (s *CustomerService) UpdateCustomer(ctx context.Context, id uuid.UUID, c *models.Customer) error {
	return s.customerRepo.Update(ctx, id, c)
}

func (s *CustomerService) GetLoyaltyBalance(ctx context.Context, customerID uuid.UUID) (*models.LoyaltyBalance, error) {
	c, err := s.customerRepo.GetByID(ctx, customerID)
	if err != nil { return nil, err }
	return &models.LoyaltyBalance{CustomerID: c.ID, MemberNumber: c.MemberNumber, LoyaltyTier: c.LoyaltyTier, Points: c.LoyaltyPoints, LifetimePoints: c.LifetimePoints, CashbackBalance: c.CashbackBalance}, nil
}

func (s *CustomerService) EarnPoints(ctx context.Context, customerID uuid.UUID, req models.EarnPointsRequest) error {
	c, err := s.customerRepo.GetByID(ctx, customerID)
	if err != nil { return err }

	lt := &models.LoyaltyTransaction{CustomerID: customerID, TransactionID: req.TransactionID, PointsEarned: req.Points, CashbackEarned: req.Cashback, Description: req.Description}
	if err := s.loyaltyRepo.AddTransaction(ctx, lt); err != nil { return err }

	newPoints := c.LoyaltyPoints + req.Points
	newLifetime := c.LifetimePoints + req.Points
	newCashback := c.CashbackBalance + req.Cashback
	tier := calculateTier(newLifetime)

	return s.customerRepo.UpdateLoyalty(ctx, customerID, newPoints, newLifetime, newCashback, tier)
}

func (s *CustomerService) RedeemPoints(ctx context.Context, customerID uuid.UUID, req models.RedeemPointsRequest) error {
	c, err := s.customerRepo.GetByID(ctx, customerID)
	if err != nil { return err }

	lt := &models.LoyaltyTransaction{CustomerID: customerID, PointsRedeemed: req.Points, CashbackRedeemed: req.Cashback, Description: req.Description}
	if err := s.loyaltyRepo.AddTransaction(ctx, lt); err != nil { return err }

	newPoints := c.LoyaltyPoints - req.Points
	newCashback := c.CashbackBalance - req.Cashback
	return s.customerRepo.UpdateLoyalty(ctx, customerID, newPoints, c.LifetimePoints, newCashback, c.LoyaltyTier)
}

func (s *CustomerService) GetLoyaltyHistory(ctx context.Context, customerID uuid.UUID, limit, offset int) ([]models.LoyaltyTransaction, int64, error) {
	return s.loyaltyRepo.GetHistory(ctx, customerID, limit, offset)
}

func calculateTier(lifetimePoints int) string {
	switch {
	case lifetimePoints >= 100000: return "diamond"
	case lifetimePoints >= 50000: return "platinum"
	case lifetimePoints >= 20000: return "gold"
	case lifetimePoints >= 5000: return "silver"
	default: return "bronze"
	}
}
