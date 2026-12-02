package dto

type CreateCommentRequest struct {
	Content string `json:"content" validate:"required" minLength:"1" maxLength:"2000" example:"Hello"`
}
