package internalapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"time"

	customErrors "github.com/ARM-auto-place/users/pkg/models/errors"
	"github.com/ARM-auto-place/users/swaggers/externalapi/models"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

const (
	rpcVersion        = "2.0"
	getCarOwnerMethod = "internalapi.getcarowner"
	maxBatchSize      = 100

	codeParseError     = -32700
	codeInvalidRequest = -32600
	codeMethodNotFound = -32601
	codeInvalidParams  = -32602
	codeInternalError  = -32603
)

type carOwnerService interface {
	GetCarOwner(context.Context, uuid.UUID) (models.SellerProfile, error)
}

type Handler struct {
	service carOwnerService
	timeout time.Duration
}

func New(service carOwnerService, timeout time.Duration) *Handler {
	return &Handler{service: service, timeout: timeout}
}

func (h *Handler) SetRoutes(app *fiber.App) {
	app.Post("/internalAPI", h.serveRPC)
}

type rpcRequest struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcResponse struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  *carOwnerResult `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type carOwnerResult struct {
	Profile models.SellerProfile `json:"profile"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (h *Handler) serveRPC(ctx *fiber.Ctx) error {
	ctx.Set(fiber.HeaderCacheControl, "no-store")
	body := bytes.TrimLeft(ctx.Body(), " \t\r\n")
	if !json.Valid(body) {
		return ctx.JSON(rpcResponse{Version: rpcVersion, Error: &rpcError{Code: codeParseError, Message: "parse error"}})
	}

	requestCtx := ctx.UserContext()
	if h.timeout > 0 {
		var cancel context.CancelFunc
		requestCtx, cancel = context.WithTimeout(requestCtx, h.timeout)
		defer cancel()
	}

	if body[0] == '[' {
		var requests []json.RawMessage
		if err := json.Unmarshal(body, &requests); err != nil || len(requests) == 0 || len(requests) > maxBatchSize {
			return ctx.JSON(invalidRequest())
		}
		responses := make([]*rpcResponse, 0, len(requests))
		for _, request := range requests {
			if response := h.call(requestCtx, request); response != nil {
				responses = append(responses, response)
			}
		}
		if len(responses) == 0 {
			return ctx.Status(fiber.StatusNoContent).Send(nil)
		}
		return ctx.JSON(responses)
	}

	if response := h.call(requestCtx, body); response != nil {
		return ctx.JSON(response)
	}
	return ctx.Status(fiber.StatusNoContent).Send(nil)
}

func (h *Handler) call(ctx context.Context, body json.RawMessage) *rpcResponse {
	var request rpcRequest
	if err := json.Unmarshal(body, &request); err != nil || request.Version != rpcVersion ||
		request.Method == "" || !validID(request.ID) {
		return invalidRequest()
	}

	response := rpcResponse{Version: rpcVersion, ID: request.ID}
	if request.Method == getCarOwnerMethod {
		response.Result, response.Error = h.getCarOwner(ctx, request.Params)
	} else {
		response.Error = &rpcError{Code: codeMethodNotFound, Message: "method not found"}
	}
	if request.ID == nil {
		return nil
	}
	return &response
}

func validID(id json.RawMessage) bool {
	if len(id) == 0 {
		return true
	}
	switch id[0] {
	case '{', '[', 't', 'f':
		return false
	default:
		return true
	}
}

func invalidRequest() *rpcResponse {
	return &rpcResponse{Version: rpcVersion, Error: &rpcError{Code: codeInvalidRequest, Message: "invalid request"}}
}

func (h *Handler) getCarOwner(ctx context.Context, data json.RawMessage) (*carOwnerResult, *rpcError) {
	const invalidCarIDMessage = "carID must contain a valid UUID"
	var params struct {
		CarID string `json:"carID"`
	}
	if err := json.Unmarshal(data, &params); err != nil || uuid.Validate(params.CarID) != nil {
		return nil, &rpcError{Code: codeInvalidParams, Message: invalidCarIDMessage}
	}
	carID, err := uuid.Parse(params.CarID)
	if err != nil || carID == uuid.Nil {
		return nil, &rpcError{Code: codeInvalidParams, Message: invalidCarIDMessage}
	}

	profile, err := h.service.GetCarOwner(ctx, carID)
	if err == nil {
		return &carOwnerResult{Profile: profile}, nil
	}

	var publicError *customErrors.Error
	if errors.As(err, &publicError) && publicError.GetStatusCode() == fiber.StatusNotFound {
		return nil, &rpcError{Code: customErrors.CodeCarOwnerNotFound, Message: publicError.Error()}
	}
	return nil, &rpcError{Code: codeInternalError, Message: "internal server error"}
}
