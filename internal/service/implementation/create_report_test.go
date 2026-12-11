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

type fakeReportRepo struct {
	err error
}

func (r *fakeReportRepo) Create(_ context.Context, rep model.Report) (model.Report, error) {
	if r.err != nil {
		return model.Report{}, r.err
	}
	rep.ID = uuid.NewString()
	rep.Status = "pending"
	return rep, nil
}

func (r *fakeReportRepo) CreateCommentReport(_ context.Context, _ string, rep model.Report) (model.Report, error) {
	if r.err != nil {
		return model.Report{}, r.err
	}
	rep.ID = uuid.NewString()
	rep.Status = "pending"
	return rep, nil
}

func TestReportService_Create_Success(t *testing.T) {
	svc := NewReportService(&fakeReportRepo{})
	report, err := svc.Create(context.Background(), uuid.NewString(), uuid.New(), dto.CreateReportRequest{Reason: "spam"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if report.ID == "" {
		t.Fatal("expected report ID")
	}
	if report.Reason != "spam" {
		t.Fatalf("reason = %s, want spam", report.Reason)
	}
}

func TestReportService_Create_WithDetails(t *testing.T) {
	svc := NewReportService(&fakeReportRepo{})
	details := "this is spam"
	report, err := svc.Create(context.Background(), uuid.NewString(), uuid.New(), dto.CreateReportRequest{Reason: "abuse", Details: &details})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if report.Details == nil || *report.Details != details {
		t.Fatalf("details = %v, want %q", report.Details, details)
	}
}

func TestReportService_Create_InvalidPostID(t *testing.T) {
	svc := NewReportService(&fakeReportRepo{})
	_, err := svc.Create(context.Background(), "bad", uuid.New(), dto.CreateReportRequest{Reason: "spam"})
	if !errors.Is(err, service.ErrInvalidPostID) {
		t.Fatalf("err = %v, want ErrInvalidPostID", err)
	}
}

func TestReportService_Create_NilPostID(t *testing.T) {
	svc := NewReportService(&fakeReportRepo{})
	_, err := svc.Create(context.Background(), uuid.Nil.String(), uuid.New(), dto.CreateReportRequest{Reason: "spam"})
	if !errors.Is(err, service.ErrInvalidPostID) {
		t.Fatalf("err = %v, want ErrInvalidPostID", err)
	}
}

func TestReportService_Create_NilUserID(t *testing.T) {
	svc := NewReportService(&fakeReportRepo{})
	_, err := svc.Create(context.Background(), uuid.NewString(), uuid.Nil, dto.CreateReportRequest{Reason: "spam"})
	if !errors.Is(err, service.ErrPostUnauthorized) {
		t.Fatalf("err = %v, want ErrPostUnauthorized", err)
	}
}

func TestReportService_Create_InvalidReason(t *testing.T) {
	svc := NewReportService(&fakeReportRepo{})
	_, err := svc.Create(context.Background(), uuid.NewString(), uuid.New(), dto.CreateReportRequest{Reason: "invalid"})
	if !errors.Is(err, service.ErrInvalidReason) {
		t.Fatalf("err = %v, want ErrInvalidReason", err)
	}
}

func TestReportService_Create_EmptyReason(t *testing.T) {
	svc := NewReportService(&fakeReportRepo{})
	_, err := svc.Create(context.Background(), uuid.NewString(), uuid.New(), dto.CreateReportRequest{Reason: ""})
	if !errors.Is(err, service.ErrInvalidReason) {
		t.Fatalf("err = %v, want ErrInvalidReason", err)
	}
}

func TestReportService_Create_AlreadyReported(t *testing.T) {
	svc := NewReportService(&fakeReportRepo{err: repository.ErrAlreadyReported})
	_, err := svc.Create(context.Background(), uuid.NewString(), uuid.New(), dto.CreateReportRequest{Reason: "spam"})
	if !errors.Is(err, service.ErrAlreadyReported) {
		t.Fatalf("err = %v, want ErrAlreadyReported", err)
	}
}

func TestReportService_Create_PostNotFound(t *testing.T) {
	svc := NewReportService(&fakeReportRepo{err: repository.ErrPostNotFound})
	_, err := svc.Create(context.Background(), uuid.NewString(), uuid.New(), dto.CreateReportRequest{Reason: "other"})
	if !errors.Is(err, service.ErrPostNotFound) {
		t.Fatalf("err = %v, want ErrPostNotFound", err)
	}
}

func TestReportService_Create_RepoError(t *testing.T) {
	svc := NewReportService(&fakeReportRepo{err: errors.New("connection lost")})
	_, err := svc.Create(context.Background(), uuid.NewString(), uuid.New(), dto.CreateReportRequest{Reason: "spam"})
	if err == nil || err.Error() != "connection lost" {
		t.Fatalf("err = %v, want connection lost", err)
	}
}
