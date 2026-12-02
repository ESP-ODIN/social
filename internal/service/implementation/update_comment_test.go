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

func (r *recordingCommentRepository) Update(context.Context, model.Comment) (model.Comment, error) {
	return model.Comment{}, errors.New("unexpected Update call")
}

type updatingCommentRepository struct{ recordingCommentRepository }

func (r *updatingCommentRepository) Update(_ context.Context, comment model.Comment) (model.Comment, error) {
	r.called, r.comment = true, comment
	return comment, r.err
}

func TestUpdateCommentValidation(t *testing.T) {
	postID, commentID, author := uuid.NewString(), uuid.NewString(), uuid.New()
	for _, tc := range []struct {
		name, postID, commentID, content string
		author                           uuid.UUID
		want                             error
	}{
		{"valid", postID, commentID, "new", author, nil},
		{"one character", postID, commentID, "a", author, nil},
		{"unicode maximum", postID, commentID, strings.Repeat("😀", 2000), author, nil},
		{"normalize", strings.ToUpper(postID), strings.ToUpper(commentID), "new", author, nil},
		{"empty", postID, commentID, "", author, service.ErrInvalidComment},
		{"too long", postID, commentID, strings.Repeat("a", 2001), author, service.ErrInvalidComment},
		{"invalid post", "bad", commentID, "new", author, service.ErrInvalidPostID},
		{"zero post", uuid.Nil.String(), commentID, "new", author, service.ErrInvalidPostID},
		{"invalid comment", postID, "bad", "new", author, service.ErrInvalidCommentID},
		{"zero comment", postID, uuid.Nil.String(), "new", author, service.ErrInvalidCommentID},
		{"missing author", postID, commentID, "new", uuid.Nil, service.ErrPostUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &updatingCommentRepository{}
			got, err := NewCommentService(repo).Update(context.Background(), tc.postID, tc.commentID, tc.author, dto.UpdateCommentRequest{Content: tc.content})
			if !errors.Is(err, tc.want) || repo.called != (tc.want == nil) {
				t.Fatalf("err=%v called=%v", err, repo.called)
			}
			if tc.want == nil && (got.ID != commentID || got.PostID != postID || got.AuthorID != author.String() || got.Content != tc.content) {
				t.Fatalf("comment=%+v", got)
			}
		})
	}
}

func TestUpdateCommentErrors(t *testing.T) {
	for _, want := range []error{repository.ErrCommentNotFound, repository.ErrCommentForbidden, errors.New("storage failure")} {
		repo := &updatingCommentRepository{recordingCommentRepository{err: want}}
		_, err := NewCommentService(repo).Update(context.Background(), uuid.NewString(), uuid.NewString(), uuid.New(), dto.UpdateCommentRequest{Content: "new"})
		if !errors.Is(err, want) {
			t.Fatalf("err=%v want=%v", err, want)
		}
	}
}
