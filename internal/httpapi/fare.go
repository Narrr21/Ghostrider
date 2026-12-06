package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/narrr21/ghostrider/internal/domain"
	"github.com/narrr21/ghostrider/internal/service"
)

type fareEstimateRequest struct {
	PickupLat       float64 `json:"pickup_lat"`
	PickupLng       float64 `json:"pickup_lng"`
	DropoffLat      float64 `json:"dropoff_lat"`
	DropoffLng      float64 `json:"dropoff_lng"`
	DurationMinutes float64 `json:"duration_minutes"`
	Demand          int     `json:"demand"`
	Supply          int     `json:"supply"`
}

type FareHandler struct {
	service *service.FareService
}

func NewFareHandler(service *service.FareService) *FareHandler {
	return &FareHandler{service: service}
}

func (h *FareHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/fares/estimate" || r.Method != http.MethodPost {
		writeError(w, http.StatusNotFound, "not_found", "route not found")
		return
	}
	var req fareEstimateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "invalid JSON body")
		return
	}
	total, surge, distance, err := h.service.Estimate(
		req.PickupLat, req.PickupLng, req.DropoffLat, req.DropoffLng,
		req.DurationMinutes, req.Demand, req.Supply,
	)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_fare_request", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, domain.Fare{
		EstimatedFare:   total,
		Currency:        "IDR",
		SurgeMultiplier: surge,
		DistanceKm:      distance,
		DurationMinutes: req.DurationMinutes,
	})
}
