package implementation

import (
	"context"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/service"
)

func (s *commentService) GetByPostID(ctx context.Context, postID string, limit, offset int) ([]model.CommentWithRepliesCount, error) {
	parsed, err := uuid.Parse(postID)
	if err != nil || parsed == uuid.Nil {
		return nil, service.ErrInvalidPostID
	}
	if limit < 1 || limit > 100 || offset < 0 {
		return nil, service.ErrInvalidCommentPagination
	}
	return s.repo.GetByPostID(ctx, parsed.String(), limit, offset)
}
