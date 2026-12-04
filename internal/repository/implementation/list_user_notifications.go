package implementation

import (
	"context"

	"social/internal/model"
)

func (r *postgresNotificationRepository) ListByUserID(ctx context.Context, userID string, limit, offset int, unread bool) ([]model.Notification, int64, error) {
	var unreadCount int64
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM public.notification WHERE user_id = $1 AND is_read = false`, userID).Scan(&unreadCount); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx, `
  SELECT id, user_id, type, payload_json, is_read, created_at
  FROM public.notification
  WHERE user_id = $1 AND (NOT $2::boolean OR is_read = false)
  ORDER BY created_at DESC, id DESC
  LIMIT $3 OFFSET $4
 `, userID, unread, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var notifications []model.Notification
	for rows.Next() {
		var n model.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.Type, &n.PayloadJSON, &n.IsRead, &n.CreatedAt); err != nil {
			return nil, 0, err
		}
		notifications = append(notifications, n)
	}
	return notifications, unreadCount, rows.Err()
}
