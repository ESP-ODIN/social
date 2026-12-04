package implementation

import (
	"social/internal/repository"
	"social/internal/service"
)

type notificationService struct {
	repo repository.NotificationRepository
}

func NewNotificationService(repo repository.NotificationRepository) service.NotificationService {
	return &notificationService{repo: repo}
}
