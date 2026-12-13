package internalapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ARM-auto-place/access/pkg/client/transport/jsonrpc"
	storageErrors "github.com/ARM-auto-place/users/internal/models/errors"
	"github.com/ARM-auto-place/users/internal/service"
	"github.com/ARM-auto-place/users/internal/storage/postgres"
	"github.com/ARM-auto-place/users/internal/transport/jsonRPC/externalapi"
	"github.com/ARM-auto-place/users/internal/transport/jsonRPC/internalapi"
	"github.com/ARM-auto-place/users/swaggers/externalapi/models"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

func TestGetCarOwner(t *testing.T) {
	carID, userID, requestID := uuid.New(), uuid.New(), uuid.New()
	params := fmt.Sprintf(`{"carID":%q}`, carID)

	for _, tt := range []struct {
		name        string
		params      string
		storageErr  error
		wantErrCode int
		wantMessage string
	}{
		{name: "returns seller profile", params: params},
		{name: "missing ID", params: `{}`, wantErrCode: -32602, wantMessage: "carID must contain a valid UUID"},
		{name: "zero ID", params: fmt.Sprintf(`{"carID":%q}`, uuid.Nil), wantErrCode: -32602, wantMessage: "carID must contain a valid UUID"},
		{name: "malformed ID", params: fmt.Sprintf(`{"carID":"x%sy"}`, carID), wantErrCode: -32602, wantMessage: "carID must contain a valid UUID"},
		{name: "owner missing", params: params, storageErr: storageErrors.ErrCarOwnerNotFound, wantErrCode: 1001, wantMessage: "car owner not found"},
		{name: "storage unavailable", params: params, storageErr: errors.New("private database error"), wantErrCode: -32603, wantMessage: "internal server error"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			storage := carOwnerStorageStub{get: func(id uuid.UUID) (models.SellerProfile, error) {
				if id != carID || tt.wantErrCode == -32602 {
					t.Errorf("unexpected lookup for car %s", id)
				}
				return models.SellerProfile{UserID: userID, Name: "Alex"}, tt.storageErr
			}}
			svc := service.NewUsersService(zerolog.Nop(), storage)
			app := externalapi.New(zerolog.Nop(), externalapi.Service(internalapi.New(svc, time.Second))).Fiber()
			body := fmt.Sprintf(`{"jsonrpc":"2.0","id":%q,"method":"internalapi.getcarowner","params":%s}`, requestID, tt.params)
			request := httptest.NewRequest(http.MethodPost, "/internalAPI", strings.NewReader(body))
			request.Header.Set("Content-Type", "application/json")
			res, err := app.Test(request)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = res.Body.Close() }()

			if res.StatusCode != http.StatusOK {
				t.Fatalf("HTTP status = %d, want 200", res.StatusCode)
			}
			var reply jsonrpc.ResponseRPC
			if err := json.NewDecoder(res.Body).Decode(&reply); err != nil {
				t.Fatal(err)
			}
			if reply.JSONRPC != "2.0" || reply.ID != requestID {
				t.Fatalf("unexpected JSON-RPC response: %+v", reply)
			}
			if tt.wantErrCode != 0 {
				if reply.Error == nil || reply.Error.Code != tt.wantErrCode || reply.Error.Message != tt.wantMessage || reply.Result != nil {
					t.Fatalf("response = %+v, want only error %d: %s", reply, tt.wantErrCode, tt.wantMessage)
				}
				return
			}

			var result struct {
				Profile map[string]json.RawMessage `json:"profile"`
			}
			if err := reply.GetObject(&result); err != nil {
				t.Fatal(err)
			}
			if reply.Error != nil || string(result.Profile["userId"]) != fmt.Sprintf("%q", userID) ||
				string(result.Profile["name"]) != `"Alex"` {
				t.Fatalf("unexpected result: %s, error: %v", reply.Result, reply.Error)
			}
			for _, field := range []string{"phone", "email", "address", "settings"} {
				if _, exists := result.Profile[field]; exists {
					t.Errorf("field %s should be omitted", field)
				}
			}
		})
	}
}

type carOwnerStorageStub struct {
	postgres.UsersStorage
	get func(uuid.UUID) (models.SellerProfile, error)
}

func (s carOwnerStorageStub) GetCarOwner(_ context.Context, id uuid.UUID) (models.SellerProfile, error) {
	return s.get(id)
}
