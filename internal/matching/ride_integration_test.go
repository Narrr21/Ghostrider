package matching

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/narrr21/ghostrider/internal/domain"
	"github.com/narrr21/ghostrider/internal/geo"
	"github.com/narrr21/ghostrider/internal/repository"
	"github.com/narrr21/ghostrider/internal/service"
	"github.com/narrr21/ghostrider/internal/trip"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type integrationTripRepository struct {
	mu   sync.Mutex
	trip domain.Trip
}

func (r *integrationTripRepository) CreateTrip(_ context.Context, requested domain.Trip) (domain.Trip, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	requested.Status = domain.TripRequested
	r.trip = requested
	r.trip.ID = "trip-integration"
	r.trip.Version = 1
	return r.trip, nil
}

func (r *integrationTripRepository) GetTrip(context.Context, string) (domain.Trip, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.trip, nil
}

func (r *integrationTripRepository) UpdateTripStatus(_ context.Context, _ string, status domain.TripStatus, version int64) (domain.Trip, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.trip.Version != version {
		return domain.Trip{}, repository.ErrOptimisticLock
	}
	r.trip.Status = status
	r.trip.Version++
	r.trip.UpdatedAt = time.Now()
	return r.trip, nil
}

func (r *integrationTripRepository) AssignDriver(_ context.Context, _ string, driverID string) (domain.Trip, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.trip.DriverID = &driverID
	r.trip.Status = domain.TripMatched
	r.trip.Version++
	return r.trip, nil
}

func (r *integrationTripRepository) snapshot() domain.Trip {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.trip
}

func TestFullRideFlow(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	store := geo.NewStore()
	store.Upsert("driver-1", -6.21, 106.81)
	repo := &integrationTripRepository{}
	tripService := service.NewTripService(repo)
	pool := NewPool(
		stubStrategy{candidates: []geo.Candidate{{UserID: "driver-1", Latitude: -6.21, Longitude: 106.81}}},
		tripService,
		&stubUserRepository{},
		store,
		1,
		time.Second,
	)
	pool.Start(ctx)

	requested, err := tripService.Request(ctx, "rider-1", "idem-integration", -6.20, 106.80, -6.30, 106.90)
	require.NoError(t, err)
	assert.Equal(t, domain.TripRequested, requested.Status)
	require.NoError(t, pool.Enqueue(ctx, requested))
	waitForOffer(t, pool, requested.ID, "driver-1")
	require.NoError(t, pool.Accept(ctx, requested.ID, "driver-1"))

	ongoing, err := tripService.Transition(ctx, requested.ID, domain.TripOngoing, repo.snapshot().Version)
	require.NoError(t, err)
	assert.Equal(t, domain.TripOngoing, ongoing.Status)

	completed, err := tripService.Transition(ctx, requested.ID, domain.TripCompleted, repo.snapshot().Version)
	require.NoError(t, err)
	assert.Equal(t, domain.TripCompleted, completed.Status)
	assert.NoError(t, trip.Transition(domain.TripOngoing, domain.TripCompleted))
}
