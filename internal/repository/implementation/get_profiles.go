package implementation

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"social/internal/model"
	"social/internal/repository"
)

func (r *postgresProfileRepository) GetByUserID(ctx context.Context, userID string) (model.Profile, error) {
	var profile model.Profile
	err := r.db.QueryRow(ctx, `
		SELECT user_id, username, display_name, bio, avatar_url, github_url, created_at, updated_at
		FROM profile
		WHERE user_id = $1
	`, userID).Scan(&profile.UserID, &profile.Username, &profile.DisplayName, &profile.Bio, &profile.AvatarURL, &profile.GithubURL, &profile.CreatedAt, &profile.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Profile{}, repository.ErrProfileNotFound
	}
	return profile, err
}

func (r *postgresProfileRepository) GetByUsername(ctx context.Context, username string) (model.Profile, error) {
	var profile model.Profile
	err := r.db.QueryRow(ctx, `
		SELECT user_id, username, display_name, bio, avatar_url, github_url, created_at, updated_at
		FROM profile
		WHERE username = $1
	`, username).Scan(&profile.UserID, &profile.Username, &profile.DisplayName, &profile.Bio, &profile.AvatarURL, &profile.GithubURL, &profile.CreatedAt, &profile.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Profile{}, repository.ErrProfileNotFound
	}
	return profile, err
}
