package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/service"
	"social/internal/testutil"
)

type fakeBookmarkService struct {
	bookmark model.Bookmark
	err      error
}

func (f *fakeBookmarkService) Create(_ context.Context, _ string, _ uuid.UUID) (model.Bookmark, error) {
	return f.bookmark, f.err
}

func (f *fakeBookmarkService) Delete(_ context.Context, _ string, _ uuid.UUID) error {
	return f.err
}

func (f *fakeBookmarkService) ListByUserID(_ context.Context, _ uuid.UUID) ([]model.Bookmark, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.bookmark.ID != "" {
		return []model.Bookmark{f.bookmark}, nil
	}
	return nil, nil
}

func TestCreateBookmark(t *testing.T) {
	a := testutil.NewAuth(t)
	userID := uuid.New()
	token := a.Token(t, a.Claims(userID))
	postID := uuid.NewString()

	for _, tc := range []struct {
		name   string
		svc    fakeBookmarkService
		status int
	}{
		{"created", fakeBookmarkService{bookmark: model.Bookmark{ID: uuid.NewString(), PostID: postID, UserID: userID.String()}}, http.StatusCreated},
		{"post not found", fakeBookmarkService{err: service.ErrPostNotFound}, http.StatusNotFound},
		{"already bookmarked", fakeBookmarkService{err: service.ErrAlreadyBookmarked}, http.StatusConflict},
		{"invalid post id", fakeBookmarkService{err: service.ErrInvalidPostID}, http.StatusBadRequest},
		{"internal error", fakeBookmarkService{err: errors.New("db error")}, http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := tc.svc
			mux := http.NewServeMux()
			mux.Handle("POST /api/v1/posts/{postId}/bookmarks", a.Authenticator.RequireAuth(CreateBookmark(&svc)))
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/v1/posts/"+postID+"/bookmarks", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			mux.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tc.status, rec.Body)
			}
			if tc.status == http.StatusCreated {
				var got model.Bookmark
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if got.PostID != postID {
					t.Fatalf("post_id = %s, want %s", got.PostID, postID)
				}
			}
		})
	}
}

func TestCreateBookmarkMissingIdentity(t *testing.T) {
	svc := &fakeBookmarkService{}
	rec := httptest.NewRecorder()
	CreateBookmark(svc).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/posts/abc/bookmarks", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}
