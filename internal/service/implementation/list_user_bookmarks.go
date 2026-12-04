package implementation

import (
	"context"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/service"
)

func (s *bookmarkService) ListByUserID(ctx context.Context, userID uuid.UUID) ([]model.Bookmark, error) {
	if userID == uuid.Nil {
		return nil, service.ErrPostUnauthorized
	}
	return s.repo.ListByUserID(ctx, userID.String())
}
