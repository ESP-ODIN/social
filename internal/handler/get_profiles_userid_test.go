package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"social/internal/dto"
	"social/internal/model"
	"social/internal/service"
	"social/internal/testutil"
)

func TestGetProfilesUserId(t *testing.T) {
	target, viewer := uuid.New(), uuid.New()
	a := testutil.NewAuth(t)
	following := true
	for _, tc := range []struct {
		name       string
		withViewer bool
		err        error
		status     int
		message    string
	}{
		{"anonymous", false, nil, 200, ""},
		{"authenticated viewer", true, nil, 200, ""},
		{"invalid user id", false, service.ErrInvalidUserID, 400, service.ErrInvalidUserID.Error()},
		{"profile not found", false, service.ErrProfileNotFound, 404, service.ErrProfileNotFound.Error()},
		{"storage failure", false, errors.New("private SQL details"), 500, "could not get profile"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			profile := model.PublicProfile{Profile: model.Profile{UserID: target.String(), Username: "john_doe"}, FollowersCount: 3, FollowingCount: 2}
			if tc.withViewer {
				profile.IsFollowing = &following
			}
			svc := &fakePublicProfilesService{profile: profile, err: tc.err}
			req := httptest.NewRequest(http.MethodGet, "/api/v1/profiles/"+target.String(), nil)
			req.SetPathValue("userId", target.String())
			var h http.Handler = GetProfilesUserId(svc)
			wantViewer := ""
			if tc.withViewer {
				req.Header.Set("Authorization", "Bearer "+a.Token(t, a.Claims(viewer)))
				h = a.Authenticator.RequireAuth(h)
				wantViewer = viewer.String()
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			// The profile id comes from the path; the viewer id only from the JWT.
			if rec.Code != tc.status || svc.userID != target.String() || svc.viewerID != wantViewer || rec.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("status=%d, service=%+v, body=%s", rec.Code, svc, rec.Body)
			}
			if tc.status != 200 {
				var response dto.ErrorResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil || response.Error != tc.message {
					t.Fatalf("invalid error: %s", rec.Body)
				}
				return
			}
			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["user_id"] != target.String() || body["followers_count"] != float64(3) || body["following_count"] != float64(2) {
				t.Fatalf("invalid response: %s", rec.Body)
			}
			if _, present := body["is_following"]; present != tc.withViewer {
				t.Fatalf("is_following present=%v, want %v: %s", present, tc.withViewer, rec.Body)
			}
		})
	}
}

type fakePublicProfilesService struct {
	service.ProfilesService
	userID, viewerID string
	profile          model.PublicProfile
	err              error
}

func (s *fakePublicProfilesService) GetPublicByUserID(_ context.Context, userID, viewerID string) (model.PublicProfile, error) {
	s.userID, s.viewerID = userID, viewerID
	return s.profile, s.err
}
