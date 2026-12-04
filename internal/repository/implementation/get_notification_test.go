package implementation

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"social/internal/model"
	"social/internal/repository"
)

type getNotificationDB struct {
	notificationDB
	notification model.Notification
	err          error
}

func (db *getNotificationDB) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	db.queries = append(db.queries, query)
	db.args = append(db.args, args)
	if db.err != nil {
		return commentRow{err: db.err}
	}
	n := db.notification
	if n.ID != args[0] || n.UserID != args[1] {
		return commentRow{err: pgx.ErrNoRows}
	}
	return commentRow{values: []any{n.ID, n.UserID, n.Type, n.PayloadJSON, n.IsRead, n.CreatedAt}}
}
func TestGetNotificationRepository(t *testing.T) {
	payload := `{"post_id":"post"}`
	now := time.Now()
	for _, tc := range []struct {
		name, id, userID string
		payload          *string
		read             bool
		failure, want    error
	}{
		{"owned", "notification", "owner", &payload, false, nil, nil},
		{"already read", "notification", "owner", &payload, true, nil, nil},
		{"nullable", "notification", "owner", nil, false, nil, nil},
		{"missing", "missing", "owner", nil, false, nil, repository.ErrNotificationNotFound},
		{"another user", "notification", "other", nil, false, nil, repository.ErrNotificationNotFound},
		{"storage error", "notification", "owner", nil, false, errors.New("storage failure"), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := model.Notification{ID: "notification", UserID: "owner", Type: "comment", PayloadJSON: tc.payload, IsRead: tc.read, CreatedAt: &now}
			db := &getNotificationDB{notification: n, err: tc.failure}
			got, err := NewNotificationRepository(db).GetByID(context.Background(), tc.id, tc.userID)
			want := tc.want
			if tc.failure != nil {
				want = tc.failure
			}
			if !errors.Is(err, want) {
				t.Fatalf("err=%v want=%v", err, want)
			}
			if want == nil && got != n {
				t.Fatalf("got=%+v", got)
			}
			if len(db.queries) != 1 || !strings.HasPrefix(strings.TrimSpace(db.queries[0]), "SELECT") || !strings.Contains(db.queries[0], "WHERE id = $1 AND user_id = $2") || !reflect.DeepEqual(db.args, [][]any{{tc.id, tc.userID}}) {
				t.Fatalf("queries=%v args=%v", db.queries, db.args)
			}
			if db.notification != n {
				t.Fatal("notification changed")
			}
		})
	}
}
