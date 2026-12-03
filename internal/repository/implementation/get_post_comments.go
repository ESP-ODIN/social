package implementation

import (
	"context"

	"social/internal/model"
	"social/internal/repository"
)

func (r *postgresCommentRepository) GetByPostID(ctx context.Context, postID string, limit, offset int) ([]model.CommentWithRepliesCount, error) {
	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM post WHERE id = $1)`, postID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, repository.ErrPostNotFound
	}
	rows, err := r.db.Query(ctx, `
		SELECT c.id, c.post_id, c.author_id, c.content, c.created_at, c.updated_at, c.parent_id,
		       (SELECT COUNT(*) FROM comment reply WHERE reply.parent_id = c.id) AS replies_count
		FROM comment c
		WHERE c.post_id = $1 AND c.parent_id IS NULL
		ORDER BY c.created_at ASC, c.id ASC
		LIMIT $2 OFFSET $3
	`, postID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []model.CommentWithRepliesCount
	for rows.Next() {
		var c model.CommentWithRepliesCount
		if err := rows.Scan(&c.ID, &c.PostID, &c.AuthorID, &c.Content, &c.CreatedAt, &c.UpdatedAt, &c.ParentID, &c.RepliesCount); err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, rows.Err()
}
