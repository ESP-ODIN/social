package implementation

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"social/internal/service"
)

func TestBookmarkService_ListByUserID_Success(t *testing.T) {
	svc := NewBookmarkService(&fakeBookmarkRepo{})
	result, err := svc.ListByUserID(context.Background(), uuid.New())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != nil {
		t.Fatalf("expected nil, got %v", result)
	}
}

func TestBookmarkService_ListByUserID_NilUserID(t *testing.T) {
	svc := NewBookmarkService(&fakeBookmarkRepo{})
	_, err := svc.ListByUserID(context.Background(), uuid.Nil)
	if !errors.Is(err, service.ErrPostUnauthorized) {
		t.Fatalf("err = %v, want ErrPostUnauthorized", err)
	}
}

func TestBookmarkService_ListByUserID_RepoError(t *testing.T) {
	svc := NewBookmarkService(&fakeBookmarkRepo{err: errors.New("connection lost")})
	_, err := svc.ListByUserID(context.Background(), uuid.New())
	if err == nil || err.Error() != "connection lost" {
		t.Fatalf("err = %v, want connection lost", err)
	}
}
