package implementation

import (
	"social/internal/repository"
)

type postgresReportRepository struct {
	db queryRower
}

func NewReportRepository(db queryRower) repository.ReportRepository {
	return &postgresReportRepository{db: db}
}
