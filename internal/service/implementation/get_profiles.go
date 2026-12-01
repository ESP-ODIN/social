package implementation

import (
	"context"

	"social/internal/model"
	"social/internal/service"

	"github.com/google/uuid"
)

func (s *profileService) GetByUserID(ctx context.Context, userID string) (model.Profile, error) {
	parsed, err := uuid.Parse(userID)
	if err != nil || parsed == uuid.Nil {
		return model.Profile{}, service.ErrInvalidUserID
	}
	profile, err := s.repo.GetByUserID(ctx, parsed.String())
	if err != nil {
		return model.Profile{}, err
	}
	return profile, nil
}
