package main

import (
	"context"
	"log"

	"github.com/ARM-auto-place/users/internal/app"
	"github.com/ARM-auto-place/users/internal/config"
	"github.com/ARM-auto-place/users/internal/service"
	"github.com/ARM-auto-place/users/internal/storage/postgres"
	"github.com/ARM-auto-place/users/internal/transport/jsonRPC/internalapi"
	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
)

func main() {
	cfg, err := config.InternalValues()
	if err != nil {
		log.Fatal(err)
	}
	err = app.Run(cfg.ServerConfig, func(ctx context.Context, logger zerolog.Logger, storage postgres.UsersStorage) app.Server {
		server := newServer(ctx, cfg, logger, storage)
		server.ServeMetrics(logger, cfg.MetricsPath, cfg.MetricsBind)
		return server
	})
	if err != nil {
		log.Fatal(err)
	}
}

func newServer(ctx context.Context, cfg config.InternalConfig, logger zerolog.Logger, storage postgres.UsersStorage) *internalapi.Server {
	svc := service.NewInternalUsersAPIService(logger, storage)
	return internalapi.New(logger,
		internalapi.SetReadBufferSize(cfg.MaxRequestHeaderSize),
		internalapi.MaxBodySize(cfg.MaxRequestBodySize),
		internalapi.ReadTimeout(cfg.ReadTimeout),
		internalapi.WriteTimeout(cfg.WriteTimeout),
		internalapi.MaxBatchSize(100),
		internalapi.MaxBatchWorkers(1),
		internalapi.WithRequestID("X-Request-Id"),
		internalapi.Use(func(c *fiber.Ctx) error {
			requestCtx, cancel := context.WithTimeout(ctx, cfg.WriteTimeout)
			defer cancel()
			c.SetUserContext(zerolog.Ctx(c.UserContext()).WithContext(requestCtx))
			c.Set(fiber.HeaderCacheControl, "no-store")
			return c.Next()
		}),
		internalapi.InternalUsersAPI(internalapi.NewInternalUsersAPI(svc)),
	).WithLog().WithMetrics()
}
