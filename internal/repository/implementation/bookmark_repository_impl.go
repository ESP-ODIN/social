package implementation

import (
	"social/internal/repository"
)

type postgresBookmarkRepository struct {
	db queryRower
}

func NewBookmarkRepository(db queryRower) repository.BookmarkRepository {
	return &postgresBookmarkRepository{db: db}
}
