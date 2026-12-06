package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/narrr21/ghostrider/internal/domain"
	"github.com/narrr21/ghostrider/internal/repository"
	"github.com/narrr21/ghostrider/internal/service"
)

type requestTripRequest struct {
	PickupLat  float64 `json:"pickup_lat"`
	PickupLng  float64 `json:"pickup_lng"`
	DropoffLat float64 `json:"dropoff_lat"`
	DropoffLng float64 `json:"dropoff_lng"`
}

type transitionRequest struct {
	Status  domain.TripStatus `json:"status"`
	Version int64             `json:"version"`
}

type assignRequest struct {
	DriverID string `json:"driver_id"`
}

type TripHandler struct {
	service *service.TripService
}

func NewTripHandler(service *service.TripService) *TripHandler {
	return &TripHandler{service: service}
}

func (h *TripHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/trips" {
		h.requestTrip(w, r)
		return
	}

	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 || parts[0] != "trips" {
		writeError(w, http.StatusNotFound, "not_found", "route not found")
		return
	}

	tripID := parts[1]
	switch parts[2] {
	case "transition":
		h.transition(w, r, tripID)
	case "assign":
		h.assign(w, r, tripID)
	default:
		writeError(w, http.StatusNotFound, "not_found", "route not found")
	}
}

func (h *TripHandler) requestTrip(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	riderID := r.Header.Get("X-User-ID")
	idempotencyKey := r.Header.Get("Idempotency-Key")
	var req requestTripRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid JSON body")
		return
	}
	trip, err := h.service.Request(r.Context(), riderID, idempotencyKey,
		req.PickupLat, req.PickupLng, req.DropoffLat, req.DropoffLng)
	h.writeTripResult(w, err, trip, http.StatusCreated)
}

func (h *TripHandler) transition(w http.ResponseWriter, r *http.Request, tripID string) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	var req transitionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid JSON body")
		return
	}
	trip, err := h.service.Transition(r.Context(), tripID, req.Status, req.Version)
	h.writeTripResult(w, err, trip, http.StatusOK)
}

func (h *TripHandler) assign(w http.ResponseWriter, r *http.Request, tripID string) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	var req assignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid JSON body")
		return
	}
	trip, err := h.service.AssignDriver(r.Context(), tripID, req.DriverID)
	h.writeTripResult(w, err, trip, http.StatusOK)
}

func (h *TripHandler) writeTripResult(w http.ResponseWriter, err error, trip domain.Trip, successStatus int) {
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			writeError(w, http.StatusNotFound, "not_found", "resource not found")
		case errors.Is(err, repository.ErrOptimisticLock):
			writeError(w, http.StatusConflict, "version_conflict", "trip version conflict")
		case errors.Is(err, service.ErrInvalidTripTransition):
			writeError(w, http.StatusConflict, "invalid_transition", "invalid trip state transition")
		case err.Error() == "coordinates out of range":
			writeError(w, http.StatusBadRequest, "invalid_coordinates", err.Error())
		case err.Error() == "idempotency key is required":
			writeError(w, http.StatusBadRequest, "idempotency_key_required", err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "internal_error", "failed to process trip")
		}
		return
	}
	writeJSON(w, successStatus, trip)
}
