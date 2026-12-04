package implementation

import (
	"context"

	"social/internal/model"
	"social/internal/service"

	"github.com/google/uuid"
)

func (s *profileService) GetPublicByUserID(ctx context.Context, userID string, viewerID string) (model.PublicProfile, error) {
	parsed, err := uuid.Parse(userID)
	if err != nil || parsed == uuid.Nil {
		return model.PublicProfile{}, service.ErrInvalidUserID
	}
	profile, err := s.repo.GetPublicByUserID(ctx, parsed.String(), viewerID)
	if err != nil {
		return model.PublicProfile{}, err
	}
	return profile, nil
}
