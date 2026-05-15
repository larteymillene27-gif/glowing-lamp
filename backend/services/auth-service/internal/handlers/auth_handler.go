package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/auth-service/internal/models"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/auth-service/internal/service"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/middleware"
	sharedmodels "github.com/larteymillene27-gif/glowing-lamp/backend/shared/models"
)

type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	resp, err := h.svc.Login(r.Context(), req)
	if err != nil {
		status := http.StatusUnauthorized
		if err == service.ErrAccountLocked {
			status = http.StatusForbidden
		}
		sharedmodels.RespondError(w, status, "AUTH_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, resp)
}

func (h *AuthHandler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	user, err := h.svc.Register(r.Context(), req)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "REGISTER_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusCreated, user)
}

func (h *AuthHandler) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	user, err := h.svc.GetUser(r.Context(), userID)
	if err != nil {
		sharedmodels.RespondError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		return
	}
	sharedmodels.RespondJSON(w, http.StatusOK, user)
}

func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	var req models.ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	userID := middleware.GetUserID(r.Context())
	if err := h.svc.ChangePassword(r.Context(), userID, req); err != nil {
		status := http.StatusInternalServerError
		if err == service.ErrPasswordMismatch {
			status = http.StatusBadRequest
		}
		sharedmodels.RespondError(w, status, "PASSWORD_CHANGE_FAILED", err.Error())
		return
	}

	sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "password changed"})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, _ *http.Request) {
	sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "logged out"})
}

func (h *AuthHandler) RefreshToken(w http.ResponseWriter, _ *http.Request) {
	sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "token refreshed"})
}

func (h *AuthHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	orgID := middleware.GetOrgID(r.Context())
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	p := sharedmodels.PaginationParams{Page: page, PerPage: perPage}
	p.Normalize()

	users, total, err := h.svc.ListUsers(r.Context(), orgID, p.PerPage, p.Offset())
	if err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "LIST_FAILED", err.Error())
		return
	}
	sharedmodels.RespondPaginated(w, http.StatusOK, users, p.Page, p.PerPage, total)
}

func (h *AuthHandler) UpdateUserRole(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_ID", "invalid user ID")
		return
	}

	var req models.UpdateRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sharedmodels.RespondError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	if err := h.svc.UpdateRole(r.Context(), id, req.Role); err != nil {
		sharedmodels.RespondError(w, http.StatusInternalServerError, "UPDATE_FAILED", err.Error())
		return
	}
	sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "role updated"})
}
