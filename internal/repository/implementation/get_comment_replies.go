package implementation

import (
	"context"

	"social/internal/model"
	"social/internal/repository"
)

func (r *postgresCommentRepository) GetReplies(ctx context.Context, postID, commentID string, limit, offset int) ([]model.Comment, error) {
	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM comment WHERE post_id = $1 AND id = $2 AND parent_id IS NULL)`, postID, commentID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, repository.ErrCommentNotFound
	}
	rows, err := r.db.Query(ctx, `
		SELECT c.id, c.post_id, c.author_id, c.content, c.created_at, c.updated_at, c.parent_id
		FROM comment c
		WHERE c.post_id = $1 AND c.parent_id = $2
		ORDER BY c.created_at ASC, c.id ASC
		LIMIT $3 OFFSET $4
	`, postID, commentID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []model.Comment
	for rows.Next() {
		var c model.Comment
		if err := rows.Scan(&c.ID, &c.PostID, &c.AuthorID, &c.Content, &c.CreatedAt, &c.UpdatedAt, &c.ParentID); err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, rows.Err()
}
