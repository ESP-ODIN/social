package implementation

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"social/internal/dto"
	"social/internal/model"
	"social/internal/repository"
	"social/internal/service"
)

type fakeCommentReportRepo struct {
	fakeReportRepo
	commentErr error
}

func (r *fakeCommentReportRepo) CreateCommentReport(_ context.Context, _ string, rep model.Report) (model.Report, error) {
	if r.commentErr != nil {
		return model.Report{}, r.commentErr
	}
	rep.ID = uuid.NewString()
	rep.Status = "pending"
	return rep, nil
}

func TestCommentReport_Success(t *testing.T) {
	svc := NewReportService(&fakeCommentReportRepo{})
	report, err := svc.CreateCommentReport(context.Background(), uuid.NewString(), uuid.NewString(), uuid.New(), dto.CreateReportRequest{Reason: "spam"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if report.ID == "" {
		t.Fatal("expected report ID")
	}
	if report.CommentID == nil {
		t.Fatal("expected comment_id")
	}
}

func TestCommentReport_WithDetails(t *testing.T) {
	svc := NewReportService(&fakeCommentReportRepo{})
	details := "offensive comment"
	report, err := svc.CreateCommentReport(context.Background(), uuid.NewString(), uuid.NewString(), uuid.New(), dto.CreateReportRequest{Reason: "abuse", Details: &details})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if report.Details == nil || *report.Details != details {
		t.Fatalf("details = %v, want %q", report.Details, details)
	}
}

func TestCommentReport_InvalidPostID(t *testing.T) {
	svc := NewReportService(&fakeCommentReportRepo{})
	_, err := svc.CreateCommentReport(context.Background(), "bad", uuid.NewString(), uuid.New(), dto.CreateReportRequest{Reason: "spam"})
	if !errors.Is(err, service.ErrInvalidPostID) {
		t.Fatalf("err = %v, want ErrInvalidPostID", err)
	}
}

func TestCommentReport_NilPostID(t *testing.T) {
	svc := NewReportService(&fakeCommentReportRepo{})
	_, err := svc.CreateCommentReport(context.Background(), uuid.Nil.String(), uuid.NewString(), uuid.New(), dto.CreateReportRequest{Reason: "spam"})
	if !errors.Is(err, service.ErrInvalidPostID) {
		t.Fatalf("err = %v, want ErrInvalidPostID", err)
	}
}

func TestCommentReport_InvalidCommentID(t *testing.T) {
	svc := NewReportService(&fakeCommentReportRepo{})
	_, err := svc.CreateCommentReport(context.Background(), uuid.NewString(), "bad", uuid.New(), dto.CreateReportRequest{Reason: "spam"})
	if !errors.Is(err, service.ErrInvalidCommentID) {
		t.Fatalf("err = %v, want ErrInvalidCommentID", err)
	}
}

func TestCommentReport_NilCommentID(t *testing.T) {
	svc := NewReportService(&fakeCommentReportRepo{})
	_, err := svc.CreateCommentReport(context.Background(), uuid.NewString(), uuid.Nil.String(), uuid.New(), dto.CreateReportRequest{Reason: "spam"})
	if !errors.Is(err, service.ErrInvalidCommentID) {
		t.Fatalf("err = %v, want ErrInvalidCommentID", err)
	}
}

func TestCommentReport_NilUserID(t *testing.T) {
	svc := NewReportService(&fakeCommentReportRepo{})
	_, err := svc.CreateCommentReport(context.Background(), uuid.NewString(), uuid.NewString(), uuid.Nil, dto.CreateReportRequest{Reason: "spam"})
	if !errors.Is(err, service.ErrPostUnauthorized) {
		t.Fatalf("err = %v, want ErrPostUnauthorized", err)
	}
}

func TestCommentReport_InvalidReason(t *testing.T) {
	svc := NewReportService(&fakeCommentReportRepo{})
	_, err := svc.CreateCommentReport(context.Background(), uuid.NewString(), uuid.NewString(), uuid.New(), dto.CreateReportRequest{Reason: "invalid"})
	if !errors.Is(err, service.ErrInvalidReason) {
		t.Fatalf("err = %v, want ErrInvalidReason", err)
	}
}

func TestCommentReport_AlreadyReported(t *testing.T) {
	svc := NewReportService(&fakeCommentReportRepo{commentErr: repository.ErrAlreadyReportedComment})
	_, err := svc.CreateCommentReport(context.Background(), uuid.NewString(), uuid.NewString(), uuid.New(), dto.CreateReportRequest{Reason: "spam"})
	if !errors.Is(err, service.ErrAlreadyReportedComment) {
		t.Fatalf("err = %v, want ErrAlreadyReportedComment", err)
	}
}

func TestCommentReport_CommentNotFound(t *testing.T) {
	svc := NewReportService(&fakeCommentReportRepo{commentErr: repository.ErrCommentNotBelongToPost})
	_, err := svc.CreateCommentReport(context.Background(), uuid.NewString(), uuid.NewString(), uuid.New(), dto.CreateReportRequest{Reason: "other"})
	if !errors.Is(err, service.ErrCommentNotFound) {
		t.Fatalf("err = %v, want ErrCommentNotFound", err)
	}
}

func TestCommentReport_RepoError(t *testing.T) {
	svc := NewReportService(&fakeCommentReportRepo{commentErr: errors.New("connection lost")})
	_, err := svc.CreateCommentReport(context.Background(), uuid.NewString(), uuid.NewString(), uuid.New(), dto.CreateReportRequest{Reason: "spam"})
	if err == nil || err.Error() != "connection lost" {
		t.Fatalf("err = %v, want connection lost", err)
	}
}
