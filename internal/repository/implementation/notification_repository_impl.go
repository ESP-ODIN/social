package implementation

import (
	"context"

	"github.com/jackc/pgx/v5/pgconn"
	"social/internal/repository"
)

type notificationDatabase interface {
	queryRower
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

type postgresNotificationRepository struct {
	db notificationDatabase
}

func NewNotificationRepository(db notificationDatabase) repository.NotificationRepository {
	return &postgresNotificationRepository{db: db}
}
