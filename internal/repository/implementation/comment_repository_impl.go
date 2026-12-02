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
	db commentDatabase
}

type commentDatabase interface {
	transactionBeginner
	queryRower
}

func NewCommentRepository(db commentDatabase) repository.CommentRepository {
	return &postgresCommentRepository{db: db}
}
