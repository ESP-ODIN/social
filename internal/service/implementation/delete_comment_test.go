package implementation

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"social/internal/repository"
	"social/internal/service"
)

func (r *recordingCommentRepository) Delete(context.Context, string, string, string) error {
	return errors.New("unexpected Delete call")
}

type deletingCommentRepository struct {
	recordingCommentRepository
	postID, commentID, userID string
}

func (r *deletingCommentRepository) Delete(_ context.Context, postID, commentID, userID string) error {
	r.called = true
	r.postID, r.commentID, r.userID = postID, commentID, userID
	return r.err
}

func TestDeleteCommentValidation(t *testing.T) {
	postID, commentID, userID := uuid.NewString(), uuid.NewString(), uuid.New()
	for _, tc := range []struct {
		name, postID, commentID string
		userID                  uuid.UUID
		want                    error
	}{
		{"valid", postID, commentID, userID, nil},
		{"normalize", strings.ToUpper(postID), strings.ToUpper(commentID), userID, nil},
		{"invalid post", "bad", commentID, userID, service.ErrInvalidPostID},
		{"zero post", uuid.Nil.String(), commentID, userID, service.ErrInvalidPostID},
		{"invalid comment", postID, "bad", userID, service.ErrInvalidCommentID},
		{"zero comment", postID, uuid.Nil.String(), userID, service.ErrInvalidCommentID},
		{"missing user", postID, commentID, uuid.Nil, service.ErrPostUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &deletingCommentRepository{}
			err := NewCommentService(repo).Delete(context.Background(), tc.postID, tc.commentID, tc.userID)
			if !errors.Is(err, tc.want) || repo.called != (tc.want == nil) {
				t.Fatalf("err=%v called=%v", err, repo.called)
			}
			if tc.want == nil && (repo.postID != postID || repo.commentID != commentID || repo.userID != userID.String()) {
				t.Fatalf("arguments=%+v", repo)
			}
		})
	}
}

func TestDeleteCommentErrors(t *testing.T) {
	for _, want := range []error{repository.ErrCommentNotFound, repository.ErrDeleteCommentForbidden, errors.New("storage failure")} {
		repo := &deletingCommentRepository{recordingCommentRepository: recordingCommentRepository{err: want}}
		err := NewCommentService(repo).Delete(context.Background(), uuid.NewString(), uuid.NewString(), uuid.New())
		if !errors.Is(err, want) {
			t.Fatalf("err=%v want=%v", err, want)
		}
	}
}
