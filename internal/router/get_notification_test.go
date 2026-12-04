package router

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/repository"
	serviceimpl "social/internal/service/implementation"
	"social/internal/testutil"
)

func (r *notificationRepositoryStub) GetByID(context.Context, string, string) (model.Notification, error) {
	return model.Notification{}, errors.New("unexpected GetByID call")
}

type getNotificationRepository struct {
	notificationRepositoryStub
	notification model.Notification
	id           string
}

func (r *getNotificationRepository) GetByID(_ context.Context, id, userID string) (model.Notification, error) {
	r.called, r.id, r.userID = true, id, userID
	if r.err != nil {
		return model.Notification{}, r.err
	}
	if id != r.notification.ID || userID != r.notification.UserID {
		return model.Notification{}, repository.ErrNotificationNotFound
	}
	return r.notification, nil
}
func TestGetNotificationRoute(t *testing.T) {
	a := testutil.NewAuth(t)
	owner, other := uuid.New(), uuid.New()
	token, otherToken := a.Token(t, a.Claims(owner)), a.Token(t, a.Claims(other))
	id := uuid.NewString()
	payload := `{"post_id":"post","count":9007199254740993}`
	invalidPayload := "private invalid JSON"
	jsonNull := "null"
	for _, tc := range []struct {
		name, id, token string
		payload         *string
		status          int
		called          bool
		err             error
	}{
		{"owned", id, token, &payload, 200, true, nil},
		{"nullable", id, token, nil, 200, true, nil},
		{"JSON null", id, token, &jsonNull, 200, true, nil},
		{"missing", uuid.NewString(), token, nil, 404, true, nil},
		{"other user", id, otherToken, nil, 404, true, nil},
		{"invalid UUID", "bad", token, nil, 400, false, nil},
		{"zero UUID", uuid.Nil.String(), token, nil, 400, false, nil},
		{"no auth", id, "", nil, 401, false, nil},
		{"invalid auth", id, "invalid", nil, 401, false, nil},
		{"repository error", id, token, nil, 500, true, errors.New("private SQL details")},
		{"invalid stored JSON", id, token, &invalidPayload, 500, true, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &getNotificationRepository{notificationRepositoryStub: notificationRepositoryStub{err: tc.err}, notification: model.Notification{ID: id, UserID: owner.String(), Type: "comment", PayloadJSON: tc.payload}}
			routes := New(fakePinger{}, nil, nil, nil, nil, nil, nil, nil, serviceimpl.NewNotificationService(repo), a.Authenticator)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications/"+tc.id+"?user_id="+owner.String(), nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			routes.ServeHTTP(rec, req)
			if rec.Code != tc.status || repo.called != tc.called {
				t.Fatalf("status=%d called=%v body=%s", rec.Code, repo.called, rec.Body)
			}
			expectedUser := owner
			if tc.token == otherToken {
				expectedUser = other
			}
			if tc.called && (repo.id != tc.id || repo.userID != expectedUser.String()) {
				t.Fatalf("repo=%+v", repo)
			}
			if tc.status == 200 {
				var got struct {
					ID          string          `json:"id"`
					Type        string          `json:"type"`
					PayloadJSON json.RawMessage `json:"payload_json"`
					IsRead      bool            `json:"is_read"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				wantPayload := "null"
				if tc.payload != nil {
					wantPayload = *tc.payload
				}
				if got.ID != id || got.Type != "comment" || string(got.PayloadJSON) != wantPayload || got.IsRead {
					t.Fatalf("body=%s", rec.Body)
				}
			}
			if tc.status == 404 && strings.TrimSpace(rec.Body.String()) != `{"error":"notification not found"}` {
				t.Fatalf("body=%s", rec.Body)
			}
			if strings.Contains(rec.Body.String(), "private") {
				t.Fatal("internal details exposed")
			}
		})
	}
}
