package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"social/internal/dto"
	"social/internal/model"
	"social/internal/service"
	"social/internal/testutil"
)

type fakeReportService struct {
	report model.Report
	err    error
}

func (f *fakeReportService) Create(_ context.Context, _ string, _ uuid.UUID, _ dto.CreateReportRequest) (model.Report, error) {
	return f.report, f.err
}

func (f *fakeReportService) CreateCommentReport(_ context.Context, _, _ string, _ uuid.UUID, _ dto.CreateReportRequest) (model.Report, error) {
	return model.Report{}, nil
}

func TestCreateReport(t *testing.T) {
	a := testutil.NewAuth(t)
	userID := uuid.New()
	token := a.Token(t, a.Claims(userID))
	postID := uuid.NewString()
	pid := postID

	for _, tc := range []struct {
		name   string
		body   string
		svc    fakeReportService
		status int
	}{
		{"created", `{"reason":"spam","details":"bad content"}`, fakeReportService{report: model.Report{ID: uuid.NewString(), ReporterID: userID.String(), PostID: &pid, Reason: "spam", Status: "pending"}}, http.StatusCreated},
		{"post not found", `{"reason":"spam"}`, fakeReportService{err: service.ErrPostNotFound}, http.StatusNotFound},
		{"already reported", `{"reason":"spam"}`, fakeReportService{err: service.ErrAlreadyReported}, http.StatusConflict},
		{"invalid post id", `{"reason":"spam"}`, fakeReportService{err: service.ErrInvalidPostID}, http.StatusBadRequest},
		{"invalid reason", `{"reason":"spam"}`, fakeReportService{err: service.ErrInvalidReason}, http.StatusBadRequest},
		{"internal error", `{"reason":"spam"}`, fakeReportService{err: errors.New("db error")}, http.StatusInternalServerError},
		{"invalid JSON", `{bad`, fakeReportService{}, http.StatusBadRequest},
		{"empty body", ``, fakeReportService{}, http.StatusBadRequest},
		{"body too large", `{"reason":"` + strings.Repeat("a", 1<<20) + `"}`, fakeReportService{}, http.StatusRequestEntityTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := tc.svc
			mux := http.NewServeMux()
			mux.Handle("POST /api/v1/posts/{postId}/reports", a.Authenticator.RequireAuth(CreateReport(&svc)))
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/v1/posts/"+postID+"/reports", strings.NewReader(tc.body))
			req.Header.Set("Authorization", "Bearer "+token)
			mux.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tc.status, rec.Body)
			}
			if tc.status == http.StatusCreated {
				var got model.Report
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if got.Reason != "spam" {
					t.Fatalf("reason = %s, want spam", got.Reason)
				}
			}
		})
	}
}

func TestCreateReportMissingIdentity(t *testing.T) {
	svc := &fakeReportService{}
	rec := httptest.NewRecorder()
	CreateReport(svc).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/posts/abc/reports", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}
