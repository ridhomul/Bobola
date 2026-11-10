package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ridhomul/Bobola/services/player/internal/audit"
	"github.com/ridhomul/Bobola/services/player/internal/auth"
	"github.com/ridhomul/Bobola/services/player/internal/config"
	"github.com/ridhomul/Bobola/services/player/internal/db"
	"github.com/ridhomul/Bobola/services/player/internal/httpapi"
	"github.com/ridhomul/Bobola/services/player/internal/photo"
	"github.com/ridhomul/Bobola/services/player/internal/player"
	"github.com/ridhomul/Bobola/services/player/internal/serviceauth"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	if err := run(logger); err != nil {
		logger.Error("service stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	dbContext, dbCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer dbCancel()

	pool, err := db.Open(dbContext, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()

	playerRepository := player.NewPostgresRepository(pool)

	photoStore, err := photo.NewLocalStore(cfg.ProfilePhotoDir)
	if err != nil {
		return fmt.Errorf("open profile photo store: %w", err)
	}

	authContext, authCancel := context.WithCancel(context.Background())
	defer authCancel()

	validator, err := auth.NewClerkValidator(authContext, auth.ClerkConfig{
		Issuer:            cfg.ClerkIssuer,
		JWKSURL:           cfg.ClerkJWKSURL,
		AuthorizedParties: cfg.ClerkParties,
		Audience:          cfg.ClerkAudience,
	})
	if err != nil {
		return fmt.Errorf("configure authentication: %w", err)
	}

	auditRecorder := audit.NewPostgresRecorder(pool)
	internalAuth := serviceauth.New(map[string]string{
		"performance": cfg.InternalPerformanceToken,
		"medical":     cfg.InternalMedicalToken,
		"contract":    cfg.InternalContractToken,
	}, logger)

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           httpapi.New(pool, playerRepository, photoStore, validator, auditRecorder, internalAuth, logger).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("service listening",
			"service", cfg.ServiceName,
			"port", cfg.Port,
		)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	stopContext, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErrors:
		return fmt.Errorf("serve: %w", err)
	case <-stopContext.Done():
		logger.Info("shutdown requested")
	}

	shutdownContext, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownContext); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}

	logger.Info("service stopped cleanly")
	return nil
}
