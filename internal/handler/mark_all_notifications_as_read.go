package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/ESP-ODIN/authkit-go"
	"social/internal/service"
)

// MarkAllNotificationsAsRead godoc
//
//	@Summary Mark all my notifications as read
//	@Description Marks all unread notifications belonging to the authenticated user as read. Idempotent: returns 204 even when no notifications need updating.
//	@Tags notifications
//	@Security BearerAuth
//	@Success 204 "Notifications marked as read"
//	@Failure 401 {string} string "Unauthorized"
//	@Failure 500 {object} dto.ErrorResponse
//	@Router /api/v1/notifications/read-all [post]
func MarkAllNotificationsAsRead(notifications service.NotificationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authkit.IdentityFromContext(r.Context())
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		err := notifications.MarkAllAsRead(r.Context(), identity.ID)
		switch {
		case errors.Is(err, service.ErrPostUnauthorized):
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
		case err != nil:
			slog.Error("mark all notifications as read failed", "error", err)
			writeNotificationError(w, http.StatusInternalServerError, "could not mark all notifications as read")
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
