package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/narrr21/ghostrider/internal/domain"
	"github.com/narrr21/ghostrider/internal/matching"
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
	matcher *matching.Pool
	history *service.HistoryService
}

func NewTripHandler(service *service.TripService, matcher ...*matching.Pool) *TripHandler {
	handler := &TripHandler{service: service}
	if len(matcher) > 0 {
		handler.matcher = matcher[0]
	}
	return handler
}

func (h *TripHandler) SetHistory(history *service.HistoryService) {
	h.history = history
}

func (h *TripHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/trips" {
		h.requestTrip(w, r)
		return
	}
	if r.URL.Path == "/trips/history" {
		h.historyTrips(w, r)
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
	case "accept":
		h.accept(w, r, tripID)
	case "reject":
		h.reject(w, r, tripID)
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
	if err == nil && h.matcher != nil {
		if enqueueErr := h.matcher.Enqueue(r.Context(), trip); enqueueErr != nil {
			writeError(w, http.StatusServiceUnavailable, "matching_unavailable", "failed to enqueue matching")
			return
		}
	}
	h.writeTripResult(w, err, trip, http.StatusCreated)
}

func (h *TripHandler) historyTrips(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	if h.history == nil {
		writeError(w, http.StatusServiceUnavailable, "history_unavailable", "history is not configured")
		return
	}
	limit, err := parsePagination(r.URL.Query().Get("limit"), 20)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_limit", "limit must be an integer")
		return
	}
	offset, err := parsePagination(r.URL.Query().Get("offset"), 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_offset", "offset must be an integer")
		return
	}
	page, err := h.history.List(r.Context(), r.Header.Get("X-User-ID"), limit, offset)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_history_request", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, page)
}

func parsePagination(value string, fallback int) (int, error) {
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}
	return parsed, nil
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

func (h *TripHandler) accept(w http.ResponseWriter, r *http.Request, tripID string) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	if h.matcher == nil {
		writeError(w, http.StatusServiceUnavailable, "matching_unavailable", "matching is not configured")
		return
	}
	if err := h.matcher.Accept(r.Context(), tripID, r.Header.Get("X-User-ID")); err != nil {
		h.writeMatcherError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ACCEPTED", "trip_id": tripID})
}

func (h *TripHandler) reject(w http.ResponseWriter, r *http.Request, tripID string) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	if h.matcher == nil {
		writeError(w, http.StatusServiceUnavailable, "matching_unavailable", "matching is not configured")
		return
	}
	if err := h.matcher.Reject(r.Context(), tripID, r.Header.Get("X-User-ID")); err != nil {
		h.writeMatcherError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "REJECTED", "trip_id": tripID})
}

func (h *TripHandler) writeMatcherError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, matching.ErrOfferNotFound), errors.Is(err, matching.ErrOfferExpired):
		writeError(w, http.StatusNotFound, "offer_not_found", "active offer not found")
	default:
		writeError(w, http.StatusConflict, "offer_failed", err.Error())
	}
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
