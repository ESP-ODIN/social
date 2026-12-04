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
var ErrInvalidCommentID = errors.New("comment id must be a non-zero UUID")
var ErrCommentNotFound = model.ErrCommentNotFound
var ErrCommentForbidden = model.ErrCommentForbidden
var ErrDeleteCommentForbidden = model.ErrDeleteCommentForbidden

type CommentService interface {
	GetReplies(context.Context, string, string, int, int) ([]model.Comment, error)
	CreateReply(context.Context, string, string, uuid.UUID, dto.CreateCommentRequest) (model.Comment, error)
	Create(context.Context, string, uuid.UUID, dto.CreateCommentRequest) (model.Comment, error)
	GetByPostID(context.Context, string, int, int) ([]model.CommentWithRepliesCount, error)
	Update(context.Context, string, string, uuid.UUID, dto.UpdateCommentRequest) (model.Comment, error)
	Delete(context.Context, string, string, uuid.UUID) error
}
