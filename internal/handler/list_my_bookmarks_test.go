package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"social/internal/model"
	"social/internal/service"
	"social/internal/testutil"
)

type fakeMarketplaceClient struct {
	agents []service.SavedAgent
	err    error
}

func (f *fakeMarketplaceClient) GetSavedAgents(_ string) ([]service.SavedAgent, error) {
	return f.agents, f.err
}

func (f *fakeMarketplaceClient) GetAgentsByCreator(context.Context, string, int, int) ([]service.AgentSummary, error) {
	return nil, errors.New("unexpected GetAgentsByCreator call")
}

func TestListMyBookmarks(t *testing.T) {
	a := testutil.NewAuth(t)
	userID := uuid.New()
	token := a.Token(t, a.Claims(userID))
	postID := uuid.NewString()

	for _, tc := range []struct {
		name        string
		query       string
		svc         fakeBookmarkService
		marketplace fakeMarketplaceClient
		status      int
		wantType    string
	}{
		{"default type returns posts", "", fakeBookmarkService{bookmark: model.Bookmark{ID: uuid.NewString(), PostID: postID, UserID: userID.String()}}, fakeMarketplaceClient{}, http.StatusOK, "posts"},
		{"explicit type=posts", "?type=posts", fakeBookmarkService{bookmark: model.Bookmark{ID: uuid.NewString(), PostID: postID, UserID: userID.String()}}, fakeMarketplaceClient{}, http.StatusOK, "posts"},
		{"empty list", "", fakeBookmarkService{}, fakeMarketplaceClient{}, http.StatusOK, "posts"},
		{"type=agents success", "?type=agents", fakeBookmarkService{}, fakeMarketplaceClient{agents: []service.SavedAgent{{ID: uuid.NewString(), Name: "my-agent"}}}, http.StatusOK, "agents"},
		{"type=agents empty", "?type=agents", fakeBookmarkService{}, fakeMarketplaceClient{}, http.StatusOK, "agents"},
		{"type=agents marketplace error", "?type=agents", fakeBookmarkService{}, fakeMarketplaceClient{err: errors.New("connection refused")}, http.StatusBadGateway, ""},
		{"invalid type", "?type=invalid", fakeBookmarkService{}, fakeMarketplaceClient{}, http.StatusBadRequest, ""},
		{"internal error", "", fakeBookmarkService{err: errors.New("db error")}, fakeMarketplaceClient{}, http.StatusInternalServerError, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := tc.svc
			mp := tc.marketplace
			mux := http.NewServeMux()
			mux.Handle("GET /api/v1/profiles/me/bookmarks", a.Authenticator.RequireAuth(ListMyBookmarks(&svc, &mp)))
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/api/v1/profiles/me/bookmarks"+tc.query, nil)
			req.Header.Set("Authorization", "Bearer "+token)
			mux.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tc.status, rec.Body)
			}
			if tc.status == http.StatusOK {
				var got struct {
					Type  string            `json:"type"`
					Items []json.RawMessage `json:"items"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if got.Type != tc.wantType {
					t.Fatalf("type = %s, want %s", got.Type, tc.wantType)
				}
			}
		})
	}
}

func TestListMyBookmarksMissingIdentity(t *testing.T) {
	svc := &fakeBookmarkService{}
	mp := &fakeMarketplaceClient{}
	rec := httptest.NewRecorder()
	ListMyBookmarks(svc, mp).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/profiles/me/bookmarks", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}
