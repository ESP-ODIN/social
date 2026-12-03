package implementation

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"social/internal/repository"
)

func (r *postgresCommentRepository) Delete(ctx context.Context, postID, commentID, userID string) error {
	var deletedID string
	// The existing parent_id foreign key cascades deletion to replies.
	err := r.db.QueryRow(ctx, `
		DELETE FROM comment c
		USING post p
		WHERE c.id = $1 AND c.post_id = $2 AND p.id = c.post_id
		  AND (c.author_id = $3 OR p.author_id = $3)
		RETURNING c.id
	`, commentID, postID, userID).Scan(&deletedID)
	if errors.Is(err, pgx.ErrNoRows) {
		// Only diagnose a failed deletion; the database enforces permissions atomically.
		var exists bool
		if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM comment WHERE id = $1 AND post_id = $2)`, commentID, postID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return repository.ErrCommentNotFound
		}
		return repository.ErrDeleteCommentForbidden
	}
	return err
}
