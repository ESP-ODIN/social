package implementation

import (
	"context"
	"unicode/utf8"

	"github.com/google/uuid"
	"social/internal/dto"
	"social/internal/model"
	"social/internal/service"
)

func (s *commentService) Update(ctx context.Context, postID, commentID string, authorID uuid.UUID, req dto.UpdateCommentRequest) (model.Comment, error) {
	parsedPostID, err := uuid.Parse(postID)
	if err != nil || parsedPostID == uuid.Nil {
		return model.Comment{}, service.ErrInvalidPostID
	}
	parsedCommentID, err := uuid.Parse(commentID)
	if err != nil || parsedCommentID == uuid.Nil {
		return model.Comment{}, service.ErrInvalidCommentID
	}
	if authorID == uuid.Nil {
		return model.Comment{}, service.ErrPostUnauthorized
	}
	if n := utf8.RuneCountInString(req.Content); n < 1 || n > 2000 {
		return model.Comment{}, service.ErrInvalidComment
	}
	return s.repo.Update(ctx, model.Comment{
		ID:       parsedCommentID.String(),
		PostID:   parsedPostID.String(),
		AuthorID: authorID.String(),
		Content:  req.Content,
	})
}
