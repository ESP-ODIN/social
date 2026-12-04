package implementation

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/service"
)

type notificationRepositoryStub struct {
	called        bool
	userID        string
	limit, offset int
	unread        bool
	result        []model.Notification
	count         int64
	err           error
}

func (r *notificationRepositoryStub) ListByUserID(_ context.Context, userID string, limit, offset int, unread bool) ([]model.Notification, int64, error) {
	r.called, r.userID, r.limit, r.offset, r.unread = true, userID, limit, offset, unread
	return r.result, r.count, r.err
}
func TestListUserNotifications(t *testing.T) {
	userID := uuid.New()
	for _, tc := range []struct {
		name          string
		userID        uuid.UUID
		limit, offset int
		unread        bool
		want          error
	}{
		{"defaults", userID, 20, 0, false, nil},
		{"unread", userID, 1, 2, true, nil},
		{"maximum", userID, 100, 0, false, nil},
		{"missing user", uuid.Nil, 20, 0, false, service.ErrPostUnauthorized},
		{"zero limit", userID, 0, 0, false, service.ErrInvalidNotificationPagination},
		{"negative limit", userID, -1, 0, false, service.ErrInvalidNotificationPagination},
		{"excessive limit", userID, 101, 0, false, service.ErrInvalidNotificationPagination},
		{"negative offset", userID, 20, -1, false, service.ErrInvalidNotificationPagination},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &notificationRepositoryStub{result: []model.Notification{{ID: uuid.NewString(), UserID: userID.String()}}, count: 4}
			got, count, err := NewNotificationService(repo).ListByUserID(context.Background(), tc.userID, tc.limit, tc.offset, tc.unread)
			if !errors.Is(err, tc.want) || repo.called != (tc.want == nil) {
				t.Fatalf("err=%v called=%v", err, repo.called)
			}
			if tc.want == nil && (repo.userID != userID.String() || repo.limit != tc.limit || repo.offset != tc.offset || repo.unread != tc.unread || count != 4 || !reflect.DeepEqual(got, repo.result)) {
				t.Fatalf("result=%v count=%d repo=%+v", got, count, repo)
			}
		})
	}
	failure := errors.New("storage failure")
	repo := &notificationRepositoryStub{err: failure}
	_, _, err := NewNotificationService(repo).ListByUserID(context.Background(), userID, 20, 0, false)
	if !errors.Is(err, failure) {
		t.Fatal(err)
	}
}
