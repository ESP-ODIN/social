package implementation

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"social/internal/dto"
	"social/internal/model"
	"social/internal/repository"
	"social/internal/service"
)

type recordingCommentRepository struct {
	called  bool
	comment model.Comment
	err     error
}

func (r *recordingCommentRepository) Create(_ context.Context, comment model.Comment) (model.Comment, error) {
	r.called = true
	r.comment = comment
	comment.ID = uuid.NewString()
	return comment, r.err
}

func TestCreateCommentValidation(t *testing.T) {
	postID, authorID := uuid.NewString(), uuid.New()
	for _, tc := range []struct {
		name, postID, content string
		authorID              uuid.UUID
		want                  error
	}{
		{"one character", postID, "a", authorID, nil},
		{"maximum", postID, strings.Repeat("a", 2000), authorID, nil},
		{"unicode maximum", postID, strings.Repeat("😀", 2000), authorID, nil},
		{"preserves content", postID, " hello ", authorID, nil},
		{"empty", postID, "", authorID, service.ErrInvalidComment},
		{"too long", postID, strings.Repeat("a", 2001), authorID, service.ErrInvalidComment},
		{"unicode too long", postID, strings.Repeat("😀", 2001), authorID, service.ErrInvalidComment},
		{"invalid post", "bad", "hello", authorID, service.ErrInvalidPostID},
		{"zero post", uuid.Nil.String(), "hello", authorID, service.ErrInvalidPostID},
		{"missing author", postID, "hello", uuid.Nil, service.ErrPostUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &recordingCommentRepository{}
			got, err := NewCommentService(repo).Create(context.Background(), tc.postID, tc.authorID, dto.CreateCommentRequest{Content: tc.content})
			if !errors.Is(err, tc.want) || repo.called != (tc.want == nil) {
				t.Fatalf("err=%v, called=%v", err, repo.called)
			}
			if tc.want == nil && (got.ID == "" || got.AuthorID != authorID.String() || got.PostID != postID || got.Content != tc.content) {
				t.Fatalf("comment=%+v", got)
			}
		})
	}
}

func TestCreateCommentRepositoryErrors(t *testing.T) {
	for _, want := range []error{repository.ErrPostNotFound, errors.New("storage failure")} {
		repo := &recordingCommentRepository{err: want}
		_, err := NewCommentService(repo).Create(context.Background(), uuid.NewString(), uuid.New(), dto.CreateCommentRequest{Content: "hello"})
		if !errors.Is(err, want) {
			t.Fatalf("err=%v, want=%v", err, want)
		}
	}
}
