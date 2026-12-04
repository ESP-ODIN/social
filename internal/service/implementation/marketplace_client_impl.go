package implementation

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"social/internal/service"
)

type marketplaceClient struct {
	baseURL string
	http    *http.Client
}

func NewMarketplaceClient(baseURL string) service.MarketplaceClient {
	return &marketplaceClient{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *marketplaceClient) GetSavedAgents(authHeader string) ([]service.SavedAgent, error) {
	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/api/v1/profiles/me/saved-agents", nil)
	if err != nil {
		return nil, fmt.Errorf("marketplace request: %w", err)
	}
	req.Header.Set("Authorization", authHeader)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("marketplace call failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("marketplace returned status %d", resp.StatusCode)
	}

	var body struct {
		Data []service.SavedAgent `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("marketplace response decode: %w", err)
	}
	return body.Data, nil
}

func (c *marketplaceClient) GetAgentsByCreator(ctx context.Context, creatorID string, limit, offset int) ([]service.AgentSummary, error) {
	query := url.Values{}
	query.Set("creator_id", creatorID)
	query.Set("limit", strconv.Itoa(limit))
	query.Set("offset", strconv.Itoa(offset))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/v1/agents?"+query.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("marketplace request: %w", err)
	}
	// No Authorization header: without it marketplace returns published agents only.

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("marketplace call failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("marketplace returned status %d", resp.StatusCode)
	}

	var body struct {
		Data []service.AgentSummary `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("marketplace response decode: %w", err)
	}
	return body.Data, nil
}
