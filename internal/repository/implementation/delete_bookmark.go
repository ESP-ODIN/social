package implementation

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (r *postgresBookmarkRepository) Delete(ctx context.Context, postID, userID string) error {
	err := r.db.QueryRow(ctx, `
		DELETE FROM bookmark
		WHERE post_id = $1 AND user_id = $2
		RETURNING id
	`, postID, userID).Scan(new(string))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	return err
}
