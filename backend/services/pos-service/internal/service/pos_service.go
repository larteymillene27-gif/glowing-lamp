package service

import (
	"context"
	"errors"
	"math"

	"github.com/google/uuid"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/pos-service/internal/models"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/pos-service/internal/repository"
)

var (
	ErrTransactionNotFound = errors.New("transaction not found")
	ErrInvalidStatus       = errors.New("invalid transaction status for this operation")
	ErrInsufficientPayment = errors.New("insufficient payment amount")
	ErrShiftNotOpen        = errors.New("no open shift found")
)

type POSService struct {
	transactionRepo *repository.TransactionRepository
	registerRepo    *repository.RegisterRepository
	shiftRepo       *repository.ShiftRepository
}

func NewPOSService(
	transactionRepo *repository.TransactionRepository,
	registerRepo *repository.RegisterRepository,
	shiftRepo *repository.ShiftRepository,
) *POSService {
	return &POSService{
		transactionRepo: transactionRepo,
		registerRepo:    registerRepo,
		shiftRepo:       shiftRepo,
	}
}

func (s *POSService) CreateTransaction(ctx context.Context, req models.CreateTransactionRequest, cashierID, orgID uuid.UUID) (*models.Transaction, error) {
	tx := &models.Transaction{
		OrgID:        orgID,
		StoreID:      req.StoreID,
		RegisterID:   req.RegisterID,
		ShiftID:      req.ShiftID,
		CashierID:    cashierID,
		CustomerID:   req.CustomerID,
		CurrencyCode: "USD",
	}

	if err := s.transactionRepo.Create(ctx, tx); err != nil {
		return nil, err
	}
	return tx, nil
}

func (s *POSService) GetTransaction(ctx context.Context, id uuid.UUID) (*models.Transaction, error) {
	tx, err := s.transactionRepo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrTransactionNotFound
	}
	return tx, nil
}

func (s *POSService) ListTransactions(ctx context.Context, storeID uuid.UUID, limit, offset int) ([]models.Transaction, int64, error) {
	return s.transactionRepo.ListByStore(ctx, storeID, limit, offset)
}

func (s *POSService) AddItem(ctx context.Context, transactionID uuid.UUID, req models.AddItemRequest) (*models.TransactionItem, error) {
	tx, err := s.transactionRepo.GetByID(ctx, transactionID)
	if err != nil {
		return nil, ErrTransactionNotFound
	}
	if tx.Status != models.StatusInProgress {
		return nil, ErrInvalidStatus
	}

	taxAmount := roundTo(req.Quantity*req.UnitPrice*req.TaxRate, 4)
	lineTotal := roundTo(req.Quantity*req.UnitPrice+taxAmount, 4)

	item := &models.TransactionItem{
		TransactionID: transactionID,
		ProductID:     req.ProductID,
		SKU:           req.SKU,
		Name:          req.Name,
		Quantity:      req.Quantity,
		UnitPrice:     req.UnitPrice,
		TaxAmount:     taxAmount,
		TaxRate:       req.TaxRate,
		Total:         lineTotal,
		IsWeighted:    req.IsWeighted,
	}

	if err := s.transactionRepo.AddItem(ctx, item); err != nil {
		return nil, err
	}

	if err := s.recalculateTotals(ctx, transactionID); err != nil {
		return nil, err
	}

	return item, nil
}

func (s *POSService) RemoveItem(ctx context.Context, transactionID, itemID uuid.UUID) error {
	tx, err := s.transactionRepo.GetByID(ctx, transactionID)
	if err != nil {
		return ErrTransactionNotFound
	}
	if tx.Status != models.StatusInProgress {
		return ErrInvalidStatus
	}

	if err := s.transactionRepo.RemoveItem(ctx, transactionID, itemID); err != nil {
		return err
	}
	return s.recalculateTotals(ctx, transactionID)
}

