package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ARM-auto-place/access/pkg/client/transport/jsonrpc"
	"github.com/ARM-auto-place/users/internal/transport/jsonRPC/externalapi"
	"github.com/ARM-auto-place/users/internal/transport/jsonRPC/middlewares"
	usersapi "github.com/ARM-auto-place/users/pkg/interfaces/externalapi"
	"github.com/ARM-auto-place/users/swaggers/externalapi/models"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func TestProfileAccess(t *testing.T) {
	tests := []struct {
		name        string
		rpcPayload  string
		upstreamErr bool
		wantStatus  int
	}{
		{name: "admin", rpcPayload: `"result":{"role":"admin"}`, wantStatus: http.StatusOK},
		{name: "owner", rpcPayload: `"result":{"role":"owner"}`, wantStatus: http.StatusOK},
		{name: "other role", rpcPayload: `"result":{"role":"viewer"}`, wantStatus: http.StatusForbidden},
		{name: "empty role", rpcPayload: `"result":{"role":""}`, wantStatus: http.StatusForbidden},
		{name: "role not assigned", rpcPayload: `"error":{"code":1001,"message":"role not assigned"}`, wantStatus: http.StatusForbidden},
		{name: "access internal error", rpcPayload: `"error":{"code":-32603,"message":"internal server error"}`, wantStatus: http.StatusInternalServerError},
		{name: "access unavailable", upstreamErr: true, wantStatus: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			access := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var request jsonrpc.RequestRPC
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Errorf("decode JSON-RPC request: %v", err)
					http.Error(w, "bad request", http.StatusBadRequest)
					return
				}
				if tt.upstreamErr {
					http.Error(w, "unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				if _, err := fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%q,%s}`, request.ID.String(), tt.rpcPayload); err != nil {
					t.Errorf("write JSON-RPC response: %v", err)
				}
			}))
			defer access.Close()

			app := fiber.New()
			svc := middlewares.NewAccessMiddleware(profileServiceStub{}, newAccessClient(access.URL))
			externalapi.NewExternalAPI(svc).SetRoutes(app)

			req := httptest.NewRequest(http.MethodGet, "/api/users/v1/profile", nil)
			req.Header.Set("X-User-Id", "00000000-0000-0000-0000-000000000001")
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != tt.wantStatus {
				t.Errorf("HTTP status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
		})
	}
}

type profileServiceStub struct {
	usersapi.ExternalAPI
}

func (profileServiceStub) GetProfile(context.Context, uuid.UUID) (models.Profile, error) {
	return models.Profile{}, nil
}
