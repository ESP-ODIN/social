package repository

import (
	"context"

	"social/internal/model"
)

type CommentRepository interface {
	// Create persists the comment and its notification atomically, except for self-comments.
	Create(context.Context, model.Comment) (model.Comment, error)
	GetByPostID(context.Context, string, int, int) ([]model.CommentWithRepliesCount, error)
}
