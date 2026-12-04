package router

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/repository"
	serviceimpl "social/internal/service/implementation"
	"social/internal/testutil"
)

func (r *commentRepositoryStub) GetByPostID(context.Context, string, int, int) ([]model.CommentWithRepliesCount, error) {
	return nil, errors.New("unexpected GetByPostID call")
}

type listingCommentRepository struct {
	commentRepositoryStub
	comments      []model.CommentWithRepliesCount
	postID        string
	limit, offset int
}

func (r *listingCommentRepository) GetByPostID(_ context.Context, postID string, limit, offset int) ([]model.CommentWithRepliesCount, error) {
	r.called, r.postID, r.limit, r.offset = true, postID, limit, offset
	return r.comments, r.err
}

func TestGetPostCommentsRoute(t *testing.T) {
	a := testutil.NewAuth(t)
	token := a.Token(t, a.Claims(uuid.New()))
	id := uuid.NewString()
	comments := []model.CommentWithRepliesCount{{Comment: model.Comment{ID: uuid.NewString(), PostID: id, AuthorID: uuid.NewString(), Content: "hello", CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}, RepliesCount: 3}}
	for _, tc := range []struct {
		name, id, query, token string
		err                    error
		empty                  bool
		status, limit, offset  int
		called                 bool
	}{
		{"defaults", id, "", token, nil, false, 200, 20, 0, true},
		{"pagination", id, "?limit=1&offset=2", token, nil, false, 200, 1, 2, true},
		{"empty page", id, "?offset=100", token, nil, true, 200, 20, 100, true},
		{"no comments", id, "", token, nil, true, 200, 20, 0, true},
		{"missing post", id, "", token, repository.ErrPostNotFound, false, 404, 20, 0, true},
		{"storage error", id, "", token, errors.New("private SQL details"), false, 500, 20, 0, true},
		{"missing token", id, "", "", nil, false, 401, 0, 0, false},
		{"invalid token", id, "", "invalid", nil, false, 401, 0, 0, false},
		{"invalid ID", "bad", "", token, nil, false, 400, 0, 0, false},
		{"zero ID", uuid.Nil.String(), "", token, nil, false, 400, 0, 0, false},
		{"zero limit", id, "?limit=0", token, nil, false, 400, 0, 0, false},
		{"negative limit", id, "?limit=-1", token, nil, false, 400, 0, 0, false},
		{"excessive limit", id, "?limit=101", token, nil, false, 400, 0, 0, false},
		{"negative offset", id, "?offset=-1", token, nil, false, 400, 0, 0, false},
		{"non-integer", id, "?limit=abc", token, nil, false, 400, 0, 0, false},
		{"fractional offset", id, "?offset=1.5", token, nil, false, 400, 0, 0, false},
		{"empty limit", id, "?limit=", token, nil, false, 400, 0, 0, false},
		{"overflow", id, "?offset=999999999999999999999999", token, nil, false, 400, 0, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &listingCommentRepository{commentRepositoryStub: commentRepositoryStub{err: tc.err}, comments: comments}
			if tc.empty {
				repo.comments = nil
			}
			req := httptest.NewRequest(http.MethodGet, "/api/v1/posts/"+tc.id+"/comments"+tc.query, nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			New(fakePinger{}, nil, nil, serviceimpl.NewCommentService(repo), nil, nil, nil, nil, nil, a.Authenticator).ServeHTTP(rec, req)
			if rec.Code != tc.status || repo.called != tc.called {
				t.Fatalf("status=%d called=%v body=%s", rec.Code, repo.called, rec.Body)
			}
			if tc.called && (repo.postID != id || repo.limit != tc.limit || repo.offset != tc.offset) {
				t.Fatalf("arguments=%+v", repo)
			}
			if tc.status == 200 {
				if rec.Header().Get("Content-Type") != "application/json" {
					t.Fatal("missing JSON content type")
				}
				if tc.empty {
					if strings.TrimSpace(rec.Body.String()) != "[]" {
						t.Fatalf("body=%s", rec.Body)
					}
				} else {
					var got []model.CommentWithRepliesCount
					if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
						t.Fatal(err)
					}
					if !reflect.DeepEqual(got, comments) {
						t.Fatalf("comments=%+v", got)
					}
				}
			}
			if strings.Contains(rec.Body.String(), "private SQL details") {
				t.Fatal("storage details exposed")
			}
		})
	}
}

func TestGetPostCommentsSwagger(t *testing.T) {
	a := testutil.NewAuth(t)
	rec := httptest.NewRecorder()
	New(fakePinger{}, nil, nil, nil, nil, nil, nil, nil, nil, a.Authenticator).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil))
	var spec struct {
		Paths map[string]map[string]struct {
			Responses  map[string]json.RawMessage `json:"responses"`
			Security   []map[string][]string      `json:"security"`
			Parameters []struct {
				Name string `json:"name"`
				In   string `json:"in"`
			} `json:"parameters"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &spec); err != nil {
		t.Fatal(err)
	}
	op, ok := spec.Paths["/api/v1/posts/{postId}/comments"]["get"]
	if !ok {
		t.Fatal("GET comments missing from Swagger")
	}
	for _, status := range []string{"200", "400", "401", "404", "500"} {
		if _, ok := op.Responses[status]; !ok {
			t.Fatalf("missing response %s", status)
		}
	}
	if len(op.Security) != 1 {
		t.Fatal("missing security")
	}
	if _, ok := op.Security[0]["BearerAuth"]; !ok {
		t.Fatal("missing BearerAuth")
	}
	params := map[string]string{}
	for _, p := range op.Parameters {
		params[p.Name] = p.In
	}
	if !reflect.DeepEqual(params, map[string]string{"postId": "path", "limit": "query", "offset": "query"}) {
		t.Fatalf("parameters=%v", params)
	}
}
