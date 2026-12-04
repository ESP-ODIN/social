package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/ESP-ODIN/authkit-go"
	"social/internal/service"
)

// MarkNotificationAsRead godoc
//
//	@Summary Mark a notification as read
//	@Description Marks the authenticated user's notification as read. Idempotent: already-read notifications also return 204. Missing notifications and notifications owned by another user both return 404.
//	@Tags notifications
//	@Security BearerAuth
//	@Param notificationId path string true "Notification ID" format(uuid)
//	@Success 204 "Notification marked as read"
//	@Failure 400 {object} dto.ErrorResponse
//	@Failure 401 {string} string "Unauthorized"
//	@Failure 404 {object} dto.ErrorResponse
//	@Failure 500 {object} dto.ErrorResponse
//	@Router /api/v1/notifications/{notificationId}/read [patch]
func MarkNotificationAsRead(notifications service.NotificationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authkit.IdentityFromContext(r.Context())
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		err := notifications.MarkAsRead(r.Context(), r.PathValue("notificationId"), identity.ID)
		switch {
		case errors.Is(err, service.ErrInvalidNotificationID):
			writeNotificationError(w, http.StatusBadRequest, service.ErrInvalidNotificationID.Error())
		case errors.Is(err, service.ErrPostUnauthorized):
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
		case errors.Is(err, service.ErrNotificationNotFound):
			writeNotificationError(w, http.StatusNotFound, service.ErrNotificationNotFound.Error())
		case err != nil:
			slog.Error("mark notification as read failed", "error", err)
			writeNotificationError(w, http.StatusInternalServerError, "could not mark notification as read")
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
