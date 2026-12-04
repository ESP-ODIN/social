package repository

import (
	"context"

	"social/internal/model"
)

type NotificationRepository interface {
	ListByUserID(context.Context, string, int, int, bool) ([]model.Notification, int64, error)
}
