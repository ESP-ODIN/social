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

func (s *reportService) CreateCommentReport(ctx context.Context, postID, commentID string, userID uuid.UUID, req dto.CreateReportRequest) (model.Report, error) {
	parsedPostID, err := uuid.Parse(postID)
	if err != nil || parsedPostID == uuid.Nil {
		return model.Report{}, service.ErrInvalidPostID
	}
	parsedCommentID, err := uuid.Parse(commentID)
	if err != nil || parsedCommentID == uuid.Nil {
		return model.Report{}, service.ErrInvalidCommentID
	}
	if userID == uuid.Nil {
		return model.Report{}, service.ErrPostUnauthorized
	}
	if !validReasons[req.Reason] {
		return model.Report{}, service.ErrInvalidReason
	}
	cid := parsedCommentID.String()
	report, err := s.repo.CreateCommentReport(ctx, parsedPostID.String(), model.Report{
		ReporterID: userID.String(),
		CommentID:  &cid,
		Reason:     req.Reason,
		Details:    req.Details,
	})
	if errors.Is(err, repository.ErrAlreadyReportedComment) {
		return model.Report{}, service.ErrAlreadyReportedComment
	}
	if errors.Is(err, repository.ErrCommentNotBelongToPost) {
		return model.Report{}, service.ErrCommentNotFound
	}
	return report, err
}
