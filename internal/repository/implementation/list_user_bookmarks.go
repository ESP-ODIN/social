package implementation

import (
	"context"

	"social/internal/model"
)

func (r *postgresBookmarkRepository) ListByUserID(ctx context.Context, userID string) ([]model.Bookmark, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, post_id, user_id, created_at
		FROM bookmark
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookmarks []model.Bookmark
	for rows.Next() {
		var b model.Bookmark
		if err := rows.Scan(&b.ID, &b.PostID, &b.UserID, &b.CreatedAt); err != nil {
			return nil, err
		}
		bookmarks = append(bookmarks, b)
	}
	return bookmarks, rows.Err()
}
