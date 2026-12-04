package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"social/internal/service"

	"github.com/ESP-ODIN/authkit-go"
)

// GetProfilesUserId godoc
//
//	@Summary Get a user's public profile
//	@Description Returns the public profile of a user with follower and following counts. Authentication is optional: when a valid Bearer token is sent, is_following tells whether the caller follows this profile; an invalid token returns 401.
//	@Tags profiles
//	@Produce json
//	@Security BearerAuth
//	@Param userId path string true "User ID" format(uuid)
//	@Success 200 {object} model.PublicProfile
//	@Failure 400 {object} dto.ErrorResponse
//	@Failure 401 {string} string "Invalid token"
//	@Failure 404 {object} dto.ErrorResponse
//	@Failure 500 {object} dto.ErrorResponse
//	@Router /api/v1/profiles/{userId} [get]
func GetProfilesUserId(profiles service.ProfilesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		viewerID := ""
		if identity, ok := authkit.IdentityFromContext(r.Context()); ok {
			viewerID = identity.ID.String()
		}
		profile, err := profiles.GetPublicByUserID(r.Context(), r.PathValue("userId"), viewerID)
		switch {
		case errors.Is(err, service.ErrInvalidUserID):
			writeProfileError(w, http.StatusBadRequest, service.ErrInvalidUserID.Error())
		case errors.Is(err, service.ErrProfileNotFound):
			writeProfileError(w, http.StatusNotFound, service.ErrProfileNotFound.Error())
		case err != nil:
			slog.Error("get profile failed", "error", err)
			writeProfileError(w, http.StatusInternalServerError, "could not get profile")
		default:
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(profile); err != nil {
				slog.Error("write get profile response failed", "error", err)
			}
		}
	}
}
