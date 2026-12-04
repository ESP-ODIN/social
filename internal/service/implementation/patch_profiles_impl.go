package implementation

import (
	"context"
	"net/url"
	"unicode/utf8"

	"social/internal/dto"
	"social/internal/model"
	"social/internal/service"

	"github.com/google/uuid"
)

const (
	maxDisplayNameLength = 100
	maxURLLength         = 500
)

func (s *profileService) UpdateProfile(ctx context.Context, userID string, req dto.UpdateProfileRequest) (model.Profile, error) {
	parsed, err := uuid.Parse(userID)
	if err != nil || parsed == uuid.Nil {
		return model.Profile{}, service.ErrInvalidUserID
	}
	if !validUpdateProfile(req) {
		return model.Profile{}, service.ErrInvalidProfile
	}
	return s.repo.UpdateProfile(ctx, parsed.String(), model.UpdateProfile{
		DisplayName: req.DisplayName,
		Bio:         req.Bio,
		AvatarURL:   req.AvatarURL,
		GithubURL:   req.GithubURL,
	})
}

func validUpdateProfile(req dto.UpdateProfileRequest) bool {
	if req.DisplayName != nil && utf8.RuneCountInString(*req.DisplayName) > maxDisplayNameLength {
		return false
	}
	return validOptionalURL(req.AvatarURL) && validOptionalURL(req.GithubURL)
}

// validOptionalURL accepts a missing value, an empty string (clears the field)
// or an absolute http(s) URL of at most maxURLLength characters.
func validOptionalURL(value *string) bool {
	if value == nil || *value == "" {
		return true
	}
	if utf8.RuneCountInString(*value) > maxURLLength {
		return false
	}
	u, err := url.ParseRequestURI(*value)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}
