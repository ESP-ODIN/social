package repository

import (
	"context"

	"social/internal/model"
)

var ErrNotificationNotFound = model.ErrNotificationNotFound

type NotificationRepository interface {
	MarkAsRead(context.Context, string, string) error
	GetByID(context.Context, string, string) (model.Notification, error)
	ListByUserID(context.Context, string, int, int, bool) ([]model.Notification, int64, error)
}
