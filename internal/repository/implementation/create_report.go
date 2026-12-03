package implementation

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"social/internal/model"
	"social/internal/repository"
)

func (r *postgresReportRepository) Create(ctx context.Context, report model.Report) (model.Report, error) {
	err := r.db.QueryRow(ctx, `
		INSERT INTO report (reporter_id, post_id, reason, details)
		VALUES ($1, $2, $3, $4)
		RETURNING id, reporter_id, post_id, reason, details, status, created_at
	`, report.ReporterID, report.PostID, report.Reason, report.Details).Scan(
		&report.ID, &report.ReporterID, &report.PostID, &report.Reason, &report.Details, &report.Status, &report.CreatedAt,
	)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return model.Report{}, repository.ErrAlreadyReported
	}
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return model.Report{}, repository.ErrPostNotFound
	}
	return report, err
}
