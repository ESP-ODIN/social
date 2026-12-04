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

func TestGetProfilesMe(t *testing.T) {
	userID := uuid.New()
	a := testutil.NewAuth(t)
	token := a.Token(t, a.Claims(userID))
	for _, tc := range []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{"found", nil, 200, ""},
		{"invalid user id", service.ErrInvalidUserID, 400, service.ErrInvalidUserID.Error()},
		{"no profile yet", service.ErrProfileNotFound, 404, service.ErrProfileNotFound.Error()},
		{"storage failure", errors.New("private SQL details"), 500, "could not get profile"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := &fakeProfilesService{profile: model.Profile{UserID: userID.String(), Username: "john_doe"}, err: tc.err}
			req := httptest.NewRequest(http.MethodGet, "/api/v1/profiles/me", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()
			a.Authenticator.RequireAuth(GetProfilesMe(svc)).ServeHTTP(rec, req)
			// The user id must come from the JWT, never from the request.
			if rec.Code != tc.status || !svc.called || svc.userID != userID.String() || rec.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("status=%d, service=%+v, body=%s", rec.Code, svc, rec.Body)
			}
			if tc.status == 200 {
				var profile model.Profile
				if err := json.Unmarshal(rec.Body.Bytes(), &profile); err != nil || profile.UserID != userID.String() || profile.Username != "john_doe" {
					t.Fatalf("invalid response: %s", rec.Body)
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

func TestGetProfilesMeMissingIdentity(t *testing.T) {
	svc := &fakeProfilesService{}
	rec := httptest.NewRecorder()
	// Called without RequireAuth: the handler itself must refuse with a JSON 401.
	GetProfilesMe(svc).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/profiles/me", nil))
	var response dto.ErrorResponse
	if rec.Code != http.StatusUnauthorized || svc.called || json.Unmarshal(rec.Body.Bytes(), &response) != nil || response.Error != "unauthorized" {
		t.Fatalf("status=%d, called=%v, body=%s", rec.Code, svc.called, rec.Body)
	}
}

type fakeProfilesService struct {
	service.ProfilesService
	userID  string
	profile model.Profile
	update  dto.UpdateProfileRequest
	err     error
	called  bool
}

func (s *fakeProfilesService) GetByUserID(_ context.Context, userID string) (model.Profile, error) {
	s.called = true
	s.userID = userID
	return s.profile, s.err
}
