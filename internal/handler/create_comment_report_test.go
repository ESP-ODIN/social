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

type fakeCommentReportService struct {
	fakeReportService
	commentReport    model.Report
	commentReportErr error
}

func (f *fakeCommentReportService) CreateCommentReport(_ context.Context, _, _ string, _ uuid.UUID, _ dto.CreateReportRequest) (model.Report, error) {
	return f.commentReport, f.commentReportErr
}

func TestCreateCommentReport(t *testing.T) {
	a := testutil.NewAuth(t)
	userID := uuid.New()
	token := a.Token(t, a.Claims(userID))
	postID := uuid.NewString()
	commentID := uuid.NewString()
	cid := commentID
	pid := postID

	for _, tc := range []struct {
		name   string
		body   string
		svc    fakeCommentReportService
		status int
	}{
		{"created", `{"reason":"spam","details":"bad content"}`, fakeCommentReportService{commentReport: model.Report{ID: uuid.NewString(), ReporterID: userID.String(), PostID: &pid, CommentID: &cid, Reason: "spam", Status: "pending"}}, http.StatusCreated},
		{"comment not found", `{"reason":"spam"}`, fakeCommentReportService{commentReportErr: service.ErrCommentNotFound}, http.StatusNotFound},
		{"already reported", `{"reason":"spam"}`, fakeCommentReportService{commentReportErr: service.ErrAlreadyReportedComment}, http.StatusConflict},
		{"invalid post id", `{"reason":"spam"}`, fakeCommentReportService{commentReportErr: service.ErrInvalidPostID}, http.StatusBadRequest},
		{"invalid comment id", `{"reason":"spam"}`, fakeCommentReportService{commentReportErr: service.ErrInvalidCommentID}, http.StatusBadRequest},
		{"invalid reason", `{"reason":"spam"}`, fakeCommentReportService{commentReportErr: service.ErrInvalidReason}, http.StatusBadRequest},
		{"internal error", `{"reason":"spam"}`, fakeCommentReportService{commentReportErr: errors.New("db error")}, http.StatusInternalServerError},
		{"invalid JSON", `{bad`, fakeCommentReportService{}, http.StatusBadRequest},
		{"empty body", ``, fakeCommentReportService{}, http.StatusBadRequest},
		{"body too large", `{"reason":"` + strings.Repeat("a", 1<<20) + `"}`, fakeCommentReportService{}, http.StatusRequestEntityTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := tc.svc
			mux := http.NewServeMux()
			mux.Handle("POST /api/v1/posts/{postId}/comments/{commentId}/reports", a.Authenticator.RequireAuth(CreateCommentReport(&svc)))
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/v1/posts/"+postID+"/comments/"+commentID+"/reports", strings.NewReader(tc.body))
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
				if got.CommentID == nil || *got.CommentID != commentID {
					t.Fatalf("comment_id = %v, want %s", got.CommentID, commentID)
				}
			}
		})
	}
}

func TestCreateCommentReportMissingIdentity(t *testing.T) {
	svc := &fakeCommentReportService{}
	rec := httptest.NewRecorder()
	CreateCommentReport(svc).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/posts/abc/comments/def/reports", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}
