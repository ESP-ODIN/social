package implementation

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"social/internal/repository"
)

func (r *postgresNotificationRepository) MarkAsRead(ctx context.Context, id, userID string) error {
	err := r.db.QueryRow(ctx, `
		UPDATE public.notification
		SET is_read = true
		WHERE id = $1 AND user_id = $2
		RETURNING id
	`, id, userID).Scan(new(string))
	if errors.Is(err, pgx.ErrNoRows) {
		return repository.ErrNotificationNotFound
	}
	return err
}
