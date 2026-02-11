package repository_token

import (
	"github.com/dqso/mincer/server/internal/log"
)

type Repository struct {
	logger log.Logger

	userIDPool uint64
}

func NewRepository(logger log.Logger) *Repository {
	return &Repository{
		logger: logger.With(log.Module("repo_token")),
	}
}
