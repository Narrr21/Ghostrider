package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/narrr21/ghostrider/internal/domain"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) CreateUser(ctx context.Context, name string, role domain.UserRole) (domain.User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.User{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var user domain.User
	err = tx.QueryRow(ctx,
		`INSERT INTO users (name, role) VALUES ($1, $2)
		 RETURNING id::text, name, role::text, created_at`,
		name, role,
	).Scan(&user.ID, &user.Name, &user.Role, &user.CreatedAt)
	if err != nil {
		return domain.User{}, err
	}

	if role == domain.RoleDriver {
		_, err = tx.Exec(ctx,
			`INSERT INTO drivers (user_id) VALUES ($1::uuid)`,
			user.ID,
		)
		if err != nil {
			return domain.User{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.User{}, err
	}
	return user, nil
}

func (r *PostgresRepository) SetDriverStatus(ctx context.Context, userID, status string) (domain.Driver, error) {
	if status != "online" && status != "offline" {
		return domain.Driver{}, ErrInvalidStatus
	}

	var driver domain.Driver
	err := r.pool.QueryRow(ctx,
		`UPDATE drivers d
		 SET status = $2, version = d.version + 1, updated_at = NOW()
		 FROM users u
		 WHERE d.user_id = u.id
		   AND d.user_id = $1::uuid
		   AND u.role = 'driver'
		 RETURNING d.user_id::text, d.status, d.latitude, d.longitude, d.version, d.updated_at`,
		userID, status,
	).Scan(&driver.UserID, &driver.Status, &driver.Latitude, &driver.Longitude, &driver.Version, &driver.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Driver{}, ErrNotFound
	}
	if err != nil {
		return domain.Driver{}, fmt.Errorf("set driver status: %w", err)
	}
	return driver, nil
}

func (r *PostgresRepository) UpdateDriverLocation(ctx context.Context, userID string, lat, lng float64) (domain.Driver, error) {
	var driver domain.Driver
	err := r.pool.QueryRow(ctx,
		`UPDATE drivers d
		 SET latitude = $2, longitude = $3, version = d.version + 1, updated_at = NOW()
		 FROM users u
		 WHERE d.user_id = u.id
		   AND d.user_id = $1::uuid
		   AND u.role = 'driver'
		   AND d.status = 'online'
		 RETURNING d.user_id::text, d.status, d.latitude, d.longitude, d.version, d.updated_at`,
		userID, lat, lng,
	).Scan(&driver.UserID, &driver.Status, &driver.Latitude, &driver.Longitude, &driver.Version, &driver.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Driver{}, ErrNotFound
	}
	if err != nil {
		return domain.Driver{}, fmt.Errorf("update driver location: %w", err)
	}
	return driver, nil
}
