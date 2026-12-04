package implementation

import (
	"context"

	"github.com/google/uuid"
	"social/internal/service"
)

func (s *notificationService) MarkAsRead(ctx context.Context, id string, userID uuid.UUID) error {
	parsed, err := uuid.Parse(id)
	if err != nil || parsed == uuid.Nil {
		return service.ErrInvalidNotificationID
	}
	if userID == uuid.Nil {
		return service.ErrPostUnauthorized
	}
	return s.repo.MarkAsRead(ctx, parsed.String(), userID.String())
}
