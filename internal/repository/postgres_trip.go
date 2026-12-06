package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/narrr21/ghostrider/internal/domain"
)

func (r *PostgresRepository) CreateTrip(ctx context.Context, trip domain.Trip) (domain.Trip, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Trip{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var created domain.Trip
	err = tx.QueryRow(ctx,
		`INSERT INTO trips (
			rider_id, pickup_lat, pickup_lng, dropoff_lat, dropoff_lng,
			status, idempotency_key
		 ) VALUES ($1::uuid, $2, $3, $4, $5, 'REQUESTED', $6)
		   ON CONFLICT (rider_id, idempotency_key) DO NOTHING
		 RETURNING id::text, rider_id::text, driver_id::text,
			pickup_lat, pickup_lng, dropoff_lat, dropoff_lng,
			status::text, idempotency_key, version,
			requested_at, updated_at, completed_at`,
		trip.RiderID, trip.PickupLat, trip.PickupLng,
		trip.DropoffLat, trip.DropoffLng, trip.IdempotencyKey,
	).Scan(
		&created.ID, &created.RiderID, &created.DriverID,
		&created.PickupLat, &created.PickupLng,
		&created.DropoffLat, &created.DropoffLng,
		&created.Status, &created.IdempotencyKey, &created.Version,
		&created.RequestedAt, &created.UpdatedAt, &created.CompletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(ctx,
			`SELECT id::text, rider_id::text, driver_id::text,
				pickup_lat, pickup_lng, dropoff_lat, dropoff_lng,
				status::text, idempotency_key, version,
				requested_at, updated_at, completed_at
			 FROM trips
			 WHERE rider_id = $1::uuid AND idempotency_key = $2`,
			trip.RiderID, trip.IdempotencyKey,
		).Scan(
			&created.ID, &created.RiderID, &created.DriverID,
			&created.PickupLat, &created.PickupLng,
			&created.DropoffLat, &created.DropoffLng,
			&created.Status, &created.IdempotencyKey, &created.Version,
			&created.RequestedAt, &created.UpdatedAt, &created.CompletedAt,
		)
	}
	if err != nil {
		return domain.Trip{}, fmt.Errorf("create trip: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Trip{}, err
	}
	return created, nil
}

func (r *PostgresRepository) GetTrip(ctx context.Context, tripID string) (domain.Trip, error) {
	var trip domain.Trip
	err := r.pool.QueryRow(ctx,
		`SELECT id::text, rider_id::text, driver_id::text,
			pickup_lat, pickup_lng, dropoff_lat, dropoff_lng,
			status::text, idempotency_key, version,
			requested_at, updated_at, completed_at
		 FROM trips WHERE id = $1::uuid`,
		tripID,
	).Scan(
		&trip.ID, &trip.RiderID, &trip.DriverID,
		&trip.PickupLat, &trip.PickupLng,
		&trip.DropoffLat, &trip.DropoffLng,
		&trip.Status, &trip.IdempotencyKey, &trip.Version,
		&trip.RequestedAt, &trip.UpdatedAt, &trip.CompletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Trip{}, ErrNotFound
	}
	if err != nil {
		return domain.Trip{}, err
	}
	return trip, nil
}

func (r *PostgresRepository) UpdateTripStatus(ctx context.Context, tripID string, status domain.TripStatus, version int64) (domain.Trip, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Trip{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var currentStatus domain.TripStatus
	err = tx.QueryRow(ctx,
		`SELECT status::text FROM trips
		 WHERE id = $1::uuid AND version = $2
		 FOR UPDATE`,
		tripID, version,
	).Scan(&currentStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Trip{}, ErrOptimisticLock
	}
	if err != nil {
		return domain.Trip{}, err
	}

	var trip domain.Trip
	err = tx.QueryRow(ctx,
		`UPDATE trips
		 SET status = $2, version = version + 1, updated_at = NOW(),
		     completed_at = CASE WHEN $2 IN ('COMPLETED', 'CANCELLED') THEN NOW() ELSE completed_at END
		 WHERE id = $1::uuid AND version = $3
		 RETURNING id::text, rider_id::text, driver_id::text,
			pickup_lat, pickup_lng, dropoff_lat, dropoff_lng,
			status::text, idempotency_key, version,
			requested_at, updated_at, completed_at`,
		tripID, status, version,
	).Scan(
		&trip.ID, &trip.RiderID, &trip.DriverID,
		&trip.PickupLat, &trip.PickupLng,
		&trip.DropoffLat, &trip.DropoffLng,
		&trip.Status, &trip.IdempotencyKey, &trip.Version,
		&trip.RequestedAt, &trip.UpdatedAt, &trip.CompletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Trip{}, ErrOptimisticLock
	}
	if err != nil {
		return domain.Trip{}, err
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO trip_events (trip_id, from_status, to_status)
		 VALUES ($1, $2, $3)`,
		tripID, currentStatus, status,
	)
	if err != nil {
		return domain.Trip{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Trip{}, err
	}
	return trip, nil
}

func (r *PostgresRepository) AssignDriver(ctx context.Context, tripID, driverID string) (domain.Trip, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Trip{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var claimed string
	err = tx.QueryRow(ctx,
		`SELECT user_id::text
		 FROM drivers
		 WHERE user_id = $1::uuid AND status = 'online'
		 FOR UPDATE SKIP LOCKED`,
		driverID,
	).Scan(&claimed)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Trip{}, ErrNotFound
	}
	if err != nil {
		return domain.Trip{}, err
	}

	_, err = tx.Exec(ctx,
		`UPDATE drivers SET status = 'busy', version = version + 1, updated_at = NOW()
		 WHERE user_id = $1::uuid`,
		claimed,
	)
	if err != nil {
		return domain.Trip{}, err
	}

	var trip domain.Trip
	err = tx.QueryRow(ctx,
		`UPDATE trips
		 SET driver_id = $2::uuid, status = 'MATCHED',
		     version = version + 1, updated_at = NOW()
		 WHERE id = $1::uuid AND status = 'REQUESTED'
		 RETURNING id::text, rider_id::text, driver_id::text,
			pickup_lat, pickup_lng, dropoff_lat, dropoff_lng,
			status::text, idempotency_key, version,
			requested_at, updated_at, completed_at`,
		tripID, claimed,
	).Scan(
		&trip.ID, &trip.RiderID, &trip.DriverID,
		&trip.PickupLat, &trip.PickupLng,
		&trip.DropoffLat, &trip.DropoffLng,
		&trip.Status, &trip.IdempotencyKey, &trip.Version,
		&trip.RequestedAt, &trip.UpdatedAt, &trip.CompletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Trip{}, ErrInvalidStatus
	}
	if err != nil {
		return domain.Trip{}, err
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO trip_events (trip_id, from_status, to_status)
		 VALUES ($1, 'REQUESTED', 'MATCHED')`,
		tripID,
	)
	if err != nil {
		return domain.Trip{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Trip{}, err
	}
	return trip, nil
}
