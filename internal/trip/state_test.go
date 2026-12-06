package trip

import (
	"testing"

	"github.com/narrr21/ghostrider/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestTripStateTransitions(t *testing.T) {
	tests := []struct {
		name string
		from domain.TripStatus
		to   domain.TripStatus
		ok   bool
	}{
		{name: "request to matched", from: domain.TripRequested, to: domain.TripMatched, ok: true},
		{name: "request to accepted", from: domain.TripRequested, to: domain.TripAccepted, ok: false},
		{name: "matched to accepted", from: domain.TripMatched, to: domain.TripAccepted, ok: true},
		{name: "matched to completed", from: domain.TripMatched, to: domain.TripCompleted, ok: false},
		{name: "accepted to ongoing", from: domain.TripAccepted, to: domain.TripOngoing, ok: true},
		{name: "ongoing to completed", from: domain.TripOngoing, to: domain.TripCompleted, ok: true},
		{name: "ongoing to cancelled", from: domain.TripOngoing, to: domain.TripCancelled, ok: true},
		{name: "completed terminal", from: domain.TripCompleted, to: domain.TripCancelled, ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Transition(tt.from, tt.to)
			assert.Equal(t, tt.ok, err == nil)
		})
	}
}
