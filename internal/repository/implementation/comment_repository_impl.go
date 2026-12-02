package implementation

import (
	"context"

	"github.com/jackc/pgx/v5"
	"social/internal/repository"
)

type transactionBeginner interface {
	Begin(context.Context) (pgx.Tx, error)
}

type postgresCommentRepository struct {
	db transactionBeginner
}

func NewCommentRepository(db transactionBeginner) repository.CommentRepository {
	return &postgresCommentRepository{db: db}
}
