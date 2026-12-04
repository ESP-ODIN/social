package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"social/internal/service"
	serviceimpl "social/internal/service/implementation"
	"social/internal/testutil"
)

func TestGetProfilesMeAgentsRoute(t *testing.T) {
	a := testutil.NewAuth(t)
	me := uuid.New()
	var creatorID, authorization string
	marketplace := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/agents" {
			http.NotFound(w, r)
			return
		}
		creatorID, authorization = r.URL.Query().Get("creator_id"), r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"data":[{"id":"a1","name":"reviewer","publication_status":"published"}]}`))
	}))
	defer marketplace.Close()
	routes := New(fakePinger{}, nil, nil, nil, nil, nil, serviceimpl.NewMarketplaceClient(marketplace.URL), nil, nil, a.Authenticator)
	token := a.Token(t, a.Claims(me))

	for _, tc := range []struct {
		name, query, token string
		status             int
	}{
		{"my agents", "", token, 200},
		{"bad pagination", "?limit=0", token, 400},
		{"missing token", "", "", 401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			creatorID = ""
			req := httptest.NewRequest(http.MethodGet, "/api/v1/profiles/me/agents"+tc.query, nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			routes.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("status=%d, body=%s", rec.Code, rec.Body)
			}
			if tc.status == 200 {
				var agents []service.AgentSummary
				if err := json.Unmarshal(rec.Body.Bytes(), &agents); err != nil || len(agents) != 1 || agents[0].ID != "a1" || creatorID != me.String() || authorization != "" {
					t.Fatalf("agents=%s creator_id=%q authorization=%q", rec.Body, creatorID, authorization)
				}
			}
		})
	}

	t.Run("marketplace down", func(t *testing.T) {
		down := httptest.NewServer(http.NotFoundHandler())
		down.Close()
		routes := New(fakePinger{}, nil, nil, nil, nil, nil, serviceimpl.NewMarketplaceClient(down.URL), nil, nil, a.Authenticator)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/profiles/me/agents", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadGateway {
			t.Fatalf("status=%d, body=%s", rec.Code, rec.Body)
		}
	})
}
