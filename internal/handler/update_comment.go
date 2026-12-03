package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/ESP-ODIN/authkit-go"
	"social/internal/dto"
	"social/internal/service"
)

// UpdateComment godoc
//
//	@Summary		Update a comment
//	@Description	Updates content and updated_at. Only the comment author may update it.
//	@Tags			comments
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			postId	path		string	true	"Post ID"	format(uuid)
//	@Param			commentId	path		string	true	"Comment ID"	format(uuid)
//	@Param			comment	body		dto.UpdateCommentRequest	true	"Comment to update"
//	@Success		200		{object}	model.Comment
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		401		{string}	string	"Unauthorized"
//	@Failure		404		{object}	dto.ErrorResponse
//	@Failure		403		{object}	dto.ErrorResponse
//	@Failure		413		{object}	dto.ErrorResponse
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/api/v1/posts/{postId}/comments/{commentId} [patch]
func UpdateComment(comments service.CommentService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authkit.IdentityFromContext(r.Context())
		if !ok {
			writeCommentError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var req dto.UpdateCommentRequest
		if err := decoder.Decode(&req); err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				writeCommentError(w, http.StatusRequestEntityTooLarge, "request body too large")
				return
			}
			writeCommentError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}
		if err := decoder.Decode(new(any)); err != io.EOF {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				writeCommentError(w, http.StatusRequestEntityTooLarge, "request body too large")
				return
			}
			writeCommentError(w, http.StatusBadRequest, "request body must contain one JSON object")
			return
		}

		comment, err := comments.Update(r.Context(), r.PathValue("postId"), r.PathValue("commentId"), identity.ID, req)
		switch {
		case errors.Is(err, service.ErrInvalidComment), errors.Is(err, service.ErrInvalidPostID), errors.Is(err, service.ErrInvalidCommentID):
			writeCommentError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, service.ErrPostUnauthorized):
			writeCommentError(w, http.StatusUnauthorized, "Unauthorized")
		case errors.Is(err, service.ErrCommentNotFound):
			writeCommentError(w, http.StatusNotFound, service.ErrCommentNotFound.Error())
		case errors.Is(err, service.ErrCommentForbidden):
			writeCommentError(w, http.StatusForbidden, service.ErrCommentForbidden.Error())
		case err != nil:
			slog.Error("update comment failed", "error", err)
			writeCommentError(w, http.StatusInternalServerError, "could not update comment")
		default:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(comment)
		}
	}
}
