package router

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/repository"
	serviceimpl "social/internal/service/implementation"
	"social/internal/testutil"
)

func TestGetProfilesMeRoute(t *testing.T) {
	a := testutil.NewAuth(t)
	withProfile, withoutProfile := uuid.New(), uuid.New()
	repo := &profileRepository{profiles: []model.Profile{{UserID: withProfile.String(), Username: "john_doe"}}}
	routes := New(fakePinger{}, nil, nil, nil, nil, nil, nil, serviceimpl.NewProfilesService(repo), nil, a.Authenticator)
	for _, tc := range []struct {
		name, token string
		status      int
	}{
		{"own profile", a.Token(t, a.Claims(withProfile)), 200},
		{"no profile yet", a.Token(t, a.Claims(withoutProfile)), 404},
		// authkit rejects a zero id before the handler runs.
		{"zero user id", a.Token(t, a.Claims(uuid.Nil)), 401},
		{"missing token", "", 401},
		{"invalid token", "invalid", 401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/profiles/me", nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			routes.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("status=%d, body=%s", rec.Code, rec.Body)
			}
		})
	}
}

// profileRepository is an in-memory ProfileRepository for route tests.
type profileRepository struct {
	repository.ProfileRepository
	profiles []model.Profile
}

func (r *profileRepository) GetByUserID(_ context.Context, userID string) (model.Profile, error) {
	for _, profile := range r.profiles {
		if profile.UserID == userID {
			return profile, nil
		}
	}
	return model.Profile{}, repository.ErrProfileNotFound
}
