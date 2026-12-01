package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"social/internal/dto"
	"social/internal/service"

	"github.com/ESP-ODIN/authkit-go"
)

// GetProfilesMe godoc
//
//	@Summary Get my profile
//	@Description Returns the profile of the authenticated user.
//	@Tags profiles
//	@Produce json
//	@Security BearerAuth
//	@Success 200 {object} model.Profile
//	@Failure 400 {object} dto.ErrorResponse
//	@Failure 401 {string} string "Unauthorized"
//	@Failure 404 {object} dto.ErrorResponse
//	@Failure 500 {object} dto.ErrorResponse
//	@Router /api/v1/profiles/me [get]
func GetProfilesMe(profiles service.ProfilesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authkit.IdentityFromContext(r.Context())
		if !ok {
			writeProfileError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		profile, err := profiles.GetByUserID(r.Context(), identity.ID.String())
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

func writeProfileError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(dto.ErrorResponse{Error: message})
}
