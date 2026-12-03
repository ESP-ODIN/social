package implementation

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/service"
)

type fakeDeleteBookmarkRepo struct {
	err error
}

func (r *fakeDeleteBookmarkRepo) Create(_ context.Context, b model.Bookmark) (model.Bookmark, error) {
	return b, nil
}

func (r *fakeDeleteBookmarkRepo) Delete(_ context.Context, _, _ string) error {
	return r.err
}

func (r *fakeDeleteBookmarkRepo) ListByUserID(_ context.Context, _ string) ([]model.Bookmark, error) {
	return nil, r.err
}

func TestBookmarkService_Delete_Success(t *testing.T) {
	svc := NewBookmarkService(&fakeDeleteBookmarkRepo{})
	err := svc.Delete(context.Background(), uuid.NewString(), uuid.New())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBookmarkService_Delete_InvalidPostID(t *testing.T) {
	svc := NewBookmarkService(&fakeDeleteBookmarkRepo{})
	err := svc.Delete(context.Background(), "bad", uuid.New())
	if !errors.Is(err, service.ErrInvalidPostID) {
		t.Fatalf("err = %v, want ErrInvalidPostID", err)
	}
}

func TestBookmarkService_Delete_NilUserID(t *testing.T) {
	svc := NewBookmarkService(&fakeDeleteBookmarkRepo{})
	err := svc.Delete(context.Background(), uuid.NewString(), uuid.Nil)
	if !errors.Is(err, service.ErrPostUnauthorized) {
		t.Fatalf("err = %v, want ErrPostUnauthorized", err)
	}
}

func TestBookmarkService_Delete_RepoError(t *testing.T) {
	dbErr := errors.New("database unavailable")
	svc := NewBookmarkService(&fakeDeleteBookmarkRepo{err: dbErr})
	err := svc.Delete(context.Background(), uuid.NewString(), uuid.New())
	if !errors.Is(err, dbErr) {
		t.Fatalf("err = %v, want %v", err, dbErr)
	}
}
