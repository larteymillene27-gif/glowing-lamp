package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/pos-service/internal/models"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/pos-service/internal/service"
	sharedmodels "github.com/larteymillene27-gif/glowing-lamp/backend/shared/models"
)

type RegisterHandler struct {
	svc *service.POSService
}

func NewRegisterHandler(svc *service.POSService) *RegisterHandler {
	return &RegisterHandler{svc: svc}
}

func (h *RegisterHandler) ListRegisters(w http.ResponseWriter, r *http.Request) {
	storeID, err := uuid.Parse(r.URL.Query().Get("store_id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_STORE", "valid store_id required")
		return
	}

	registers, err := h.svc.ListRegisters(r.Context(), storeID)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "LIST_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, registers)
}

func (h *RegisterHandler) CreateRegister(w http.ResponseWriter, r *http.Request) {
	var req models.CreateRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	reg, err := h.svc.CreateRegister(r.Context(), req)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "CREATE_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusCreated, reg)
}

func (h *RegisterHandler) GetRegister(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid register ID")
		return
	}

	reg, err := h.svc.GetRegister(r.Context(), id)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, reg)
}

func (h *RegisterHandler) UpdateRegister(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid register ID")
		return
	}

	var req models.UpdateRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	if err := h.svc.UpdateRegister(r.Context(), id, req); err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "UPDATE_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "register updated"})
}
