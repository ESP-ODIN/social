package implementation

import (
	"context"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/service"
)

func (s *notificationService) ListByUserID(ctx context.Context, userID uuid.UUID, limit, offset int, unread bool) ([]model.Notification, int64, error) {
	if userID == uuid.Nil {
		return nil, 0, service.ErrPostUnauthorized
	}
	if limit < 1 || limit > 100 || offset < 0 {
		return nil, 0, service.ErrInvalidNotificationPagination
	}
	return s.repo.ListByUserID(ctx, userID.String(), limit, offset, unread)
}
