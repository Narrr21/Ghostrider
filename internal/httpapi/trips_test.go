package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/narrr21/ghostrider/internal/domain"
	"github.com/narrr21/ghostrider/internal/repository"
	"github.com/narrr21/ghostrider/internal/service"
	"github.com/stretchr/testify/assert"
)

type httpTripStubRepository struct{}

func (*httpTripStubRepository) CreateTrip(context.Context, domain.Trip) (domain.Trip, error) {
	return domain.Trip{ID: "trip-1", Status: domain.TripRequested, Version: 0}, nil
}

func (*httpTripStubRepository) GetTrip(context.Context, string) (domain.Trip, error) {
	return domain.Trip{ID: "trip-1", Status: domain.TripMatched, Version: 1}, nil
}

func (*httpTripStubRepository) UpdateTripStatus(context.Context, string, domain.TripStatus, int64) (domain.Trip, error) {
	return domain.Trip{ID: "trip-1", Status: domain.TripAccepted, Version: 2}, nil
}

func (*httpTripStubRepository) AssignDriver(context.Context, string, string) (domain.Trip, error) {
	return domain.Trip{ID: "trip-1", Status: domain.TripMatched, Version: 1}, nil
}

func TestRequestTripHandler(t *testing.T) {
	handler := NewTripHandler(service.NewTripService(&httpTripStubRepository{}))
	req := httptest.NewRequest(http.MethodPost, "/trips",
		strings.NewReader(`{"pickup_lat":-6.2,"pickup_lng":106.8,"dropoff_lat":-6.3,"dropoff_lng":106.9}`))
	req.Header.Set("X-User-ID", "rider-1")
	req.Header.Set("Idempotency-Key", "idem-1")
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	assert.Equal(t, http.StatusCreated, res.Code)
	assert.Contains(t, res.Body.String(), `"status":"REQUESTED"`)
}

func TestTransitionTripHandlerRejectsBadJSON(t *testing.T) {
	handler := NewTripHandler(service.NewTripService(&httpTripStubRepository{}))
	req := httptest.NewRequest(http.MethodPost, "/trips/trip-1/transition",
		strings.NewReader(`{`))
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	assert.Equal(t, http.StatusBadRequest, res.Code)
	assert.Contains(t, res.Body.String(), "invalid_json")
}

var _ repository.TripRepository = (*httpTripStubRepository)(nil)
