package implementation

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"social/internal/service"
)

func TestGetAgentsByCreator(t *testing.T) {
	description := "Reviews pull requests"
	var got *http.Request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		w.Header().Set("Content-Type", "application/json")
		// Extra fields marketplace sends must be ignored.
		_, _ = w.Write([]byte(`{"data":[{"id":"a1","name":"reviewer","creator_id":"u1","category":"dev","agent_type":"cli","description":"Reviews pull requests","publication_status":"published","created_at":"2026-12-01T10:00:00Z","likes_count":3}]}`))
	}))
	defer server.Close()

	agents, err := NewMarketplaceClient(server.URL).GetAgentsByCreator(context.Background(), "u1", 5, 10)
	if err != nil {
		t.Fatal(err)
	}
	want := []service.AgentSummary{{ID: "a1", Name: "reviewer", Category: "dev", AgentType: "cli", Description: &description, CreatedAt: "2026-12-01T10:00:00Z"}}
	if !reflect.DeepEqual(agents, want) {
		t.Fatalf("agents = %+v", agents)
	}
	query := got.URL.Query()
	if got.Method != http.MethodGet || got.URL.Path != "/api/v1/agents" || query.Get("creator_id") != "u1" || query.Get("limit") != "5" || query.Get("offset") != "10" {
		t.Fatalf("unexpected request %s %s", got.Method, got.URL)
	}
	// With a JWT, marketplace would add the creator's drafts.
	if got.Header.Get("Authorization") != "" {
		t.Fatalf("no Authorization header must be sent, got %q", got.Header.Get("Authorization"))
	}
}

func TestGetAgentsByCreatorEmpty(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	defer server.Close()
	agents, err := NewMarketplaceClient(server.URL).GetAgentsByCreator(context.Background(), "u1", 20, 0)
	if err != nil || len(agents) != 0 {
		t.Fatalf("agents=%+v err=%v", agents, err)
	}
}

func TestGetAgentsByCreatorErrors(t *testing.T) {
	for _, tc := range []struct {
		name    string
		handler http.HandlerFunc
	}{
		{"error status", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) }},
		{"invalid JSON", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`not json`)) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(tc.handler)
			defer server.Close()
			if _, err := NewMarketplaceClient(server.URL).GetAgentsByCreator(context.Background(), "u1", 20, 0); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	t.Run("marketplace down", func(t *testing.T) {
		server := httptest.NewServer(http.NotFoundHandler())
		server.Close()
		if _, err := NewMarketplaceClient(server.URL).GetAgentsByCreator(context.Background(), "u1", 20, 0); err == nil {
			t.Fatal("expected an error")
		}
	})

	t.Run("caller gone", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		}))
		defer server.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		start := time.Now()
		if _, err := NewMarketplaceClient(server.URL).GetAgentsByCreator(ctx, "u1", 20, 0); err == nil {
			t.Fatal("expected an error")
		}
		if time.Since(start) > time.Second {
			t.Fatal("request was not cancelled with the caller's context")
		}
	})
}
