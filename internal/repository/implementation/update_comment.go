package implementation

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"social/internal/model"
	"social/internal/repository"
)

func (r *postgresCommentRepository) Update(ctx context.Context, comment model.Comment) (model.Comment, error) {
	err := r.db.QueryRow(ctx, `
		UPDATE comment
		SET content = $4, updated_at = now()
		WHERE id = $1 AND post_id = $2 AND author_id = $3
		RETURNING id, post_id, author_id, content, created_at, updated_at, parent_id
	`, comment.ID, comment.PostID, comment.AuthorID, comment.Content).Scan(
		&comment.ID, &comment.PostID, &comment.AuthorID, &comment.Content,
		&comment.CreatedAt, &comment.UpdatedAt, &comment.ParentID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		// Only diagnose a failed update; the database enforces ownership atomically.
		var exists bool
		if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM comment WHERE id = $1 AND post_id = $2)`, comment.ID, comment.PostID).Scan(&exists); err != nil {
			return model.Comment{}, err
		}
		if !exists {
			return model.Comment{}, repository.ErrCommentNotFound
		}
		return model.Comment{}, repository.ErrCommentForbidden
	}
	if err != nil {
		return model.Comment{}, err
	}
	return comment, nil
}
