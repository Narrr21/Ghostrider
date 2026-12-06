package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/narrr21/ghostrider/internal/domain"
	"github.com/narrr21/ghostrider/internal/service"
)

type registerRequest struct {
	Name string          `json:"name"`
	Role domain.UserRole `json:"role"`
}

type UserHandler struct {
	service *service.UserService
}

func NewUserHandler(service *service.UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.Register(w, r)
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}

	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid JSON body")
		return
	}

	user, err := h.service.Register(r.Context(), req.Name, req.Role)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidRole):
			writeError(w, http.StatusBadRequest, "invalid_role", "role must be rider or driver")
		case err.Error() == "name is required":
			writeError(w, http.StatusBadRequest, "invalid_name", err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "internal_error", "failed to create user")
		}
		return
	}
	writeJSON(w, http.StatusCreated, user)
}
