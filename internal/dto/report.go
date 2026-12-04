package dto

type CreateReportRequest struct {
	Reason  string  `json:"reason" example:"spam"`
	Details *string `json:"details,omitempty" example:"This is spam content"`
}
