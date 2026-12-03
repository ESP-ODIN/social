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

func (db commentDB) QueryRow(context.Context, string, ...any) pgx.Row {
	return commentRow{err: errors.New("unexpected QueryRow call")}
}

func (db commentDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("unexpected Query call")
}

type commentListRows struct {
	pgx.Rows
	comments         []model.CommentWithRepliesCount
	index            int
	scanErr, rowsErr error
	closed           bool
}

func (r *commentListRows) Next() bool {
	if r.index >= len(r.comments) {
		return false
	}
	r.index++
	return true
}

func (r *commentListRows) Scan(dest ...any) error {
	c := r.comments[r.index-1]
	return (commentRow{values: []any{c.ID, c.PostID, c.AuthorID, c.Content, c.CreatedAt, c.UpdatedAt, c.ParentID, c.RepliesCount}, err: r.scanErr}).Scan(dest...)
}

func (r *commentListRows) Close()     { r.closed = true }
func (r *commentListRows) Err() error { return r.rowsErr }

type commentListDB struct {
	commentDB
	exists              bool
	existsErr, queryErr error
	rows                *commentListRows
	queries             []string
	args                [][]any
}

func (db *commentListDB) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	db.queries = append(db.queries, query)
	db.args = append(db.args, args)
	return commentRow{values: []any{db.exists}, err: db.existsErr}
}

func (db *commentListDB) Query(_ context.Context, query string, args ...any) (pgx.Rows, error) {
	db.queries = append(db.queries, query)
	db.args = append(db.args, args)
	return db.rows, db.queryErr
}

func TestGetPostCommentsRepository(t *testing.T) {
	for _, empty := range []bool{false, true} {
		t.Run(map[bool]string{false: "comments with counts", true: "empty page"}[empty], func(t *testing.T) {
			want := []model.CommentWithRepliesCount{
				{Comment: model.Comment{ID: "first", PostID: "post", AuthorID: "author", Content: "one", CreatedAt: time.Now()}, RepliesCount: 3},
				{Comment: model.Comment{ID: "second", PostID: "post", AuthorID: "author", Content: "two", CreatedAt: time.Now()}, RepliesCount: 0},
			}
			if empty {
				want = nil
			}
			db := &commentListDB{exists: true, rows: &commentListRows{comments: want}}
			got, err := NewCommentRepository(db).GetByPostID(context.Background(), "post", 2, 4)
			if err != nil || !reflect.DeepEqual(got, want) || !db.rows.closed {
				t.Fatalf("got=%+v err=%v closed=%v", got, err, db.rows.closed)
			}
			if len(db.queries) != 2 || !reflect.DeepEqual(db.args, [][]any{{"post"}, {"post", 2, 4}}) {
				t.Fatalf("queries=%v args=%v", db.queries, db.args)
			}
			for _, fragment := range []string{"c.post_id = $1 AND c.parent_id IS NULL", "COUNT(*) FROM comment reply WHERE reply.parent_id = c.id", "ORDER BY c.created_at ASC, c.id ASC", "LIMIT $2 OFFSET $3"} {
				if !strings.Contains(db.queries[1], fragment) {
					t.Fatalf("missing SQL condition %q", fragment)
				}
			}
		})
	}
}

func TestGetPostCommentsRepositoryErrors(t *testing.T) {
	failure := errors.New("storage failure")
	for _, stage := range []string{"missing post", "existence query", "list query", "scan", "iteration"} {
		t.Run(stage, func(t *testing.T) {
			db := &commentListDB{exists: true, rows: &commentListRows{comments: []model.CommentWithRepliesCount{{}}}}
			want := failure
			switch stage {
			case "missing post":
				db.exists = false
				want = repository.ErrPostNotFound
			case "existence query":
				db.existsErr = failure
			case "list query":
				db.queryErr = failure
			case "scan":
				db.rows.scanErr = failure
			case "iteration":
				db.rows.rowsErr = failure
			}
			_, err := NewCommentRepository(db).GetByPostID(context.Background(), "post", 20, 0)
			if !errors.Is(err, want) {
				t.Fatalf("err=%v want=%v", err, want)
			}
			if (stage == "missing post" || stage == "existence query") && len(db.queries) != 1 {
				t.Fatal("listed comments despite missing post or failed lookup")
			}
			if (stage == "scan" || stage == "iteration") && !db.rows.closed {
				t.Fatal("rows not closed")
			}
		})
	}
}
