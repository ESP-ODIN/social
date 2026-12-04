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
	mux.Handle("GET /api/v1/profiles/{userId}", optionalAuth(authenticator, handler.GetProfilesUserId(user)))
}

// optionalAuth lets anonymous requests through; when an Authorization header
// is sent, the token must be valid and its identity is placed in the context.
func optionalAuth(authenticator *authkit.Authenticator, next http.Handler) http.Handler {
	authenticated := authenticator.RequireAuth(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.Header.Values("Authorization")) == 0 {
			next.ServeHTTP(w, r)
			return
		}
		authenticated.ServeHTTP(w, r)
	})
}
