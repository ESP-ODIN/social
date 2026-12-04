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

type postListRows struct {
	pgx.Rows
	posts            []model.Post
	index            int
	scanErr, rowsErr error
	closed           bool
}

func (r *postListRows) Next() bool {
	if r.index >= len(r.posts) {
		return false
	}
	r.index++
	return true
}

func (r *postListRows) Scan(dest ...any) error {
	return fakeRow{post: r.posts[r.index-1], err: r.scanErr}.Scan(dest...)
}

func (r *postListRows) Close()     { r.closed = true }
func (r *postListRows) Err() error { return r.rowsErr }

type postListDB struct {
	fakeQueryRower
	rows     *postListRows
	queryErr error
	query    string
	args     []any
}

func (db *postListDB) Query(_ context.Context, query string, args ...any) (pgx.Rows, error) {
	db.query, db.args = query, args
	return db.rows, db.queryErr
}

func TestGetByAuthorID(t *testing.T) {
	for _, empty := range []bool{false, true} {
		t.Run(map[bool]string{false: "posts", true: "empty page"}[empty], func(t *testing.T) {
			url := "https://example.com/image.jpg"
			want := []model.Post{
				{ID: "newer", AuthorID: "author", Content: "two", MediaURL: &url, CreatedAt: time.Now(), UpdatedAt: time.Now()},
				{ID: "older", AuthorID: "author", Content: "one", CreatedAt: time.Now(), UpdatedAt: time.Now()},
			}
			if empty {
				want = nil
			}
			db := &postListDB{rows: &postListRows{posts: want}}
			got, err := NewPostRepository(db).GetByAuthorID(context.Background(), "author", 2, 4)
			if err != nil || !reflect.DeepEqual(got, want) || !db.rows.closed {
				t.Fatalf("got=%+v err=%v closed=%v", got, err, db.rows.closed)
			}
			if !reflect.DeepEqual(db.args, []any{"author", 2, 4}) {
				t.Fatalf("args=%v", db.args)
			}
			for _, fragment := range []string{"WHERE author_id = $1", "ORDER BY created_at DESC, id DESC", "LIMIT $2 OFFSET $3"} {
				if !strings.Contains(db.query, fragment) {
					t.Fatalf("missing SQL fragment %q", fragment)
				}
			}
		})
	}
}

func TestGetByAuthorIDErrors(t *testing.T) {
	failure := errors.New("storage failure")
	for _, stage := range []string{"query", "scan", "iteration"} {
		t.Run(stage, func(t *testing.T) {
			db := &postListDB{rows: &postListRows{posts: []model.Post{{}}}}
			switch stage {
			case "query":
				db.queryErr = failure
			case "scan":
				db.rows.scanErr = failure
			case "iteration":
				db.rows.rowsErr = failure
			}
			_, err := NewPostRepository(db).GetByAuthorID(context.Background(), "author", 20, 0)
			if !errors.Is(err, failure) {
				t.Fatalf("err=%v", err)
			}
		})
	}
}
