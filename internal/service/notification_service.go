package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"social/internal/model"
)

var ErrInvalidNotificationPagination = errors.New("limit must be between 1 and 100 and offset must be non-negative")
var ErrInvalidNotificationFilter = errors.New("unread must be a boolean")
var ErrInvalidNotificationID = errors.New("notification id must be a non-zero UUID")
var ErrNotificationNotFound = model.ErrNotificationNotFound

type NotificationService interface {
	MarkAllAsRead(context.Context, uuid.UUID) error
	MarkAsRead(context.Context, string, uuid.UUID) error
	GetByID(context.Context, string, uuid.UUID) (model.Notification, error)
	ListByUserID(context.Context, uuid.UUID, int, int, bool) ([]model.Notification, int64, error)
}
