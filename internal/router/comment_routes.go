package router

import (
	"net/http"

	"github.com/ESP-ODIN/authkit-go"

	"social/internal/handler"
	"social/internal/service"
)

func registerCommentRoutes(mux *http.ServeMux, comments service.CommentService, authenticator *authkit.Authenticator) {
	mux.Handle("GET /api/v1/posts/{postId}/comments/{commentId}/replies", authenticator.RequireAuth(handler.GetCommentReplies(comments)))
	mux.Handle("POST /api/v1/posts/{postId}/comments/{commentId}/replies", authenticator.RequireAuth(handler.CreateReply(comments)))
	mux.Handle("POST /api/v1/posts/{postId}/comments", authenticator.RequireAuth(handler.CreateComment(comments)))
	mux.Handle("GET /api/v1/posts/{postId}/comments", authenticator.RequireAuth(handler.GetPostComments(comments)))
	mux.Handle("PATCH /api/v1/posts/{postId}/comments/{commentId}", authenticator.RequireAuth(handler.UpdateComment(comments)))
	mux.Handle("DELETE /api/v1/posts/{postId}/comments/{commentId}", authenticator.RequireAuth(handler.DeleteComment(comments)))
}
