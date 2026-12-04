package router

import (
	"net/http"

	"github.com/ESP-ODIN/authkit-go"
	"social/internal/handler"
	"social/internal/service"
)

func registerNotificationRoutes(mux *http.ServeMux, notifications service.NotificationService, authenticator *authkit.Authenticator) {
	mux.Handle("GET /api/v1/notifications/{notificationId}", authenticator.RequireAuth(handler.GetNotification(notifications)))
	mux.Handle("GET /api/v1/notifications", authenticator.RequireAuth(handler.ListMyNotifications(notifications)))
}
