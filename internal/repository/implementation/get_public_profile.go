package implementation

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"social/internal/model"
	"social/internal/repository"
)

func (r *postgresProfileRepository) GetPublicByUserID(ctx context.Context, userID, viewerID string) (model.PublicProfile, error) {
	var viewer *string
	if viewerID != "" {
		viewer = &viewerID
	}
	var p model.PublicProfile
	var isFollowing bool
	err := r.db.QueryRow(ctx, `
                SELECT p.user_id, p.username, p.display_name, p.bio, p.avatar_url, p.github_url, p.created_at, p.updated_at,
                       (SELECT count(*) FROM follow WHERE followed_id = p.user_id),
                       (SELECT count(*) FROM follow WHERE follower_id = p.user_id),
                       EXISTS (SELECT 1 FROM follow WHERE follower_id = $2 AND followed_id = p.user_id)
                FROM profile p
                WHERE p.user_id = $1
        `, userID, viewer).Scan(&p.UserID, &p.Username, &p.DisplayName, &p.Bio, &p.AvatarURL, &p.GithubURL, &p.CreatedAt, &p.UpdatedAt,
		&p.FollowersCount, &p.FollowingCount, &isFollowing)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.PublicProfile{}, repository.ErrProfileNotFound
	}
	if viewer != nil {
		p.IsFollowing = &isFollowing
	}
	return p, err
}
