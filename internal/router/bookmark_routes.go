package router

import (
	"net/http"

	"github.com/ESP-ODIN/authkit-go"

	"social/internal/handler"
	"social/internal/service"
)

func registerBookmarkRoutes(mux *http.ServeMux, bookmarks service.BookmarkService, marketplace service.MarketplaceClient, authenticator *authkit.Authenticator) {
	mux.Handle("POST /api/v1/posts/{postId}/bookmarks", authenticator.RequireAuth(handler.CreateBookmark(bookmarks)))
	mux.Handle("DELETE /api/v1/posts/{postId}/bookmarks", authenticator.RequireAuth(handler.DeleteBookmark(bookmarks)))
	mux.Handle("GET /api/v1/profiles/me/bookmarks", authenticator.RequireAuth(handler.ListMyBookmarks(bookmarks, marketplace)))
}
