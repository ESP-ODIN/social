package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/ESP-ODIN/authkit-go"
	"social/internal/dto"
	"social/internal/service"
)

// CreateBookmark godoc
//
//	@Summary		Bookmark a post
//	@Description	Adds the post to the authenticated user's bookmarks.
//	@Tags			bookmarks
//	@Produce		json
//	@Security		BearerAuth
//	@Param			postId	path		string	true	"Post ID"	format(uuid)
//	@Success		201		{object}	model.Bookmark
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		401		{string}	string	"Unauthorized"
//	@Failure		404		{object}	dto.ErrorResponse
//	@Failure		409		{object}	dto.ErrorResponse
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/api/v1/posts/{postId}/bookmarks [post]
func CreateBookmark(bookmarks service.BookmarkService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authkit.IdentityFromContext(r.Context())
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		bookmark, err := bookmarks.Create(r.Context(), r.PathValue("postId"), identity.ID)
		switch {
		case errors.Is(err, service.ErrInvalidPostID):
			writeBookmarkError(w, http.StatusBadRequest, service.ErrInvalidPostID.Error())
		case errors.Is(err, service.ErrPostNotFound):
			writeBookmarkError(w, http.StatusNotFound, service.ErrPostNotFound.Error())
		case errors.Is(err, service.ErrAlreadyBookmarked):
			writeBookmarkError(w, http.StatusConflict, service.ErrAlreadyBookmarked.Error())
		case err != nil:
			slog.Error("create bookmark failed", "error", err)
			writeBookmarkError(w, http.StatusInternalServerError, "could not bookmark post")
		default:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(bookmark)
		}
	}
}

func writeBookmarkError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(dto.ErrorResponse{Error: message})
}
