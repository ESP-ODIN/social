package handler

import (
	"net/http"

	"github.com/ESP-ODIN/authkit-go"

	"social/internal/service"
)

// GetProfilesMePosts godoc
//
//	@Summary		Get my posts
//	@Description	Returns a page of the authenticated user's posts, newest first. Equal timestamps are ordered by ID. The user is taken from the JWT.
//	@Tags			profiles
//	@Produce		json
//	@Security		BearerAuth
//	@Param			limit	query		int	false	"Page size"	default(20)	minimum(1)	maximum(100)
//	@Param			offset	query		int	false	"Number of posts to skip"	default(0)	minimum(0)
//	@Success		200		{array}		model.Post
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		401		{string}	string	"Unauthorized"
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/api/v1/profiles/me/posts [get]
func GetProfilesMePosts(posts service.PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authkit.IdentityFromContext(r.Context())
		if !ok {
			writePostError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		limit, offset, ok := parsePostPagination(r)
		if !ok {
			writePostError(w, http.StatusBadRequest, service.ErrInvalidPostPagination.Error())
			return
		}
		result, err := posts.GetByUserID(r.Context(), identity.ID.String(), limit, offset)
		writePostList(w, result, err, "get my posts")
	}
}
