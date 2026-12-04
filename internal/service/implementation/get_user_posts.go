package implementation

import (
	"context"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/service"
)

func (s *postService) GetByUserID(ctx context.Context, userID string, limit, offset int) ([]model.Post, error) {
	parsed, err := uuid.Parse(userID)
	if err != nil || parsed == uuid.Nil {
		return nil, service.ErrInvalidUserID
	}
	if limit < 1 || limit > 100 || offset < 0 {
		return nil, service.ErrInvalidPostPagination
	}
	return s.repo.GetByAuthorID(ctx, parsed.String(), limit, offset)
}
