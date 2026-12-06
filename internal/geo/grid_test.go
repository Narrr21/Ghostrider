package geo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNearestStrategyRanksByDistance(t *testing.T) {
	store := NewStore()
	store.Upsert("far", -6.3, 106.9)
	store.Upsert("near", -6.21, 106.81)
	store.Upsert("middle", -6.25, 106.85)

	strategy := NewNearestStrategy(store)
	candidates, err := strategy.FindNearest(context.Background(), -6.20, 106.80, 2)

	require.NoError(t, err)
	require.Len(t, candidates, 2)
	assert.Equal(t, "near", candidates[0].UserID)
	assert.Equal(t, "middle", candidates[1].UserID)
	assert.Less(t, candidates[0].Distance, candidates[1].Distance)
}

func TestStoreUpsertMovesDriverBucket(t *testing.T) {
	store := NewStore()
	store.Upsert("driver-1", -6.2, 106.8)
	store.Upsert("driver-1", -7.2, 107.8)

	candidates, err := NewNearestStrategy(store).FindNearest(context.Background(), -7.2, 107.8, 1)

	require.NoError(t, err)
	require.Len(t, candidates, 1)
	assert.Equal(t, "driver-1", candidates[0].UserID)
}

func TestStoreRemove(t *testing.T) {
	store := NewStore()
	store.Upsert("driver-1", -6.2, 106.8)
	store.Remove("driver-1")

	candidates, err := NewNearestStrategy(store).FindNearest(context.Background(), -6.2, 106.8, 10)

	require.NoError(t, err)
	assert.Empty(t, candidates)
}

func TestHaversineKnownDistance(t *testing.T) {
	distance := HaversineKilometers(0, 0, 0, 1)

	assert.InDelta(t, 111.195, distance, 0.1)
}

func TestNearestStrategyHonorsCancellation(t *testing.T) {
	store := NewStore()
	store.Upsert("driver-1", -6.2, 106.8)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := NewNearestStrategy(store).FindNearest(ctx, -6.2, 106.8, 1)

	assert.ErrorIs(t, err, context.Canceled)
}
