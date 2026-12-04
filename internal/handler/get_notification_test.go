package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetNotificationMissingIdentity(t *testing.T) {
	rec := httptest.NewRecorder()
	GetNotification(nil).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/notifications/any", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", rec.Code)
	}
}
