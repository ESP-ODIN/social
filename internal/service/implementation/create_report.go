package implementation

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"social/internal/dto"
	"social/internal/model"
	"social/internal/repository"
	"social/internal/service"
)

var validReasons = map[string]bool{"spam": true, "abuse": true, "other": true}

func (s *reportService) Create(ctx context.Context, postID string, userID uuid.UUID, req dto.CreateReportRequest) (model.Report, error) {
	parsedPostID, err := uuid.Parse(postID)
	if err != nil || parsedPostID == uuid.Nil {
		return model.Report{}, service.ErrInvalidPostID
	}
	if userID == uuid.Nil {
		return model.Report{}, service.ErrPostUnauthorized
	}
	if !validReasons[req.Reason] {
		return model.Report{}, service.ErrInvalidReason
	}
	pid := parsedPostID.String()
	report, err := s.repo.Create(ctx, model.Report{
		ReporterID: userID.String(),
		PostID:     &pid,
		Reason:     req.Reason,
		Details:    req.Details,
	})
	if errors.Is(err, repository.ErrAlreadyReported) {
		return model.Report{}, service.ErrAlreadyReported
	}
	if errors.Is(err, repository.ErrPostNotFound) {
		return model.Report{}, service.ErrPostNotFound
	}
	return report, err
}
