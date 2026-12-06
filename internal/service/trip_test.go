package service

import (
	"context"
	"testing"

	"github.com/narrr21/ghostrider/internal/domain"
	"github.com/narrr21/ghostrider/internal/repository"
	"github.com/stretchr/testify/assert"
)

type stubTripRepository struct {
	trip domain.Trip
	err  error
}

func (s *stubTripRepository) CreateTrip(context.Context, domain.Trip) (domain.Trip, error) {
	return s.trip, s.err
}

func (s *stubTripRepository) GetTrip(context.Context, string) (domain.Trip, error) {
	return s.trip, s.err
}

func (s *stubTripRepository) UpdateTripStatus(context.Context, string, domain.TripStatus, int64) (domain.Trip, error) {
	return s.trip, s.err
}

func (s *stubTripRepository) AssignDriver(context.Context, string, string) (domain.Trip, error) {
	return s.trip, s.err
}

func TestRequestTrip(t *testing.T) {
	expected := domain.Trip{ID: "trip-1", RiderID: "rider-1", Status: domain.TripRequested}
	service := NewTripService(&stubTripRepository{trip: expected})

	created, err := service.Request(context.Background(), "rider-1", "idem-1", -6.2, 106.8, -6.3, 106.9)

	assert.NoError(t, err)
	assert.Equal(t, expected, created)
}

func TestRequestTripRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name   string
		rider  string
		key    string
		lat    float64
		lng    float64
		errMsg string
	}{
		{name: "empty rider", rider: "", key: "idem", lat: -6.2, lng: 106.8, errMsg: "not found"},
		{name: "empty key", rider: "rider-1", key: "", lat: -6.2, lng: 106.8, errMsg: "idempotency key is required"},
		{name: "bad coordinates", rider: "rider-1", key: "idem", lat: 91, lng: 106.8, errMsg: "coordinates out of range"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewTripService(&stubTripRepository{})
			_, err := service.Request(context.Background(), tt.rider, tt.key, tt.lat, tt.lng, tt.lat, tt.lng)
			assert.EqualError(t, err, tt.errMsg)
		})
	}
}

func TestTransitionTrip(t *testing.T) {
	current := domain.Trip{ID: "trip-1", Status: domain.TripMatched, Version: 1}
	repo := &stubTripRepository{trip: current}
	service := NewTripService(repo)

	_, err := service.Transition(context.Background(), "trip-1", domain.TripAccepted, 1)

	assert.NoError(t, err)
}

func TestTransitionTripRejectsInvalidTransition(t *testing.T) {
	current := domain.Trip{ID: "trip-1", Status: domain.TripCompleted, Version: 3}
	service := NewTripService(&stubTripRepository{trip: current})

	_, err := service.Transition(context.Background(), "trip-1", domain.TripCancelled, 3)

	assert.ErrorIs(t, err, ErrInvalidTripTransition)
}

func TestTransitionTripRejectsStaleVersion(t *testing.T) {
	current := domain.Trip{ID: "trip-1", Status: domain.TripRequested, Version: 2}
	service := NewTripService(&stubTripRepository{trip: current})

	_, err := service.Transition(context.Background(), "trip-1", domain.TripCancelled, 1)

	assert.ErrorIs(t, err, repository.ErrOptimisticLock)
}

func TestAssignDriver(t *testing.T) {
	service := NewTripService(&stubTripRepository{
		trip: domain.Trip{ID: "trip-1", Status: domain.TripRequested, Version: 1},
	})

	_, err := service.AssignDriver(context.Background(), "trip-1", "driver-1")

	assert.NoError(t, err)
}
