package repository

import (
	"context"
	"errors"

	"social/internal/model"
)

var ErrAlreadyReported = errors.New("user already reported this post")
var ErrAlreadyReportedComment = errors.New("user already reported this comment")
var ErrCommentNotBelongToPost = errors.New("comment does not belong to this post")

type ReportRepository interface {
	Create(context.Context, model.Report) (model.Report, error)
	CreateCommentReport(ctx context.Context, postID string, report model.Report) (model.Report, error)
}
