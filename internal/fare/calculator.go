package fare

import (
	"math"

	"github.com/narrr21/ghostrider/internal/geo"
)

const (
	BaseFare         = 5000.0
	PerKilometerFare = 3500.0
	PerMinuteFare    = 300.0
	MaxSurge         = 3.0
)

func SurgeMultiplier(demand, supply int) float64 {
	if supply <= 0 {
		return MaxSurge
	}
	ratio := float64(demand) / float64(supply)
	surge := 1.0 + math.Max(0, ratio-1.0)*0.5
	return math.Min(MaxSurge, surge)
}

func Estimate(pickupLat, pickupLng, dropoffLat, dropoffLng float64, durationMinutes float64, demand, supply int) (float64, float64, float64) {
	distanceKm := geo.HaversineKilometers(pickupLat, pickupLng, dropoffLat, dropoffLng)
	surge := SurgeMultiplier(demand, supply)
	total := (BaseFare + PerKilometerFare*distanceKm + PerMinuteFare*durationMinutes) * surge
	return math.Round(total), surge, distanceKm
}
