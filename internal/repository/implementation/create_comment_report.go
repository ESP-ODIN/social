package implementation

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"social/internal/model"
	"social/internal/repository"
)

func (r *postgresReportRepository) CreateCommentReport(ctx context.Context, postID string, report model.Report) (model.Report, error) {
	err := r.db.QueryRow(ctx, `
		INSERT INTO report (reporter_id, comment_id, reason, details)
		SELECT $1, $2, $3, $4
		WHERE EXISTS (SELECT 1 FROM comment WHERE id = $2 AND post_id = $5)
		RETURNING id, reporter_id, comment_id, reason, details, status, created_at
	`, report.ReporterID, report.CommentID, report.Reason, report.Details, postID).Scan(
		&report.ID, &report.ReporterID, &report.CommentID,
		&report.Reason, &report.Details, &report.Status, &report.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Report{}, repository.ErrCommentNotBelongToPost
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return model.Report{}, repository.ErrAlreadyReportedComment
	}
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return model.Report{}, repository.ErrCommentNotBelongToPost
	}
	return report, err
}
