package service

import (
	"context"
	"errors"
	"strings"

	"github.com/narrr21/ghostrider/internal/domain"
	"github.com/narrr21/ghostrider/internal/repository"
	"github.com/narrr21/ghostrider/internal/trip"
)

var ErrInvalidTripTransition = errors.New("invalid trip transition")

type TripService struct {
	repo repository.TripRepository
}

func NewTripService(repo repository.TripRepository) *TripService {
	return &TripService{repo: repo}
}

func validateTripCoordinates(trip domain.Trip) error {
	if trip.PickupLat < -90 || trip.PickupLat > 90 ||
		trip.PickupLng < -180 || trip.PickupLng > 180 ||
		trip.DropoffLat < -90 || trip.DropoffLat > 90 ||
		trip.DropoffLng < -180 || trip.DropoffLng > 180 {
		return errors.New("coordinates out of range")
	}
	return nil
}

func (s *TripService) Request(ctx context.Context, riderID, idempotencyKey string, pickupLat, pickupLng, dropoffLat, dropoffLng float64) (domain.Trip, error) {
	riderID = strings.TrimSpace(riderID)
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if riderID == "" {
		return domain.Trip{}, repository.ErrNotFound
	}
	if idempotencyKey == "" {
		return domain.Trip{}, errors.New("idempotency key is required")
	}

	request := domain.Trip{
		RiderID: riderID, PickupLat: pickupLat, PickupLng: pickupLng,
		DropoffLat: dropoffLat, DropoffLng: dropoffLng,
		IdempotencyKey: idempotencyKey,
	}
	if err := validateTripCoordinates(request); err != nil {
		return domain.Trip{}, err
	}
	return s.repo.CreateTrip(ctx, request)
}

func (s *TripService) Transition(ctx context.Context, tripID string, to domain.TripStatus, version int64) (domain.Trip, error) {
	current, err := s.repo.GetTrip(ctx, tripID)
	if err != nil {
		return domain.Trip{}, err
	}
	if err := trip.Transition(current.Status, to); err != nil {
		return domain.Trip{}, ErrInvalidTripTransition
	}
	if version != current.Version {
		return domain.Trip{}, repository.ErrOptimisticLock
	}
	return s.repo.UpdateTripStatus(ctx, tripID, to, version)
}

func (s *TripService) AssignDriver(ctx context.Context, tripID, driverID string) (domain.Trip, error) {
	current, err := s.repo.GetTrip(ctx, tripID)
	if err != nil {
		return domain.Trip{}, err
	}
	if err := trip.Transition(current.Status, domain.TripMatched); err != nil {
		return domain.Trip{}, ErrInvalidTripTransition
	}
	return s.repo.AssignDriver(ctx, tripID, driverID)
}
