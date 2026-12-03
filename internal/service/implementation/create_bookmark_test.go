package implementation

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/repository"
	"social/internal/service"
)

type fakeBookmarkRepo struct {
	bookmark model.Bookmark
	err      error
}

func (r *fakeBookmarkRepo) Create(_ context.Context, b model.Bookmark) (model.Bookmark, error) {
	if r.err != nil {
		return model.Bookmark{}, r.err
	}
	b.ID = uuid.NewString()
	return b, nil
}

func (r *fakeBookmarkRepo) Delete(_ context.Context, _, _ string) error {
	return r.err
}

func (r *fakeBookmarkRepo) ListByUserID(_ context.Context, _ string) ([]model.Bookmark, error) {
	if r.err != nil {
		return nil, r.err
	}
	if r.bookmark.ID != "" {
		return []model.Bookmark{r.bookmark}, nil
	}
	return nil, nil
}

func TestBookmarkService_Create_Success(t *testing.T) {
	repo := &fakeBookmarkRepo{}
	svc := NewBookmarkService(repo)
	bm, err := svc.Create(context.Background(), uuid.NewString(), uuid.New())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if bm.ID == "" {
		t.Fatal("expected bookmark ID")
	}
}

func TestBookmarkService_Create_InvalidPostID(t *testing.T) {
	svc := NewBookmarkService(&fakeBookmarkRepo{})
	_, err := svc.Create(context.Background(), "bad", uuid.New())
	if !errors.Is(err, service.ErrInvalidPostID) {
		t.Fatalf("err = %v, want ErrInvalidPostID", err)
	}
}

func TestBookmarkService_Create_NilPostID(t *testing.T) {
	svc := NewBookmarkService(&fakeBookmarkRepo{})
	_, err := svc.Create(context.Background(), uuid.Nil.String(), uuid.New())
	if !errors.Is(err, service.ErrInvalidPostID) {
		t.Fatalf("err = %v, want ErrInvalidPostID", err)
	}
}

func TestBookmarkService_Create_NilUserID(t *testing.T) {
	svc := NewBookmarkService(&fakeBookmarkRepo{})
	_, err := svc.Create(context.Background(), uuid.NewString(), uuid.Nil)
	if !errors.Is(err, service.ErrPostUnauthorized) {
		t.Fatalf("err = %v, want ErrPostUnauthorized", err)
	}
}

func TestBookmarkService_Create_AlreadyBookmarked(t *testing.T) {
	svc := NewBookmarkService(&fakeBookmarkRepo{err: repository.ErrAlreadyBookmarked})
	_, err := svc.Create(context.Background(), uuid.NewString(), uuid.New())
	if !errors.Is(err, service.ErrAlreadyBookmarked) {
		t.Fatalf("err = %v, want ErrAlreadyBookmarked", err)
	}
}

func TestBookmarkService_Create_PostNotFound(t *testing.T) {
	svc := NewBookmarkService(&fakeBookmarkRepo{err: repository.ErrPostNotFound})
	_, err := svc.Create(context.Background(), uuid.NewString(), uuid.New())
	if !errors.Is(err, service.ErrPostNotFound) {
		t.Fatalf("err = %v, want ErrPostNotFound", err)
	}
}
