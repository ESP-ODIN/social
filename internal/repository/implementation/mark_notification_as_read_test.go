package implementation

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"social/internal/model"
	"social/internal/repository"
)

type markNotificationDB struct {
	notificationDB
	notification model.Notification
	err          error
}

func (db *markNotificationDB) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	db.queries = append(db.queries, query)
	db.args = append(db.args, args)
	if db.err != nil {
		return commentRow{err: db.err}
	}
	if db.notification.ID != args[0] || db.notification.UserID != args[1] {
		return commentRow{err: pgx.ErrNoRows}
	}
	db.notification.IsRead = true
	return commentRow{values: []any{db.notification.ID}}
}
func TestMarkNotificationAsReadRepository(t *testing.T) {
	failure := errors.New("storage failure")
	for _, tc := range []struct {
		name, id, userID string
		read             bool
		failure, want    error
	}{
		{"unread", "notification", "owner", false, nil, nil},
		{"already read", "notification", "owner", true, nil, nil},
		{"missing", "missing", "owner", false, nil, repository.ErrNotificationNotFound},
		{"other user", "notification", "other", false, nil, repository.ErrNotificationNotFound},
		{"storage failure", "notification", "owner", false, failure, failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			original := model.Notification{ID: "notification", UserID: "owner", Type: "comment", IsRead: tc.read}
			db := &markNotificationDB{notification: original, err: tc.failure}
			repo := NewNotificationRepository(db)
			for attempt := 0; attempt < 2; attempt++ {
				err := repo.MarkAsRead(context.Background(), tc.id, tc.userID)
				if !errors.Is(err, tc.want) {
					t.Fatalf("err=%v want=%v", err, tc.want)
				}
				want := original
				if tc.want == nil {
					want.IsRead = true
				}
				if db.notification != want {
					t.Fatalf("notification=%+v", db.notification)
				}
				expectedSQL := "UPDATE public.notification SET is_read = true WHERE id = $1 AND user_id = $2 RETURNING id"
				if strings.Join(strings.Fields(db.queries[attempt]), " ") != expectedSQL || !reflect.DeepEqual(db.args[attempt], []any{tc.id, tc.userID}) {
					t.Fatalf("query=%s args=%v", db.queries[attempt], db.args[attempt])
				}
			}
			if len(db.queries) != 2 {
				t.Fatal("expected one atomic update per call")
			}
		})
	}
}
