package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/pos-service/internal/models"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/pos-service/internal/service"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/middleware"
	sharedmodels "github.com/larteymillene27-gif/glowing-lamp/backend/shared/models"
)

type TransactionHandler struct {
	svc *service.POSService
}

func NewTransactionHandler(svc *service.POSService) *TransactionHandler {
	return &TransactionHandler{svc: svc}
}

func (h *TransactionHandler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var req models.CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	cashierID := middleware.GetUserID(r.Context())
	orgID := middleware.GetOrgID(r.Context())

	tx, err := h.svc.CreateTransaction(r.Context(), req, cashierID, orgID)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "CREATE_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusCreated, tx)
}

func (h *TransactionHandler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid transaction ID")
		return
	}

	tx, err := h.svc.GetTransaction(r.Context(), id)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, tx)
}

func (h *TransactionHandler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	storeID, err := uuid.Parse(r.URL.Query().Get("store_id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_STORE", "valid store_id is required")
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	params := sharedmodels.PaginationParams{Page: page, PerPage: perPage}
	params.Normalize()

	txns, total, err := h.svc.ListTransactions(r.Context(), storeID, params.PerPage, params.Offset())
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "LIST_FAILED", err.Error())
		return
	}

	sharedmodels.RespondPaginated(w, http.StatusOK, txns, params.Page, params.PerPage, total)
}

func (h *TransactionHandler) AddItem(w http.ResponseWriter, r *http.Request) {
	txID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid transaction ID")
		return
	}

	var req models.AddItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	item, err := h.svc.AddItem(r.Context(), txID, req)
	if err != nil {
		status := http.StatusInternalServerError
		if err == service.ErrTransactionNotFound {
			status = http.StatusNotFound
		} else if err == service.ErrInvalidStatus {
			status = http.StatusConflict
		}
		sharedmodels.RespondError(w, status, "ADD_ITEM_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusCreated, item)
}

func (h *TransactionHandler) RemoveItem(w http.ResponseWriter, r *http.Request) {
	txID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid transaction ID")
		return
	}
	itemID, err := uuid.Parse(chi.URLParam(r, "itemId"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ITEM_ID", "invalid item ID")
		return
	}

	if err := h.svc.RemoveItem(r.Context(), txID, itemID); err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "REMOVE_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "item voided"})
}

func (h *TransactionHandler) AddPayment(w http.ResponseWriter, r *http.Request) {
	txID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid transaction ID")
		return
	}

	var req models.AddPaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	payment, err := h.svc.AddPayment(r.Context(), txID, req)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "PAYMENT_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusCreated, payment)
}

func (h *TransactionHandler) CompleteTransaction(w http.ResponseWriter, r *http.Request) {
	txID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid transaction ID")
		return
	}

	tx, err := h.svc.CompleteTransaction(r.Context(), txID)
	if err != nil {
		status := http.StatusInternalServerError
		if err == service.ErrInsufficientPayment {
			status = http.StatusPaymentRequired
		} else if err == service.ErrInvalidStatus {
			status = http.StatusConflict
		}
		sharedmodels.RespondError(w, status, "COMPLETE_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, tx)
}

func (h *TransactionHandler) VoidTransaction(w http.ResponseWriter, r *http.Request) {
	txID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid transaction ID")
		return
	}

	if err := h.svc.VoidTransaction(r.Context(), txID); err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "VOID_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "transaction voided"})
}

func (h *TransactionHandler) SuspendTransaction(w http.ResponseWriter, r *http.Request) {
	txID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid transaction ID")
		return
	}

	if err := h.svc.SuspendTransaction(r.Context(), txID); err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "SUSPEND_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "transaction suspended"})
}

func (h *TransactionHandler) ResumeTransaction(w http.ResponseWriter, r *http.Request) {
	txID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid transaction ID")
		return
	}

	if err := h.svc.ResumeTransaction(r.Context(), txID); err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "RESUME_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "transaction resumed"})
}

func (h *TransactionHandler) RefundTransaction(w http.ResponseWriter, r *http.Request) {
	txID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid transaction ID")
		return
	}

	var req models.RefundRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	tx, err := h.svc.RefundTransaction(r.Context(), txID, req)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "REFUND_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, tx)
}

func (h *TransactionHandler) GetReceipt(w http.ResponseWriter, r *http.Request) {
	txID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid transaction ID")
		return
	}

	tx, err := h.svc.GetTransaction(r.Context(), txID)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		return
	}

	receipt := buildReceipt(tx)
	sharedmodels.RespondJSON(w, http.StatusOK, receipt)
}

func buildReceipt(tx *models.Transaction) *models.Receipt {
	receipt := &models.Receipt{
		TransactionNumber: tx.TransactionNumber,
		Subtotal:          tx.Subtotal,
		TaxTotal:          tx.TaxTotal,
		DiscountTotal:     tx.DiscountTotal,
		Total:             tx.Total,
		LoyaltyEarned:     tx.LoyaltyPointsEarned,
		DateTime:          tx.CreatedAt,
	}

	for _, item := range tx.Items {
		if item.IsVoided {
			continue
		}
		receipt.Items = append(receipt.Items, models.ReceiptItem{
			Name:     item.Name,
			Quantity: item.Quantity,
			Price:    item.UnitPrice,
			Total:    item.Total,
			Discount: item.DiscountAmount,
		})
	}

	for _, p := range tx.Payments {
		receipt.Payments = append(receipt.Payments, models.ReceiptPayment{
			Method: string(p.PaymentMethod),
			Amount: p.Amount,
			Change: p.ChangeAmount,
		})
	}

	return receipt
}
