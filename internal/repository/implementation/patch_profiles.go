package implementation

import (
	"context"
	"errors"
	"social/internal/model"
	"social/internal/repository"

	"github.com/jackc/pgx/v5"
)

func (r *postgresProfileRepository) UpdateProfile(ctx context.Context, userID string, req model.UpdateProfile) (model.Profile, error) {
	var profile model.Profile
	err := r.db.QueryRow(ctx, `
		UPDATE profile
		SET display_name = COALESCE($2, display_name),
		    bio = COALESCE($3, bio),
		    avatar_url = COALESCE($4, avatar_url),
		    github_url = COALESCE($5, github_url),
		    updated_at = NOW()
		WHERE user_id = $1
		RETURNING user_id, username, display_name, bio, avatar_url, github_url, created_at, updated_at
	`, userID, req.DisplayName, req.Bio, req.AvatarURL, req.GithubURL).Scan(&profile.UserID, &profile.Username, &profile.DisplayName, &profile.Bio, &profile.AvatarURL, &profile.GithubURL, &profile.CreatedAt, &profile.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Profile{}, repository.ErrProfileNotFound
	}
	return profile, err
}
