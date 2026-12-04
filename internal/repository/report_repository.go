package repository

import (
	"context"
	"errors"

	"social/internal/model"
)

var ErrAlreadyReported = errors.New("user already reported this post")

type ReportRepository interface {
	Create(context.Context, model.Report) (model.Report, error)
}
