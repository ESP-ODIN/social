package implementation

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"social/internal/model"
	"social/internal/repository"
)

func (r *postgresCommentRepository) Create(ctx context.Context, comment model.Comment) (model.Comment, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return model.Comment{}, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	var postAuthor string
	// Keep the post alive until both writes have committed.
	err = tx.QueryRow(ctx, `SELECT author_id FROM public.post WHERE id = $1 FOR KEY SHARE`, comment.PostID).Scan(&postAuthor)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Comment{}, repository.ErrPostNotFound
	}
	if err != nil {
		return model.Comment{}, err
	}

	if comment.ParentID != nil {
		// Only a main comment from this post can receive replies; keep it alive until commit.
		err = tx.QueryRow(ctx, `SELECT author_id FROM public.comment WHERE id = $1 AND post_id = $2 AND parent_id IS NULL FOR KEY SHARE`, *comment.ParentID, comment.PostID).Scan(&postAuthor)
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Comment{}, repository.ErrCommentNotFound
		}
		if err != nil {
			return model.Comment{}, err
		}
	}

	err = tx.QueryRow(ctx, `
		INSERT INTO public.comment (post_id, author_id, content, parent_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id, post_id, author_id, content, created_at, updated_at, parent_id
	`, comment.PostID, comment.AuthorID, comment.Content, comment.ParentID).Scan(
		&comment.ID, &comment.PostID, &comment.AuthorID, &comment.Content,
		&comment.CreatedAt, &comment.UpdatedAt, &comment.ParentID,
	)
	if err != nil {
		return model.Comment{}, err
	}

	if postAuthor != comment.AuthorID {
		payload, err := json.Marshal(struct {
			PostID    string `json:"post_id"`
			CommentID string `json:"comment_id"`
			AuthorID  string `json:"author_id"`
		}{comment.PostID, comment.ID, comment.AuthorID})
		if err != nil {
			return model.Comment{}, err
		}
		_, err = tx.Exec(ctx, `INSERT INTO public.notification (user_id, type, payload_json) VALUES ($1, 'comment', $2)`, postAuthor, string(payload))
		if err != nil {
			return model.Comment{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return model.Comment{}, err
	}
	return comment, nil
}
