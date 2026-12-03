package repository

import (
	"context"
	"errors"

	"social/internal/model"
)

var ErrAlreadyBookmarked = errors.New("user already bookmarked this post")

type BookmarkRepository interface {
	Create(context.Context, model.Bookmark) (model.Bookmark, error)
	Delete(ctx context.Context, postID, userID string) error
	ListByUserID(ctx context.Context, userID string) ([]model.Bookmark, error)
}
