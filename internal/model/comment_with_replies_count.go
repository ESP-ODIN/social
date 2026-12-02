package model

type CommentWithRepliesCount struct {
	Comment
	RepliesCount int64 `json:"replies_count" example:"0"`
}
