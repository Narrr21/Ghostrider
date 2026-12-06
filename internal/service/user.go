package service

import (
	"context"
	"errors"
	"strings"

	"github.com/narrr21/ghostrider/internal/domain"
	"github.com/narrr21/ghostrider/internal/repository"
)

var ErrInvalidRole = errors.New("invalid user role")

type UserService struct {
	repo repository.Repository
}

func NewUserService(repo repository.Repository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Register(ctx context.Context, name string, role domain.UserRole) (domain.User, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.User{}, errors.New("name is required")
	}
	if role != domain.RoleRider && role != domain.RoleDriver {
		return domain.User{}, ErrInvalidRole
	}
	return s.repo.CreateUser(ctx, name, role)
}

func (s *UserService) SetDriverStatus(ctx context.Context, userID, status string) (domain.Driver, error) {
	if strings.TrimSpace(userID) == "" {
		return domain.Driver{}, repository.ErrNotFound
	}
	return s.repo.SetDriverStatus(ctx, userID, status)
}

func (s *UserService) UpdateDriverLocation(ctx context.Context, userID string, lat, lng float64) (domain.Driver, error) {
	if lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return domain.Driver{}, errors.New("coordinates out of range")
	}
	return s.repo.UpdateDriverLocation(ctx, userID, lat, lng)
}
