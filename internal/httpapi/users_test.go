package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/narrr21/ghostrider/internal/domain"
	"github.com/narrr21/ghostrider/internal/repository"
	"github.com/narrr21/ghostrider/internal/service"
	"github.com/stretchr/testify/assert"
)

type httpStubRepository struct{}

func (*httpStubRepository) CreateUser(_ context.Context, _ string, _ domain.UserRole) (domain.User, error) {
	return domain.User{ID: "user-1", Name: "Nadhif", Role: domain.RoleRider}, nil
}

func (*httpStubRepository) SetDriverStatus(_ context.Context, _ string, status string) (domain.Driver, error) {
	if status != "online" && status != "offline" {
		return domain.Driver{}, repository.ErrInvalidStatus
	}
	return domain.Driver{UserID: "driver-1", Status: status}, nil
}

func (*httpStubRepository) UpdateDriverLocation(_ context.Context, _ string, lat, lng float64) (domain.Driver, error) {
	return domain.Driver{UserID: "driver-1", Status: "online", Latitude: &lat, Longitude: &lng}, nil
}

func TestRegisterHandler(t *testing.T) {
	userService := service.NewUserService(&httpStubRepository{})
	handler := NewUserHandler(userService)
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(`{"name":"Nadhif","role":"rider"}`))
	res := httptest.NewRecorder()

	handler.Register(res, req)

	assert.Equal(t, http.StatusCreated, res.Code)
	assert.JSONEq(t, `{"id":"user-1","name":"Nadhif","role":"rider","created_at":"0001-01-01T00:00:00Z"}`, res.Body.String())
}

func TestRegisterHandlerRejectsInvalidRole(t *testing.T) {
	userService := service.NewUserService(&httpStubRepository{})
	handler := NewUserHandler(userService)
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(`{"name":"Nadhif","role":"admin"}`))
	res := httptest.NewRecorder()

	handler.Register(res, req)

	assert.Equal(t, http.StatusBadRequest, res.Code)
	assert.Contains(t, res.Body.String(), "invalid_role")
}
