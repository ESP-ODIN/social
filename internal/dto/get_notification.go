package dto

import (
	"encoding/json"

	"social/internal/model"
)

type NotificationResponse struct {
	model.Notification
	PayloadJSON json.RawMessage `json:"payload_json" swaggertype:"object"`
}
