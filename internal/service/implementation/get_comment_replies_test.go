package implementation

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/repository"
	"social/internal/service"
)

func (r *recordingCommentRepository) GetReplies(context.Context, string, string, int, int) ([]model.Comment, error) {
	return nil, errors.New("unexpected GetReplies call")
}

type listingReplyRepository struct {
	recordingCommentRepository
	postID, commentID string
	limit, offset     int
	comments          []model.Comment
}

func (r *listingReplyRepository) GetReplies(_ context.Context, postID, commentID string, limit, offset int) ([]model.Comment, error) {
	r.called, r.postID, r.commentID, r.limit, r.offset = true, postID, commentID, limit, offset
	return r.comments, r.err
}

func TestGetCommentRepliesValidation(t *testing.T) {
	id := uuid.NewString()
	parentID := uuid.NewString()
	for _, tc := range []struct {
		name, id      string
		limit, offset int
		want          error
	}{
		{"valid", id, 20, 0, nil},
		{"maximum limit", id, 100, 10, nil},
		{"minimum limit", id, 1, 0, nil},
		{"normalize UUID", strings.ToUpper(id), 20, 0, nil},
		{"invalid ID", "bad", 20, 0, service.ErrInvalidPostID},
		{"zero ID", uuid.Nil.String(), 20, 0, service.ErrInvalidPostID},
		{"zero limit", id, 0, 0, service.ErrInvalidCommentPagination},
		{"negative limit", id, -1, 0, service.ErrInvalidCommentPagination},
		{"excessive limit", id, 101, 0, service.ErrInvalidCommentPagination},
		{"negative offset", id, 20, -1, service.ErrInvalidCommentPagination},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &listingReplyRepository{comments: []model.Comment{{ID: uuid.NewString()}}}
			got, err := NewCommentService(repo).GetReplies(context.Background(), tc.id, strings.ToUpper(parentID), tc.limit, tc.offset)
			if !errors.Is(err, tc.want) || repo.called != (tc.want == nil) {
				t.Fatalf("err=%v called=%v", err, repo.called)
			}
			if tc.want == nil && (repo.postID != id || repo.commentID != parentID || repo.limit != tc.limit || repo.offset != tc.offset || !reflect.DeepEqual(got, repo.comments)) {
				t.Fatalf("unexpected result or arguments: %+v %+v", got, repo)
			}
		})
	}
}

func TestGetCommentRepliesErrors(t *testing.T) {
	for _, want := range []error{repository.ErrCommentNotFound, errors.New("database failure")} {
		repo := &listingReplyRepository{recordingCommentRepository: recordingCommentRepository{err: want}}
		_, err := NewCommentService(repo).GetReplies(context.Background(), uuid.NewString(), uuid.NewString(), 20, 0)
		if !errors.Is(err, want) {
			t.Fatalf("err=%v want=%v", err, want)
		}
	}
}

func TestGetCommentRepliesInvalidParentID(t *testing.T) {
	for _, id := range []string{"bad", uuid.Nil.String()} {
		repo := &listingReplyRepository{}
		_, err := NewCommentService(repo).GetReplies(context.Background(), uuid.NewString(), id, 20, 0)
		if !errors.Is(err, service.ErrInvalidCommentID) || repo.called {
			t.Fatalf("err=%v called=%v", err, repo.called)
		}
	}
}
