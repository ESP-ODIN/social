package repository

import (
	"context"

	"social/internal/model"
)

var ErrProfileNotFound = model.ErrProfileNotFound
var ErrUsernameTaken = model.ErrUsernameTaken

type ProfileRepository interface {
	GetByUserID(ctx context.Context, userID string) (model.Profile, error)
	UpdateProfile(ctx context.Context, userID string, in model.UpdateProfile) (model.Profile, error)
	GetPublicByUserID(ctx context.Context, userID, viewerID string) (model.PublicProfile, error)
}
