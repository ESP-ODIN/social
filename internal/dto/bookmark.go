package dto

type BookmarksResponse struct {
	Type  string `json:"type" example:"posts"`
	Items any    `json:"items"`
}
