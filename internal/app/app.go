package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/ARM-auto-place/users/internal/config"
	"github.com/ARM-auto-place/users/internal/storage/postgres"
	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
)

type Server interface {
	Fiber() *fiber.App
	ServeHealth(address string, response any)
	Shutdown()
}

// Run owns the database pools and server lifetime for both API processes.
func Run(cfg config.ServerConfig, newServer func(context.Context, zerolog.Logger, postgres.UsersStorage) Server) error {
	logger := cfg.Logger()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	users, err := postgres.New(ctx, cfg.Users)
	if err != nil {
		return fmt.Errorf("connect to users postgres: %w", err)
	}
	defer users.GetMasterConn().Close()
	defer users.GetReplicaConn().Close()
	cars, err := postgres.New(ctx, cfg.Cars)
	if err != nil {
		return fmt.Errorf("connect to cars postgres: %w", err)
	}
	defer cars.GetMasterConn().Close()
	defer cars.GetReplicaConn().Close()

	server := newServer(ctx, logger, postgres.NewUsersStorage(users, cars))
	server.ServeHealth(cfg.HealthBind, fiber.Map{"status": "ok"})
	listen := make(chan error, 1)
	go func() {
		logger.Info().Str("address", cfg.ServiceBind).Msg("HTTP server starting")
		listen <- server.Fiber().Listen(cfg.ServiceBind)
	}()

	select {
	case err = <-listen:
		stop()
	case <-ctx.Done():
		logger.Info().Msg("server stopping")
	}

	shutdown, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	done := make(chan struct{})
	go func() {
		server.Shutdown()
		close(done)
	}()
	select {
	case <-done:
		return err
	case <-shutdown.Done():
		return shutdown.Err()
	}
}