func (s *POSService) AddPayment(ctx context.Context, transactionID uuid.UUID, req models.AddPaymentRequest) (*models.Payment, error) {
	tx, err := s.transactionRepo.GetByID(ctx, transactionID)
	if err != nil {
		return nil, ErrTransactionNotFound
	}
	if tx.Status != models.StatusInProgress {
		return nil, ErrInvalidStatus
	}

	changeAmount := 0.0
	if req.PaymentMethod == models.PaymentCash && req.Tendered > req.Amount {
		changeAmount = roundTo(req.Tendered-req.Amount, 2)
	}

	payment := &models.Payment{
		TransactionID:     transactionID,
		PaymentMethod:     req.PaymentMethod,
		Amount:            req.Amount,
		Tendered:          req.Tendered,
		ChangeAmount:      changeAmount,
		Status:            "captured",
		ReferenceNumber:   req.ReferenceNumber,
		CardLastFour:      req.CardLastFour,
		CardBrand:         req.CardBrand,
		AuthorizationCode: req.AuthorizationCode,
		GiftCardID:        req.GiftCardID,
	}

	if err := s.transactionRepo.AddPayment(ctx, payment); err != nil {
		return nil, err
	}
	return payment, nil
}

func (s *POSService) CompleteTransaction(ctx context.Context, transactionID uuid.UUID) (*models.Transaction, error) {
	tx, err := s.transactionRepo.GetByID(ctx, transactionID)
	if err != nil {
		return nil, ErrTransactionNotFound
	}
	if tx.Status != models.StatusInProgress {
		return nil, ErrInvalidStatus
	}

	totalPaid := 0.0
	for _, p := range tx.Payments {
		totalPaid += p.Amount
	}
	if totalPaid < tx.Total {
		return nil, ErrInsufficientPayment
	}

	if err := s.transactionRepo.UpdateStatus(ctx, transactionID, models.StatusCompleted); err != nil {
		return nil, err
	}

	return s.transactionRepo.GetByID(ctx, transactionID)
}

func (s *POSService) VoidTransaction(ctx context.Context, transactionID uuid.UUID) error {
	tx, err := s.transactionRepo.GetByID(ctx, transactionID)
	if err != nil {
		return ErrTransactionNotFound
	}
	if tx.Status != models.StatusInProgress && tx.Status != models.StatusSuspended {
		return ErrInvalidStatus
	}
	return s.transactionRepo.UpdateStatus(ctx, transactionID, models.StatusVoided)
}

func (s *POSService) SuspendTransaction(ctx context.Context, transactionID uuid.UUID) error {
	tx, err := s.transactionRepo.GetByID(ctx, transactionID)
	if err != nil {
		return ErrTransactionNotFound
	}
	if tx.Status != models.StatusInProgress {
		return ErrInvalidStatus
	}
	return s.transactionRepo.UpdateStatus(ctx, transactionID, models.StatusSuspended)
}

func (s *POSService) ResumeTransaction(ctx context.Context, transactionID uuid.UUID) error {
	tx, err := s.transactionRepo.GetByID(ctx, transactionID)
	if err != nil {
		return ErrTransactionNotFound
	}
	if tx.Status != models.StatusSuspended {
		return ErrInvalidStatus
	}
	return s.transactionRepo.UpdateStatus(ctx, transactionID, models.StatusInProgress)
}

func (s *POSService) RefundTransaction(ctx context.Context, transactionID uuid.UUID, req models.RefundRequest) (*models.Transaction, error) {
	tx, err := s.transactionRepo.GetByID(ctx, transactionID)
	if err != nil {
		return nil, ErrTransactionNotFound
	}
	if tx.Status != models.StatusCompleted {
		return nil, ErrInvalidStatus
	}
	if err := s.transactionRepo.UpdateStatus(ctx, transactionID, models.StatusRefunded); err != nil {
		return nil, err
	}
	return s.transactionRepo.GetByID(ctx, transactionID)
}

