package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"social/internal/dto"
	"social/internal/model"
)

var ErrInvalidPost = errors.New("author_id must not be empty, content must not be empty, and media_url must be at most 255 characters")
var ErrInvalidPostID = errors.New("post id must be a non-zero UUID")
var ErrPostNotFound = model.ErrPostNotFound
var ErrPostForbidden = errors.New("only the author can delete this post")
var ErrPostUnauthorized = errors.New("unauthorized")

var ErrInvalidUserID = errors.New("user id must be a non-zero UUID")
var ErrInvalidPostPagination = errors.New("limit must be between 1 and 100 and offset must be non-negative")

type PostService interface {
	Create(context.Context, uuid.UUID, dto.CreatePostRequest) (model.Post, error)
	GetByID(context.Context, string) (model.Post, error)
	GetByUserID(ctx context.Context, userID string, limit, offset int) ([]model.Post, error)
	Delete(context.Context, string, uuid.UUID) error
}
