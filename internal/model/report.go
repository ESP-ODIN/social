package model

import "time"

type Report struct {
	ID         string    `json:"id" format:"uuid" example:"550e8400-e29b-41d4-a716-446655440000"`
	ReporterID string    `json:"reporter_id" format:"uuid" example:"c3c4fb8b-08f6-49fe-931e-e7b1fba62651"`
	PostID     *string   `json:"post_id,omitempty" format:"uuid" example:"97ba14e4-612b-4a6b-8d0f-ce5d289dfc80"`
	CommentID  *string   `json:"comment_id,omitempty" format:"uuid"`
	Reason     string    `json:"reason" example:"spam"`
	Details    *string   `json:"details,omitempty" example:"This is spam content"`
	Status     string    `json:"status" example:"pending"`
	CreatedAt  time.Time `json:"created_at" format:"date-time"`
}
