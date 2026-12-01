package service

import (
	"context"
	"social/internal/model"
)

var ErrProfileNotFound = model.ErrProfileNotFound

type ProfilesService interface {
	GetByUserID(ctx context.Context, userID string) (model.Profile, error)
}
