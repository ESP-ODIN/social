package router

import (
	"net/http"

	"social/internal/handler"
	"social/internal/service"

	"github.com/ESP-ODIN/authkit-go"
)

func registerProfileRoutes(mux *http.ServeMux, user service.ProfilesService, authenticator *authkit.Authenticator) {
	mux.Handle("GET /api/v1/profiles/me", authenticator.RequireAuth(handler.GetProfilesMe(user)))
	mux.Handle("PATCH /api/v1/profiles/me", authenticator.RequireAuth(handler.UpdateProfile(user)))

}
