package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/narrr21/ghostrider/internal/repository"
	"github.com/narrr21/ghostrider/internal/service"
)

type statusRequest struct {
	Status string `json:"status"`
}

type locationRequest struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type DriverHandler struct {
	service *service.UserService
}

func NewDriverHandler(service *service.UserService) *DriverHandler {
	return &DriverHandler{service: service}
}

func (h *DriverHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 3 || parts[0] != "drivers" {
		writeError(w, http.StatusNotFound, "not_found", "route not found")
		return
	}

	userID := parts[1]
	if r.Header.Get("X-User-ID") != userID {
		writeError(w, http.StatusForbidden, "forbidden", "X-User-ID must match the driver id")
		return
	}

	switch parts[2] {
	case "status":
		h.setStatus(w, r, userID)
	case "location":
		h.updateLocation(w, r, userID)
	default:
		writeError(w, http.StatusNotFound, "not_found", "route not found")
	}
}

func (h *DriverHandler) setStatus(w http.ResponseWriter, r *http.Request, userID string) {
	if r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	var req statusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid JSON body")
		return
	}
	driver, err := h.service.SetDriverStatus(r.Context(), userID, strings.ToLower(strings.TrimSpace(req.Status)))
	h.writeDriverResult(w, err, driver)
}

func (h *DriverHandler) updateLocation(w http.ResponseWriter, r *http.Request, userID string) {
	if r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	var req locationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid JSON body")
		return
	}
	driver, err := h.service.UpdateDriverLocation(r.Context(), userID, req.Latitude, req.Longitude)
	h.writeDriverResult(w, err, driver)
}

func (h *DriverHandler) writeDriverResult(w http.ResponseWriter, err error, driver any) {
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			writeError(w, http.StatusNotFound, "driver_not_found", "driver not found or not online")
		case errors.Is(err, repository.ErrInvalidStatus):
			writeError(w, http.StatusBadRequest, "invalid_status", "status must be online or offline")
		case err.Error() == "coordinates out of range":
			writeError(w, http.StatusBadRequest, "invalid_coordinates", err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "internal_error", "failed to update driver")
		}
		return
	}
	writeJSON(w, http.StatusOK, driver)
}
