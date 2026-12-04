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

func (r *commentRepositoryStub) Delete(context.Context, string, string, string) error {
	return errors.New("unexpected Delete call")
}

type deletingCommentRepository struct {
	commentRepositoryStub
	postAuthorID string
	deleted      bool
}

func (r *deletingCommentRepository) Delete(_ context.Context, postID, commentID, userID string) error {
	r.called = true
	if r.err != nil {
		return r.err
	}
	if r.deleted || postID != r.comment.PostID || commentID != r.comment.ID {
		return repository.ErrCommentNotFound
	}
	if userID != r.comment.AuthorID && userID != r.postAuthorID {
		return repository.ErrDeleteCommentForbidden
	}
	r.deleted = true
	return nil
}

func TestDeleteCommentRoute(t *testing.T) {
	a := testutil.NewAuth(t)
	author, postAuthor := uuid.New(), uuid.New()
	authorToken := a.Token(t, a.Claims(author))
	postAuthorToken := a.Token(t, a.Claims(postAuthor))
	otherToken := a.Token(t, a.Claims(uuid.New()))
	postID, commentID, parentID := uuid.NewString(), uuid.NewString(), uuid.NewString()
	for _, tc := range []struct {
		name, postID, commentID, token string
		parent                         *string
		err                            error
		status                         int
		called                         bool
	}{
		{"comment author", postID, commentID, authorToken, nil, nil, 204, true},
		{"post author", postID, commentID, postAuthorToken, nil, nil, 204, true},
		{"reply author", postID, commentID, authorToken, &parentID, nil, 204, true},
		{"post author deletes reply", postID, commentID, postAuthorToken, &parentID, nil, 204, true},
		{"third party", postID, commentID, otherToken, nil, nil, 403, true},
		{"third party reply", postID, commentID, otherToken, &parentID, nil, 403, true},
		{"wrong post", uuid.NewString(), commentID, authorToken, nil, nil, 404, true},
		{"wrong post third party", uuid.NewString(), commentID, otherToken, nil, nil, 404, true},
		{"missing comment", postID, uuid.NewString(), authorToken, nil, nil, 404, true},
		{"invalid post", "bad", commentID, authorToken, nil, nil, 400, false},
		{"zero post", uuid.Nil.String(), commentID, authorToken, nil, nil, 400, false},
		{"invalid comment", postID, "bad", authorToken, nil, nil, 400, false},
		{"zero comment", postID, uuid.Nil.String(), authorToken, nil, nil, 400, false},
		{"missing JWT", postID, commentID, "", nil, nil, 401, false},
		{"invalid JWT", postID, commentID, "invalid", nil, nil, 401, false},
		{"storage error", postID, commentID, authorToken, nil, errors.New("private SQL details"), 500, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &deletingCommentRepository{commentRepositoryStub: commentRepositoryStub{comment: model.Comment{ID: commentID, PostID: postID, AuthorID: author.String(), ParentID: tc.parent}, err: tc.err}, postAuthorID: postAuthor.String()}
			routes := New(fakePinger{}, nil, nil, serviceimpl.NewCommentService(repo), nil, nil, nil, nil, nil, a.Authenticator)
			request := func() *httptest.ResponseRecorder {
				req := httptest.NewRequest(http.MethodDelete, "/api/v1/posts/"+tc.postID+"/comments/"+tc.commentID, nil)
				if tc.token != "" {
					req.Header.Set("Authorization", "Bearer "+tc.token)
				}
				rec := httptest.NewRecorder()
				routes.ServeHTTP(rec, req)
				return rec
			}
			rec := request()
			if rec.Code != tc.status || repo.called != tc.called || repo.deleted != (tc.status == 204) {
				t.Fatalf("status=%d called=%v deleted=%v body=%s", rec.Code, repo.called, repo.deleted, rec.Body)
			}
			if tc.status == 204 {
				if rec.Body.Len() != 0 {
					t.Fatal("204 must have no body")
				}
				if got := request(); got.Code != 404 {
					t.Fatalf("second DELETE: %d", got.Code)
				}
			}
			if strings.Contains(rec.Body.String(), "private SQL details") {
				t.Fatal("storage details exposed")
			}
		})
	}
}

func TestDeleteCommentSwagger(t *testing.T) {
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
	op, ok := spec.Paths["/api/v1/posts/{postId}/comments/{commentId}"]["delete"]
	if !ok {
		t.Fatal("DELETE missing from Swagger")
	}
	for _, status := range []string{"204", "400", "401", "403", "404", "500"} {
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
