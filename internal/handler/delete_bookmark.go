package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/ESP-ODIN/authkit-go"
	"social/internal/service"
)

// DeleteBookmark godoc
//
//	@Summary		Remove a bookmark
//	@Description	Removes the post from the authenticated user's bookmarks. Idempotent: always returns 204.
//	@Tags			bookmarks
//	@Security		BearerAuth
//	@Param			postId	path	string	true	"Post ID"	format(uuid)
//	@Success		204		"Bookmark removed"
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		401		{string}	string	"Unauthorized"
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/api/v1/posts/{postId}/bookmarks [delete]
func DeleteBookmark(bookmarks service.BookmarkService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authkit.IdentityFromContext(r.Context())
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		err := bookmarks.Delete(r.Context(), r.PathValue("postId"), identity.ID)
		switch {
		case errors.Is(err, service.ErrInvalidPostID):
			writeBookmarkError(w, http.StatusBadRequest, service.ErrInvalidPostID.Error())
		case err != nil:
			slog.Error("delete bookmark failed", "error", err)
			writeBookmarkError(w, http.StatusInternalServerError, "could not remove bookmark")
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
