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
)

type notificationRows struct {
	pgx.Rows
	values           []model.Notification
	index            int
	scanErr, rowsErr error
	closed           bool
}

func (r *notificationRows) Next() bool {
	if r.index >= len(r.values) {
		return false
	}
	r.index++
	return true
}
func (r *notificationRows) Scan(dest ...any) error {
	n := r.values[r.index-1]
	return (commentRow{values: []any{n.ID, n.UserID, n.Type, n.PayloadJSON, n.IsRead, n.CreatedAt}, err: r.scanErr}).Scan(dest...)
}
func (r *notificationRows) Close()     { r.closed = true }
func (r *notificationRows) Err() error { return r.rowsErr }

type notificationDB struct {
	count              int64
	countErr, queryErr error
	rows               *notificationRows
	queries            []string
	args               [][]any
}

func (db *notificationDB) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	db.queries = append(db.queries, query)
	db.args = append(db.args, args)
	return commentRow{values: []any{db.count}, err: db.countErr}
}
func (db *notificationDB) Query(_ context.Context, query string, args ...any) (pgx.Rows, error) {
	db.queries = append(db.queries, query)
	db.args = append(db.args, args)
	return db.rows, db.queryErr
}
func TestListUserNotificationsRepository(t *testing.T) {
	now := time.Now()
	payload := "plain text, not necessarily JSON"
	for _, userID := range []string{"user-a", "user-b"} {
		for _, unread := range []bool{false, true} {
			for _, empty := range []bool{false, true} {
				want := []model.Notification{{ID: "first", UserID: userID, Type: "comment", PayloadJSON: &payload, CreatedAt: &now}, {ID: "nullable", UserID: userID, Type: "comment", IsRead: true}}
				if empty {
					want = nil
				}
				db := &notificationDB{count: 7, rows: &notificationRows{values: want}}
				got, count, err := NewNotificationRepository(db).ListByUserID(context.Background(), userID, 2, 4, unread)
				if err != nil || count != 7 || !reflect.DeepEqual(got, want) || !db.rows.closed {
					t.Fatalf("got=%v count=%d err=%v", got, count, err)
				}
				if !reflect.DeepEqual(db.args, [][]any{{userID}, {userID, unread, 2, 4}}) {
					t.Fatalf("args=%v", db.args)
				}
				if !strings.Contains(db.queries[0], "WHERE user_id = $1 AND is_read = false") {
					t.Fatal("unread count is not scoped to user")
				}
				for _, fragment := range []string{"WHERE user_id = $1 AND (NOT $2::boolean OR is_read = false)", "ORDER BY created_at DESC, id DESC", "LIMIT $3 OFFSET $4", "payload_json"} {
					if !strings.Contains(db.queries[1], fragment) {
						t.Fatalf("missing SQL constraint %q", fragment)
					}
				}
			}
		}
	}
}
func TestListUserNotificationsRepositoryErrors(t *testing.T) {
	failure := errors.New("storage failure")
	for _, stage := range []string{"count", "query", "scan", "iteration"} {
		t.Run(stage, func(t *testing.T) {
			db := &notificationDB{rows: &notificationRows{values: []model.Notification{{}}}}
			switch stage {
			case "count":
				db.countErr = failure
			case "query":
				db.queryErr = failure
			case "scan":
				db.rows.scanErr = failure
			case "iteration":
				db.rows.rowsErr = failure
			}
			_, _, err := NewNotificationRepository(db).ListByUserID(context.Background(), "user", 20, 0, false)
			if !errors.Is(err, failure) {
				t.Fatal(err)
			}
			if stage == "count" && len(db.queries) != 1 {
				t.Fatal("query after count failure")
			}
			if (stage == "scan" || stage == "iteration") && !db.rows.closed {
				t.Fatal("rows not closed")
			}
		})
	}
}
