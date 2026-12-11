package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"social/internal/dto"
	"social/internal/model"
)

var ErrAlreadyReported = errors.New("user already reported this post")
var ErrAlreadyReportedComment = errors.New("user already reported this comment")
var ErrInvalidReason = errors.New("reason must be one of: spam, abuse, other")

type ReportService interface {
	Create(ctx context.Context, postID string, userID uuid.UUID, req dto.CreateReportRequest) (model.Report, error)
	CreateCommentReport(ctx context.Context, postID, commentID string, userID uuid.UUID, req dto.CreateReportRequest) (model.Report, error)
}
