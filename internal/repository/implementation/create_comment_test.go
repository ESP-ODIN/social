package implementation

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"social/internal/model"
	"social/internal/repository"
)

type commentRow struct {
	values []any
	err    error
}

func (r commentRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	for i, v := range r.values {
		reflect.ValueOf(dest[i]).Elem().Set(reflect.ValueOf(v))
	}
	return nil
}

type commentTx struct {
	pgx.Tx
	author                                           string
	comment                                          model.Comment
	selectErr, insertErr, notificationErr, commitErr error
	queries                                          []string
	args                                             [][]any
	notificationArgs                                 []any
	parentAuthor                                     string
	parentErr                                        error
	committed, rolledBack                            bool
}

func (tx *commentTx) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	tx.queries = append(tx.queries, query)
	tx.args = append(tx.args, args)
	if len(tx.queries) == 1 {
		return commentRow{values: []any{tx.author}, err: tx.selectErr}
	}
	if strings.Contains(query, "SELECT author_id FROM public.comment") {
		return commentRow{values: []any{tx.parentAuthor}, err: tx.parentErr}
	}
	c := tx.comment
	return commentRow{values: []any{c.ID, c.PostID, c.AuthorID, c.Content, c.CreatedAt, c.UpdatedAt, c.ParentID}, err: tx.insertErr}
}
func (tx *commentTx) Exec(_ context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	tx.queries = append(tx.queries, query)
	tx.notificationArgs = args
	return pgconn.NewCommandTag("INSERT 0 1"), tx.notificationErr
}
func (tx *commentTx) Commit(context.Context) error   { tx.committed = true; return tx.commitErr }
func (tx *commentTx) Rollback(context.Context) error { tx.rolledBack = true; return nil }

type commentDB struct {
	tx  *commentTx
	err error
}

func (db commentDB) Begin(context.Context) (pgx.Tx, error) { return db.tx, db.err }

func TestCommentRepositoryCreate(t *testing.T) {
	for _, self := range []bool{false, true} {
		t.Run(map[bool]string{false: "notify post author", true: "self comment"}[self], func(t *testing.T) {
			want := model.Comment{ID: "comment", PostID: "post", AuthorID: "author", Content: "hello", CreatedAt: time.Now(), UpdatedAt: time.Now()}
			tx := &commentTx{author: "post-author", comment: want}
			if self {
				tx.author = want.AuthorID
			}
			got, err := NewCommentRepository(commentDB{tx: tx}).Create(context.Background(), want)
			if err != nil || got != want || !tx.committed {
				t.Fatalf("got=%+v err=%v committed=%v", got, err, tx.committed)
			}
			if !strings.Contains(tx.queries[0], "FOR KEY SHARE") || !strings.Contains(tx.queries[1], "$3, $4") {
				t.Fatalf("queries=%v", tx.queries)
			}
			if !reflect.DeepEqual(tx.args[1], []any{want.PostID, want.AuthorID, want.Content, want.ParentID}) {
				t.Fatalf("args=%v", tx.args)
			}
			if self {
				if len(tx.notificationArgs) != 0 {
					t.Fatal("self-comment generated a notification")
				}
			} else {
				if len(tx.notificationArgs) != 2 || tx.notificationArgs[0] != tx.author || !strings.Contains(tx.queries[2], "'comment'") {
					t.Fatalf("notification=%v", tx.notificationArgs)
				}
				payload, ok := tx.notificationArgs[1].(string)
				if !ok {
					t.Fatal("payload must be text")
				}
				var data map[string]string
				if err := json.Unmarshal([]byte(payload), &data); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(data, map[string]string{"post_id": want.PostID, "comment_id": want.ID, "author_id": want.AuthorID}) {
					t.Fatalf("payload=%v", data)
				}
			}
		})
	}
}

func TestCommentRepositoryRollback(t *testing.T) {
	failure := errors.New("database failure")
	for _, stage := range []string{"begin", "missing post", "lookup", "comment", "notification", "commit"} {
		t.Run(stage, func(t *testing.T) {
			tx := &commentTx{author: "owner", comment: model.Comment{AuthorID: "author"}}
			db := commentDB{tx: tx}
			want := failure
			switch stage {
			case "begin":
				db.err = failure
			case "missing post":
				tx.selectErr = pgx.ErrNoRows
				want = repository.ErrPostNotFound
			case "lookup":
				tx.selectErr = failure
			case "comment":
				tx.insertErr = failure
			case "notification":
				tx.notificationErr = failure
			case "commit":
				tx.commitErr = failure
			}
			got, err := NewCommentRepository(db).Create(context.Background(), model.Comment{AuthorID: "author"})
			if !errors.Is(err, want) || got != (model.Comment{}) {
				t.Fatalf("got=%+v err=%v", got, err)
			}
			if stage != "begin" && !tx.rolledBack {
				t.Fatal("transaction not rolled back")
			}
			if stage != "commit" && tx.committed {
				t.Fatal("failed transaction committed")
			}
			if (stage == "missing post" || stage == "lookup") && len(tx.queries) != 1 {
				t.Fatal("write attempted after lookup failure")
			}
			if stage == "comment" && len(tx.notificationArgs) != 0 {
				t.Fatal("notification attempted after comment failure")
			}
		})
	}
}
