package implementation

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"social/internal/dto"
	"social/internal/model"
	"social/internal/repository"
	"social/internal/service"
)

type fakeProfileRepository struct {
	repository.ProfileRepository
	called bool
	userID string
	in     model.UpdateProfile
	err    error
}

func (r *fakeProfileRepository) UpdateProfile(_ context.Context, userID string, in model.UpdateProfile) (model.Profile, error) {
	r.called, r.userID, r.in = true, userID, in
	if r.err != nil {
		return model.Profile{}, r.err
	}
	return model.Profile{UserID: userID, DisplayName: in.DisplayName}, nil
}

func ptr(s string) *string { return &s }

func TestUpdateProfile(t *testing.T) {
	userID := uuid.NewString()
	for _, tc := range []struct {
		name    string
		userID  string
		req     dto.UpdateProfileRequest
		repoErr error
		want    error
		called  bool
	}{
		{"valid", userID, dto.UpdateProfileRequest{DisplayName: ptr("John"), AvatarURL: ptr("https://example.com/a.png"), GithubURL: ptr("http://github.com/john")}, nil, nil, true},
		{"empty body", userID, dto.UpdateProfileRequest{}, nil, nil, true},
		{"empty url clears field", userID, dto.UpdateProfileRequest{GithubURL: ptr("")}, nil, nil, true},
		{"invalid user id", "bad", dto.UpdateProfileRequest{}, nil, service.ErrInvalidUserID, false},
		{"nil user id", uuid.Nil.String(), dto.UpdateProfileRequest{}, nil, service.ErrInvalidUserID, false},
		{"display name too long", userID, dto.UpdateProfileRequest{DisplayName: ptr(strings.Repeat("é", 101))}, nil, service.ErrInvalidProfile, false},
		{"display name at limit", userID, dto.UpdateProfileRequest{DisplayName: ptr(strings.Repeat("é", 100))}, nil, nil, true},
		{"relative url", userID, dto.UpdateProfileRequest{AvatarURL: ptr("/avatar.png")}, nil, service.ErrInvalidProfile, false},
		{"bad scheme", userID, dto.UpdateProfileRequest{GithubURL: ptr("javascript:alert(1)")}, nil, service.ErrInvalidProfile, false},
		{"url too long", userID, dto.UpdateProfileRequest{AvatarURL: ptr("https://example.com/" + strings.Repeat("a", 500))}, nil, service.ErrInvalidProfile, false},
		{"profile not found", userID, dto.UpdateProfileRequest{}, repository.ErrProfileNotFound, service.ErrProfileNotFound, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeProfileRepository{err: tc.repoErr}
			profile, err := NewProfilesService(repo).UpdateProfile(context.Background(), tc.userID, tc.req)
			if !errors.Is(err, tc.want) || (tc.want == nil && err != nil) || repo.called != tc.called {
				t.Fatalf("err=%v, called=%v", err, repo.called)
			}
			if tc.called && (repo.userID != tc.userID || repo.in.DisplayName != tc.req.DisplayName || repo.in.GithubURL != tc.req.GithubURL) {
				t.Fatalf("repository got userID=%q in=%+v", repo.userID, repo.in)
			}
			if tc.want == nil && profile.UserID != tc.userID {
				t.Fatalf("profile=%+v", profile)
			}
		})
	}
}
