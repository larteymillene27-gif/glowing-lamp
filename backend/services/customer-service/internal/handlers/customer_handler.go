package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/customer-service/internal/models"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/customer-service/internal/service"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/middleware"
	sharedmodels "github.com/larteymillene27-gif/glowing-lamp/backend/shared/models"
)

type CustomerHandler struct {
	svc *service.CustomerService
}

func NewCustomerHandler(svc *service.CustomerService) *CustomerHandler {
	return &CustomerHandler{svc: svc}
}

func (h *CustomerHandler) CreateCustomer(w http.ResponseWriter, r *http.Request) {
	var req models.CreateCustomerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}
	orgID := middleware.GetOrgID(r.Context())
	c, err := h.svc.CreateCustomer(r.Context(), req, orgID)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "CREATE_FAILED", err.Error())
		return
	}
	sharedmodels.RespondJSON(w, http.StatusCreated, c)
}

func (h *CustomerHandler) GetCustomer(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid customer ID")
		return
	}
	c, err := h.svc.GetCustomer(r.Context(), id)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		return
	}
	sharedmodels.RespondJSON(w, http.StatusOK, c)
}

func (h *CustomerHandler) ListCustomers(w http.ResponseWriter, r *http.Request) {
	orgID := middleware.GetOrgID(r.Context())
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	p := sharedmodels.PaginationParams{Page: page, PerPage: perPage}
	p.Normalize()
	customers, total, err := h.svc.ListCustomers(r.Context(), orgID, p.PerPage, p.Offset())
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "LIST_FAILED", err.Error())
		return
	}
	sharedmodels.RespondPaginated(w, http.StatusOK, customers, p.Page, p.PerPage, total)
}

func (h *CustomerHandler) SearchCustomers(w http.ResponseWriter, r *http.Request) {
	orgID := middleware.GetOrgID(r.Context())
	q := r.URL.Query().Get("q")
	customers, err := h.svc.SearchCustomers(r.Context(), orgID, q)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "SEARCH_FAILED", err.Error())
		return
	}
	sharedmodels.RespondJSON(w, http.StatusOK, customers)
}

func (h *CustomerHandler) GetByMemberNumber(w http.ResponseWriter, r *http.Request) {
	number := chi.URLParam(r, "number")
	c, err := h.svc.GetByMemberNumber(r.Context(), number)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		return
	}
	sharedmodels.RespondJSON(w, http.StatusOK, c)
}

func (h *CustomerHandler) UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid customer ID")
		return
	}
	var c models.Customer
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}
	if err := h.svc.UpdateCustomer(r.Context(), id, &c); err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "UPDATE_FAILED", err.Error())
		return
	}
	sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "customer updated"})
}

type LoyaltyHandler struct {
	svc *service.CustomerService
}

func NewLoyaltyHandler(svc *service.CustomerService) *LoyaltyHandler {
	return &LoyaltyHandler{svc: svc}
}

func (h *LoyaltyHandler) GetBalance(w http.ResponseWriter, r *http.Request) {
	id, _ := uuid.Parse(chi.URLParam(r, "customerId"))
	balance, err := h.svc.GetLoyaltyBalance(r.Context(), id)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		return
	}
	sharedmodels.RespondJSON(w, http.StatusOK, balance)
}

func (h *LoyaltyHandler) EarnPoints(w http.ResponseWriter, r *http.Request) {
	id, _ := uuid.Parse(chi.URLParam(r, "customerId"))
	var req models.EarnPointsRequest
	json.NewDecoder(r.Body).Decode(&req)
	if err := h.svc.EarnPoints(r.Context(), id, req); err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "EARN_FAILED", err.Error())
		return
	}
	sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "points earned"})
}

func (h *LoyaltyHandler) RedeemPoints(w http.ResponseWriter, r *http.Request) {
	id, _ := uuid.Parse(chi.URLParam(r, "customerId"))
	var req models.RedeemPointsRequest
	json.NewDecoder(r.Body).Decode(&req)
	if err := h.svc.RedeemPoints(r.Context(), id, req); err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "REDEEM_FAILED", err.Error())
		return
	}
	sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "points redeemed"})
}

func (h *LoyaltyHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	id, _ := uuid.Parse(chi.URLParam(r, "customerId"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	p := sharedmodels.PaginationParams{Page: page, PerPage: perPage}
	p.Normalize()
	txns, total, err := h.svc.GetLoyaltyHistory(r.Context(), id, p.PerPage, p.Offset())
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "FETCH_FAILED", err.Error())
		return
	}
	sharedmodels.RespondPaginated(w, http.StatusOK, txns, p.Page, p.PerPage, total)
}
