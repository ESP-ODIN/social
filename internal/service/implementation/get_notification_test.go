package implementation

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/repository"
	"social/internal/service"
)

func (r *notificationRepositoryStub) GetByID(context.Context, string, string) (model.Notification, error) {
	return model.Notification{}, errors.New("unexpected GetByID call")
}

type getNotificationRepository struct {
	notificationRepositoryStub
	id           string
	notification model.Notification
}

func (r *getNotificationRepository) GetByID(_ context.Context, id, userID string) (model.Notification, error) {
	r.called, r.id, r.userID = true, id, userID
	return r.notification, r.err
}
func TestGetNotificationValidation(t *testing.T) {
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
			repo := &getNotificationRepository{notification: model.Notification{ID: id, UserID: userID.String()}}
			got, err := NewNotificationService(repo).GetByID(context.Background(), tc.id, tc.userID)
			if !errors.Is(err, tc.want) || repo.called != (tc.want == nil) {
				t.Fatalf("err=%v called=%v", err, repo.called)
			}
			if tc.want == nil && (repo.id != id || repo.userID != userID.String() || got != repo.notification) {
				t.Fatalf("got=%+v repo=%+v", got, repo)
			}
		})
	}
}
func TestGetNotificationRepositoryErrors(t *testing.T) {
	for _, want := range []error{repository.ErrNotificationNotFound, errors.New("storage failure")} {
		repo := &getNotificationRepository{notificationRepositoryStub: notificationRepositoryStub{err: want}}
		_, err := NewNotificationService(repo).GetByID(context.Background(), uuid.NewString(), uuid.New())
		if !errors.Is(err, want) {
			t.Fatal(err)
		}
	}
}
