package service

import (
	"context"
	"testing"

	"github.com/narrr21/ghostrider/internal/domain"
	"github.com/stretchr/testify/assert"
)

type stubHistoryRepository struct {
	trips []domain.Trip
}

func (s *stubHistoryRepository) ListTrips(context.Context, string, int, int) ([]domain.Trip, error) {
	return s.trips, nil
}

func TestHistoryPagination(t *testing.T) {
	repo := &stubHistoryRepository{trips: []domain.Trip{
		{ID: "trip-1"},
		{ID: "trip-2"},
		{ID: "trip-3"},
	}}
	service := NewHistoryService(repo)

	page, err := service.List(context.Background(), "rider-1", 2, 0)

	assert.NoError(t, err)
	assert.Len(t, page.Trips, 2)
	assert.Equal(t, 2, page.Limit)
	assert.NotNil(t, page.NextOffset)
	assert.Equal(t, 2, *page.NextOffset)
}

func TestHistoryRequiresUser(t *testing.T) {
	service := NewHistoryService(&stubHistoryRepository{})

	_, err := service.List(context.Background(), "", 20, 0)

	assert.EqualError(t, err, "X-User-ID is required")
}
