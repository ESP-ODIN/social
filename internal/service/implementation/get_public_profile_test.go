package implementation

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/repository"
	"social/internal/service"
)

type publicProfileRepository struct {
	repository.ProfileRepository
	profile          model.PublicProfile
	err              error
	called           bool
	userID, viewerID string
}

func (r *publicProfileRepository) GetPublicByUserID(_ context.Context, userID, viewerID string) (model.PublicProfile, error) {
	r.called, r.userID, r.viewerID = true, userID, viewerID
	return r.profile, r.err
}

func TestGetPublicByUserID(t *testing.T) {
	id, viewer := uuid.New(), uuid.NewString()
	storageErr := errors.New("database unavailable")
	for _, tc := range []struct {
		name, userID string
		repoErr      error
		want         error
		callsRepo    bool
	}{
		{"found", id.String(), nil, nil, true},
		{"invalid uuid", "not-a-uuid", nil, service.ErrInvalidUserID, false},
		{"nil uuid", uuid.Nil.String(), nil, service.ErrInvalidUserID, false},
		{"not found", id.String(), repository.ErrProfileNotFound, service.ErrProfileNotFound, true},
		{"storage error", id.String(), storageErr, storageErr, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &publicProfileRepository{profile: model.PublicProfile{Profile: model.Profile{UserID: id.String()}, FollowersCount: 1}, err: tc.repoErr}
			got, err := NewProfilesService(repo).GetPublicByUserID(context.Background(), tc.userID, viewer)
			if !errors.Is(err, tc.want) || repo.called != tc.callsRepo {
				t.Fatalf("err=%v, called=%v", err, repo.called)
			}
			if tc.callsRepo && (repo.userID != id.String() || repo.viewerID != viewer) {
				t.Fatalf("repo got userID=%q viewerID=%q", repo.userID, repo.viewerID)
			}
			if tc.want == nil && (got.UserID != id.String() || got.FollowersCount != 1) {
				t.Fatalf("got %+v", got)
			}
		})
	}
}
