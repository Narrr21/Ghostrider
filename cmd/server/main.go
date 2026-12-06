package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/narrr21/ghostrider/internal/config"
	"github.com/narrr21/ghostrider/internal/geo"
	"github.com/narrr21/ghostrider/internal/httpapi"
	"github.com/narrr21/ghostrider/internal/matching"
	"github.com/narrr21/ghostrider/internal/repository"
	"github.com/narrr21/ghostrider/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration error", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("create database pool", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		slog.Error("database unavailable", "error", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.Handle("/health", httpapi.HealthHandler{DB: pool})
	repo := repository.NewPostgresRepository(pool)
	locationStore := geo.NewStore()
	userService := service.NewUserService(repo, locationStore)
	mux.Handle("/users", httpapi.NewUserHandler(userService))
	mux.Handle("/drivers/", httpapi.NewDriverHandler(userService))
	tripService := service.NewTripService(repo)
	matchingPool := matching.NewPool(
		geo.NewNearestStrategy(locationStore),
		tripService,
		repo,
		locationStore,
		4,
		15*time.Second,
	)
	matchingPool.Start(ctx)
	historyService := service.NewHistoryService(repo)
	tripHandler := httpapi.NewTripHandler(tripService, matchingPool)
	tripHandler.SetHistory(historyService)
	mux.Handle("/trips", tripHandler)
	mux.Handle("/trips/", tripHandler)
	mux.Handle("/fares/estimate", httpapi.NewFareHandler(service.NewFareService()))

	server := &http.Server{
		Addr:              cfg.Host + ":" + cfg.Port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			slog.Error("server shutdown", "error", err)
		}
	}()

	slog.Info("ghostrider starting", "address", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
	slog.Info("ghostrider stopped")
}
