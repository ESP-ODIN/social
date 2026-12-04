package repository

import (
	"context"

	"social/internal/model"
)

var ErrCommentNotFound = model.ErrCommentNotFound
var ErrCommentForbidden = model.ErrCommentForbidden
var ErrDeleteCommentForbidden = model.ErrDeleteCommentForbidden

type CommentRepository interface {
	GetReplies(context.Context, string, string, int, int) ([]model.Comment, error)
	// Create persists the comment and its notification atomically, except for self-comments.
	Create(context.Context, model.Comment) (model.Comment, error)
	GetByPostID(context.Context, string, int, int) ([]model.CommentWithRepliesCount, error)
	Update(context.Context, model.Comment) (model.Comment, error)
	Delete(context.Context, string, string, string) error
}
