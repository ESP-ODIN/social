package implementation

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"social/internal/repository"
)

type publicProfileRow struct {
	values []any
	err    error
}

func (r publicProfileRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	if len(dest) != len(r.values) {
		return errors.New("unexpected column count")
	}
	for i, value := range r.values {
		reflect.ValueOf(dest[i]).Elem().Set(reflect.ValueOf(value))
	}
	return nil
}

type publicProfileQueryRower struct {
	row   publicProfileRow
	query string
	args  []any
}

func (q *publicProfileQueryRower) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	q.query, q.args = query, args
	return q.row
}

func (q *publicProfileQueryRower) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("unexpected Query call")
}

func TestGetPublicByUserID(t *testing.T) {
	const userID, viewerID = "7e733b0f-136e-4cd9-923d-19c733cd466a", "1b4e28ba-2fa1-41d2-883f-0016d3cca427"
	now := time.Now().UTC()
	name := "John Doe"
	row := func(isFollowing bool) publicProfileRow {
		return publicProfileRow{values: []any{userID, "john_doe", &name, (*string)(nil), (*string)(nil), (*string)(nil), now, now, 5, 2, isFollowing}}
	}
	storageErr := errors.New("database unavailable")
	for _, tc := range []struct {
		name          string
		viewerID      string
		row           publicProfileRow
		wantErr       error
		wantFollowing *bool
	}{
		{"anonymous viewer has no is_following", "", row(false), nil, nil},
		{"viewer follows", viewerID, row(true), nil, ptr(true)},
		{"viewer does not follow", viewerID, row(false), nil, ptr(false)},
		{"not found", viewerID, publicProfileRow{err: pgx.ErrNoRows}, repository.ErrProfileNotFound, nil},
		{"storage error", "", publicProfileRow{err: storageErr}, storageErr, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := &publicProfileQueryRower{row: tc.row}
			got, err := NewProfileRepository(db).GetPublicByUserID(context.Background(), userID, tc.viewerID)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err=%v, want %v", err, tc.wantErr)
			}
			// $1 is the profile, $2 the viewer: NULL (nil *string) when anonymous.
			viewerArg, _ := db.args[1].(*string)
			if len(db.args) != 2 || db.args[0] != userID || (tc.viewerID == "") != (viewerArg == nil) || (viewerArg != nil && *viewerArg != tc.viewerID) {
				t.Fatalf("args=%v", db.args)
			}
			if !strings.Contains(db.query, "FROM profile p") || !strings.Contains(db.query, "FROM follow") {
				t.Fatalf("unexpected query: %s", db.query)
			}
			if tc.wantErr != nil {
				return
			}
			if got.UserID != userID || got.Username != "john_doe" || got.DisplayName != &name || got.FollowersCount != 5 || got.FollowingCount != 2 {
				t.Fatalf("got %+v", got)
			}
			if (got.IsFollowing == nil) != (tc.wantFollowing == nil) || (got.IsFollowing != nil && *got.IsFollowing != *tc.wantFollowing) {
				t.Fatalf("is_following=%v, want %v", got.IsFollowing, tc.wantFollowing)
			}
		})
	}
}

func ptr[T any](v T) *T { return &v }
