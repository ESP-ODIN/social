package model

import "time"

type Comment struct {
	ID        string    `json:"id" format:"uuid"`
	PostID    string    `json:"post_id" format:"uuid"`
	AuthorID  string    `json:"author_id" format:"uuid"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	UpdatedAt time.Time `json:"updated_at" format:"date-time"`
	ParentID  *string   `json:"parent_id" format:"uuid"`
}
