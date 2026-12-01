package dto

type CreateProfileRequest struct {
	Username    string  `json:"username" validate:"required,max=50" example:"john_doe"`
	DisplayName *string `json:"display_name,omitempty" validate:"omitempty,max=100" example:"John Doe"`
	Bio         *string `json:"bio,omitempty" example:"Hello, I'm John!"`
	AvatarURL   *string `json:"avatar_url,omitempty" validate:"omitempty,max=500,url" example:"https://example.com/avatar.jpg"`
	GithubURL   *string `json:"github_url,omitempty" validate:"omitempty,max=500,url" example:"https://github.com/john_doe"`
}

type UpdateProfileRequest struct {
	Username    *string `json:"username,omitempty" validate:"omitempty,max=50" example:"john_doe"`
	DisplayName *string `json:"display_name,omitempty" validate:"omitempty,max=100" example:"John Doe"`
	Bio         *string `json:"bio,omitempty" example:"Hello, I'm John!"`
	AvatarURL   *string `json:"avatar_url,omitempty" validate:"omitempty,max=500,url" example:"https://example.com/avatar.jpg"`
	GithubURL   *string `json:"github_url,omitempty" validate:"omitempty,max=500,url" example:"https://github.com/john_doe"`
}
