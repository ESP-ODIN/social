package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/google/uuid"
	"social/internal/dto"
	"social/internal/service"
	"social/internal/testutil"
)

type agentsMarketplaceClient struct {
	fakeMarketplaceClient
	agents        []service.AgentSummary
	err           error
	called        bool
	creatorID     string
	limit, offset int
}

func (f *agentsMarketplaceClient) GetAgentsByCreator(_ context.Context, creatorID string, limit, offset int) ([]service.AgentSummary, error) {
	f.called, f.creatorID, f.limit, f.offset = true, creatorID, limit, offset
	return f.agents, f.err
}

func TestGetProfilesMeAgents(t *testing.T) {
	userID := uuid.New()
	a := testutil.NewAuth(t)
	token := a.Token(t, a.Claims(userID))
	agents := []service.AgentSummary{{ID: uuid.NewString(), Name: "reviewer"}}
	for _, tc := range []struct {
		name, query   string
		agents        []service.AgentSummary
		err           error
		status        int
		limit, offset int
		body          string
	}{
		{"default page", "", agents, nil, 200, 20, 0, ""},
		{"explicit page", "?limit=5&offset=10", agents, nil, 200, 5, 10, ""},
		{"no agents is an empty array", "", nil, nil, 200, 20, 0, "[]\n"},
		{"marketplace unavailable", "", nil, errors.New("connection refused"), 502, 20, 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mp := &agentsMarketplaceClient{agents: tc.agents, err: tc.err}
			req := httptest.NewRequest(http.MethodGet, "/api/v1/profiles/me/agents"+tc.query, nil)
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()
			a.Authenticator.RequireAuth(GetProfilesMeAgents(mp)).ServeHTTP(rec, req)
			// The creator must come from the JWT.
			if rec.Code != tc.status || !mp.called || mp.creatorID != userID.String() || mp.limit != tc.limit || mp.offset != tc.offset || rec.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("status=%d, client=%+v, body=%s", rec.Code, mp, rec.Body)
			}
			switch {
			case tc.body != "":
				if rec.Body.String() != tc.body {
					t.Fatalf("body=%q", rec.Body)
				}
			case tc.status == 200:
				var got []service.AgentSummary
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || !reflect.DeepEqual(got, tc.agents) {
					t.Fatalf("invalid response: %s", rec.Body)
				}
			default:
				var response dto.ErrorResponse
				// Marketplace's own error must not leak to the caller.
				if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil || response.Error != "could not fetch agents from marketplace" {
					t.Fatalf("invalid error: %s", rec.Body)
				}
			}
		})
	}
}

func TestGetProfilesMeAgentsBadQuery(t *testing.T) {
	a := testutil.NewAuth(t)
	token := a.Token(t, a.Claims(uuid.New()))
	for _, query := range []string{"?limit=abc", "?limit=0", "?limit=101", "?offset=-1", "?offset=1.5"} {
		mp := &agentsMarketplaceClient{}
		req := httptest.NewRequest(http.MethodGet, "/api/v1/profiles/me/agents"+query, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		a.Authenticator.RequireAuth(GetProfilesMeAgents(mp)).ServeHTTP(rec, req)
		var response dto.ErrorResponse
		if rec.Code != 400 || mp.called || json.Unmarshal(rec.Body.Bytes(), &response) != nil || response.Error != service.ErrInvalidAgentPagination.Error() {
			t.Fatalf("%s: status=%d called=%v body=%s", query, rec.Code, mp.called, rec.Body)
		}
	}
}

func TestGetProfilesMeAgentsMissingIdentity(t *testing.T) {
	mp := &agentsMarketplaceClient{}
	rec := httptest.NewRecorder()
	// Called without RequireAuth: the handler itself must refuse with a JSON 401.
	GetProfilesMeAgents(mp).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/profiles/me/agents", nil))
	var response dto.ErrorResponse
	if rec.Code != http.StatusUnauthorized || mp.called || json.Unmarshal(rec.Body.Bytes(), &response) != nil || response.Error != "unauthorized" {
		t.Fatalf("status=%d, called=%v, body=%s", rec.Code, mp.called, rec.Body)
	}
}
