package implementation

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"social/internal/model"
	"social/internal/repository"
)

func TestCommentRepositoryCreateReply(t *testing.T) {
	for _, self := range []bool{false, true} {
		t.Run(map[bool]string{false: "notify parent author", true: "self reply"}[self], func(t *testing.T) {
			parentID := "parent"
			want := model.Comment{ID: "reply", PostID: "post", AuthorID: "author", Content: "hello", ParentID: &parentID}
			tx := &commentTx{author: "post-author", parentAuthor: "parent-author", comment: want}
			if self {
				tx.parentAuthor = want.AuthorID
			}
			got, err := NewCommentRepository(commentDB{tx: tx}).Create(context.Background(), want)
			if err != nil || got != want || !tx.committed {
				t.Fatalf("got=%+v err=%v committed=%v", got, err, tx.committed)
			}
			if !strings.Contains(tx.queries[1], "id = $1 AND post_id = $2 AND parent_id IS NULL FOR KEY SHARE") || !reflect.DeepEqual(tx.args[1], []any{parentID, want.PostID}) {
				t.Fatalf("parent query=%s args=%v", tx.queries[1], tx.args[1])
			}
			if !reflect.DeepEqual(tx.args[2], []any{want.PostID, want.AuthorID, want.Content, want.ParentID}) {
				t.Fatalf("insert args=%v", tx.args[2])
			}
			if self {
				if len(tx.notificationArgs) != 0 {
					t.Fatal("self reply generated a notification")
				}
			} else {
				if len(tx.notificationArgs) != 2 || tx.notificationArgs[0] != tx.parentAuthor {
					t.Fatalf("notification=%v", tx.notificationArgs)
				}
				var payload map[string]string
				if err := json.Unmarshal([]byte(tx.notificationArgs[1].(string)), &payload); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(payload, map[string]string{"post_id": want.PostID, "comment_id": want.ID, "author_id": want.AuthorID}) {
					t.Fatalf("payload=%v", payload)
				}
			}
		})
	}
}

func TestCommentRepositoryCreateReplyRollback(t *testing.T) {
	failure := errors.New("database failure")
	for _, stage := range []string{"begin", "missing post", "post lookup", "missing parent", "parent lookup", "insert", "notification", "commit"} {
		t.Run(stage, func(t *testing.T) {
			parentID := "parent"
			comment := model.Comment{PostID: "post", AuthorID: "author", ParentID: &parentID}
			tx := &commentTx{author: "post-author", parentAuthor: "parent-author", comment: comment}
			db := commentDB{tx: tx}
			want := failure
			switch stage {
			case "begin":
				db.err = failure
			case "missing post":
				tx.selectErr = pgx.ErrNoRows
				want = repository.ErrPostNotFound
			case "post lookup":
				tx.selectErr = failure
			case "missing parent":
				tx.parentErr = pgx.ErrNoRows
				want = repository.ErrCommentNotFound
			case "parent lookup":
				tx.parentErr = failure
			case "insert":
				tx.insertErr = failure
			case "notification":
				tx.notificationErr = failure
			case "commit":
				tx.commitErr = failure
			}
			got, err := NewCommentRepository(db).Create(context.Background(), comment)
			if !errors.Is(err, want) || got != (model.Comment{}) {
				t.Fatalf("got=%+v err=%v", got, err)
			}
			if stage != "begin" && !tx.rolledBack {
				t.Fatal("transaction not rolled back")
			}
			if stage != "commit" && tx.committed {
				t.Fatal("failed transaction committed")
			}
			if (stage == "missing parent" || stage == "parent lookup") && len(tx.queries) != 2 {
				t.Fatal("write attempted after parent lookup failure")
			}
		})
	}
}
