package implementation

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"social/internal/dto"
	"social/internal/repository"
	"social/internal/service"
)

func TestCreateReplyValidation(t *testing.T) {
	parentID := uuid.NewString()
	postID, authorID := uuid.NewString(), uuid.New()
	for _, tc := range []struct {
		name, postID, content string
		authorID              uuid.UUID
		want                  error
	}{
		{"one character", postID, "a", authorID, nil},
		{"maximum", postID, strings.Repeat("a", 2000), authorID, nil},
		{"unicode maximum", postID, strings.Repeat("\U0001F600", 2000), authorID, nil},
		{"preserves content", postID, " hello ", authorID, nil},
		{"empty", postID, "", authorID, service.ErrInvalidComment},
		{"too long", postID, strings.Repeat("a", 2001), authorID, service.ErrInvalidComment},
		{"unicode too long", postID, strings.Repeat("\U0001F600", 2001), authorID, service.ErrInvalidComment},
		{"invalid post", "bad", "hello", authorID, service.ErrInvalidPostID},
		{"zero post", uuid.Nil.String(), "hello", authorID, service.ErrInvalidPostID},
		{"missing author", postID, "hello", uuid.Nil, service.ErrPostUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &recordingCommentRepository{}
			got, err := NewCommentService(repo).CreateReply(context.Background(), tc.postID, parentID, tc.authorID, dto.CreateCommentRequest{Content: tc.content})
			if !errors.Is(err, tc.want) || repo.called != (tc.want == nil) {
				t.Fatalf("err=%v, called=%v", err, repo.called)
			}
			if tc.want == nil && (got.ParentID == nil || *got.ParentID != parentID || got.ID == "" || got.AuthorID != authorID.String() || got.PostID != postID || got.Content != tc.content) {
				t.Fatalf("comment=%+v", got)
			}
		})
	}
}

func TestCreateReplyInvalidParentID(t *testing.T) {
	for _, parentID := range []string{"bad", uuid.Nil.String()} {
		repo := &recordingCommentRepository{}
		_, err := NewCommentService(repo).CreateReply(context.Background(), uuid.NewString(), parentID, uuid.New(), dto.CreateCommentRequest{Content: "hello"})
		if !errors.Is(err, service.ErrInvalidCommentID) || repo.called {
			t.Fatalf("err=%v called=%v", err, repo.called)
		}
	}
}

func TestCreateReplyRepositoryErrors(t *testing.T) {
	for _, want := range []error{repository.ErrPostNotFound, repository.ErrCommentNotFound, errors.New("storage failure")} {
		repo := &recordingCommentRepository{err: want}
		_, err := NewCommentService(repo).CreateReply(context.Background(), uuid.NewString(), uuid.NewString(), uuid.New(), dto.CreateCommentRequest{Content: "hello"})
		if !errors.Is(err, want) {
			t.Fatalf("err=%v, want=%v", err, want)
		}
	}
}
