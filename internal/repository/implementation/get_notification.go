package implementation

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"social/internal/model"
	"social/internal/repository"
)

func (r *postgresNotificationRepository) GetByID(ctx context.Context, id, userID string) (model.Notification, error) {
	var n model.Notification
	err := r.db.QueryRow(ctx, `
  SELECT id, user_id, type, payload_json, is_read, created_at
  FROM public.notification
  WHERE id = $1 AND user_id = $2
 `, id, userID).Scan(&n.ID, &n.UserID, &n.Type, &n.PayloadJSON, &n.IsRead, &n.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Notification{}, repository.ErrNotificationNotFound
	}
	return n, err
}
