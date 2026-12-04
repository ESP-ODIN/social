package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"social/internal/model"
	serviceimpl "social/internal/service/implementation"
	"social/internal/testutil"
)

func TestGetProfilesMePostsRoute(t *testing.T) {
	a := testutil.NewAuth(t)
	me, other := uuid.New(), uuid.NewString()
	repo := &recordingRepository{posts: []model.Post{
		{ID: "mine-newest", AuthorID: me.String()},
		{ID: "someone-else", AuthorID: other},
		{ID: "mine-older", AuthorID: me.String()},
	}}
	routes := New(fakePinger{}, serviceimpl.NewPostService(repo), nil, nil, nil, nil, nil, nil, nil, a.Authenticator)
	token := a.Token(t, a.Claims(me))
	for _, tc := range []struct {
		name, query, token string
		status             int
		want               []string
	}{
		{"only my posts", "", token, 200, []string{"mine-newest", "mine-older"}},
		{"second page", "?limit=1&offset=1", token, 200, []string{"mine-older"}},
		{"past the end", "?offset=5", token, 200, []string{}},
		{"limit too high", "?limit=101", token, 400, nil},
		{"missing token", "", "", 401, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/profiles/me/posts"+tc.query, nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			routes.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("status=%d, body=%s", rec.Code, rec.Body)
			}
			if tc.status == 200 {
				var posts []model.Post
				if err := json.Unmarshal(rec.Body.Bytes(), &posts); err != nil || posts == nil || len(posts) != len(tc.want) {
					t.Fatalf("unexpected posts: %s", rec.Body)
				}
				for i, id := range tc.want {
					if posts[i].ID != id {
						t.Fatalf("unexpected posts: %s", rec.Body)
					}
				}
			}
		})
	}
}
