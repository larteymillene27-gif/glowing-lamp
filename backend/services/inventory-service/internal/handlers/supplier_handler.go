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

type SupplierHandler struct {
	svc *service.InventoryService
}

func NewSupplierHandler(svc *service.InventoryService) *SupplierHandler {
	return &SupplierHandler{svc: svc}
}

func (h *SupplierHandler) ListSuppliers(w http.ResponseWriter, r *http.Request) {
	orgID := middleware.GetOrgID(r.Context())

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	p := sharedmodels.PaginationParams{Page: page, PerPage: perPage}
	p.Normalize()

	suppliers, total, err := h.svc.ListSuppliers(r.Context(), orgID, p.PerPage, p.Offset())
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "LIST_FAILED", err.Error())
		return
	}

	sharedmodels.RespondPaginated(w, http.StatusOK, suppliers, p.Page, p.PerPage, total)
}

func (h *SupplierHandler) CreateSupplier(w http.ResponseWriter, r *http.Request) {
	var sup models.Supplier
	if err := json.NewDecoder(r.Body).Decode(&sup); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	sup.OrgID = middleware.GetOrgID(r.Context())
	if err := h.svc.CreateSupplier(r.Context(), &sup); err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "CREATE_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusCreated, sup)
}

func (h *SupplierHandler) GetSupplier(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid supplier ID")
		return
	}

	sup, err := h.svc.GetSupplier(r.Context(), id)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, sup)
}

func (h *SupplierHandler) UpdateSupplier(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid supplier ID")
		return
	}

	var sup models.Supplier
	if err := json.NewDecoder(r.Body).Decode(&sup); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	if err := h.svc.UpdateSupplier(r.Context(), id, &sup); err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "UPDATE_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "supplier updated"})
}
