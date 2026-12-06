package matching

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/narrr21/ghostrider/internal/domain"
	"github.com/narrr21/ghostrider/internal/geo"
	"github.com/narrr21/ghostrider/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubStrategy struct {
	candidates []geo.Candidate
}

func (s stubStrategy) FindNearest(context.Context, float64, float64, int) ([]geo.Candidate, error) {
	return s.candidates, nil
}

type stubTripRepository struct {
	mu      sync.Mutex
	current domain.Trip
}

func (s *stubTripRepository) CreateTrip(context.Context, domain.Trip) (domain.Trip, error) {
	return s.current, nil
}

func (s *stubTripRepository) GetTrip(context.Context, string) (domain.Trip, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.current, nil
}

func (s *stubTripRepository) UpdateTripStatus(context.Context, string, domain.TripStatus, int64) (domain.Trip, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.current.Status = domain.TripAccepted
	s.current.Version++
	return s.current, nil
}

func (s *stubTripRepository) AssignDriver(context.Context, string, string) (domain.Trip, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.current.Status = domain.TripMatched
	s.current.Version++
	return s.current, nil
}

type stubUserRepository struct{}

func (*stubUserRepository) CreateUser(context.Context, string, domain.UserRole) (domain.User, error) {
	return domain.User{}, nil
}

func (*stubUserRepository) SetDriverStatus(context.Context, string, string) (domain.Driver, error) {
	return domain.Driver{Status: "online"}, nil
}

func (*stubUserRepository) UpdateDriverLocation(context.Context, string, float64, float64) (domain.Driver, error) {
	return domain.Driver{Status: "online"}, nil
}

func waitForOffer(t *testing.T, pool *Pool, tripID, driverID string) {
	t.Helper()
	require.Eventually(t, func() bool {
		pool.mu.RLock()
		active := pool.offers[tripID]
		pool.mu.RUnlock()
		return active != nil && active.DriverID == driverID
	}, time.Second, 5*time.Millisecond)
}

func TestPoolRejectFallsToNextCandidate(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	store := geo.NewStore()
	store.Upsert("driver-1", -6.21, 106.81)
	store.Upsert("driver-2", -6.22, 106.82)
	tripRepo := &stubTripRepository{current: domain.Trip{
		ID: "trip-1", Status: domain.TripRequested, Version: 1,
		PickupLat: -6.20, PickupLng: 106.80,
	}}
	tripService := service.NewTripService(tripRepo)
	pool := NewPool(
		stubStrategy{candidates: []geo.Candidate{
			{UserID: "driver-1", Latitude: -6.21, Longitude: 106.81},
			{UserID: "driver-2", Latitude: -6.22, Longitude: 106.82},
		}},
		tripService,
		&stubUserRepository{},
		store,
		1,
		100*time.Millisecond,
	)
	pool.Start(ctx)

	require.NoError(t, pool.Enqueue(ctx, tripRepo.current))
	waitForOffer(t, pool, "trip-1", "driver-1")
	require.NoError(t, pool.Reject(ctx, "trip-1", "driver-1"))

	waitForOffer(t, pool, "trip-1", "driver-2")
	assert.NoError(t, pool.Accept(ctx, "trip-1", "driver-2"))
}

func TestPoolOfferTimeout(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	store := geo.NewStore()
	store.Upsert("driver-1", -6.21, 106.81)
	tripRepo := &stubTripRepository{current: domain.Trip{
		ID: "trip-1", Status: domain.TripRequested, Version: 1,
		PickupLat: -6.20, PickupLng: 106.80,
	}}
	pool := NewPool(
		stubStrategy{candidates: []geo.Candidate{{UserID: "driver-1", Latitude: -6.21, Longitude: 106.81}}},
		service.NewTripService(tripRepo),
		&stubUserRepository{},
		store,
		1,
		20*time.Millisecond,
	)
	pool.Start(ctx)

	require.NoError(t, pool.Enqueue(ctx, tripRepo.current))
	time.Sleep(50 * time.Millisecond)

	assert.ErrorIs(t, pool.Accept(ctx, "trip-1", "driver-1"), ErrOfferNotFound)
}
