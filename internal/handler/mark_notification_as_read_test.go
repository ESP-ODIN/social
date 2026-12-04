package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMarkNotificationAsReadMissingIdentity(t *testing.T) {
	rec := httptest.NewRecorder()
	MarkNotificationAsRead(nil).ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/api/v1/notifications/any/read", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", rec.Code)
	}
}
