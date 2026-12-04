package handler

import (
	"net/http"

	"social/internal/service"
)

// GetUserPosts godoc
//
//	@Summary		Get posts by user
//	@Description	Returns a page of posts authored by the given user, newest first. Equal timestamps are ordered by ID.
//	@Tags			posts
//	@Produce		json
//	@Security		BearerAuth
//	@Param			userId	path		string	true	"User ID"	format(uuid)
//	@Param			limit	query		int		false	"Page size"	default(20)	minimum(1)	maximum(100)
//	@Param			offset	query		int		false	"Number of posts to skip"	default(0)	minimum(0)
//	@Success		200		{array}		model.Post
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		401		{string}	string	"Unauthorized"
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/api/v1/users/{userId}/posts [get]
func GetUserPosts(posts service.PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, offset, ok := parsePostPagination(r)
		if !ok {
			writePostError(w, http.StatusBadRequest, service.ErrInvalidPostPagination.Error())
			return
		}
		result, err := posts.GetByUserID(r.Context(), r.PathValue("userId"), limit, offset)
		writePostList(w, result, err, "get user posts")
	}
}
