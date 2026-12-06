package repository

import (
	"context"

	"github.com/narrr21/ghostrider/internal/domain"
)

type TripRepository interface {
	CreateTrip(context.Context, domain.Trip) (domain.Trip, error)
	GetTrip(context.Context, string) (domain.Trip, error)
	UpdateTripStatus(context.Context, string, domain.TripStatus, int64) (domain.Trip, error)
	AssignDriver(context.Context, string, string) (domain.Trip, error)
}

type HistoryRepository interface {
	ListTrips(context.Context, string, int, int) ([]domain.Trip, error)
}
