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

func TestGetProfilesUserIdRoute(t *testing.T) {
	a := testutil.NewAuth(t)
	target, viewer := uuid.New(), uuid.New()
	repo := &profileRepository{profiles: []model.Profile{{UserID: target.String(), Username: "john_doe"}}}
	routes := New(fakePinger{}, nil, nil, nil, nil, nil, nil, serviceimpl.NewProfilesService(repo), nil, a.Authenticator)
	for _, tc := range []struct {
		name, path, header, wantViewer string
		status                         int
	}{
		{"anonymous", target.String(), "", "", 200},
		{"authenticated", target.String(), "Bearer " + a.Token(t, a.Claims(viewer)), viewer.String(), 200},
		{"invalid token", target.String(), "Bearer invalid", "", 401},
		{"empty authorization header", target.String(), " ", "", 401},
		{"invalid uuid", "not-a-uuid", "", "", 400},
		{"nil uuid", uuid.Nil.String(), "", "", 400},
		{"unknown profile", uuid.NewString(), "", "", 404},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo.viewerID = "unset"
			req := httptest.NewRequest(http.MethodGet, "/api/v1/profiles/"+tc.path, nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()
			routes.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("status=%d, body=%s", rec.Code, rec.Body)
			}
			if tc.status == 200 && repo.viewerID != tc.wantViewer {
				t.Fatalf("viewer=%q, want %q", repo.viewerID, tc.wantViewer)
			}
		})
	}
}

// /profiles/me must keep priority over /profiles/{userId} and stay authenticated.
func TestGetProfilesMeNotShadowedByUserIdRoute(t *testing.T) {
	a := testutil.NewAuth(t)
	rec := httptest.NewRecorder()
	New(fakePinger{}, nil, nil, nil, nil, nil, nil, serviceimpl.NewProfilesService(&profileRepository{}), nil, a.Authenticator).
		ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/profiles/me", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d, want 401", rec.Code)
	}
}

// profileRepository is an in-memory ProfileRepository for route tests.
type profileRepository struct {
	repository.ProfileRepository
	profiles []model.Profile
	viewerID string
}

func (r *profileRepository) GetByUserID(_ context.Context, userID string) (model.Profile, error) {
	for _, profile := range r.profiles {
		if profile.UserID == userID {
			return profile, nil
		}
	}
	return model.Profile{}, repository.ErrProfileNotFound
}

func (r *profileRepository) GetPublicByUserID(ctx context.Context, userID, viewerID string) (model.PublicProfile, error) {
	r.viewerID = viewerID
	profile, err := r.GetByUserID(ctx, userID)
	return model.PublicProfile{Profile: profile}, err
}
