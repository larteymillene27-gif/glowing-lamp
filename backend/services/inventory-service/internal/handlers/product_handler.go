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

type ProductHandler struct {
	svc *service.InventoryService
}

func NewProductHandler(svc *service.InventoryService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req models.CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	orgID := middleware.GetOrgID(r.Context())
	product, err := h.svc.CreateProduct(r.Context(), req, orgID)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "CREATE_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusCreated, product)
}

func (h *ProductHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid product ID")
		return
	}

	product, err := h.svc.GetProduct(r.Context(), id)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, product)
}

func (h *ProductHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	orgID := middleware.GetOrgID(r.Context())

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	p := sharedmodels.PaginationParams{Page: page, PerPage: perPage}
	p.Normalize()

	products, total, err := h.svc.ListProducts(r.Context(), orgID, p.PerPage, p.Offset())
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "LIST_FAILED", err.Error())
		return
	}

	sharedmodels.RespondPaginated(w, http.StatusOK, products, p.Page, p.PerPage, total)
}

func (h *ProductHandler) SearchProducts(w http.ResponseWriter, r *http.Request) {
	orgID := middleware.GetOrgID(r.Context())
	query := r.URL.Query().Get("q")
	if query == "" {
		sharedmodels.RespondError(w, http.StatusBadRequest, "MISSING_QUERY", "search query required")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	products, err := h.svc.SearchProducts(r.Context(), orgID, query, limit)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "SEARCH_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, products)
}

func (h *ProductHandler) GetByBarcode(w http.ResponseWriter, r *http.Request) {
	barcode := chi.URLParam(r, "barcode")
	product, err := h.svc.GetProductByBarcode(r.Context(), barcode)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusNotFound, "NOT_FOUND", "product not found")
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, product)
}

func (h *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid product ID")
		return
	}

	var product models.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	if err := h.svc.UpdateProduct(r.Context(), id, &product); err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "UPDATE_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "product updated"})
}
