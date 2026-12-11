package router

import (
	"net/http"

	"github.com/ESP-ODIN/authkit-go"

	"social/internal/handler"
	"social/internal/service"
)

func registerReportRoutes(mux *http.ServeMux, reports service.ReportService, authenticator *authkit.Authenticator) {
	mux.Handle("POST /api/v1/posts/{postId}/reports", authenticator.RequireAuth(handler.CreateReport(reports)))
	mux.Handle("POST /api/v1/posts/{postId}/comments/{commentId}/reports", authenticator.RequireAuth(handler.CreateCommentReport(reports)))
}
