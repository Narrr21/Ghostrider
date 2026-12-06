package trip

import (
	"fmt"

	"github.com/narrr21/ghostrider/internal/domain"
)

var allowedTransitions = map[domain.TripStatus]map[domain.TripStatus]bool{
	domain.TripRequested: {
		domain.TripMatched:   true,
		domain.TripCancelled: true,
	},
	domain.TripMatched: {
		domain.TripAccepted:  true,
		domain.TripCancelled: true,
	},
	domain.TripAccepted: {
		domain.TripOngoing:   true,
		domain.TripCancelled: true,
	},
	domain.TripOngoing: {
		domain.TripCompleted: true,
		domain.TripCancelled: true,
	},
	domain.TripCompleted: {},
	domain.TripCancelled: {},
}

func CanTransition(from, to domain.TripStatus) bool {
	return allowedTransitions[from][to]
}

func Transition(from, to domain.TripStatus) error {
	if !CanTransition(from, to) {
		return fmt.Errorf("invalid trip transition: %s -> %s", from, to)
	}
	return nil
}
