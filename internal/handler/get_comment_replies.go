package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"social/internal/model"
	"social/internal/service"
)

// GetCommentReplies godoc
//
//	@Summary		Get replies to a comment
//	@Description	Returns a page of replies to a top-level comment on this post, oldest first. Equal timestamps are ordered by ID.
//	@Tags			comments
//	@Produce		json
//	@Security		BearerAuth
//	@Param			postId	path		string	true	"Post ID"	format(uuid)
//	@Param			commentId	path		string	true	"Parent comment ID"	format(uuid)
//	@Param			limit	query		int	false	"Page size"	default(20)	minimum(1)	maximum(100)
//	@Param			offset	query		int	false	"Number of replies to skip"	default(0)	minimum(0)
//	@Success		200		{array}		model.Comment
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		401		{string}	string	"Unauthorized"
//	@Failure		404		{object}	dto.ErrorResponse
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/api/v1/posts/{postId}/comments/{commentId}/replies [get]
func GetCommentReplies(comments service.CommentService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, offset := 20, 0
		query := r.URL.Query()
		for _, param := range []struct {
			name  string
			value *int
		}{{"limit", &limit}, {"offset", &offset}} {
			if query.Has(param.name) {
				value, err := strconv.Atoi(query.Get(param.name))
				if err != nil {
					writeCommentError(w, http.StatusBadRequest, service.ErrInvalidCommentPagination.Error())
					return
				}
				*param.value = value
			}
		}
		result, err := comments.GetReplies(r.Context(), r.PathValue("postId"), r.PathValue("commentId"), limit, offset)
		switch {
		case errors.Is(err, service.ErrInvalidCommentID), errors.Is(err, service.ErrInvalidPostID), errors.Is(err, service.ErrInvalidCommentPagination):
			writeCommentError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, service.ErrCommentNotFound):
			writeCommentError(w, http.StatusNotFound, service.ErrCommentNotFound.Error())
		case err != nil:
			slog.Error("get comment replies failed", "error", err)
			writeCommentError(w, http.StatusInternalServerError, "could not get comment replies")
		default:
			if result == nil {
				result = []model.Comment{}
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(result); err != nil {
				slog.Error("write get comment replies response failed", "error", err)
			}
		}
	}
}