func (s *POSService) OpenShift(ctx context.Context, req models.OpenShiftRequest, cashierID uuid.UUID) (*models.CashierShift, error) {
	shift := &models.CashierShift{
		RegisterID:    req.RegisterID,
		CashierID:     cashierID,
		StoreID:       req.StoreID,
		OpeningAmount: req.OpeningAmount,
	}
	if err := s.shiftRepo.OpenShift(ctx, shift); err != nil {
		return nil, err
	}
	return shift, nil
}

func (s *POSService) CloseShift(ctx context.Context, shiftID uuid.UUID, req models.CloseShiftRequest) (*models.CashierShift, error) {
	if err := s.shiftRepo.CloseShift(ctx, shiftID, req.ClosingAmount, req.Notes); err != nil {
		return nil, err
	}
	return s.shiftRepo.GetByID(ctx, shiftID)
}

func (s *POSService) GetShift(ctx context.Context, shiftID uuid.UUID) (*models.CashierShift, error) {
	return s.shiftRepo.GetByID(ctx, shiftID)
}

func (s *POSService) GetCurrentShift(ctx context.Context, registerID uuid.UUID) (*models.CashierShift, error) {
	return s.shiftRepo.GetCurrentByRegister(ctx, registerID)
}

func (s *POSService) CashDrop(ctx context.Context, shiftID, userID uuid.UUID, req models.CashDropRequest) (*models.CashDrop, error) {
	drop := &models.CashDrop{
		ShiftID:     shiftID,
		Amount:      req.Amount,
		PerformedBy: userID,
		Notes:       req.Notes,
	}
	if err := s.shiftRepo.AddCashDrop(ctx, drop); err != nil {
		return nil, err
	}
	return drop, nil
}

func (s *POSService) GetShiftSummary(ctx context.Context, shiftID uuid.UUID) (*models.ShiftSummary, error) {
	shift, err := s.shiftRepo.GetByID(ctx, shiftID)
	if err != nil {
		return nil, err
	}
	drops, err := s.shiftRepo.GetCashDrops(ctx, shiftID)
	if err != nil {
		return nil, err
	}
	return &models.ShiftSummary{
		Shift:     *shift,
		CashDrops: drops,
	}, nil
}

func (s *POSService) ListRegisters(ctx context.Context, storeID uuid.UUID) ([]models.Register, error) {
	return s.registerRepo.ListByStore(ctx, storeID)
}

func (s *POSService) CreateRegister(ctx context.Context, req models.CreateRegisterRequest) (*models.Register, error) {
	reg := &models.Register{
		StoreID:        req.StoreID,
		RegisterNumber: req.RegisterNumber,
		Name:           req.Name,
		IsSelfCheckout: req.IsSelfCheckout,
		HardwareConfig: req.HardwareConfig,
	}
	if err := s.registerRepo.Create(ctx, reg); err != nil {
		return nil, err
	}
	return reg, nil
}

func (s *POSService) GetRegister(ctx context.Context, id uuid.UUID) (*models.Register, error) {
	return s.registerRepo.GetByID(ctx, id)
}

func (s *POSService) UpdateRegister(ctx context.Context, id uuid.UUID, req models.UpdateRegisterRequest) error {
	return s.registerRepo.Update(ctx, id, &req)
}

func (s *POSService) recalculateTotals(ctx context.Context, transactionID uuid.UUID) error {
	items, err := s.transactionRepo.GetItems(ctx, transactionID)
	if err != nil {
		return err
	}

	var subtotal, taxTotal, discountTotal float64
	count := 0
	for _, item := range items {
		if item.IsVoided {
			continue
		}
		subtotal += item.Quantity * item.UnitPrice
		taxTotal += item.TaxAmount
		discountTotal += item.DiscountAmount
		count++
	}

	total := roundTo(subtotal+taxTotal-discountTotal, 4)
	return s.transactionRepo.UpdateTotals(ctx, transactionID, roundTo(subtotal, 4), roundTo(taxTotal, 4), roundTo(discountTotal, 4), total, count)
}

func roundTo(val float64, places int) float64 {
	pow := math.Pow(10, float64(places))
	return math.Round(val*pow) / pow
}
