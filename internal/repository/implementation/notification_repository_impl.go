package implementation

import "social/internal/repository"

type postgresNotificationRepository struct {
	db queryRower
}

func NewNotificationRepository(db queryRower) repository.NotificationRepository {
	return &postgresNotificationRepository{db: db}
}
