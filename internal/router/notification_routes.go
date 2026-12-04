package router

import (
	"net/http"

	"github.com/ESP-ODIN/authkit-go"
	"social/internal/handler"
	"social/internal/service"
)

func registerNotificationRoutes(mux *http.ServeMux, notifications service.NotificationService, authenticator *authkit.Authenticator) {
	mux.Handle("POST /api/v1/notifications/read-all", authenticator.RequireAuth(handler.MarkAllNotificationsAsRead(notifications)))
	mux.Handle("PATCH /api/v1/notifications/{notificationId}/read", authenticator.RequireAuth(handler.MarkNotificationAsRead(notifications)))
	mux.Handle("GET /api/v1/notifications/{notificationId}", authenticator.RequireAuth(handler.GetNotification(notifications)))
	mux.Handle("GET /api/v1/notifications", authenticator.RequireAuth(handler.ListMyNotifications(notifications)))
}
