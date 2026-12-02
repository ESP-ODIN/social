package implementation

import (
	"social/internal/repository"
	"social/internal/service"
)

type commentService struct {
	repo repository.CommentRepository
}

func NewCommentService(repo repository.CommentRepository) service.CommentService {
	return &commentService{repo: repo}
}
