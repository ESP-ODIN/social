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

// UpdateProfile godoc
//
//	@Summary Update my profile
//	@Description Updates the display name, bio, avatar URL and GitHub URL of the authenticated user. Omitted fields are left unchanged; the username cannot be changed here.
//	@Tags profiles
//	@Accept json
//	@Produce json
//	@Security BearerAuth
//	@Param body body dto.UpdateProfileRequest true "Fields to update"
//	@Success 200 {object} model.Profile
//	@Failure 400 {object} dto.ErrorResponse
//	@Failure 401 {object} dto.ErrorResponse
//	@Failure 404 {object} dto.ErrorResponse
//	@Failure 500 {object} dto.ErrorResponse
//	@Router /api/v1/profiles/me [patch]
func UpdateProfile(profiles service.ProfilesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authkit.IdentityFromContext(r.Context())
		if !ok {
			writeProfileError(w, http.StatusUnauthorized, "unauthorized")
			return
		}

		var req dto.UpdateProfileRequest
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&req); err != nil {
			writeProfileError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		profile, err := profiles.UpdateProfile(r.Context(), identity.ID.String(), req)
		switch {
		case errors.Is(err, service.ErrInvalidUserID):
			writeProfileError(w, http.StatusBadRequest, service.ErrInvalidUserID.Error())
		case errors.Is(err, service.ErrInvalidProfile):
			writeProfileError(w, http.StatusBadRequest, service.ErrInvalidProfile.Error())
		case errors.Is(err, service.ErrProfileNotFound):
			writeProfileError(w, http.StatusNotFound, service.ErrProfileNotFound.Error())
		case err != nil:
			slog.Error("update profile failed", "error", err)
			writeProfileError(w, http.StatusInternalServerError, "could not update profile")
		default:
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(profile); err != nil {
				slog.Error("write update profile response failed", "error", err)
			}
		}
	}
}
