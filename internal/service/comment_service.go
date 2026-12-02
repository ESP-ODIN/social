package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"social/internal/dto"
	"social/internal/model"
)

var ErrInvalidComment = errors.New("content must contain between 1 and 2000 characters")
var ErrInvalidCommentPagination = errors.New("limit must be between 1 and 100 and offset must be non-negative")

type CommentService interface {
	Create(context.Context, string, uuid.UUID, dto.CreateCommentRequest) (model.Comment, error)
	GetByPostID(context.Context, string, int, int) ([]model.CommentWithRepliesCount, error)
}
