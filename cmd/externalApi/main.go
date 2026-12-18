package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"time"

	accessClient "github.com/ARM-auto-place/access/pkg/client/transport"
	"github.com/ARM-auto-place/access/pkg/client/transport/jsonrpc"
	"github.com/ARM-auto-place/users/internal/app"
	"github.com/ARM-auto-place/users/internal/config"
	"github.com/ARM-auto-place/users/internal/service"
	"github.com/ARM-auto-place/users/internal/storage/postgres"
	customhandlers "github.com/ARM-auto-place/users/internal/transport/custom-handels"
	"github.com/ARM-auto-place/users/internal/transport/jsonRPC/externalapi"
	"github.com/ARM-auto-place/users/internal/transport/jsonRPC/middlewares"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/rs/zerolog"
)

func main() {
	cfg, err := config.Values()
	if err != nil {
		log.Fatal(err)
	}
	err = app.Run(cfg.ServerConfig, func(_ context.Context, logger zerolog.Logger, storage postgres.UsersStorage) app.Server {
		return newServer(cfg, logger, storage)
	})
	if err != nil {
		log.Fatal(err)
	}
}

func newServer(cfg config.Config, logger zerolog.Logger, storage postgres.UsersStorage) *externalapi.Server {
	svc := service.NewUsersService(logger, storage)
	externalSvc := middlewares.NewAccessMiddleware(svc, newAccessClient(cfg.AccessAddr))
	return externalapi.New(logger,
		externalapi.SetReadBufferSize(cfg.MaxRequestHeaderSize),
		externalapi.MaxBodySize(cfg.MaxRequestBodySize),
		externalapi.ReadTimeout(cfg.ReadTimeout),
		externalapi.WriteTimeout(cfg.WriteTimeout),
		externalapi.WithRequestID("X-Request-Id"),
		externalapi.Use(cors.New(cors.Config{
			AllowOriginsFunc: func(origin string) bool { return slices.Contains(cfg.AllowedOrigins, origin) },
			AllowMethods:     "GET,POST,OPTIONS",
			AllowHeaders:     "Content-Type,Accept,X-Request-Id",
			AllowCredentials: true,
		})),
		externalapi.Use(customhandlers.LogRequests),
		externalapi.Use(customhandlers.JSONRequests),
		externalapi.ExternalAPI(externalapi.NewExternalAPI(externalSvc)),
	)
}

func newAccessClient(addr string) *accessClient.ClientInternalAPI {
	return accessClient.New(addr,
		accessClient.ClientOption(jsonrpc.ClientHTTP(&http.Client{Timeout: 5 * time.Second})),
		accessClient.DecodeError(func(data json.RawMessage) error {
			var rpcErr jsonrpc.RPCError
			if err := json.Unmarshal(data, &rpcErr); err != nil {
				return err
			}
			return &rpcErr
		}),
	).InternalAPI()
}
