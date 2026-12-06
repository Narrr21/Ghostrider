package domain

import "time"

type GeoDriver struct {
	UserID    string
	Latitude  float64
	Longitude float64
}

type TripStatus string

const (
	TripRequested TripStatus = "REQUESTED"
	TripMatched   TripStatus = "MATCHED"
	TripAccepted  TripStatus = "ACCEPTED"
	TripOngoing   TripStatus = "ONGOING"
	TripCompleted TripStatus = "COMPLETED"
	TripCancelled TripStatus = "CANCELLED"
)

type Trip struct {
	ID             string     `json:"id"`
	RiderID        string     `json:"rider_id"`
	DriverID       *string    `json:"driver_id,omitempty"`
	PickupLat      float64    `json:"pickup_lat"`
	PickupLng      float64    `json:"pickup_lng"`
	DropoffLat     float64    `json:"dropoff_lat"`
	DropoffLng     float64    `json:"dropoff_lng"`
	Status         TripStatus `json:"status"`
	IdempotencyKey string     `json:"-"`
	Version        int64      `json:"version"`
	RequestedAt    time.Time  `json:"requested_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
}
