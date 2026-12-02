package implementation

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/repository"
	"social/internal/service"
)

func (s *bookmarkService) Create(ctx context.Context, postID string, userID uuid.UUID) (model.Bookmark, error) {
	parsedPostID, err := uuid.Parse(postID)
	if err != nil || parsedPostID == uuid.Nil {
		return model.Bookmark{}, service.ErrInvalidPostID
	}
	if userID == uuid.Nil {
		return model.Bookmark{}, service.ErrPostUnauthorized
	}
	bookmark, err := s.repo.Create(ctx, model.Bookmark{
		PostID: parsedPostID.String(),
		UserID: userID.String(),
	})
	if errors.Is(err, repository.ErrAlreadyBookmarked) {
		return model.Bookmark{}, service.ErrAlreadyBookmarked
	}
	if errors.Is(err, repository.ErrPostNotFound) {
		return model.Bookmark{}, service.ErrPostNotFound
	}
	return bookmark, err
}
