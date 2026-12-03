package implementation

import (
	"social/internal/repository"
	"social/internal/service"
)

type reportService struct {
	repo repository.ReportRepository
}

func NewReportService(repo repository.ReportRepository) service.ReportService {
	return &reportService{repo: repo}
}
