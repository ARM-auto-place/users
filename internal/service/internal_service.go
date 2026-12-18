package service

import (
	"context"

	"github.com/ARM-auto-place/users/internal/storage/postgres"
	"github.com/ARM-auto-place/users/pkg/interfaces/internalapi"
	customErrors "github.com/ARM-auto-place/users/pkg/models/errors"
	"github.com/ARM-auto-place/users/swaggers/externalapi/models"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type internalUsersService struct {
	logger  zerolog.Logger
	storage postgres.UsersStorage
}

func NewInternalUsersAPIService(logger zerolog.Logger, storage postgres.UsersStorage) internalapi.InternalUsersAPI {
	return &internalUsersService{logger: logger, storage: storage}
}

func (s *internalUsersService) GetCarOwner(ctx context.Context, carID uuid.UUID) (models.SellerProfile, error) {
	if carID == uuid.Nil {
		return models.SellerProfile{}, customErrors.BadRequest("carID must contain a valid UUID")
	}

	profile, err := s.storage.GetCarOwner(ctx, carID)
	if err != nil {
		return models.SellerProfile{}, storageError(ctx, s.logger, "get car owner", err)
	}
	return profile, nil
}
