package service

import (
	"context"
	"errors"
	"testing"

	"github.com/narrr21/ghostrider/internal/domain"
	"github.com/narrr21/ghostrider/internal/repository"
	"github.com/stretchr/testify/assert"
)

type stubRepository struct {
	createdUser domain.User
	createErr   error
	driver      domain.Driver
	driverErr   error
}

func (s *stubRepository) CreateUser(context.Context, string, domain.UserRole) (domain.User, error) {
	return s.createdUser, s.createErr
}

func (s *stubRepository) SetDriverStatus(context.Context, string, string) (domain.Driver, error) {
	return s.driver, s.driverErr
}

func (s *stubRepository) UpdateDriverLocation(context.Context, string, float64, float64) (domain.Driver, error) {
	return s.driver, s.driverErr
}

func TestRegister(t *testing.T) {
	expected := domain.User{ID: "user-1", Name: "Nadhif", Role: domain.RoleRider}
	service := NewUserService(&stubRepository{createdUser: expected})

	user, err := service.Register(context.Background(), " Nadhif ", domain.RoleRider)

	assert.NoError(t, err)
	assert.Equal(t, expected, user)
}

func TestRegisterRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name      string
		inputName string
		role      domain.UserRole
		want      error
	}{
		{name: "empty name", inputName: " ", role: domain.RoleRider, want: errors.New("name is required")},
		{name: "invalid role", inputName: "Nadhif", role: "admin", want: ErrInvalidRole},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewUserService(&stubRepository{})
			_, err := service.Register(context.Background(), tt.inputName, tt.role)
			assert.EqualError(t, err, tt.want.Error())
		})
	}
}

func TestSetDriverStatus(t *testing.T) {
	expected := domain.Driver{UserID: "driver-1", Status: "online"}
	service := NewUserService(&stubRepository{driver: expected})

	driver, err := service.SetDriverStatus(context.Background(), "driver-1", "online")

	assert.NoError(t, err)
	assert.Equal(t, expected, driver)
}

func TestSetDriverStatusRejectsEmptyID(t *testing.T) {
	service := NewUserService(&stubRepository{})

	_, err := service.SetDriverStatus(context.Background(), "", "online")

	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestUpdateDriverLocation(t *testing.T) {
	expected := domain.Driver{UserID: "driver-1", Status: "online"}
	service := NewUserService(&stubRepository{driver: expected})

	driver, err := service.UpdateDriverLocation(context.Background(), "driver-1", -6.2, 106.8)

	assert.NoError(t, err)
	assert.Equal(t, expected, driver)
}

func TestUpdateDriverLocationRejectsCoordinates(t *testing.T) {
	tests := []struct {
		name string
		lat  float64
		lng  float64
	}{
		{name: "latitude too low", lat: -91, lng: 106},
		{name: "latitude too high", lat: 91, lng: 106},
		{name: "longitude too low", lat: -6, lng: -181},
		{name: "longitude too high", lat: -6, lng: 181},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewUserService(&stubRepository{})
			_, err := service.UpdateDriverLocation(context.Background(), "driver-1", tt.lat, tt.lng)
			assert.EqualError(t, err, "coordinates out of range")
		})
	}
}
