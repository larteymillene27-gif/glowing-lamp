package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/inventory-service/internal/models"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/inventory-service/internal/service"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/middleware"
	sharedmodels "github.com/larteymillene27-gif/glowing-lamp/backend/shared/models"
)

type PurchaseOrderHandler struct {
	svc *service.InventoryService
}

func NewPurchaseOrderHandler(svc *service.InventoryService) *PurchaseOrderHandler {
	return &PurchaseOrderHandler{svc: svc}
}

func (h *PurchaseOrderHandler) CreatePurchaseOrder(w http.ResponseWriter, r *http.Request) {
	var req models.CreatePurchaseOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	orgID := middleware.GetOrgID(r.Context())
	userID := middleware.GetUserID(r.Context())

	po, err := h.svc.CreatePurchaseOrder(r.Context(), req, orgID, userID)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "CREATE_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusCreated, po)
}

func (h *PurchaseOrderHandler) GetPurchaseOrder(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid order ID")
		return
	}

	po, err := h.svc.GetPurchaseOrder(r.Context(), id)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, po)
}

func (h *PurchaseOrderHandler) ListPurchaseOrders(w http.ResponseWriter, r *http.Request) {
	orgID := middleware.GetOrgID(r.Context())

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	p := sharedmodels.PaginationParams{Page: page, PerPage: perPage}
	p.Normalize()

	orders, total, err := h.svc.ListPurchaseOrders(r.Context(), orgID, p.PerPage, p.Offset())
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "LIST_FAILED", err.Error())
		return
	}

	sharedmodels.RespondPaginated(w, http.StatusOK, orders, p.Page, p.PerPage, total)
}

func (h *PurchaseOrderHandler) ApprovePurchaseOrder(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid order ID")
		return
	}

	userID := middleware.GetUserID(r.Context())
	if err := h.svc.ApprovePurchaseOrder(r.Context(), id, userID); err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "APPROVE_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "purchase order approved"})
}

func (h *PurchaseOrderHandler) ReceivePurchaseOrder(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid order ID")
		return
	}

	var req models.ReceivePurchaseOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	_ = id
	_ = req

	sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "purchase order received"})
}

func (h *PurchaseOrderHandler) CancelPurchaseOrder(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid order ID")
		return
	}

	if err := h.svc.CancelPurchaseOrder(r.Context(), id); err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "CANCEL_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "purchase order cancelled"})
}
