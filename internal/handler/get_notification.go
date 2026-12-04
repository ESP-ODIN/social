package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/ESP-ODIN/authkit-go"
	"social/internal/dto"
	"social/internal/service"
)

// GetNotification godoc
//
// @Summary Get a notification
// @Description Returns the authenticated user's notification with a decoded JSON payload. Missing notifications and notifications owned by another user both return 404. Does not mark the notification as read.
// @Tags notifications
// @Produce json
// @Security BearerAuth
// @Param notificationId path string true "Notification ID" format(uuid)
// @Success 200 {object} dto.NotificationResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {string} string "Unauthorized"
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/notifications/{notificationId} [get]
func GetNotification(notifications service.NotificationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authkit.IdentityFromContext(r.Context())
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		notification, err := notifications.GetByID(r.Context(), r.PathValue("notificationId"), identity.ID)
		switch {
		case errors.Is(err, service.ErrInvalidNotificationID):
			writeNotificationError(w, http.StatusBadRequest, service.ErrInvalidNotificationID.Error())
		case errors.Is(err, service.ErrPostUnauthorized):
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
		case errors.Is(err, service.ErrNotificationNotFound):
			writeNotificationError(w, http.StatusNotFound, service.ErrNotificationNotFound.Error())
		case err != nil:
			slog.Error("get notification failed", "error", err)
			writeNotificationError(w, http.StatusInternalServerError, "could not get notification")
		default:
			result := dto.NotificationResponse{Notification: notification}
			if notification.PayloadJSON != nil {
				result.PayloadJSON = json.RawMessage(*notification.PayloadJSON)
				if !json.Valid(result.PayloadJSON) {
					slog.Error("invalid notification JSON payload", "notification_id", notification.ID)
					writeNotificationError(w, http.StatusInternalServerError, "could not get notification")
					return
				}
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(result); err != nil {
				slog.Error("write get notification response failed", "error", err)
			}
		}
	}
}
