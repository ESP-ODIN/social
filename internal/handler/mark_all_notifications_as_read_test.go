package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMarkAllNotificationsAsReadMissingIdentity(t *testing.T) {
	rec := httptest.NewRecorder()
	MarkAllNotificationsAsRead(nil).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/notifications/read-all", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", rec.Code)
	}
}
