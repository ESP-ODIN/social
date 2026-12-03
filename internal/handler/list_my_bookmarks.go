package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/ESP-ODIN/authkit-go"
	"social/internal/dto"
	"social/internal/model"
	"social/internal/service"
)

// ListMyBookmarks godoc
//
//	@Summary		List my bookmarks
//	@Description	Returns the authenticated user's bookmarks. Use type=posts (default) for bookmarked posts, or type=agents for saved marketplace agents.
//	@Tags			bookmarks
//	@Produce		json
//	@Security		BearerAuth
//	@Param			type	query		string	false	"Bookmark type: posts (default) or agents"	Enums(posts,agents)
//	@Success		200		{object}	dto.BookmarksResponse
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		401		{string}	string	"Unauthorized"
//	@Failure		502		{object}	dto.ErrorResponse
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/api/v1/profiles/me/bookmarks [get]
func ListMyBookmarks(bookmarks service.BookmarkService, marketplace service.MarketplaceClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authkit.IdentityFromContext(r.Context())
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		typ := r.URL.Query().Get("type")
		if typ == "" {
			typ = "posts"
		}
		if typ != "posts" && typ != "agents" {
			writeBookmarkError(w, http.StatusBadRequest, "type must be one of: posts, agents")
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if typ == "agents" {
			agents, err := marketplace.GetSavedAgents(r.Header.Get("Authorization"))
			if err != nil {
				slog.Error("list saved agents failed", "error", err)
				writeBookmarkError(w, http.StatusBadGateway, "could not fetch saved agents from marketplace")
				return
			}
			if agents == nil {
				agents = []service.SavedAgent{}
			}
			_ = json.NewEncoder(w).Encode(dto.BookmarksResponse{Type: typ, Items: agents})
			return
		}

		result, err := bookmarks.ListByUserID(r.Context(), identity.ID)
		if err != nil {
			slog.Error("list my bookmarks failed", "error", err)
			writeBookmarkError(w, http.StatusInternalServerError, "could not list bookmarks")
			return
		}
		if result == nil {
			result = []model.Bookmark{}
		}
		_ = json.NewEncoder(w).Encode(dto.BookmarksResponse{Type: typ, Items: result})
	}
}
