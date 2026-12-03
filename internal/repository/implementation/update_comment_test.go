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

type updateCommentDB struct {
	commentDB
	rows    []commentRow
	queries []string
	args    [][]any
}

func (db *updateCommentDB) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	db.queries = append(db.queries, query)
	db.args = append(db.args, args)
	return db.rows[len(db.queries)-1]
}

func TestUpdateCommentRepository(t *testing.T) {
	parent := "parent"
	for _, parentID := range []*string{nil, &parent} {
		want := model.Comment{ID: "comment", PostID: "post", AuthorID: "author", Content: "new", CreatedAt: time.Now().Add(-time.Hour), UpdatedAt: time.Now(), ParentID: parentID}
		db := &updateCommentDB{rows: []commentRow{{values: []any{want.ID, want.PostID, want.AuthorID, want.Content, want.CreatedAt, want.UpdatedAt, want.ParentID}}}}
		got, err := NewCommentRepository(db).Update(context.Background(), want)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("got=%+v err=%v", got, err)
		}
		if len(db.queries) != 1 || !reflect.DeepEqual(db.args[0], []any{want.ID, want.PostID, want.AuthorID, want.Content}) {
			t.Fatalf("args=%v", db.args)
		}
		for _, part := range []string{"SET content = $4, updated_at = now()", "WHERE id = $1 AND post_id = $2 AND author_id = $3", "RETURNING id, post_id, author_id, content, created_at, updated_at, parent_id"} {
			if !strings.Contains(db.queries[0], part) {
				t.Fatalf("missing SQL condition %s", part)
			}
		}
	}
}

func TestUpdateCommentRepositoryErrors(t *testing.T) {
	failure := errors.New("storage failure")
	for _, tc := range []struct {
		name string
		rows []commentRow
		want error
	}{
		{"not found or wrong post", []commentRow{{err: pgx.ErrNoRows}, {values: []any{false}}}, repository.ErrCommentNotFound},
		{"other author", []commentRow{{err: pgx.ErrNoRows}, {values: []any{true}}}, repository.ErrCommentForbidden},
		{"update failure", []commentRow{{err: failure}}, failure},
		{"lookup failure", []commentRow{{err: pgx.ErrNoRows}, {err: failure}}, failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := &updateCommentDB{rows: tc.rows}
			got, err := NewCommentRepository(db).Update(context.Background(), model.Comment{ID: "comment", PostID: "post", AuthorID: "author", Content: "new"})
			if !errors.Is(err, tc.want) || got != (model.Comment{}) {
				t.Fatalf("got=%+v err=%v", got, err)
			}
			if len(db.queries) != len(tc.rows) {
				t.Fatalf("queries=%v", db.queries)
			}
			if len(db.queries) == 2 && (!strings.Contains(db.queries[1], "id = $1 AND post_id = $2") || !reflect.DeepEqual(db.args[1], []any{"comment", "post"})) {
				t.Fatalf("incorrect lookup: %v %v", db.queries, db.args)
			}
		})
	}
}
