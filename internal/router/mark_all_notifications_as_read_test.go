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
	serviceimpl "social/internal/service/implementation"
	"social/internal/testutil"
)

func (r *notificationRepositoryStub) MarkAllAsRead(context.Context, string) error {
	return errors.New("unexpected MarkAllAsRead call")
}

type markAllNotificationsRepository struct {
	notificationRepositoryStub
	notifications []model.Notification
}

func (r *markAllNotificationsRepository) MarkAllAsRead(_ context.Context, userID string) error {
	r.called, r.userID = true, userID
	if r.err != nil {
		return r.err
	}
	for i := range r.notifications {
		if r.notifications[i].UserID == userID {
			r.notifications[i].IsRead = true
		}
	}
	return nil
}
func TestMarkAllNotificationsAsReadRoute(t *testing.T) {
	a := testutil.NewAuth(t)
	owner, other := uuid.New(), uuid.New()
	token := a.Token(t, a.Claims(owner))
	for _, tc := range []struct {
		name, token string
		empty, read bool
		status      int
		called      bool
		err         error
	}{
		{"multiple unread", token, false, false, 204, true, nil},
		{"already read", token, false, true, 204, true, nil},
		{"empty", token, true, false, 204, true, nil},
		{"no auth", "", false, false, 401, false, nil},
		{"invalid JWT", "invalid", false, false, 401, false, nil},
		{"repository error", token, false, false, 500, true, errors.New("private SQL details")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &markAllNotificationsRepository{notificationRepositoryStub: notificationRepositoryStub{err: tc.err}}
			if !tc.empty {
				repo.notifications = []model.Notification{{ID: "a", UserID: owner.String(), IsRead: tc.read}, {ID: "b", UserID: owner.String(), IsRead: tc.read}, {ID: "c", UserID: other.String()}}
			}
			routes := New(fakePinger{}, nil, nil, nil, nil, nil, nil, nil, serviceimpl.NewNotificationService(repo), a.Authenticator)
			for attempt := 0; attempt < 2; attempt++ {
				req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications/read-all?user_id="+other.String(), nil)
				if tc.token != "" {
					req.Header.Set("Authorization", "Bearer "+tc.token)
				}
				rec := httptest.NewRecorder()
				routes.ServeHTTP(rec, req)
				if rec.Code != tc.status || repo.called != tc.called {
					t.Fatalf("status=%d called=%v body=%s", rec.Code, repo.called, rec.Body)
				}
				if tc.called && repo.userID != owner.String() {
					t.Fatalf("userID=%s", repo.userID)
				}
				if tc.status == 204 && rec.Body.Len() != 0 {
					t.Fatalf("body=%s", rec.Body)
				}
				for _, n := range repo.notifications {
					want := tc.read || tc.status == 204
					if n.UserID == other.String() {
						want = false
					}
					if n.IsRead != want {
						t.Fatalf("notification=%+v", n)
					}
				}
				if strings.Contains(rec.Body.String(), "private") {
					t.Fatal("internal error exposed")
				}
			}
		})
	}
}
func TestMarkAllNotificationsAsReadSwagger(t *testing.T) {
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
	op, ok := spec.Paths["/api/v1/notifications/read-all"]["post"]
	if !ok || len(op.Security) != 1 {
		t.Fatal("missing route or security")
	}
	if _, ok := op.Security[0]["BearerAuth"]; !ok {
		t.Fatal("missing BearerAuth")
	}
	for _, status := range []string{"204", "401", "500"} {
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
