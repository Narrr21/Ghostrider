package service

import (
	"context"
	"errors"

	"github.com/narrr21/ghostrider/internal/domain"
	"github.com/narrr21/ghostrider/internal/repository"
)

type HistoryService struct {
	repo repository.HistoryRepository
}

func NewHistoryService(repo repository.HistoryRepository) *HistoryService {
	return &HistoryService{repo: repo}
}

func (s *HistoryService) List(ctx context.Context, userID string, limit, offset int) (domain.TripPage, error) {
	if userID == "" {
		return domain.TripPage{}, errors.New("X-User-ID is required")
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	trips, err := s.repo.ListTrips(ctx, userID, limit+1, offset)
	if err != nil {
		return domain.TripPage{}, err
	}
	page := domain.TripPage{Trips: trips, Limit: limit, Offset: offset}
	if len(trips) > limit {
		page.Trips = trips[:limit]
		next := offset + limit
		page.NextOffset = &next
	}
	return page, nil
}
