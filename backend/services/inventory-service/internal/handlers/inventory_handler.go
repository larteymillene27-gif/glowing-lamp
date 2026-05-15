package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/inventory-service/internal/models"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/inventory-service/internal/service"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/middleware"
	sharedmodels "github.com/larteymillene27-gif/glowing-lamp/backend/shared/models"
)

type InventoryHandler struct {
	svc *service.InventoryService
}

func NewInventoryHandler(svc *service.InventoryService) *InventoryHandler {
	return &InventoryHandler{svc: svc}
}

func (h *InventoryHandler) GetInventory(w http.ResponseWriter, r *http.Request) {
	warehouseID, err := uuid.Parse(r.URL.Query().Get("warehouse_id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_WAREHOUSE", "valid warehouse_id required")
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	p := sharedmodels.PaginationParams{Page: page, PerPage: perPage}
	p.Normalize()

	items, total, err := h.svc.GetInventory(r.Context(), warehouseID, p.PerPage, p.Offset())
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "FETCH_FAILED", err.Error())
		return
	}

	sharedmodels.RespondPaginated(w, http.StatusOK, items, p.Page, p.PerPage, total)
}

func (h *InventoryHandler) AdjustStock(w http.ResponseWriter, r *http.Request) {
	var req models.StockAdjustment
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	userID := middleware.GetUserID(r.Context())
	if err := h.svc.AdjustStock(r.Context(), req, userID); err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "ADJUST_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "stock adjusted"})
}

func (h *InventoryHandler) GetMovements(w http.ResponseWriter, r *http.Request) {
	warehouseID, err := uuid.Parse(r.URL.Query().Get("warehouse_id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_WAREHOUSE", "valid warehouse_id required")
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	p := sharedmodels.PaginationParams{Page: page, PerPage: perPage}
	p.Normalize()

	movements, total, err := h.svc.GetMovements(r.Context(), warehouseID, p.PerPage, p.Offset())
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "FETCH_FAILED", err.Error())
		return
	}

	sharedmodels.RespondPaginated(w, http.StatusOK, movements, p.Page, p.PerPage, total)
}

func (h *InventoryHandler) GetLowStock(w http.ResponseWriter, r *http.Request) {
	warehouseID, err := uuid.Parse(r.URL.Query().Get("warehouse_id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_WAREHOUSE", "valid warehouse_id required")
		return
	}

	items, err := h.svc.GetLowStock(r.Context(), warehouseID)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "FETCH_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, items)
}

func (h *InventoryHandler) GetExpiring(w http.ResponseWriter, r *http.Request) {
	warehouseID, err := uuid.Parse(r.URL.Query().Get("warehouse_id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_WAREHOUSE", "valid warehouse_id required")
		return
	}

	days, _ := strconv.Atoi(r.URL.Query().Get("days"))

	batches, err := h.svc.GetExpiring(r.Context(), warehouseID, days)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "FETCH_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, batches)
}

func (h *InventoryHandler) StockCount(w http.ResponseWriter, r *http.Request) {
	var req models.StockCountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	userID := middleware.GetUserID(r.Context())

	for _, item := range req.Items {
		adj := models.StockAdjustment{
			ProductID:    item.ProductID,
			WarehouseID:  req.WarehouseID,
			Quantity:     item.CountedQty,
			MovementType: "adjustment_add",
			Reason:       "stock count adjustment",
		}
		if err := h.svc.AdjustStock(r.Context(), adj, userID); err != nil {
			sharedmodels.RespondError(w, http.StatusInternalServerError, "COUNT_FAILED", err.Error())
			return
		}
	}

	sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "stock count completed"})
}
