package implementation

import (
	"context"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/service"
)

func (s *notificationService) GetByID(ctx context.Context, id string, userID uuid.UUID) (model.Notification, error) {
	parsed, err := uuid.Parse(id)
	if err != nil || parsed == uuid.Nil {
		return model.Notification{}, service.ErrInvalidNotificationID
	}
	if userID == uuid.Nil {
		return model.Notification{}, service.ErrPostUnauthorized
	}
	return s.repo.GetByID(ctx, parsed.String(), userID.String())
}
