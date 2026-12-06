package repository

import (
	"context"
	"fmt"

	"github.com/narrr21/ghostrider/internal/domain"
)

func (r *PostgresRepository) ListTrips(ctx context.Context, userID string, limit, offset int) ([]domain.Trip, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT t.id::text, t.rider_id::text, t.driver_id::text,
		        t.pickup_lat, t.pickup_lng, t.dropoff_lat, t.dropoff_lng,
		        t.status::text, t.idempotency_key, t.version,
		        t.requested_at, t.updated_at, t.completed_at
		 FROM trips t
		 WHERE t.rider_id = $1::uuid OR t.driver_id = $1::uuid
		 ORDER BY t.requested_at DESC
		 LIMIT $2 OFFSET $3`,
		userID, limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("list trips: %w", err)
	}
	defer rows.Close()

	trips := make([]domain.Trip, 0)
	for rows.Next() {
		var trip domain.Trip
		if err := rows.Scan(
			&trip.ID, &trip.RiderID, &trip.DriverID,
			&trip.PickupLat, &trip.PickupLng,
			&trip.DropoffLat, &trip.DropoffLng,
			&trip.Status, &trip.IdempotencyKey, &trip.Version,
			&trip.RequestedAt, &trip.UpdatedAt, &trip.CompletedAt,
		); err != nil {
			return nil, fmt.Errorf("scan trip: %w", err)
		}
		trips = append(trips, trip)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate trips: %w", err)
	}
	return trips, nil
}
