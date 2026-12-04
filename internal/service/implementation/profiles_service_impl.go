package implementation

import (
	"social/internal/repository"
	"social/internal/service"
)

type profileService struct {
	repo repository.ProfileRepository
}

func NewProfilesService(repo repository.ProfileRepository) service.ProfilesService {
	return &profileService{repo: repo}
}
