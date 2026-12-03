package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"social/internal/model"
)

var ErrAlreadyBookmarked = errors.New("user already bookmarked this post")

type BookmarkService interface {
	Create(ctx context.Context, postID string, userID uuid.UUID) (model.Bookmark, error)
	Delete(ctx context.Context, postID string, userID uuid.UUID) error
	ListByUserID(ctx context.Context, userID uuid.UUID) ([]model.Bookmark, error)
}
