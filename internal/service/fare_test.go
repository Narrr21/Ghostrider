package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFareEstimate(t *testing.T) {
	service := NewFareService()

	total, surge, distance, err := service.Estimate(-6.2, 106.8, -6.3, 106.9, 20, 20, 10)

	assert.NoError(t, err)
	assert.InDelta(t, 1.5, surge, 0.001)
	assert.Greater(t, distance, float64(0))
	assert.Greater(t, total, float64(0))
}

func TestFareEstimateValidation(t *testing.T) {
	service := NewFareService()

	_, _, _, err := service.Estimate(-91, 106.8, -6.3, 106.9, 20, 10, 10)
	assert.EqualError(t, err, "coordinates out of range")

	_, _, _, err = service.Estimate(-6.2, 106.8, -6.3, 106.9, -1, 10, 10)
	assert.EqualError(t, err, "duration cannot be negative")
}
