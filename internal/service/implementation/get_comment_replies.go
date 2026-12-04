package implementation

import (
	"context"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/service"
)

func (s *commentService) GetReplies(ctx context.Context, postID, commentID string, limit, offset int) ([]model.Comment, error) {
	parsed, err := uuid.Parse(postID)
	if err != nil || parsed == uuid.Nil {
		return nil, service.ErrInvalidPostID
	}
	parsedCommentID, err := uuid.Parse(commentID)
	if err != nil || parsedCommentID == uuid.Nil {
		return nil, service.ErrInvalidCommentID
	}
	if limit < 1 || limit > 100 || offset < 0 {
		return nil, service.ErrInvalidCommentPagination
	}
	return s.repo.GetReplies(ctx, parsed.String(), parsedCommentID.String(), limit, offset)
}
