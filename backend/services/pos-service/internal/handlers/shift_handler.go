package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/pos-service/internal/models"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/pos-service/internal/service"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/middleware"
	sharedmodels "github.com/larteymillene27-gif/glowing-lamp/backend/shared/models"
)

type ShiftHandler struct {
	svc *service.POSService
}

func NewShiftHandler(svc *service.POSService) *ShiftHandler {
	return &ShiftHandler{svc: svc}
}

func (h *ShiftHandler) OpenShift(w http.ResponseWriter, r *http.Request) {
	var req models.OpenShiftRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	cashierID := middleware.GetUserID(r.Context())
	shift, err := h.svc.OpenShift(r.Context(), req, cashierID)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "OPEN_SHIFT_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusCreated, shift)
}

func (h *ShiftHandler) CloseShift(w http.ResponseWriter, r *http.Request) {
	shiftID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid shift ID")
		return
	}

	var req models.CloseShiftRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	shift, err := h.svc.CloseShift(r.Context(), shiftID, req)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "CLOSE_SHIFT_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, shift)
}

func (h *ShiftHandler) GetShift(w http.ResponseWriter, r *http.Request) {
	shiftID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid shift ID")
		return
	}

	shift, err := h.svc.GetShift(r.Context(), shiftID)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, shift)
}

func (h *ShiftHandler) GetCurrentShift(w http.ResponseWriter, r *http.Request) {
	registerID, err := uuid.Parse(r.URL.Query().Get("register_id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REGISTER", "valid register_id required")
		return
	}

	shift, err := h.svc.GetCurrentShift(r.Context(), registerID)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusNotFound, "NO_OPEN_SHIFT", "no open shift found")
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, shift)
}

func (h *ShiftHandler) CashDrop(w http.ResponseWriter, r *http.Request) {
	shiftID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid shift ID")
		return
	}

	var req models.CashDropRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	userID := middleware.GetUserID(r.Context())
	drop, err := h.svc.CashDrop(r.Context(), shiftID, userID, req)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "CASH_DROP_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusCreated, drop)
}

func (h *ShiftHandler) GetShiftSummary(w http.ResponseWriter, r *http.Request) {
	shiftID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid shift ID")
		return
	}

	summary, err := h.svc.GetShiftSummary(r.Context(), shiftID)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, summary)
}
