package dto

type UpdateCommentRequest struct {
	Content string `json:"content" validate:"required" minLength:"1" maxLength:"2000" example:"Updated comment"`
}
