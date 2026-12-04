package implementation

import "context"

func (r *postgresNotificationRepository) MarkAllAsRead(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE public.notification
		SET is_read = true
		WHERE user_id = $1 AND is_read = false
	`, userID)
	return err
}
