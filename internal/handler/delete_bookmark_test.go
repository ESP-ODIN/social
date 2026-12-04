package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"social/internal/service"
	"social/internal/testutil"
)

func TestDeleteBookmark(t *testing.T) {
	a := testutil.NewAuth(t)
	token := a.Token(t, a.Claims(uuid.New()))
	postID := uuid.NewString()

	for _, tc := range []struct {
		name   string
		svc    fakeBookmarkService
		status int
	}{
		{"success", fakeBookmarkService{}, http.StatusNoContent},
		{"idempotent (not found)", fakeBookmarkService{}, http.StatusNoContent},
		{"invalid post id", fakeBookmarkService{err: service.ErrInvalidPostID}, http.StatusBadRequest},
		{"internal error", fakeBookmarkService{err: errors.New("db error")}, http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := tc.svc
			mux := http.NewServeMux()
			mux.Handle("DELETE /api/v1/posts/{postId}/bookmarks", a.Authenticator.RequireAuth(DeleteBookmark(&svc)))
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodDelete, "/api/v1/posts/"+postID+"/bookmarks", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			mux.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tc.status, rec.Body)
			}
		})
	}
}

func TestDeleteBookmarkMissingIdentity(t *testing.T) {
	rec := httptest.NewRecorder()
	DeleteBookmark(&fakeBookmarkService{}).ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/v1/posts/abc/bookmarks", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}
