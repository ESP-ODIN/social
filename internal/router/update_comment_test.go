package router

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/repository"
	serviceimpl "social/internal/service/implementation"
	"social/internal/testutil"
)

func (r *commentRepositoryStub) Update(context.Context, model.Comment) (model.Comment, error) {
	return model.Comment{}, errors.New("unexpected Update call")
}

type updatingCommentRepository struct{ commentRepositoryStub }

func (r *updatingCommentRepository) Update(_ context.Context, input model.Comment) (model.Comment, error) {
	r.called = true
	if r.err != nil {
		return model.Comment{}, r.err
	}
	if input.ID != r.comment.ID || input.PostID != r.comment.PostID {
		return model.Comment{}, repository.ErrCommentNotFound
	}
	if input.AuthorID != r.comment.AuthorID {
		return model.Comment{}, repository.ErrCommentForbidden
	}
	r.comment.Content = input.Content
	r.comment.UpdatedAt = r.comment.UpdatedAt.Add(time.Second)
	return r.comment, nil
}

func TestUpdateCommentRoute(t *testing.T) {
	a := testutil.NewAuth(t)
	author := uuid.New()
	ownerToken := a.Token(t, a.Claims(author))
	otherToken := a.Token(t, a.Claims(uuid.New()))
	postID, commentID := uuid.NewString(), uuid.NewString()
	parent := uuid.NewString()
	for _, tc := range []struct {
		name, postID, commentID, body, token string
		err                                  error
		parent                               *string
		status                               int
		called                               bool
	}{
		{"owner", postID, commentID, `{"content":"new"}`, ownerToken, nil, nil, 200, true},
		{"reply", postID, commentID, `{"content":"new"}`, ownerToken, nil, &parent, 200, true},
		{"other author", postID, commentID, `{"content":"new"}`, otherToken, nil, nil, 403, true},
		{"wrong post", uuid.NewString(), commentID, `{"content":"new"}`, ownerToken, nil, nil, 404, true},
		{"wrong post other author", uuid.NewString(), commentID, `{"content":"new"}`, otherToken, nil, nil, 404, true},
		{"missing comment", postID, uuid.NewString(), `{"content":"new"}`, ownerToken, nil, nil, 404, true},
		{"missing JWT", postID, commentID, `{"content":"new"}`, "", nil, nil, 401, false},
		{"invalid JWT", postID, commentID, `{"content":"new"}`, "invalid", nil, nil, 401, false},
		{"invalid post", "bad", commentID, `{"content":"new"}`, ownerToken, nil, nil, 400, false},
		{"invalid comment", postID, "bad", `{"content":"new"}`, ownerToken, nil, nil, 400, false},
		{"empty content", postID, commentID, `{"content":""}`, ownerToken, nil, nil, 400, false},
		{"missing content", postID, commentID, `{}`, ownerToken, nil, nil, 400, false},
		{"null", postID, commentID, `null`, ownerToken, nil, nil, 400, false},
		{"wrong type", postID, commentID, `{"content":1}`, ownerToken, nil, nil, 400, false},
		{"invalid JSON", postID, commentID, `{"content":`, ownerToken, nil, nil, 400, false},
		{"two objects", postID, commentID, `{"content":"new"} {}`, ownerToken, nil, nil, 400, false},
		{"spoof author", postID, commentID, `{"content":"new","author_id":"other"}`, ownerToken, nil, nil, 400, false},
		{"change parent", postID, commentID, `{"content":"new","parent_id":null}`, ownerToken, nil, nil, 400, false},
		{"too long", postID, commentID, `{"content":"` + strings.Repeat("a", 2001) + `"}`, ownerToken, nil, nil, 400, false},
		{"body limit", postID, commentID, `{"content":"` + strings.Repeat("a", 1<<20) + `"}`, ownerToken, nil, nil, 413, false},
		{"trailing body limit", postID, commentID, `{"content":"new"}` + strings.Repeat(" ", 1<<20), ownerToken, nil, nil, 413, false},
		{"storage error", postID, commentID, `{"content":"new"}`, ownerToken, errors.New("private SQL details"), nil, 500, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := model.Comment{ID: commentID, PostID: postID, AuthorID: author.String(), Content: "old", CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), UpdatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), ParentID: tc.parent}
			repo := &updatingCommentRepository{commentRepositoryStub{comment: before, err: tc.err}}
			req := httptest.NewRequest(http.MethodPatch, "/api/v1/posts/"+tc.postID+"/comments/"+tc.commentID, strings.NewReader(tc.body))
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			New(fakePinger{}, nil, nil, serviceimpl.NewCommentService(repo), nil, nil, nil, nil, nil, a.Authenticator).ServeHTTP(rec, req)
			if rec.Code != tc.status || repo.called != tc.called {
				t.Fatalf("status=%d called=%v body=%s", rec.Code, repo.called, rec.Body)
			}
			if tc.status == 200 {
				var got model.Comment
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if got.ID != before.ID || got.PostID != before.PostID || got.AuthorID != before.AuthorID || got.Content != "new" || !got.CreatedAt.Equal(before.CreatedAt) || !got.UpdatedAt.After(before.UpdatedAt) {
					t.Fatalf("comment=%+v", got)
				}
				if (got.ParentID == nil) != (before.ParentID == nil) || (got.ParentID != nil && *got.ParentID != *before.ParentID) {
					t.Fatal("parent changed")
				}
			} else if repo.comment != before {
				t.Fatal("comment changed on rejected request")
			}
			if strings.Contains(rec.Body.String(), "private SQL details") {
				t.Fatal("storage details exposed")
			}
		})
	}
}

func TestUpdateCommentSwagger(t *testing.T) {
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
	op, ok := spec.Paths["/api/v1/posts/{postId}/comments/{commentId}"]["patch"]
	if !ok {
		t.Fatal("PATCH missing from Swagger")
	}
	for _, status := range []string{"200", "400", "401", "403", "404", "413", "500"} {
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
}
