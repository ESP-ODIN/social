package service

import (
	"context"
	"errors"

	"social/internal/dto"
	"social/internal/model"
)

var ErrProfileNotFound = model.ErrProfileNotFound

var ErrInvalidProfile = errors.New("invalid profile fields")

type ProfilesService interface {
	GetByUserID(ctx context.Context, userID string) (model.Profile, error)
	UpdateProfile(ctx context.Context, userID string, req dto.UpdateProfileRequest) (model.Profile, error)
	GetPublicByUserID(ctx context.Context, userID string, viewerID string) (model.PublicProfile, error)
}
