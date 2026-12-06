package service

import (
	"errors"

	farecalc "github.com/narrr21/ghostrider/internal/fare"
)

type FareService struct{}

func NewFareService() *FareService {
	return &FareService{}
}

func (s *FareService) Estimate(pickupLat, pickupLng, dropoffLat, dropoffLng float64, durationMinutes float64, demand, supply int) (float64, float64, float64, error) {
	if pickupLat < -90 || pickupLat > 90 || dropoffLat < -90 || dropoffLat > 90 ||
		pickupLng < -180 || pickupLng > 180 || dropoffLng < -180 || dropoffLng > 180 {
		return 0, 0, 0, errors.New("coordinates out of range")
	}
	if durationMinutes < 0 {
		return 0, 0, 0, errors.New("duration cannot be negative")
	}
	if demand < 0 || supply < 0 {
		return 0, 0, 0, errors.New("demand and supply cannot be negative")
	}
	total, surge, distance := farecalc.Estimate(pickupLat, pickupLng, dropoffLat, dropoffLng, durationMinutes, demand, supply)
	return total, surge, distance, nil
}
