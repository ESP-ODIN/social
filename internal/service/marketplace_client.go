package service

import "encoding/json"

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

type MarketplaceClient interface {
	GetSavedAgents(authHeader string) ([]SavedAgent, error)
}
