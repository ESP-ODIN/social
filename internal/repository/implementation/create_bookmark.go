package implementation

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"social/internal/model"
	"social/internal/repository"
)

func (r *postgresBookmarkRepository) Create(ctx context.Context, bookmark model.Bookmark) (model.Bookmark, error) {
	err := r.db.QueryRow(ctx, `
		INSERT INTO bookmark (post_id, user_id)
		VALUES ($1, $2)
		RETURNING id, post_id, user_id, created_at
	`, bookmark.PostID, bookmark.UserID).Scan(
		&bookmark.ID, &bookmark.PostID, &bookmark.UserID, &bookmark.CreatedAt,
	)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return model.Bookmark{}, repository.ErrAlreadyBookmarked
	}
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return model.Bookmark{}, repository.ErrPostNotFound
	}
	return bookmark, err
}
