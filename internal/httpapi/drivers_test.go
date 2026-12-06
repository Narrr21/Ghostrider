package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/narrr21/ghostrider/internal/service"
	"github.com/stretchr/testify/assert"
)

func TestDriverStatusHandler(t *testing.T) {
	userService := service.NewUserService(&httpStubRepository{})
	handler := NewDriverHandler(userService)
	req := httptest.NewRequest(http.MethodPut, "/drivers/driver-1/status", strings.NewReader(`{"status":"online"}`))
	req.Header.Set("X-User-ID", "driver-1")
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	assert.Equal(t, http.StatusOK, res.Code)
	assert.Contains(t, res.Body.String(), `"status":"online"`)
}

func TestDriverStatusHandlerRejectsMismatch(t *testing.T) {
	userService := service.NewUserService(&httpStubRepository{})
	handler := NewDriverHandler(userService)
	req := httptest.NewRequest(http.MethodPut, "/drivers/driver-1/status", strings.NewReader(`{"status":"online"}`))
	req.Header.Set("X-User-ID", "other-user")
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	assert.Equal(t, http.StatusForbidden, res.Code)
	assert.Contains(t, res.Body.String(), "forbidden")
}

func TestDriverLocationHandler(t *testing.T) {
	userService := service.NewUserService(&httpStubRepository{})
	handler := NewDriverHandler(userService)
	req := httptest.NewRequest(http.MethodPut, "/drivers/driver-1/location", strings.NewReader(`{"latitude":-6.2,"longitude":106.8}`))
	req.Header.Set("X-User-ID", "driver-1")
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	assert.Equal(t, http.StatusOK, res.Code)
	assert.Contains(t, res.Body.String(), `"latitude":-6.2`)
	assert.Contains(t, res.Body.String(), `"longitude":106.8`)
}
