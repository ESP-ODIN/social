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

// CreateReply godoc
//
//	@Summary		Create a reply
//	@Description	Creates a reply to a top-level comment and notifies its author unless replying to their own comment.
//	@Tags			comments
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			postId	path		string	true	"Post ID"	format(uuid)
//	@Param			commentId	path		string	true	"Parent comment ID"	format(uuid)
//	@Param			comment	body		dto.CreateCommentRequest	true	"Comment to create"
//	@Success		201		{object}	model.Comment
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		401		{string}	string	"Unauthorized"
//	@Failure		404		{object}	dto.ErrorResponse
//	@Failure		413		{object}	dto.ErrorResponse
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/api/v1/posts/{postId}/comments/{commentId}/replies [post]
func CreateReply(comments service.CommentService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authkit.IdentityFromContext(r.Context())
		if !ok {
			writeCommentError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var req dto.CreateCommentRequest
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

		comment, err := comments.CreateReply(r.Context(), r.PathValue("postId"), r.PathValue("commentId"), identity.ID, req)
		switch {
		case errors.Is(err, service.ErrInvalidCommentID), errors.Is(err, service.ErrInvalidComment), errors.Is(err, service.ErrInvalidPostID):
			writeCommentError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, service.ErrPostUnauthorized):
			writeCommentError(w, http.StatusUnauthorized, "Unauthorized")
		case errors.Is(err, service.ErrCommentNotFound):
			writeCommentError(w, http.StatusNotFound, service.ErrCommentNotFound.Error())
		case errors.Is(err, service.ErrPostNotFound):
			writeCommentError(w, http.StatusNotFound, service.ErrPostNotFound.Error())
		case err != nil:
			slog.Error("create reply failed", "error", err)
			writeCommentError(w, http.StatusInternalServerError, "could not create reply")
		default:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(comment)
		}
	}
}
