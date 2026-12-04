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

type replyListRows struct {
	pgx.Rows
	comments         []model.Comment
	index            int
	scanErr, rowsErr error
	closed           bool
}

func (r *replyListRows) Next() bool {
	if r.index >= len(r.comments) {
		return false
	}
	r.index++
	return true
}

func (r *replyListRows) Scan(dest ...any) error {
	c := r.comments[r.index-1]
	return (commentRow{values: []any{c.ID, c.PostID, c.AuthorID, c.Content, c.CreatedAt, c.UpdatedAt, c.ParentID}, err: r.scanErr}).Scan(dest...)
}

func (r *replyListRows) Close()     { r.closed = true }
func (r *replyListRows) Err() error { return r.rowsErr }

type replyListDB struct {
	commentDB
	exists              bool
	existsErr, queryErr error
	rows                *replyListRows
	queries             []string
	args                [][]any
}

func (db *replyListDB) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	db.queries = append(db.queries, query)
	db.args = append(db.args, args)
	return commentRow{values: []any{db.exists}, err: db.existsErr}
}

func (db *replyListDB) Query(_ context.Context, query string, args ...any) (pgx.Rows, error) {
	db.queries = append(db.queries, query)
	db.args = append(db.args, args)
	return db.rows, db.queryErr
}

func TestGetCommentRepliesRepository(t *testing.T) {
	for _, empty := range []bool{false, true} {
		t.Run(map[bool]string{false: "replies", true: "empty page"}[empty], func(t *testing.T) {
			parentID := "parent"
			want := []model.Comment{
				{ID: "first", PostID: "post", AuthorID: "author", Content: "one", CreatedAt: time.Now(), ParentID: &parentID},
				{ID: "second", PostID: "post", AuthorID: "author", Content: "two", CreatedAt: time.Now(), ParentID: &parentID},
			}
			if empty {
				want = nil
			}
			db := &replyListDB{exists: true, rows: &replyListRows{comments: want}}
			got, err := NewCommentRepository(db).GetReplies(context.Background(), "post", "parent", 2, 4)
			if err != nil || !reflect.DeepEqual(got, want) || !db.rows.closed {
				t.Fatalf("got=%+v err=%v closed=%v", got, err, db.rows.closed)
			}
			if len(db.queries) != 2 || !reflect.DeepEqual(db.args, [][]any{{"post", "parent"}, {"post", "parent", 2, 4}}) {
				t.Fatalf("queries=%v args=%v", db.queries, db.args)
			}
			for _, fragment := range []string{"c.post_id = $1 AND c.parent_id = $2", "ORDER BY c.created_at ASC, c.id ASC", "LIMIT $3 OFFSET $4"} {
				if !strings.Contains(db.queries[1], fragment) {
					t.Fatalf("missing SQL condition %q", fragment)
				}
			}
			if !strings.Contains(db.queries[0], "FROM comment WHERE post_id = $1 AND id = $2 AND parent_id IS NULL") {
				t.Fatalf("parent must be a top-level comment on this post: %s", db.queries[0])
			}
		})
	}
}

func TestGetCommentRepliesRepositoryErrors(t *testing.T) {
	failure := errors.New("storage failure")
	for _, stage := range []string{"missing parent", "existence query", "list query", "scan", "iteration"} {
		t.Run(stage, func(t *testing.T) {
			db := &replyListDB{exists: true, rows: &replyListRows{comments: []model.Comment{{}}}}
			want := failure
			switch stage {
			case "missing parent":
				db.exists = false
				want = repository.ErrCommentNotFound
			case "existence query":
				db.existsErr = failure
			case "list query":
				db.queryErr = failure
			case "scan":
				db.rows.scanErr = failure
			case "iteration":
				db.rows.rowsErr = failure
			}
			_, err := NewCommentRepository(db).GetReplies(context.Background(), "post", "parent", 20, 0)
			if !errors.Is(err, want) {
				t.Fatalf("err=%v want=%v", err, want)
			}
			if (stage == "missing parent" || stage == "existence query") && len(db.queries) != 1 {
				t.Fatal("listed comments despite missing parent or failed lookup")
			}
			if (stage == "scan" || stage == "iteration") && !db.rows.closed {
				t.Fatal("rows not closed")
			}
		})
	}
}
