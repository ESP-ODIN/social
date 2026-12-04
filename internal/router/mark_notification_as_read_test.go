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

func (r *notificationRepositoryStub) MarkAsRead(context.Context, string, string) error {
	return errors.New("unexpected MarkAsRead call")
}

type markNotificationRepository struct {
	notificationRepositoryStub
	notification model.Notification
	id           string
}

func (r *markNotificationRepository) MarkAsRead(_ context.Context, id, userID string) error {
	r.called, r.id, r.userID = true, id, userID
	if r.err != nil {
		return r.err
	}
	if id != r.notification.ID || userID != r.notification.UserID {
		return repository.ErrNotificationNotFound
	}
	r.notification.IsRead = true
	return nil
}
func TestMarkNotificationAsReadRoute(t *testing.T) {
	a := testutil.NewAuth(t)
	owner, other := uuid.New(), uuid.New()
	token, otherToken := a.Token(t, a.Claims(owner)), a.Token(t, a.Claims(other))
	id := uuid.NewString()
	for _, tc := range []struct {
		name, id, token string
		read            bool
		status          int
		called          bool
		err             error
	}{
		{"unread", id, token, false, 204, true, nil},
		{"already read", id, token, true, 204, true, nil},
		{"missing", uuid.NewString(), token, false, 404, true, nil},
		{"other user", id, otherToken, false, 404, true, nil},
		{"invalid UUID", "bad", token, false, 400, false, nil},
		{"zero UUID", uuid.Nil.String(), token, false, 400, false, nil},
		{"no auth", id, "", false, 401, false, nil},
		{"invalid auth", id, "invalid", false, 401, false, nil},
		{"repository error", id, token, false, 500, true, errors.New("private SQL details")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &markNotificationRepository{notificationRepositoryStub: notificationRepositoryStub{err: tc.err}, notification: model.Notification{ID: id, UserID: owner.String(), IsRead: tc.read}}
			routes := New(fakePinger{}, nil, nil, nil, nil, nil, nil, nil, serviceimpl.NewNotificationService(repo), a.Authenticator)
			for attempt := 0; attempt < 2; attempt++ {
				req := httptest.NewRequest(http.MethodPatch, "/api/v1/notifications/"+tc.id+"/read?user_id="+owner.String(), nil)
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
				if tc.status == 204 {
					if rec.Body.Len() != 0 || !repo.notification.IsRead {
						t.Fatalf("body=%s notification=%+v", rec.Body, repo.notification)
					}
				} else if repo.notification.IsRead != tc.read {
					t.Fatal("unauthorized or failed update changed state")
				}
				if tc.status == 404 && strings.TrimSpace(rec.Body.String()) != `{"error":"notification not found"}` {
					t.Fatalf("body=%s", rec.Body)
				}
				if strings.Contains(rec.Body.String(), "private") {
					t.Fatal("internal error exposed")
				}
			}
		})
	}
}
func TestMarkNotificationAsReadSwagger(t *testing.T) {
	a := testutil.NewAuth(t)
	rec := httptest.NewRecorder()
	New(fakePinger{}, nil, nil, nil, nil, nil, nil, nil, nil, a.Authenticator).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil))
	var spec struct {
		Paths map[string]map[string]struct {
			Responses map[string]json.RawMessage `json:"responses"`
			Security  []map[string][]string      `json:"security"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &spec); err != nil {
		t.Fatal(err)
	}
	op, ok := spec.Paths["/api/v1/notifications/{notificationId}/read"]["patch"]
	if !ok || len(op.Security) != 1 {
		t.Fatal("missing route or security")
	}
	if _, ok := op.Security[0]["BearerAuth"]; !ok {
		t.Fatal("missing BearerAuth")
	}
	for _, status := range []string{"204", "400", "401", "404", "500"} {
		if _, ok := op.Responses[status]; !ok {
			t.Fatalf("missing response %s", status)
		}
	}
	var success map[string]json.RawMessage
	if err := json.Unmarshal(op.Responses["204"], &success); err != nil {
		t.Fatal(err)
	}
	if _, ok := success["schema"]; ok {
		t.Fatal("204 must not declare a response body")
	}
}
