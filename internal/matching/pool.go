package matching

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/narrr21/ghostrider/internal/domain"
	"github.com/narrr21/ghostrider/internal/geo"
	"github.com/narrr21/ghostrider/internal/repository"
	"github.com/narrr21/ghostrider/internal/service"
)

var (
	ErrOfferNotFound = errors.New("active driver offer not found")
	ErrOfferExpired  = errors.New("active driver offer expired")
)

type job struct {
	Trip domain.Trip
}

type offer struct {
	DriverID string
	Response chan bool
	Ack      chan error
}

type Pool struct {
	strategy      geo.Strategy
	tripService   *service.TripService
	repository    repository.Repository
	locationStore *geo.Store
	timeout       time.Duration
	workers       int

	jobs   chan job
	mu     sync.RWMutex
	offers map[string]*offer
}

func NewPool(strategy geo.Strategy, tripService *service.TripService, repo repository.Repository, locationStore *geo.Store, workers int, timeout time.Duration) *Pool {
	if workers <= 0 {
		workers = 4
	}
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	return &Pool{
		strategy: strategy, tripService: tripService,
		repository: repo, locationStore: locationStore,
		timeout: timeout, workers: workers,
		jobs: make(chan job), offers: make(map[string]*offer),
	}
}

func (p *Pool) Start(ctx context.Context) {
	for i := 0; i < p.workers; i++ {
		go p.worker(ctx)
	}
}

func (p *Pool) Enqueue(ctx context.Context, trip domain.Trip) error {
	select {
	case p.jobs <- job{Trip: trip}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *Pool) worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case current := <-p.jobs:
			p.match(ctx, current.Trip)
		}
	}
}

func (p *Pool) match(ctx context.Context, trip domain.Trip) {
	candidates, err := p.strategy.FindNearest(ctx, trip.PickupLat, trip.PickupLng, 20)
	if err != nil {
		return
	}

	for _, candidate := range candidates {
		active := &offer{
			DriverID: candidate.UserID,
			Response: make(chan bool, 1),
			Ack:      make(chan error, 1),
		}
		p.mu.Lock()
		p.offers[trip.ID] = active
		p.mu.Unlock()

		timer := time.NewTimer(p.timeout)
		select {
		case accepted := <-active.Response:
			if !accepted {
				p.removeOffer(trip.ID)
				p.restoreCandidate(candidate)
				timer.Stop()
				continue
			}

			assigned, err := p.tripService.AssignDriver(ctx, trip.ID, candidate.UserID)
			if err == nil {
				_, err = p.tripService.Transition(ctx, trip.ID, domain.TripAccepted, assigned.Version)
			}
			active.Ack <- err
			p.removeOffer(trip.ID)
			if err == nil && p.locationStore != nil {
				p.locationStore.Remove(candidate.UserID)
			}
			timer.Stop()
			return

		case <-timer.C:
			p.removeOffer(trip.ID)
			p.restoreCandidate(candidate)

		case <-ctx.Done():
			p.removeOffer(trip.ID)
			p.restoreCandidate(candidate)
			return
		}
	}
}

func (p *Pool) removeOffer(tripID string) {
	p.mu.Lock()
	delete(p.offers, tripID)
	p.mu.Unlock()
}

func (p *Pool) restoreCandidate(candidate geo.Candidate) {
	if p.locationStore != nil {
		p.locationStore.Upsert(candidate.UserID, candidate.Latitude, candidate.Longitude)
	}
	if p.repository != nil {
		_, _ = p.repository.SetDriverStatus(context.Background(), candidate.UserID, "online")
	}
}

func (p *Pool) Accept(ctx context.Context, tripID, driverID string) error {
	p.mu.RLock()
	active := p.offers[tripID]
	p.mu.RUnlock()
	if active == nil {
		return ErrOfferNotFound
	}
	if active.DriverID != driverID {
		return ErrOfferNotFound
	}

	select {
	case active.Response <- true:
	case <-ctx.Done():
		return ctx.Err()
	}

	select {
	case err := <-active.Ack:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *Pool) Reject(ctx context.Context, tripID, driverID string) error {
	p.mu.RLock()
	active := p.offers[tripID]
	p.mu.RUnlock()
	if active == nil {
		return ErrOfferNotFound
	}
	if active.DriverID != driverID {
		return ErrOfferNotFound
	}

	select {
	case active.Response <- false:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
