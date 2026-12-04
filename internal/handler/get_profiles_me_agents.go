package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/ESP-ODIN/authkit-go"

	"social/internal/service"
)

// GetProfilesMeAgents godoc
//
//	@Summary		Get my agents
//	@Description	Returns a page of the agents the authenticated user has published, newest first. Drafts are not included. The agents come from the marketplace service; the user is taken from the JWT.
//	@Tags			profiles
//	@Produce		json
//	@Security		BearerAuth
//	@Param			limit	query		int	false	"Page size"	default(20)	minimum(1)	maximum(100)
//	@Param			offset	query		int	false	"Number of agents to skip"	default(0)	minimum(0)
//	@Success		200		{array}		service.AgentSummary
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		401		{string}	string	"Unauthorized"
//	@Failure		502		{object}	dto.ErrorResponse
//	@Router			/api/v1/profiles/me/agents [get]
func GetProfilesMeAgents(marketplace service.MarketplaceClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authkit.IdentityFromContext(r.Context())
		if !ok {
			writeProfileError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		limit, offset, ok := parsePostPagination(r)
		if !ok || limit < 1 || limit > 100 || offset < 0 {
			writeProfileError(w, http.StatusBadRequest, service.ErrInvalidAgentPagination.Error())
			return
		}
		agents, err := marketplace.GetAgentsByCreator(r.Context(), identity.ID.String(), limit, offset)
		if err != nil {
			slog.Error("get my agents failed", "error", err)
			writeProfileError(w, http.StatusBadGateway, "could not fetch agents from marketplace")
			return
		}
		if agents == nil {
			agents = []service.AgentSummary{}
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(agents); err != nil {
			slog.Error("write get my agents response failed", "error", err)
		}
	}
}
