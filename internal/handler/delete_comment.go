package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/ESP-ODIN/authkit-go"
	"social/internal/service"
)

// DeleteComment godoc
//
//	@Summary		Delete a comment
//	@Description	Permanently deletes a comment and its replies. Only the comment author or post author may delete it.
//	@Tags			comments
//	@Produce		json
//	@Security		BearerAuth
//	@Param			postId	path		string	true	"Post ID"	format(uuid)
//	@Param			commentId	path		string	true	"Comment ID"	format(uuid)
//	@Success		204		"Comment deleted"
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		401		{string}	string	"Unauthorized"
//	@Failure		403		{object}	dto.ErrorResponse
//	@Failure		404		{object}	dto.ErrorResponse
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/api/v1/posts/{postId}/comments/{commentId} [delete]
func DeleteComment(comments service.CommentService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authkit.IdentityFromContext(r.Context())
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		err := comments.Delete(r.Context(), r.PathValue("postId"), r.PathValue("commentId"), identity.ID)
		switch {
		case errors.Is(err, service.ErrPostUnauthorized):
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
		case errors.Is(err, service.ErrInvalidPostID), errors.Is(err, service.ErrInvalidCommentID):
			writeCommentError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, service.ErrDeleteCommentForbidden):
			writeCommentError(w, http.StatusForbidden, service.ErrDeleteCommentForbidden.Error())
		case errors.Is(err, service.ErrCommentNotFound):
			writeCommentError(w, http.StatusNotFound, service.ErrCommentNotFound.Error())
		case err != nil:
			slog.Error("delete comment failed", "error", err)
			writeCommentError(w, http.StatusInternalServerError, "could not delete comment")
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
