package geo

import (
	"container/heap"
	"context"
	"math"
	"sync"
)

const GridSizeDegrees = 1.0

type bucketKey struct {
	lat int
	lng int
}

type Candidate struct {
	UserID    string
	Latitude  float64
	Longitude float64
	Distance  float64
}

type candidateHeap []Candidate

func (h candidateHeap) Len() int           { return len(h) }
func (h candidateHeap) Less(i, j int) bool { return h[i].Distance > h[j].Distance }
func (h candidateHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *candidateHeap) Push(value any) {
	*h = append(*h, value.(Candidate))
}

func (h *candidateHeap) Pop() any {
	old := *h
	last := old[len(old)-1]
	*h = old[:len(old)-1]
	return last
}

type Store struct {
	mu      sync.RWMutex
	buckets map[bucketKey]map[string]struct{}
	drivers map[string][2]float64
}

func NewStore() *Store {
	return &Store{
		buckets: make(map[bucketKey]map[string]struct{}),
		drivers: make(map[string][2]float64),
	}
}

func key(lat, lng float64) bucketKey {
	return bucketKey{
		lat: int(math.Floor(lat / GridSizeDegrees)),
		lng: int(math.Floor(lng / GridSizeDegrees)),
	}
}

func (s *Store) Upsert(driverID string, lat, lng float64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if old, ok := s.drivers[driverID]; ok {
		oldKey := key(old[0], old[1])
		delete(s.buckets[oldKey], driverID)
		if len(s.buckets[oldKey]) == 0 {
			delete(s.buckets, oldKey)
		}
	}

	newKey := key(lat, lng)
	if s.buckets[newKey] == nil {
		s.buckets[newKey] = make(map[string]struct{})
	}
	s.buckets[newKey][driverID] = struct{}{}
	s.drivers[driverID] = [2]float64{lat, lng}
}

func (s *Store) Remove(driverID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if old, ok := s.drivers[driverID]; ok {
		oldKey := key(old[0], old[1])
		delete(s.buckets[oldKey], driverID)
		if len(s.buckets[oldKey]) == 0 {
			delete(s.buckets, oldKey)
		}
		delete(s.drivers, driverID)
	}
}

func HaversineKilometers(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadiusKm = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180
	dLng := (lng2 - lng1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * earthRadiusKm * math.Atan2(math.Sqrt(a), math.Sqrt(math.Max(0, 1-a)))
}

type Strategy interface {
	FindNearest(context.Context, float64, float64, int) ([]Candidate, error)
}

type NearestStrategy struct {
	store *Store
}

func NewNearestStrategy(store *Store) *NearestStrategy {
	return &NearestStrategy{store: store}
}

// FindNearest searches expanding grid rings instead of scanning every driver.
// Grid lookup is O(k) for k nearby candidates, followed by O(k log n) heap ranking.
func (s *NearestStrategy) FindNearest(ctx context.Context, lat, lng float64, limit int) ([]Candidate, error) {
	if limit <= 0 {
		return []Candidate{}, nil
	}

	center := key(lat, lng)
	ranked := &candidateHeap{}
	heap.Init(ranked)

	maxRing := 180
	for ring := 0; ring <= maxRing; ring++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		s.muRLockAndCollect(center, ring, lat, lng, ranked, limit)
		if ring >= 2 && ranked.Len() >= limit {
			break
		}
	}

	result := make([]Candidate, ranked.Len())
	for i := len(result) - 1; i >= 0; i-- {
		result[i] = heap.Pop(ranked).(Candidate)
	}
	return result, nil
}

func (s *NearestStrategy) muRLockAndCollect(center bucketKey, ring int, lat, lng float64, ranked *candidateHeap, limit int) {
	s.store.mu.RLock()
	defer s.store.mu.RUnlock()

	for latOffset := -ring; latOffset <= ring; latOffset++ {
		for lngOffset := -ring; lngOffset <= ring; lngOffset++ {
			if ring > 0 && math.Abs(float64(latOffset)) != float64(ring) && math.Abs(float64(lngOffset)) != float64(ring) {
				continue
			}
			bucket := s.store.buckets[bucketKey{lat: center.lat + latOffset, lng: center.lng + lngOffset}]
			for driverID := range bucket {
				position, ok := s.store.drivers[driverID]
				if !ok {
					continue
				}
				candidate := Candidate{
					UserID:    driverID,
					Latitude:  position[0],
					Longitude: position[1],
					Distance:  HaversineKilometers(lat, lng, position[0], position[1]),
				}
				if ranked.Len() < limit {
					heap.Push(ranked, candidate)
				} else if candidate.Distance < (*ranked)[0].Distance {
					heap.Pop(ranked)
					heap.Push(ranked, candidate)
				}
			}
		}
	}
}
