package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListMyNotificationsMissingIdentity(t *testing.T) {
	rec := httptest.NewRecorder()
	ListMyNotifications(nil).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/notifications", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", rec.Code)
	}
}
