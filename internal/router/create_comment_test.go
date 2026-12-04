package router

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/repository"
	serviceimpl "social/internal/service/implementation"
	"social/internal/testutil"
)

type commentRepositoryStub struct {
	called  bool
	err     error
	comment model.Comment
}

func (r *commentRepositoryStub) Create(_ context.Context, comment model.Comment) (model.Comment, error) {
	r.called = true
	comment.ID = uuid.NewString()
	r.comment = comment
	return comment, r.err
}

func TestCreateCommentRoute(t *testing.T) {
	auth := testutil.NewAuth(t)
	author := uuid.New()
	token := auth.Token(t, auth.Claims(author))
	postID := uuid.NewString()
	for _, tc := range []struct {
		name, body, token, postID string
		repoErr                   error
		status                    int
		called                    bool
	}{
		{"created", `{"content":"hello"}`, token, postID, nil, 201, true},
		{"missing JWT", `{"content":"hello"}`, "", postID, nil, 401, false},
		{"invalid JWT", `{"content":"hello"}`, "invalid", postID, nil, 401, false},
		{"missing post", `{"content":"hello"}`, token, postID, repository.ErrPostNotFound, 404, true},
		{"database failure", `{"content":"hello"}`, token, postID, errors.New("private storage details"), 500, true},
		{"bad post ID", `{"content":"hello"}`, token, "bad", nil, 400, false},
		{"empty content", `{"content":""}`, token, postID, nil, 400, false},
		{"missing content", `{}`, token, postID, nil, 400, false},
		{"null body", `null`, token, postID, nil, 400, false},
		{"null content", `{"content":null}`, token, postID, nil, 400, false},
		{"wrong type", `{"content":123}`, token, postID, nil, 400, false},
		{"malformed JSON", `{"content":`, token, postID, nil, 400, false},
		{"empty body", ``, token, postID, nil, 400, false},
		{"multiple objects", `{"content":"hello"} {}`, token, postID, nil, 400, false},
		{"trailing junk", `{"content":"hello"} x`, token, postID, nil, 400, false},
		{"spoofed author", `{"content":"hello","author_id":"other"}`, token, postID, nil, 400, false},
		{"parent not accepted on main comment route", `{"content":"hello","parent_id":"other"}`, token, postID, nil, 400, false},
		{"too long", `{"content":"` + strings.Repeat("a", 2001) + `"}`, token, postID, nil, 400, false},
		{"unicode maximum", `{"content":"` + strings.Repeat("😀", 2000) + `"}`, token, postID, nil, 201, true},
		{"body limit", `{"content":"` + strings.Repeat("a", 1<<20) + `"}`, token, postID, nil, 413, false},
		{"trailing body limit", `{"content":"hello"}` + strings.Repeat(" ", 1<<20), token, postID, nil, 413, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &commentRepositoryStub{err: tc.repoErr}
			mux := New(fakePinger{}, nil, nil, serviceimpl.NewCommentService(repo), nil, nil, nil, nil, nil, auth.Authenticator)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/posts/"+tc.postID+"/comments", strings.NewReader(tc.body))
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != tc.status || repo.called != tc.called {
				t.Fatalf("status=%d called=%v body=%s", rec.Code, repo.called, rec.Body)
			}
			if tc.status == 201 {
				var got model.Comment
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if got != repo.comment || got.AuthorID != author.String() || got.PostID != postID {
					t.Fatalf("comment=%+v", got)
				}
			}
			if strings.Contains(rec.Body.String(), "private storage details") {
				t.Fatal("internal error exposed")
			}
		})
	}
}

func TestCreateCommentSwagger(t *testing.T) {
	a := testutil.NewAuth(t)
	rec := httptest.NewRecorder()
	New(fakePinger{}, nil, nil, nil, nil, nil, nil, nil, nil, a.Authenticator).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil))
	var spec struct {
		Paths map[string]map[string]struct {
			Responses map[string]json.RawMessage `json:"responses"`
			Security  []map[string][]string      `json:"security"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &spec); err != nil {
		t.Fatal(err)
	}
	op, ok := spec.Paths["/api/v1/posts/{postId}/comments"]["post"]
	if !ok {
		t.Fatal("POST comment missing from Swagger")
	}
	for _, status := range []string{"201", "400", "401", "404", "413", "500"} {
		if _, ok := op.Responses[status]; !ok {
			t.Fatalf("missing response %s", status)
		}
	}
	if len(op.Security) != 1 {
		t.Fatal("missing security definition")
	}
	if _, ok := op.Security[0]["BearerAuth"]; !ok {
		t.Fatal("missing BearerAuth")
	}
}
