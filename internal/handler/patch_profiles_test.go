package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"social/internal/dto"
	"social/internal/model"
	"social/internal/service"
	"social/internal/testutil"
)

func (s *fakeProfilesService) UpdateProfile(_ context.Context, userID string, req dto.UpdateProfileRequest) (model.Profile, error) {
	s.called = true
	s.userID = userID
	s.update = req
	return s.profile, s.err
}

func TestUpdateProfile(t *testing.T) {
	userID := uuid.New()
	a := testutil.NewAuth(t)
	token := a.Token(t, a.Claims(userID))
	for _, tc := range []struct {
		name    string
		body    string
		err     error
		status  int
		message string
		called  bool
	}{
		{"updated", `{"display_name":"John","bio":"Hi"}`, nil, 200, "", true},
		{"invalid json", `{`, nil, 400, "invalid request body", false},
		{"username not editable", `{"username":"new"}`, nil, 400, "invalid request body", false},
		{"invalid fields", `{"avatar_url":"nope"}`, service.ErrInvalidProfile, 400, service.ErrInvalidProfile.Error(), true},
		{"invalid user id", `{}`, service.ErrInvalidUserID, 400, service.ErrInvalidUserID.Error(), true},
		{"no profile yet", `{}`, service.ErrProfileNotFound, 404, service.ErrProfileNotFound.Error(), true},
		{"storage failure", `{}`, errors.New("private SQL details"), 500, "could not update profile", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := &fakeProfilesService{profile: model.Profile{UserID: userID.String(), Username: "john_doe"}, err: tc.err}
			req := httptest.NewRequest(http.MethodPatch, "/api/v1/profiles/me", strings.NewReader(tc.body))
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()
			a.Authenticator.RequireAuth(UpdateProfile(svc)).ServeHTTP(rec, req)
			if rec.Code != tc.status || svc.called != tc.called || rec.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("status=%d, called=%v, body=%s", rec.Code, svc.called, rec.Body)
			}
			// The user id must come from the JWT, never from the request.
			if tc.called && svc.userID != userID.String() {
				t.Fatalf("service got user id %q", svc.userID)
			}
			if tc.status == 200 {
				var profile model.Profile
				if err := json.Unmarshal(rec.Body.Bytes(), &profile); err != nil || profile.UserID != userID.String() {
					t.Fatalf("invalid response: %s", rec.Body)
				}
				if svc.update.DisplayName == nil || *svc.update.DisplayName != "John" || svc.update.AvatarURL != nil {
					t.Fatalf("service got %+v", svc.update)
				}
			} else {
				var response dto.ErrorResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil || response.Error != tc.message {
					t.Fatalf("invalid error: %s", rec.Body)
				}
			}
		})
	}
}

func TestUpdateProfileMissingIdentity(t *testing.T) {
	svc := &fakeProfilesService{}
	rec := httptest.NewRecorder()
	UpdateProfile(svc).ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/api/v1/profiles/me", strings.NewReader(`{}`)))
	if rec.Code != http.StatusUnauthorized || svc.called {
		t.Fatalf("status=%d, called=%v", rec.Code, svc.called)
	}
}
