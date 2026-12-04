package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"social/internal/model"
)

var ErrInvalidNotificationPagination = errors.New("limit must be between 1 and 100 and offset must be non-negative")
var ErrInvalidNotificationFilter = errors.New("unread must be a boolean")

type NotificationService interface {
	ListByUserID(context.Context, uuid.UUID, int, int, bool) ([]model.Notification, int64, error)
}
