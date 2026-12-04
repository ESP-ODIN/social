package implementation

import (
	"context"

	"github.com/google/uuid"
	"social/internal/service"
)

func (s *notificationService) MarkAllAsRead(ctx context.Context, userID uuid.UUID) error {
	if userID == uuid.Nil {
		return service.ErrPostUnauthorized
	}
	return s.repo.MarkAllAsRead(ctx, userID.String())
}
