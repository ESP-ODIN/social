package router

import (
	"github.com/ESP-ODIN/authkit-go"
	"net/http"

	"social/internal/handler"
	"social/internal/service"
)

func New(db handler.Pinger, posts service.PostService, likes service.LikeService, comments service.CommentService, bookmarks service.BookmarkService, reports service.ReportService, marketplace service.MarketplaceClient, profiles service.ProfilesService, notifications service.NotificationService, authenticator *authkit.Authenticator) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handler.Health)
	mux.HandleFunc("GET /ready", handler.Ready(db))
	registerPostRoutes(mux, posts, authenticator)
	registerGetPostRoutes(mux, posts, authenticator)
	registerGetUserPostsRoutes(mux, posts, authenticator)
	registerDeletePostRoutes(mux, posts, authenticator)
	registerLikeRoutes(mux, likes, authenticator)
	registerCommentRoutes(mux, comments, authenticator)
	registerBookmarkRoutes(mux, bookmarks, marketplace, authenticator)
	registerReportRoutes(mux, reports, authenticator)
	registerSwaggerRoutes(mux)
	registerProfileRoutes(mux, profiles, authenticator)
	registerProfileAgentsRoutes(mux, marketplace, authenticator)
	registerNotificationRoutes(mux, notifications, authenticator)
	return mux
}
