package implementation

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"social/internal/repository"
)

type deleteCommentDB struct {
	commentDB
	rows    []commentRow
	queries []string
	args    [][]any
}

func (db *deleteCommentDB) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	db.queries = append(db.queries, query)
	db.args = append(db.args, args)
	return db.rows[len(db.queries)-1]
}

func TestDeleteCommentRepository(t *testing.T) {
	db := &deleteCommentDB{rows: []commentRow{{values: []any{"comment"}}}}
	err := NewCommentRepository(db).Delete(context.Background(), "post", "comment", "user")
	if err != nil {
		t.Fatal(err)
	}
	if len(db.queries) != 1 || !reflect.DeepEqual(db.args[0], []any{"comment", "post", "user"}) {
		t.Fatalf("queries=%v args=%v", db.queries, db.args)
	}
	for _, part := range []string{"DELETE FROM comment c", "USING post p", "c.id = $1 AND c.post_id = $2 AND p.id = c.post_id", "(c.author_id = $3 OR p.author_id = $3)", "RETURNING c.id"} {
		if !strings.Contains(db.queries[0], part) {
			t.Fatalf("missing SQL condition %s", part)
		}
	}
}

func TestDeleteCommentRepositoryErrors(t *testing.T) {
	failure := errors.New("storage failure")
	for _, tc := range []struct {
		name string
		rows []commentRow
		want error
	}{
		{"missing comment or wrong post", []commentRow{{err: pgx.ErrNoRows}, {values: []any{false}}}, repository.ErrCommentNotFound},
		{"unauthorized user", []commentRow{{err: pgx.ErrNoRows}, {values: []any{true}}}, repository.ErrDeleteCommentForbidden},
		{"delete failure", []commentRow{{err: failure}}, failure},
		{"lookup failure", []commentRow{{err: pgx.ErrNoRows}, {err: failure}}, failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := &deleteCommentDB{rows: tc.rows}
			err := NewCommentRepository(db).Delete(context.Background(), "post", "comment", "user")
			if !errors.Is(err, tc.want) {
				t.Fatalf("err=%v want=%v", err, tc.want)
			}
			if len(db.queries) != len(tc.rows) {
				t.Fatalf("queries=%v", db.queries)
			}
			if len(db.queries) == 2 && (!strings.Contains(db.queries[1], "id = $1 AND post_id = $2") || !reflect.DeepEqual(db.args[1], []any{"comment", "post"})) {
				t.Fatalf("lookup=%v args=%v", db.queries, db.args)
			}
		})
	}
}
