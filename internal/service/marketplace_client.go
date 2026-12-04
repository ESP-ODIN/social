package service

import (
	"context"
	"encoding/json"
	"errors"
)

var ErrInvalidAgentPagination = errors.New("limit must be between 1 and 100 and offset must be non-negative")

type SavedAgent struct {
	ID             string          `json:"id"`
	Name           string          `json:"name"`
	CreatorID      string          `json:"creator_id"`
	Category       string          `json:"category"`
	AgentType      string          `json:"agent_type"`
	Runtime        string          `json:"runtime"`
	Description    *string         `json:"description,omitempty"`
	IsOfficialPick bool            `json:"is_official_pick"`
	DownloadsCount int             `json:"downloads_count"`
	LikesCount     int             `json:"likes_count"`
	Tags           []string        `json:"tags"`
	Version        *string         `json:"version,omitempty"`
	Permissions    json.RawMessage `json:"permissions,omitempty"`
	CreatedAt      string          `json:"created_at"`
	UpdatedAt      string          `json:"updated_at"`
}

// AgentSummary is the short form of a published marketplace agent, as listed
// on a creator's profile. Fields marketplace sends that are not listed here are ignored.
type AgentSummary struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	AgentType   string  `json:"agent_type"`
	Description *string `json:"description,omitempty"`
	CreatedAt   string  `json:"created_at"`
}

type MarketplaceClient interface {
	GetSavedAgents(authHeader string) ([]SavedAgent, error)
	// GetAgentsByCreator lists the published agents of a creator. It sends no
	// JWT on purpose: marketplace adds the creator's drafts only when the caller
	// is that creator, and this list must show published agents only.
	GetAgentsByCreator(ctx context.Context, creatorID string, limit, offset int) ([]AgentSummary, error)
}
