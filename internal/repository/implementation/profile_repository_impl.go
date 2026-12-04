package implementation

import "social/internal/repository"

type postgresProfileRepository struct {
	db queryRower
}

func NewProfileRepository(db queryRower) repository.ProfileRepository {
	return &postgresProfileRepository{db: db}
}
