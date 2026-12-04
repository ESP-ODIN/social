package implementation

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"social/internal/service"
)

func (r *notificationRepositoryStub) MarkAllAsRead(context.Context, string) error {
	return errors.New("unexpected MarkAllAsRead call")
}

type markAllNotificationsRepository struct{ notificationRepositoryStub }

func (r *markAllNotificationsRepository) MarkAllAsRead(_ context.Context, userID string) error {
	r.called, r.userID = true, userID
	return r.err
}
func TestMarkAllNotificationsAsRead(t *testing.T) {
	failure := errors.New("storage failure")
	for _, tc := range []struct {
		name      string
		userID    uuid.UUID
		err, want error
	}{
		{"valid", uuid.New(), nil, nil},
		{"missing user", uuid.Nil, nil, service.ErrPostUnauthorized},
		{"repository error", uuid.New(), failure, failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &markAllNotificationsRepository{notificationRepositoryStub: notificationRepositoryStub{err: tc.err}}
			err := NewNotificationService(repo).MarkAllAsRead(context.Background(), tc.userID)
			if !errors.Is(err, tc.want) || repo.called != (tc.userID != uuid.Nil) {
				t.Fatalf("err=%v called=%v", err, repo.called)
			}
			if repo.called && repo.userID != tc.userID.String() {
				t.Fatalf("userID=%s", repo.userID)
			}
		})
	}
}
