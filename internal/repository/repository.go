package repository

import (
	"context"
	"errors"

	"github.com/narrr21/ghostrider/internal/domain"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrInvalidStatus  = errors.New("invalid driver status")
	ErrOptimisticLock = errors.New("trip version conflict")
)

type Repository interface {
	CreateUser(context.Context, string, domain.UserRole) (domain.User, error)
	SetDriverStatus(context.Context, string, string) (domain.Driver, error)
	UpdateDriverLocation(context.Context, string, float64, float64) (domain.Driver, error)
}
