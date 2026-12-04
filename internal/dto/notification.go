package dto

import "social/internal/model"

type NotificationsResponse struct {
	Notifications []model.Notification `json:"notifications"`
	UnreadCount   int64                `json:"unread_count"`
}
