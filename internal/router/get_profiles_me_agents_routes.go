package router

import (
	"net/http"

	"github.com/ESP-ODIN/authkit-go"

	"social/internal/handler"
	"social/internal/service"
)

func registerProfileAgentsRoutes(mux *http.ServeMux, marketplace service.MarketplaceClient, authenticator *authkit.Authenticator) {
	mux.Handle("GET /api/v1/profiles/me/agents", authenticator.RequireAuth(handler.GetProfilesMeAgents(marketplace)))
}
