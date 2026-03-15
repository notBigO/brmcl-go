package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/metro/platform/internal/cache"
	"github.com/metro/platform/internal/config"
	"github.com/metro/platform/internal/database"
	"github.com/metro/platform/internal/handlers"
	"github.com/metro/platform/internal/repository"
	"github.com/metro/platform/internal/services"
	"github.com/metro/platform/internal/utils"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	logger, err := utils.NewLogger(cfg.App.Env)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to init logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("Starting Bengaluru Metro Ticketing Platform",
		zap.String("env", cfg.App.Env),
		zap.String("port", cfg.App.Port),
	)

	db, err := database.NewPostgresDB(cfg, logger)
	if err != nil {
		logger.Fatal("PostgreSQL init failed", zap.Error(err))
	}

	if err := database.Migrate(db); err != nil {
		logger.Fatal("Database migration failed", zap.Error(err))
	}
	logger.Info("Database migrations applied")

	redisClient, err := cache.NewRedisClient(cfg, logger)
	if err != nil {
		logger.Fatal("Redis init failed", zap.Error(err))
	}
	defer redisClient.Close()

	userRepo := repository.NewUserRepository(db)
	stationRepo := repository.NewStationRepository(db)
	scheduleRepo := repository.NewScheduleRepository(db)
	ticketRepo := repository.NewTicketRepository(db)
	sosRepo := repository.NewSOSRepository(db)

	authSvc := services.NewAuthService(userRepo, cfg, redisClient, logger)
	scheduleSvc := services.NewScheduleService(scheduleRepo, stationRepo, redisClient, logger)
	ticketSvc := services.NewTicketService(ticketRepo, scheduleRepo, userRepo, stationRepo, redisClient, db, logger)
	sosSvc := services.NewSOSService(sosRepo, stationRepo, redisClient, logger)

	authHandler := handlers.NewAuthHandler(authSvc, logger)
	scheduleHandler := handlers.NewScheduleHandler(scheduleSvc, logger)
	ticketHandler := handlers.NewTicketHandler(ticketSvc, logger)
	sosHandler := handlers.NewSOSHandler(sosSvc, logger)

	router := handlers.NewRouter(cfg, redisClient, logger, authHandler, scheduleHandler, ticketHandler, sosHandler)
	engine := router.Setup()

	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			if err := ticketRepo.ExpireOldTickets(ctx); err != nil {
				logger.Warn("Ticket expiry job failed", zap.Error(err))
			}
			cancel()
		}
	}()

	srv := &http.Server{
		Addr:         ":" + cfg.App.Port,
		Handler:      engine,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("HTTP server started", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal("Server listen failed", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutdown signal received, draining connections...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Graceful shutdown failed", zap.Error(err))
	} else {
		logger.Info("Server shutdown cleanly")
	}
}
