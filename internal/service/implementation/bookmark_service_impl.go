package implementation

import (
	"social/internal/repository"
	"social/internal/service"
)

type bookmarkService struct {
	repo repository.BookmarkRepository
}

func NewBookmarkService(repo repository.BookmarkRepository) service.BookmarkService {
	return &bookmarkService{repo: repo}
}
