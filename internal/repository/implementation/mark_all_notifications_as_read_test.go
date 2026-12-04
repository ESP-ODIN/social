package implementation

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"social/internal/model"
)

// Existing read-only doubles must fail if a write is unexpectedly attempted.
func (db *notificationDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, errors.New("unexpected Exec call")
}

type markAllNotificationsDB struct {
	notificationDB
	notifications []model.Notification
	err           error
}

func (db *markAllNotificationsDB) Exec(_ context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	db.queries = append(db.queries, query)
	db.args = append(db.args, args)
	if db.err != nil {
		return pgconn.CommandTag{}, db.err
	}
	for i := range db.notifications {
		if db.notifications[i].UserID == args[0] && !db.notifications[i].IsRead {
			db.notifications[i].IsRead = true
		}
	}
	return pgconn.NewCommandTag("UPDATE 0"), nil
}
func TestMarkAllNotificationsAsReadRepository(t *testing.T) {
	failure := errors.New("storage failure")
	for _, tc := range []struct {
		name          string
		notifications []model.Notification
		err           error
	}{
		{"multiple unread", []model.Notification{{ID: "a", UserID: "owner"}, {ID: "b", UserID: "owner"}}, nil},
		{"already read", []model.Notification{{ID: "a", UserID: "owner", IsRead: true}}, nil},
		{"empty", nil, nil},
		{"isolation", []model.Notification{{ID: "a", UserID: "owner"}, {ID: "b", UserID: "other"}, {ID: "c", UserID: "other", IsRead: true}}, nil},
		{"failure", []model.Notification{{ID: "a", UserID: "owner"}}, failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := &markAllNotificationsDB{notifications: append([]model.Notification(nil), tc.notifications...), err: tc.err}
			want := append([]model.Notification(nil), tc.notifications...)
			if tc.err == nil {
				for i := range want {
					if want[i].UserID == "owner" {
						want[i].IsRead = true
					}
				}
			}
			repo := NewNotificationRepository(db)
			for attempt := 0; attempt < 2; attempt++ {
				err := repo.MarkAllAsRead(context.Background(), "owner")
				if !errors.Is(err, tc.err) || !reflect.DeepEqual(db.notifications, want) {
					t.Fatalf("err=%v notifications=%+v", err, db.notifications)
				}
				if len(db.queries) != attempt+1 || strings.Join(strings.Fields(db.queries[attempt]), " ") != "UPDATE public.notification SET is_read = true WHERE user_id = $1 AND is_read = false" || !reflect.DeepEqual(db.args[attempt], []any{"owner"}) {
					t.Fatalf("queries=%v args=%v", db.queries, db.args)
				}
			}
		})
	}
}
