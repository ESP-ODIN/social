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
	"social/internal/dto"
	"social/internal/model"
	serviceimpl "social/internal/service/implementation"
	"social/internal/testutil"
)

type notificationRepositoryStub struct {
	userID         string
	limit, offset  int
	unread, called bool
	empty          bool
	err            error
}

func (r *notificationRepositoryStub) ListByUserID(_ context.Context, userID string, limit, offset int, unread bool) ([]model.Notification, int64, error) {
	r.called, r.userID, r.limit, r.offset, r.unread = true, userID, limit, offset, unread
	if r.empty {
		return nil, 0, r.err
	}
	payload := "plain text"
	return []model.Notification{{ID: uuid.NewString(), UserID: userID, Type: "comment", PayloadJSON: &payload}}, 8, r.err
}
func TestListMyNotificationsRoute(t *testing.T) {
	a := testutil.NewAuth(t)
	userID := uuid.New()
	token := a.Token(t, a.Claims(userID))
	for _, tc := range []struct {
		name, query, token    string
		status, limit, offset int
		unread, empty, called bool
		err                   error
	}{
		{"defaults", "", token, 200, 20, 0, false, false, true, nil},
		{"pagination", "?limit=1&offset=2", token, 200, 1, 2, false, false, true, nil},
		{"unread", "?unread=true", token, 200, 20, 0, true, false, true, nil},
		{"all", "?unread=false", token, 200, 20, 0, false, false, true, nil},
		{"empty", "", token, 200, 20, 0, false, true, true, nil},
		{"spoofed user", "?user_id=" + uuid.NewString(), token, 200, 20, 0, false, false, true, nil},
		{"missing JWT", "", "", 401, 0, 0, false, false, false, nil},
		{"invalid JWT", "", "invalid", 401, 0, 0, false, false, false, nil},
		{"zero limit", "?limit=0", token, 400, 0, 0, false, false, false, nil},
		{"negative limit", "?limit=-1", token, 400, 0, 0, false, false, false, nil},
		{"excessive limit", "?limit=101", token, 400, 0, 0, false, false, false, nil},
		{"negative offset", "?offset=-1", token, 400, 0, 0, false, false, false, nil},
		{"invalid limit", "?limit=abc", token, 400, 0, 0, false, false, false, nil},
		{"empty limit", "?limit=", token, 400, 0, 0, false, false, false, nil},
		{"fractional offset", "?offset=1.5", token, 400, 0, 0, false, false, false, nil},
		{"overflow", "?offset=999999999999999999999", token, 400, 0, 0, false, false, false, nil},
		{"invalid unread", "?unread=maybe", token, 400, 0, 0, false, false, false, nil},
		{"empty unread", "?unread=", token, 400, 0, 0, false, false, false, nil},
		{"storage failure", "", token, 500, 20, 0, false, false, true, errors.New("private SQL details")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &notificationRepositoryStub{empty: tc.empty, err: tc.err}
			routes := New(fakePinger{}, nil, nil, nil, nil, nil, nil, nil, serviceimpl.NewNotificationService(repo), a.Authenticator)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications"+tc.query, nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			routes.ServeHTTP(rec, req)
			if rec.Code != tc.status || repo.called != tc.called {
				t.Fatalf("status=%d called=%v body=%s", rec.Code, repo.called, rec.Body)
			}
			if tc.called && (repo.userID != userID.String() || repo.limit != tc.limit || repo.offset != tc.offset || repo.unread != tc.unread) {
				t.Fatalf("repo=%+v", repo)
			}
			if tc.status == 200 {
				var got dto.NotificationsResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if rec.Header().Get("Content-Type") != "application/json" || got.Notifications == nil {
					t.Fatalf("body=%s", rec.Body)
				}
				if tc.empty {
					if len(got.Notifications) != 0 || got.UnreadCount != 0 {
						t.Fatalf("response=%+v", got)
					}
				} else if len(got.Notifications) != 1 || got.Notifications[0].UserID != userID.String() || got.UnreadCount != 8 || *got.Notifications[0].PayloadJSON != "plain text" {
					t.Fatalf("response=%+v", got)
				}
			}
			if strings.Contains(rec.Body.String(), "private SQL details") {
				t.Fatal("internal error exposed")
			}
		})
	}
}
func TestNotificationsIdentityIsolation(t *testing.T) {
	a := testutil.NewAuth(t)
	repo := &notificationRepositoryStub{}
	routes := New(fakePinger{}, nil, nil, nil, nil, nil, nil, nil, serviceimpl.NewNotificationService(repo), a.Authenticator)
	for _, userID := range []uuid.UUID{uuid.New(), uuid.New()} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications?unread=true", nil)
		req.Header.Set("Authorization", "Bearer "+a.Token(t, a.Claims(userID)))
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, req)
		var got dto.NotificationsResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if rec.Code != 200 || repo.userID != userID.String() || len(got.Notifications) != 1 || got.Notifications[0].UserID != userID.String() {
			t.Fatalf("wrong user: %+v", got)
		}
	}
}

func TestListMyNotificationsSwagger(t *testing.T) {
	a := testutil.NewAuth(t)
	rec := httptest.NewRecorder()
	New(fakePinger{}, nil, nil, nil, nil, nil, nil, nil, nil, a.Authenticator).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil))
	var spec struct {
		Paths map[string]map[string]struct {
			Security   []map[string][]string      `json:"security"`
			Responses  map[string]json.RawMessage `json:"responses"`
			Parameters []struct {
				Name string `json:"name"`
			} `json:"parameters"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &spec); err != nil {
		t.Fatal(err)
	}
	op, ok := spec.Paths["/api/v1/notifications"]["get"]
	if !ok || len(op.Security) != 1 {
		t.Fatal("missing GET notifications or security")
	}
	if _, ok := op.Security[0]["BearerAuth"]; !ok {
		t.Fatal("missing BearerAuth")
	}
	for _, status := range []string{"200", "400", "401", "500"} {
		if _, ok := op.Responses[status]; !ok {
			t.Fatalf("missing response %s", status)
		}
	}
	params := map[string]bool{}
	for _, p := range op.Parameters {
		params[p.Name] = true
	}
	if len(params) != 3 || !params["limit"] || !params["offset"] || !params["unread"] {
		t.Fatalf("parameters=%v", params)
	}
}
