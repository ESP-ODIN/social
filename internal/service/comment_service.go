package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"social/internal/dto"
	"social/internal/model"
)

var ErrInvalidComment = errors.New("content must contain between 1 and 2000 characters")

type CommentService interface {
	Create(context.Context, string, uuid.UUID, dto.CreateCommentRequest) (model.Comment, error)
}
