package model

import "time"

type Notification struct {
	ID          string     `json:"id" format:"uuid"`
	UserID      string     `json:"user_id" format:"uuid"`
	Type        string     `json:"type"`
	PayloadJSON *string    `json:"payload_json"`
	IsRead      bool       `json:"is_read"`
	CreatedAt   *time.Time `json:"created_at" format:"date-time"`
}
