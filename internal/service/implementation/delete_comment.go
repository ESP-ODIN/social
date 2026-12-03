package implementation

import (
	"context"

	"github.com/google/uuid"
	"social/internal/service"
)

func (s *commentService) Delete(ctx context.Context, postID, commentID string, userID uuid.UUID) error {
	parsedPostID, err := uuid.Parse(postID)
	if err != nil || parsedPostID == uuid.Nil {
		return service.ErrInvalidPostID
	}
	parsedCommentID, err := uuid.Parse(commentID)
	if err != nil || parsedCommentID == uuid.Nil {
		return service.ErrInvalidCommentID
	}
	if userID == uuid.Nil {
		return service.ErrPostUnauthorized
	}
	return s.repo.Delete(ctx, parsedPostID.String(), parsedCommentID.String(), userID.String())
}
