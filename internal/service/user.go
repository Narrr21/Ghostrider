package service

import (
	"context"
	"errors"
	"strings"

	"github.com/narrr21/ghostrider/internal/domain"
	"github.com/narrr21/ghostrider/internal/geo"
	"github.com/narrr21/ghostrider/internal/repository"
)

var ErrInvalidRole = errors.New("invalid user role")

type UserService struct {
	repo  repository.Repository
	store *geo.Store
}

func NewUserService(repo repository.Repository, stores ...*geo.Store) *UserService {
	service := &UserService{repo: repo}
	if len(stores) > 0 {
		service.store = stores[0]
	}
	return service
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
	driver, err := s.repo.SetDriverStatus(ctx, userID, status)
	if err != nil {
		return domain.Driver{}, err
	}
	if s.store != nil {
		if driver.Status == "offline" {
			s.store.Remove(driver.UserID)
		} else if driver.Latitude != nil && driver.Longitude != nil {
			s.store.Upsert(driver.UserID, *driver.Latitude, *driver.Longitude)
		}
	}
	return driver, nil
}

func (s *UserService) UpdateDriverLocation(ctx context.Context, userID string, lat, lng float64) (domain.Driver, error) {
	if lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return domain.Driver{}, errors.New("coordinates out of range")
	}
	driver, err := s.repo.UpdateDriverLocation(ctx, userID, lat, lng)
	if err != nil {
		return domain.Driver{}, err
	}
	if s.store != nil {
		s.store.Upsert(driver.UserID, lat, lng)
	}
	return driver, nil
}

func (s *UserService) FindNearest(ctx context.Context, lat, lng float64, limit int) ([]geo.Candidate, error) {
	if s.store == nil {
		return []geo.Candidate{}, nil
	}
	return geo.NewNearestStrategy(s.store).FindNearest(ctx, lat, lng, limit)
}
