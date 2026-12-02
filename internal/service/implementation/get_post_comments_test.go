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

func (r *recordingCommentRepository) GetByPostID(context.Context, string, int, int) ([]model.CommentWithRepliesCount, error) {
	return nil, errors.New("unexpected GetByPostID call")
}

type listingCommentRepository struct {
	recordingCommentRepository
	postID        string
	limit, offset int
	comments      []model.CommentWithRepliesCount
}

func (r *listingCommentRepository) GetByPostID(_ context.Context, postID string, limit, offset int) ([]model.CommentWithRepliesCount, error) {
	r.called, r.postID, r.limit, r.offset = true, postID, limit, offset
	return r.comments, r.err
}

func TestGetPostCommentsValidation(t *testing.T) {
	id := uuid.NewString()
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
			repo := &listingCommentRepository{comments: []model.CommentWithRepliesCount{{Comment: model.Comment{ID: uuid.NewString()}, RepliesCount: 2}}}
			got, err := NewCommentService(repo).GetByPostID(context.Background(), tc.id, tc.limit, tc.offset)
			if !errors.Is(err, tc.want) || repo.called != (tc.want == nil) {
				t.Fatalf("err=%v called=%v", err, repo.called)
			}
			if tc.want == nil && (repo.postID != id || repo.limit != tc.limit || repo.offset != tc.offset || !reflect.DeepEqual(got, repo.comments)) {
				t.Fatalf("unexpected result or arguments: %+v %+v", got, repo)
			}
		})
	}
}

func TestGetPostCommentsErrors(t *testing.T) {
	for _, want := range []error{repository.ErrPostNotFound, errors.New("database failure")} {
		repo := &listingCommentRepository{recordingCommentRepository: recordingCommentRepository{err: want}}
		_, err := NewCommentService(repo).GetByPostID(context.Background(), uuid.NewString(), 20, 0)
		if !errors.Is(err, want) {
			t.Fatalf("err=%v want=%v", err, want)
		}
	}
}
