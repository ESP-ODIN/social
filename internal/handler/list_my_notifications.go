package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/ESP-ODIN/authkit-go"
	"social/internal/dto"
	"social/internal/model"
	"social/internal/service"
)

// ListMyNotifications godoc
//
//	@Summary List my notifications
//	@Description Returns the authenticated user's notifications, newest first, ordered by ID for equal timestamps. unread=true selects unread notifications. unread_count counts all unread notifications for this user, independently of pagination.
//	@Tags notifications
//	@Produce json
//	@Security BearerAuth
//	@Param limit query int false "Page size" default(20) minimum(1) maximum(100)
//	@Param offset query int false "Number of notifications to skip" default(0) minimum(0)
//	@Param unread query boolean false "Only unread notifications" default(false)
//	@Success 200 {object} dto.NotificationsResponse
//	@Failure 400 {object} dto.ErrorResponse
//	@Failure 401 {string} string "Unauthorized"
//	@Failure 500 {object} dto.ErrorResponse
//	@Router /api/v1/notifications [get]
func ListMyNotifications(notifications service.NotificationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authkit.IdentityFromContext(r.Context())
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		limit, offset := 20, 0
		query := r.URL.Query()
		for _, param := range []struct {
			name  string
			value *int
		}{{"limit", &limit}, {"offset", &offset}} {
			if query.Has(param.name) {
				value, err := strconv.Atoi(query.Get(param.name))
				if err != nil {
					writeNotificationError(w, http.StatusBadRequest, service.ErrInvalidNotificationPagination.Error())
					return
				}
				*param.value = value
			}
		}
		unread := false
		if query.Has("unread") {
			value, err := strconv.ParseBool(query.Get("unread"))
			if err != nil {
				writeNotificationError(w, http.StatusBadRequest, service.ErrInvalidNotificationFilter.Error())
				return
			}
			unread = value
		}
		result, unreadCount, err := notifications.ListByUserID(r.Context(), identity.ID, limit, offset, unread)
		switch {
		case errors.Is(err, service.ErrPostUnauthorized):
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
		case errors.Is(err, service.ErrInvalidNotificationPagination):
			writeNotificationError(w, http.StatusBadRequest, err.Error())
		case err != nil:
			slog.Error("list my notifications failed", "error", err)
			writeNotificationError(w, http.StatusInternalServerError, "could not list notifications")
		default:
			if result == nil {
				result = []model.Notification{}
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(dto.NotificationsResponse{Notifications: result, UnreadCount: unreadCount}); err != nil {
				slog.Error("write list my notifications response failed", "error", err)
			}
		}
	}
}

func writeNotificationError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(dto.ErrorResponse{Error: message})
}
