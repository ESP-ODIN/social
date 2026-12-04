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

func (r *notificationRepositoryStub) MarkAsRead(context.Context, string, string) error {
	return errors.New("unexpected MarkAsRead call")
}

type markNotificationRepository struct {
	notificationRepositoryStub
	id string
}

func (r *markNotificationRepository) MarkAsRead(_ context.Context, id, userID string) error {
	r.called, r.id, r.userID = true, id, userID
	return r.err
}
func TestMarkNotificationAsReadValidation(t *testing.T) {
	id, userID := uuid.NewString(), uuid.New()
	for _, tc := range []struct {
		name, id string
		userID   uuid.UUID
		want     error
	}{
		{"valid", id, userID, nil},
		{"normalize", strings.ToUpper(id), userID, nil},
		{"invalid", "bad", userID, service.ErrInvalidNotificationID},
		{"zero", uuid.Nil.String(), userID, service.ErrInvalidNotificationID},
		{"missing user", id, uuid.Nil, service.ErrPostUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &markNotificationRepository{}
			err := NewNotificationService(repo).MarkAsRead(context.Background(), tc.id, tc.userID)
			if !errors.Is(err, tc.want) || repo.called != (tc.want == nil) {
				t.Fatalf("err=%v called=%v", err, repo.called)
			}
			if tc.want == nil && (repo.id != id || repo.userID != userID.String()) {
				t.Fatalf("repo=%+v", repo)
			}
		})
	}
}
func TestMarkNotificationAsReadRepositoryErrors(t *testing.T) {
	for _, want := range []error{repository.ErrNotificationNotFound, errors.New("storage failure")} {
		repo := &markNotificationRepository{notificationRepositoryStub: notificationRepositoryStub{err: want}}
		err := NewNotificationService(repo).MarkAsRead(context.Background(), uuid.NewString(), uuid.New())
		if !errors.Is(err, want) {
			t.Fatal(err)
		}
	}
}
