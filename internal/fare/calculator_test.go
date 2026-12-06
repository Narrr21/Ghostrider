package fare

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSurgeMultiplier(t *testing.T) {
	tests := []struct {
		name   string
		demand int
		supply int
		want   float64
	}{
		{name: "balanced", demand: 10, supply: 10, want: 1},
		{name: "high demand", demand: 20, supply: 10, want: 1.5},
		{name: "no supply", demand: 10, supply: 0, want: 3},
		{name: "capped", demand: 100, supply: 10, want: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.InDelta(t, tt.want, SurgeMultiplier(tt.demand, tt.supply), 0.001)
		})
	}
}

func TestEstimate(t *testing.T) {
	estimated, surge, distance := Estimate(-6.2, 106.8, -6.3, 106.9, 20, 10, 10)

	assert.Greater(t, distance, float64(0))
	assert.InDelta(t, 1, surge, 0.001)
	assert.Greater(t, estimated, float64(BaseFare))
}
