package implementation

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/service"
)

type listingPostRepository struct {
	fakePostRepository
	called        bool
	authorID      string
	limit, offset int
	posts         []model.Post
	err           error
}

func (r *listingPostRepository) GetByAuthorID(_ context.Context, authorID string, limit, offset int) ([]model.Post, error) {
	r.called, r.authorID, r.limit, r.offset = true, authorID, limit, offset
	return r.posts, r.err
}

func TestGetByUserIDValidation(t *testing.T) {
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
		{"invalid ID", "bad", 20, 0, service.ErrInvalidUserID},
		{"zero ID", uuid.Nil.String(), 20, 0, service.ErrInvalidUserID},
		{"zero limit", id, 0, 0, service.ErrInvalidPostPagination},
		{"negative limit", id, -1, 0, service.ErrInvalidPostPagination},
		{"excessive limit", id, 101, 0, service.ErrInvalidPostPagination},
		{"negative offset", id, 20, -1, service.ErrInvalidPostPagination},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &listingPostRepository{posts: []model.Post{{ID: uuid.NewString(), AuthorID: id}}}
			got, err := NewPostService(repo).GetByUserID(context.Background(), tc.id, tc.limit, tc.offset)
			if !errors.Is(err, tc.want) || repo.called != (tc.want == nil) {
				t.Fatalf("err=%v called=%v", err, repo.called)
			}
			if tc.want == nil && (repo.authorID != id || repo.limit != tc.limit || repo.offset != tc.offset || !reflect.DeepEqual(got, repo.posts)) {
				t.Fatalf("unexpected result or arguments: %+v %+v", got, repo)
			}
		})
	}
}

func TestGetByUserIDStorageError(t *testing.T) {
	want := errors.New("database failure")
	repo := &listingPostRepository{err: want}
	if _, err := NewPostService(repo).GetByUserID(context.Background(), uuid.NewString(), 20, 0); !errors.Is(err, want) {
		t.Fatalf("err=%v want=%v", err, want)
	}
}
