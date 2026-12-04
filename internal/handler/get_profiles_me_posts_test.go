package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/google/uuid"
	"social/internal/dto"
	"social/internal/model"
	"social/internal/service"
	"social/internal/testutil"
)

func TestGetProfilesMePosts(t *testing.T) {
	userID := uuid.New()
	a := testutil.NewAuth(t)
	token := a.Token(t, a.Claims(userID))
	posts := []model.Post{{ID: uuid.NewString(), AuthorID: userID.String(), Content: "newest"}}
	for _, tc := range []struct {
		name, query   string
		posts         []model.Post
		err           error
		status        int
		limit, offset int
		body          string
	}{
		{"default page", "", posts, nil, 200, 20, 0, ""},
		{"explicit page", "?limit=5&offset=10", posts, nil, 200, 5, 10, ""},
		{"no posts is an empty array", "", nil, nil, 200, 20, 0, "[]\n"},
		{"invalid pagination from service", "?limit=0", nil, service.ErrInvalidPostPagination, 400, 0, 0, ""},
		{"invalid user id", "", nil, service.ErrInvalidUserID, 400, 20, 0, ""},
		{"storage failure", "", nil, errors.New("private SQL details"), 500, 20, 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := &fakePostService{posts: tc.posts, err: tc.err}
			req := httptest.NewRequest(http.MethodGet, "/api/v1/profiles/me/posts"+tc.query, nil)
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()
			a.Authenticator.RequireAuth(GetProfilesMePosts(svc)).ServeHTTP(rec, req)
			// The user id must come from the JWT, never from the request.
			if rec.Code != tc.status || !svc.called || svc.userID != userID.String() || svc.limit != tc.limit || svc.offset != tc.offset || rec.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("status=%d, service=%+v, body=%s", rec.Code, svc, rec.Body)
			}
			switch {
			case tc.body != "":
				if rec.Body.String() != tc.body {
					t.Fatalf("body=%q", rec.Body)
				}
			case tc.status == 200:
				var got []model.Post
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || !reflect.DeepEqual(got, tc.posts) {
					t.Fatalf("invalid response: %s", rec.Body)
				}
			default:
				want := tc.err.Error()
				if tc.status == 500 {
					want = "could not get my posts"
				}
				var response dto.ErrorResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil || response.Error != want {
					t.Fatalf("invalid error: %s", rec.Body)
				}
			}
		})
	}
}

func TestGetProfilesMePostsBadQuery(t *testing.T) {
	a := testutil.NewAuth(t)
	token := a.Token(t, a.Claims(uuid.New()))
	for _, query := range []string{"?limit=abc", "?offset=1.5"} {
		svc := &fakePostService{}
		req := httptest.NewRequest(http.MethodGet, "/api/v1/profiles/me/posts"+query, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		a.Authenticator.RequireAuth(GetProfilesMePosts(svc)).ServeHTTP(rec, req)
		var response dto.ErrorResponse
		if rec.Code != 400 || svc.called || json.Unmarshal(rec.Body.Bytes(), &response) != nil || response.Error != service.ErrInvalidPostPagination.Error() {
			t.Fatalf("%s: status=%d called=%v body=%s", query, rec.Code, svc.called, rec.Body)
		}
	}
}

func TestGetProfilesMePostsMissingIdentity(t *testing.T) {
	svc := &fakePostService{}
	rec := httptest.NewRecorder()
	// Called without RequireAuth: the handler itself must refuse with a JSON 401.
	GetProfilesMePosts(svc).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/profiles/me/posts", nil))
	var response dto.ErrorResponse
	if rec.Code != http.StatusUnauthorized || svc.called || json.Unmarshal(rec.Body.Bytes(), &response) != nil || response.Error != "unauthorized" {
		t.Fatalf("status=%d, called=%v, body=%s", rec.Code, svc.called, rec.Body)
	}
}
