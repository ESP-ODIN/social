package model

import "time"

type Profile struct {
	UserID      string    `json:"user_id" format:"uuid" example:"7e733b0f-136e-4cd9-923d-19c733cd466a"`
	Username    string    `json:"username" example:"john_doe"`
	DisplayName *string   `json:"display_name" example:"John Doe"`
	Bio         *string   `json:"bio" example:"Hello, I'm John!"`
	AvatarURL   *string   `json:"avatar_url" example:"https://example.com/avatar.jpg"`
	GithubURL   *string   `json:"github_url" example:"https://github.com/john_doe"`
	CreatedAt   time.Time `json:"created_at" format:"date-time"`
	UpdatedAt   time.Time `json:"updated_at" format:"date-time"`
}

type UpdateProfile struct {
	DisplayName *string `json:"display_name,omitempty" example:"John Doe"`
	Bio         *string `json:"bio,omitempty" example:"Hello, I'm John!"`
	AvatarURL   *string `json:"avatar_url,omitempty" example:"https://example.com/avatar.jpg"`
	GithubURL   *string `json:"github_url,omitempty" example:"https://github.com/john_doe"`
}

type PublicProfile struct {
	Profile
	FollowersCount int   `json:"followers_count" example:"42"`
	FollowingCount int   `json:"following_count" example:"10"`
	IsFollowing    *bool `json:"is_following,omitempty"`
}
